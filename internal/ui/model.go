package ui

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/sync"
	"lightlaunchpad/internal/version"
)

const AppName = "LightLaunchpad"

const splashDuration = 1200 * time.Millisecond

type phase int

const (
	phaseSplash phase = iota
	phaseDashboard
)

type panel int

const (
	panelSync panel = iota
	panelBuild
	panelRun
	panelCount
)

type focusArea int

const (
	areaContext focusArea = iota
	areaSync
	areaBuild
	areaRun
	areaOutput
	areaCount
)

func (a focusArea) actionPanel() (panel, bool) {
	switch a {
	case areaSync:
		return panelSync, true
	case areaBuild:
		return panelBuild, true
	case areaRun:
		return panelRun, true
	default:
		return 0, false
	}
}

func panelFocus(p panel) focusArea {
	switch p {
	case panelSync:
		return areaSync
	case panelBuild:
		return areaBuild
	case panelRun:
		return areaRun
	}
	return areaContext
}

type splashDoneMsg struct{}

type Model struct {
	width      int
	height     int
	projectDir string
	homeDir    string

	phase            phase
	focus            focusArea
	outputFullscreen bool
	setupOpen        bool

	runItems     []string
	runTargets   []runItem
	runSel       int
	runSelKey    string
	runSelManual bool
	output       []string

	devices       []run.Device
	avds          []run.AVD
	avdNames      map[string]string
	runStates     map[targetKey]*runState
	desktopStates map[targetKey]*desktopState
	desktopRun    *run.Desktop
	desktopKey    targetKey
	tracker       *run.Tracker
	trackerAdb    string
	runRefreshGen int

	envChecked bool
	report     android.Report

	projectModel project.Model
	selection    project.Target
	remembered   map[string]project.Target
	targetStates map[targetKey]*targetState
	buildStates  map[targetKey]*buildState
	activeKey    targetKey

	pickerOpen    bool
	contextColumn int
	pickerIndex   int

	syncScroll   int
	buildScroll  int
	setupScroll  int
	outputScroll int
	outputFollow bool

	running         bool
	taskPanel       panel
	syncRefresh     bool
	syncRun         *sync.Run
	buildRun        *build.Run
	runRun          *run.Run
	cancelRequested bool
	spinnerFrame    int

	updateCtx    context.Context
	updateCancel context.CancelFunc
	updateLatest string
}

func New(projectDir, homeDir string) Model {
	updateCtx, updateCancel := context.WithCancel(context.Background())
	return Model{
		projectDir:    projectDir,
		homeDir:       homeDir,
		phase:         phaseSplash,
		focus:         areaRun,
		selection:     project.DefaultSelection(),
		remembered:    map[string]project.Target{},
		targetStates:  map[targetKey]*targetState{},
		buildStates:   map[targetKey]*buildState{},
		runStates:     map[targetKey]*runState{},
		desktopStates: map[targetKey]*desktopState{},
		avdNames:      map[string]string{},
		outputFollow:  true,
		updateCtx:     updateCtx,
		updateCancel:  updateCancel,
	}
}

