package ui

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/adbtools"
	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/daemon"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/runner"
	"lightlaunchpad/internal/sound"
	"lightlaunchpad/internal/sync"
	"lightlaunchpad/internal/tests"
)

const AppName = "LightLaunchpad"

type phase int

const (
	phaseSplash phase = iota
	phaseDashboard
)

type pageKind int

const (
	pageDashboard pageKind = iota
	pageCLITools
	pageADBTools
	pagePreviews
	pageTemplates
	pageTests
)

type panel int

const (
	panelSync panel = iota
	panelBuild
	panelRun
	panelPreviewScan
	panelPreviewRender
	panelCreate
	panelTestsRun
	panelDaemon
	panelADBCapture
	panelCount
)

type splashDoneMsg struct{}

type Model struct {
	width      int
	height     int
	projectDir string
	homeDir    string

	phase       phase
	page        pageKind
	splashFrame int
	drawer      drawerKind
	blocker     *blocker

	cliChecked bool
	cliReport  androidcli.Report
	detectCLI  func() androidcli.Report

	adbChecked    bool
	adbReport     adbtools.Report
	detectADB     func() adbtools.Report
	adbStatus     string
	adbStatusKind textKind
	adbCapture    *adbtools.Capture

	creation    createState
	createRun   *runner.Session
	checkCreate func() createCheck

	preview          previewState
	previewScan      *androidcli.Scan
	previewRender    *runner.Session
	previewRenderKey previewKey
	previewStdout    []string
	userCacheDir     func() (string, error)
	openImage        func(string) error
	openFolder       func(string) error

	runItems     []string
	runTargets   []runItem
	runSel       int
	runSelKey    string
	runSelManual bool
	deviceCursor int
	deviceNotice string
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

	envChecked     bool
	envToken       int
	report         android.Report
	envScroll      int
	projectCreated bool

	projectModel  project.Model
	selection     project.Target
	remembered    map[string]project.Target
	targetStates  map[targetKey]*targetState
	refreshStates map[targetKey]*refreshState
	buildStates   map[targetKey]*buildState
	activeKey     targetKey

	targetCursor int

	outputMode       outputMode
	fullscreenReturn outputMode
	outputScroll     int
	outputFollow     bool
	scrollKey        string
	scrollAt         time.Time
	scrollStep       int

	running         bool
	frozenActions   []actionKind
	taskPanel       panel
	syncRefresh     bool
	syncRun         *sync.Run
	buildRun        *build.Run
	runRun          *run.Run
	testRun         *tests.Run
	daemonRun       *daemon.Run
	daemonStatus    actionStatus
	testState       testsState
	testSession     *tests.Session
	cancelRequested bool
	spinnerFrame    int
	taskStarted     time.Time
	taskElapsed     time.Duration
	now             func() time.Time

	updateCtx    context.Context
	updateCancel context.CancelFunc
	updateLatest string

	soundMuted bool
	playSound  func(sound.Kind) error

	hoveredControl controlID
	pressedControl controlID

	confirm *confirmation
}

func New(projectDir, homeDir string) Model {
	updateCtx, updateCancel := context.WithCancel(context.Background())
	m := Model{
		projectDir:    projectDir,
		homeDir:       homeDir,
		phase:         phaseSplash,
		selection:     project.DefaultSelection(),
		remembered:    map[string]project.Target{},
		targetStates:  map[targetKey]*targetState{},
		refreshStates: map[targetKey]*refreshState{},
		buildStates:   map[targetKey]*buildState{},
		runStates:     map[targetKey]*runState{},
		desktopStates: map[targetKey]*desktopState{},
		avdNames:      map[string]string{},
		outputFollow:  true,
		now:           time.Now,
		updateCtx:     updateCtx,
		updateCancel:  updateCancel,
		playSound:     sound.Play,
		envToken:      1,
		testState: testsState{
			discoveryStatus: tests.DiscoveryNotStarted,
			selected:        map[string]string{},
		},
		testSession: tests.NewSession(),
	}
	if project.IsEmptyDir(projectDir) {
		m.page = pageTemplates
		m.creation.stage = stageCreateChecking
	}
	return m
}

