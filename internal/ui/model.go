package ui

import (
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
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

type splashDoneMsg struct{}

type Model struct {
	width      int
	height     int
	projectDir string
	homeDir    string

	phase            phase
	focus            panel
	outputFullscreen bool

	runItems []string
	runSel   int
	variants []string
	buildSel int
	output   []string

	envChecked bool
	report     android.Report

	syncScroll   int
	outputScroll int
	outputFollow bool

	states          [panelCount]actionState
	running         bool
	taskPanel       panel
	session         *runner.Session
	cancelRequested bool
	spinnerFrame    int
}

func New(projectDir, homeDir string) Model {
	return Model{
		projectDir:   projectDir,
		homeDir:      homeDir,
		phase:        phaseSplash,
		focus:        panelRun,
		variants:     []string{"Debug"},
		outputFollow: true,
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
		m.report = msg.report
		m.envChecked = true
		m.syncScroll = 0
	case taskStartedMsg:
		return m.handleTaskStarted(msg)
	case taskStartFailedMsg:
		return m.handleTaskStartFailed(msg)
	case taskEventMsg:
		return m.handleTaskEvent(msg)
	case taskClosedMsg:
		return m.handleTaskClosed(msg)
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
			m.handleScrollKey(key)
		}
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab":
		m.focus = (m.focus + 1) % panelCount
	case "shift+tab":
		m.focus = (m.focus + panelCount - 1) % panelCount
	case "r":
		m.focus = panelRun
	case "b":
		m.focus = panelBuild
	case "s":
		m.focus = panelSync
		return m, m.startAction(panelSync)
	case "enter":
		return m, m.startAction(m.focus)
	case "up":
		m.moveSelection(-1)
	case "down":
		m.moveSelection(1)
	case "pgup", "pgdown", "home", "end":
		m.handleScrollKey(key)
	case "l":
		m.outputFullscreen = !m.outputFullscreen
	case "esc":
		m.outputFullscreen = false
	}
	return m, nil
}

func (m *Model) moveSelection(delta int) {
	switch m.focus {
	case panelRun:
		m.runSel = clampMove(m.runSel, delta, len(m.runItems))
	case panelBuild:
		m.buildSel = clampMove(m.buildSel, delta, len(m.variants))
	}
}

func (m *Model) setSelection(index int) {
	switch m.focus {
	case panelRun:
		if len(m.runItems) > 0 {
			m.runSel = clamp(index, 0, len(m.runItems)-1)
		}
	case panelBuild:
		if len(m.variants) > 0 {
			m.buildSel = clamp(index, 0, len(m.variants)-1)
		}
	}
}

func (m *Model) handleScrollKey(key string) {
	if m.outputFullscreen {
		m.scrollOutputKey(key)
		return
	}
	innerH := m.focusInnerHeight()
	if innerH <= 0 {
		return
	}
	page := max(innerH-1, 1)

	if m.focus == panelSync {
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

	switch key {
	case "pgup":
		m.moveSelection(-page)
	case "pgdown":
		m.moveSelection(page)
	case "home":
		m.setSelection(0)
	case "end":
		switch m.focus {
		case panelRun:
			m.setSelection(len(m.runItems) - 1)
		case panelBuild:
			m.setSelection(len(m.variants) - 1)
		}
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
	case "pgup":
		m.outputFollow = false
		m.outputScroll = clamp(cur-page, 0, maxOffset)
	case "pgdown":
		next := cur + page
		if next >= maxOffset {
			m.outputFollow = true
			m.outputScroll = maxOffset
		} else {
			m.outputFollow = false
			m.outputScroll = next
		}
	case "home":
		m.outputFollow = false
		m.outputScroll = 0
	case "end":
		m.outputFollow = true
		m.outputScroll = maxOffset
	}
}

func (m Model) layout() bodyLayout {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	bodyH := max(h-headerHeight-1, 1)
	return computeLayout(w, bodyH, m.outputFullscreen, m.focus)
}

func (m Model) focusInnerHeight() int {
	l := m.layout()
	return panelInnerH(l.heights[m.focus])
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
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}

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
		Hint.Render("v"+version.String()),
	)

	content := lipgloss.JoinVertical(lipgloss.Left, brand, "", versionLine)
	return lipgloss.Place(
		w, h,
		lipgloss.Center, lipgloss.Center,
		content,
		lipgloss.WithWhitespaceStyle(Fill),
	)
}