func splitPath(path string) (prefix, base string) {
	i := strings.LastIndex(path, string(filepath.Separator))
	if i < 0 {
		return "", path
	}
	return path[:i+1], path[i+1:]
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{detectEnvCmd(m.projectDir, m.homeDir)}
	if cmd := m.updateCheckCmd(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if m.phase == phaseSplash {
		cmds = append(cmds, tea.Tick(splashDuration, func(time.Time) tea.Msg {
			return splashDoneMsg{}
		}))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case splashDoneMsg:
		m.phase = phaseDashboard
	case envMsg:
		return m.handleEnv(msg)
	case updateAvailableMsg:
		if msg.latest != "" {
			m.updateLatest = msg.latest
		}
	case taskStartedMsg:
		return m.handleTaskStarted(msg)
	case taskStartFailedMsg:
		return m.handleTaskStartFailed(msg)
	case syncEventMsg:
		return m.handleSyncEvent(msg)
	case buildStartedMsg:
		return m.handleBuildStarted(msg)
	case buildEventMsg:
		return m.handleBuildEvent(msg)
	case runStartedMsg:
		return m.handleRunStarted(msg)
	case runStartFailedMsg:
		return m.handleRunStartFailed(msg)
	case runEventMsg:
		return m.handleRunEvent(msg)
	case desktopStartMsg:
		return m.handleDesktopStart(msg)
	case desktopEventMsg:
		return m.handleDesktopEvent(msg)
	case trackerStartedMsg:
		return m.handleTrackerStarted(msg)
	case trackerSnapshotMsg:
		return m.handleTrackerSnapshot(msg)
	case trackerRestartMsg:
		return m.handleTrackerRestart()
	case runRefreshMsg:
		return m.handleRunRefresh(msg)
	case avdNamesMsg:
		return m.handleAvdNames(msg)
	case spinnerTickMsg:
		if !m.running {
			return m, nil
		}
		m.spinnerFrame++
		return m, spinnerTickCmd()
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.phase == phaseSplash {
		if key == "ctrl+c" {
			if m.tracker != nil {
				m.tracker.Cancel()
				m.tracker = nil
			}
			m.cancelUpdate()
			return m, tea.Quit
		}
		m.phase = phaseDashboard
		return m, nil
	}

	if m.running {
		switch key {
		case "esc", "ctrl+c":
			return m, m.cancelTask()
		case "l":
			m.outputFullscreen = !m.outputFullscreen
		case "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return m, nil
	}

	if key == "q" || key == "ctrl+c" {
		m.stopDesktop()
		if m.tracker != nil {
			m.tracker.Cancel()
			m.tracker = nil
		}
		m.cancelUpdate()
		return m, tea.Quit
	}

	if key == "u" && m.updateLatest != "" {
		return m, m.copyUpdateCommand()
	}

	if m.pickerOpen {
		return m.handlePickerKey(key)
	}

	if m.outputFullscreen {
		switch key {
		case "l", "esc":
			m.outputFullscreen = false
		case "e":
			m.outputFullscreen = false
			m.setupOpen = true
			m.setupScroll = 0
		case "pgup", "pgdown", "home", "end":
			m.handleScrollKey(key)
		}
		return m, nil
	}

	if m.setupOpen {
		return m.handleSetupKey(key)
	}

	switch key {
	case "tab":
		m.focus = (m.focus + 1) % areaCount
		m.pickerOpen = false
		if m.focus == areaRun {
			cmd := m.refreshOnRunFocus()
			return m, cmd
		}
	case "shift+tab":
		m.focus = (m.focus + areaCount - 1) % areaCount
		m.pickerOpen = false
		if m.focus == areaRun {
			cmd := m.refreshOnRunFocus()
			return m, cmd
		}
	case "r":
		m.focus = areaRun
		return m, m.startAction(panelRun)
	case "R":
		if m.focus == areaRun {
			cmd := m.refreshOnRunFocus()
			return m, cmd
		}
	case "b":
		m.focus = areaBuild
		return m, m.startAction(panelBuild)
	case "s":
		m.focus = areaSync
		return m, m.startAction(panelSync)
	case "d":
		m.focus = areaSync
		return m, m.startRefreshDependencies()
	case "e":
		m.setupOpen = true
		m.setupScroll = 0
		m.pickerOpen = false
	case "enter":
		if m.focus == areaContext {
			m.openPicker()
			return m, nil
		}
		if p, ok := m.focus.actionPanel(); ok {
			return m, m.startAction(p)
		}
	case "left", "right":
		if m.focus == areaContext {
			if m.contextColumn == 0 {
				m.contextColumn = 1
			} else {
				m.contextColumn = 0
			}
			m.pickerOpen = false
		}
	case "up", "down":
		if m.focus == areaOutput {
			m.scrollOutputKey(key)
		} else {
			delta := 1
			if key == "up" {
				delta = -1
			}
			m.moveSelection(delta)
		}
	case "pgup", "pgdown", "home", "end":
		m.handleScrollKey(key)
	case "l":
		m.outputFullscreen = !m.outputFullscreen
		m.pickerOpen = false
	case "esc":
		if m.desktopRun != nil {
			m.stopDesktop()
		} else {
			m.outputFullscreen = false
		}
	}
	return m, nil
}

func (m *Model) moveSelection(delta int) {
	if m.focus != areaRun {
		return
	}
	if delta != 0 && len(m.runItems) > 0 {
		m.runSelManual = true
	}
	m.runSel = clampMove(m.runSel, delta, len(m.runItems))
	m.syncRunSelKey()
}

func (m *Model) setSelection(index int) {
	if m.focus != areaRun {
		return
	}
	if len(m.runItems) > 0 {
		m.runSelManual = true
		m.runSel = clamp(index, 0, len(m.runItems)-1)
		m.syncRunSelKey()
	}
}

func (m *Model) handleScrollKey(key string) {
	if m.outputFullscreen || m.focus == areaOutput {
		m.scrollOutputKey(key)
		return
	}
	innerH := m.focusInnerHeight()
	if innerH <= 0 {
		return
	}
	page := max(innerH-1, 1)

	if m.focus == areaSync {
		total := len(syncPanelLines(*m))
		maxOffset := max(total-innerH, 0)
		switch key {
		case "pgup":
			m.syncScroll = clamp(m.syncScroll-page, 0, maxOffset)
		case "pgdown":
			m.syncScroll = clamp(m.syncScroll+page, 0, maxOffset)
		case "home":
			m.syncScroll = 0
		case "end":
			m.syncScroll = maxOffset
		}
		return
	}

	if m.focus == areaBuild {
		total := len(buildPanelLines(*m))
		maxOffset := max(total-innerH, 0)
		switch key {
		case "pgup":
			m.buildScroll = clamp(m.buildScroll-page, 0, maxOffset)
		case "pgdown":
			m.buildScroll = clamp(m.buildScroll+page, 0, maxOffset)
		case "home":
			m.buildScroll = 0
		case "end":
			m.buildScroll = maxOffset
		}
		return
	}

	if m.focus != areaRun {
		return
	}
	switch key {
	case "pgup":
		m.moveSelection(-page)
	case "pgdown":
		m.moveSelection(page)
	case "home":
		m.setSelection(0)
	case "end":
		m.setSelection(len(m.runItems) - 1)
	}
}

func (m *Model) scrollOutputKey(key string) {
	l := m.layout()
	innerH := panelInnerH(l.outputH)
	if innerH <= 0 || len(m.output) == 0 {
		return
	}
	maxOffset := max(len(m.output)-innerH, 0)
	cur := m.outputScroll
	if m.outputFollow {
		cur = maxOffset
	}
	page := max(innerH-1, 1)

	switch key {
	case "up":
		m.setOutputScroll(cur-1, maxOffset)
	case "down":
		m.setOutputScroll(cur+1, maxOffset)
	case "pgup":
		m.setOutputScroll(cur-page, maxOffset)
	case "pgdown":
		m.setOutputScroll(cur+page, maxOffset)
	case "home":
		m.outputFollow = false
		m.outputScroll = 0
	case "end":
		m.outputFollow = true
		m.outputScroll = maxOffset
	}
}

func (m *Model) setOutputScroll(next, maxOffset int) {
	next = clamp(next, 0, maxOffset)
	if next >= maxOffset {
		m.outputFollow = true
		m.outputScroll = maxOffset
		return
	}
	m.outputFollow = false
	m.outputScroll = next
}

func (m Model) screenSize() (int, int) {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	return w, h
}

func (m Model) bodyHeightFor(h int) int {
	return max(h-headerHeight-1-m.contextHeightFor(h), 0)
}

func (m Model) layout() bodyLayout {
	w, h := m.screenSize()
	bodyH := m.bodyHeightFor(h)
	focus := panelSync
	if p, ok := m.focus.actionPanel(); ok {
		focus = p
	}
	return computeLayout(w, bodyH, m.outputFullscreen, focus)
}

func (m Model) focusInnerHeight() int {
	l := m.layout()
	if m.focus == areaOutput {
		return panelInnerH(l.outputH)
	}
	p, ok := m.focus.actionPanel()
	if !ok {
		return 0
	}
	return panelInnerH(l.heights[p])
}

func clampMove(current, delta, length int) int {
	if length <= 0 {
		return 0
	}
	next := current + delta
	if next < 0 {
		return 0
	}
	if next >= length {
		return length - 1
	}
	return next
}

func (m Model) View() tea.View {
	w, h := m.screenSize()

	var content string
	if m.phase == phaseSplash {
		content = renderSplash(w, h)
	} else {
		content = renderDashboard(m, w, h)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = AppName
	v.BackgroundColor = Background
	return v
}

func renderSplash(w, h int) string {
	var brand string
	switch {
	case w >= WordmarkWidth():
		brand = Wordmark()
	default:
		inline := lipgloss.JoinHorizontal(
			lipgloss.Center,
			Mark.Render(AndroidHead()),
			Fill.Render(" "),
			Title.Render(AppName),
		)
		if lipgloss.Width(inline) <= w {
			brand = inline
		} else {
			brand = Fill.Width(w).Align(lipgloss.Center).MaxWidth(w).Render(Title.Render(AppName))
		}
	}

	brandWidth := lipgloss.Width(brand)
	versionLine := lipgloss.PlaceHorizontal(
		brandWidth,
		lipgloss.Center,
		Hint.Render(version.Label()),
	)

	content := lipgloss.JoinVertical(lipgloss.Left, brand, "", versionLine)
	return finishFrame(lipgloss.Place(
		w, h,
		lipgloss.Center, lipgloss.Center,
		content,
		lipgloss.WithWhitespaceStyle(Fill),
	), w, h)
}