func splitPath(path string) (prefix, base string) {
	i := strings.LastIndex(path, string(filepath.Separator))
	if i < 0 {
		return "", path
	}
	return path[:i+1], path[i+1:]
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{detectEnvCmd(m.projectDir, m.homeDir, m.envToken)}
	if cmd := m.updateCheckCmd(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if m.phase == phaseSplash {
		cmds = append(cmds, splashTickCmd(splashFrameInterval))
	}
	if m.page == pageTemplates {
		cmds = append(cmds, m.createCheckCmd(), spinnerTickCmd())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	captured := m.mouseCaptured()
	next, cmd := m.update(msg)
	if model, ok := next.(Model); ok && captured != model.mouseCaptured() {
		model.clearMouse()
		return model, cmd
	}
	return next, cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clearMouse()
	case splashTickMsg:
		if m.phase != phaseSplash {
			return m, nil
		}
		if m.splashFrame < splashFrameCount-1 {
			m.splashFrame++
			return m, splashTickCmd(splashFrameInterval)
		}
		return m, tea.Tick(splashHold, func(time.Time) tea.Msg {
			return splashDoneMsg{}
		})
	case splashDoneMsg:
		m.phase = phaseDashboard
	case envMsg:
		return m.handleEnv(msg)
	case cliMsg:
		m.cliReport = msg.report
		m.cliChecked = true
	case adbMsg:
		m.adbReport = msg.report
		m.adbChecked = true
	case adbCaptureStartedMsg:
		return m.handleADBCaptureStarted(msg)
	case adbCaptureEventMsg:
		return m.handleADBCaptureEvent(msg)
	case adbFolderOpenedMsg:
		return m.handleADBFolderOpened(msg)
	case createCheckMsg:
		return m.handleCreateCheck(msg)
	case createStartedMsg:
		return m.handleCreateStarted(msg)
	case createEventMsg:
		return m.handleCreateEvent(msg)
	case updateAvailableMsg:
		if msg.latest != "" {
			m.updateLatest = msg.latest
		}
	case updateCopiedMsg:
		return m.handleUpdateCopied(msg)
	case taskStartedMsg:
		return m.handleTaskStarted(msg)
	case taskStartFailedMsg:
		return m.handleTaskStartFailed(msg)
	case syncEventMsg:
		return m.handleSyncEvent(msg)
	case buildStartedMsg:
		return m.handleBuildStarted(msg)
	case buildStartFailedMsg:
		return m.handleBuildStartFailed(msg)
	case buildEventMsg:
		return m.handleBuildEvent(msg)
	case previewScanStartedMsg:
		return m.handlePreviewScanStarted(msg)
	case previewScanEventMsg:
		return m.handlePreviewScanEvent(msg)
	case previewRenderStartedMsg:
		return m.handlePreviewRenderStarted(msg)
	case previewRenderEventMsg:
		return m.handlePreviewRenderEvent(msg)
	case previewOpenedMsg:
		return m.handlePreviewOpened(msg)
	case runStartedMsg:
		return m.handleRunStarted(msg)
	case runStartFailedMsg:
		return m.handleRunStartFailed(msg)
	case runEventMsg:
		return m.handleRunEvent(msg)
	case testsDiscoveryMsg:
		return m.handleTestsDiscovery(msg)
	case testsRunStartedMsg:
		return m.handleTestsRunStarted(msg)
	case testsRunEventMsg:
		return m.handleTestsRunEvent(msg)
	case daemonStartedMsg:
		return m.handleDaemonStarted(msg)
	case daemonStartFailedMsg:
		return m.handleDaemonStartFailed(msg)
	case daemonEventMsg:
		return m.handleDaemonEvent(msg)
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
		if m.running {
			m.spinnerFrame++
			m.updateTaskElapsed()
			return m, spinnerTickCmd()
		}
		if m.page == pageTemplates && m.creation.stage == stageCreateChecking {
			m.spinnerFrame++
			return m, spinnerTickCmd()
		}
		return m, nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.MouseClickMsg:
		return m.handleMousePress(msg)
	case tea.MouseReleaseMsg:
		return m.handleMouseRelease(msg)
	case tea.MouseMotionMsg:
		return m.handleMouseMotion(msg)
	case tea.MouseWheelMsg:
		return m.handleMouseWheel(msg)
	}
	if m.page == pageTemplates && !m.running && m.creation.stage == stageCreateForm {
		return m, m.updateCreateFormMsg(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	m.clearMouse()

	if m.phase == phaseSplash {
		if key == "ctrl+c" {
			return m, m.quitCmd()
		}
		m.phase = phaseDashboard
		return m, nil
	}

	if m.confirm != nil {
		return m.handleConfirmKey(msg)
	}

	if key == "M" && !(m.page == pageTemplates && m.creation.stage == stageCreateForm) {
		m.toggleSound()
		return m, nil
	}

	if m.running {
		switch key {
		case "esc", "ctrl+c":
			return m, m.cancelTask()
		case "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return m, nil
	}

	if m.page == pageTemplates {
		return m, m.handleCreateKey(msg)
	}

	if key == "q" || key == "ctrl+c" {
		return m, m.quitCmd()
	}

	if key == "u" && m.updateLatest != "" {
		return m, m.copyUpdateCommand()
	}

	if m.page == pageCLITools {
		return m, m.handleCLIKey(key)
	}
	if m.page == pageADBTools {
		return m, m.handleADBKey(key)
	}
	if m.page == pagePreviews {
		return m, m.handlePreviewsKey(key)
	}
	if m.page == pageTests {
		return m, m.handleTestsKey(key)
	}

	if key == "esc" {
		m.handleEscape()
		return m, nil
	}

	if m.outputMode == outputFullscreen {
		switch key {
		case "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return m, nil
	}

	if m.drawer != drawerNone {
		return m, m.handleDrawerKey(key)
	}

	switch key {
	case "s":
		return m, m.pressAction(actionSync)
	case "b":
		return m, m.pressAction(actionBuild)
	case "r":
		return m, m.pressAction(actionRun)
	case "d":
		return m, m.pressAction(actionRefresh)
	case "g":
		return m, m.pressAction(actionStopDaemon)
	case "c":
		if m.showCLIToolsTile() {
			return m, m.pressAction(actionCLITools)
		}
	case "T":
		if m.showTestsTile() {
			return m, m.pressAction(actionTests)
		}
	case "a":
		if m.showADBToolsTile() {
			return m, m.pressAction(actionADBTools)
		}
	case "t":
		m.toggleTargetDrawer()
	case "R":
		return m, m.openDeviceDrawer()
	case "e":
		m.toggleEnvironmentDrawer()
	case "l":
		m.toggleFullscreen()
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollOutputKey(key)
	}
	return m, nil
}

func (m *Model) quitCmd() tea.Cmd {
	m.stopDesktop()
	if m.tracker != nil {
		m.tracker.Cancel()
		m.tracker = nil
	}
	m.cancelUpdate()
	return tea.Quit
}

func (m *Model) scrollOutputKey(key string) {
	if m.outputMode == outputHidden {
		return
	}
	rows := len(m.wrappedOutputRows(m.contentWidth()))
	if rows == 0 {
		return
	}
	if m.outputMode == outputCompact && key == "up" {
		if m.outputViewportHeight() <= 0 {
			return
		}
		m.outputMode = outputExpanded
	}
	innerH := m.outputViewportHeight()
	if innerH <= 0 {
		return
	}
	maxOffset := max(rows-innerH, 0)
	cur := m.outputScroll
	if m.outputFollow {
		cur = maxOffset
	}
	page := max(innerH-1, 1)

	if key != "up" && key != "down" {
		m.scrollKey = ""
		m.scrollStep = 0
	}
	switch key {
	case "up":
		m.setOutputScroll(cur-m.outputScrollStep(key, innerH), maxOffset)
	case "down":
		m.setOutputScroll(cur+m.outputScrollStep(key, innerH), maxOffset)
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

func (m *Model) outputScrollStep(key string, viewport int) int {
	const (
		window  = 250 * time.Millisecond
		maxStep = 6
	)
	now := time.Time{}
	if m.now != nil {
		now = m.now()
	}
	if m.scrollKey == key && !now.IsZero() && !m.scrollAt.IsZero() && now.Sub(m.scrollAt) <= window {
		m.scrollStep = min(m.scrollStep*2, maxStep)
	} else {
		m.scrollStep = 1
	}
	m.scrollKey = key
	m.scrollAt = now
	return min(max(m.scrollStep, 1), max(viewport/4, 1))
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
	switch {
	case m.phase == phaseSplash:
		content = renderSplash(w, h, m.splashFrame)
	case m.page == pageCLITools:
		content = m.renderCLITools(w, h)
	case m.page == pageADBTools:
		content = m.renderADBTools(w, h)
	case m.page == pagePreviews:
		content = m.renderPreviews(w, h)
	case m.page == pageTemplates:
		content = m.renderTemplates(w, h)
	case m.page == pageTests:
		content = m.renderTests(w, h)
	default:
		content = m.renderDashboard(w, h)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = AppName
	v.BackgroundColor = Background
	if m.mouseCaptured() || m.soundControlVisible(w, h) {
		v.MouseMode = tea.MouseModeAllMotion
	}
	return v
}
