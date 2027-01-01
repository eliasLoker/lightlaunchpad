package ui

import (
	"errors"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/tests"
)

type testsBlocker struct {
	title  string
	reason string
	fix    string
}

type testsState struct {
	discovery        tests.Discovery
	discoveryStatus  tests.DiscoveryStatus
	discoveryErr     string
	discoveryVisible bool
	discoveryGen     int
	activeTask       string
	activeSet        bool
	selected         map[string]string
	lastStatus       tests.Status
	haveRun          bool
	blocker          *testsBlocker
	progressIndex    int
	progressTotal    int
	progressSuite    tests.SuiteKey
}

type testsDiscoveryMsg struct {
	generation int
	discovery  tests.Discovery
	err        error
}

type testsRunStartedMsg struct {
	run *tests.Run
	err error
}

type testsRunEventMsg struct {
	event tests.Event
	ok    bool
}

func (m Model) showTestsTile() bool {
	return len(m.projectModel.Modules) > 0 && m.testState.discoveryVisible
}

func (m Model) testsDiscoveryStatus() tests.DiscoveryStatus {
	if m.testState.discoveryStatus == "" {
		return tests.DiscoveryNotStarted
	}
	return m.testState.discoveryStatus
}

func (m Model) testsModules() []tests.Module {
	byPath := make(map[string]tests.Module, len(m.testState.discovery.Modules))
	for _, module := range m.testState.discovery.Modules {
		byPath[module.Path] = module
	}
	seen := make(map[string]bool, len(byPath))
	ordered := make([]tests.Module, 0, len(byPath))
	for _, module := range m.projectModel.Modules {
		if record, ok := byPath[module.Path]; ok && !seen[module.Path] {
			ordered = append(ordered, record)
			seen[module.Path] = true
		}
	}
	for _, module := range m.testState.discovery.Modules {
		if !seen[module.Path] {
			ordered = append(ordered, module)
			seen[module.Path] = true
		}
	}
	return ordered
}

func (m Model) testsSuites(task string) []tests.Suite {
	var suites []tests.Suite
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if suite.Key.Task == task {
				suites = append(suites, suite)
			}
		}
	}
	return suites
}

func (m Model) testsTasks() []string {
	var found []string
	seen := make(map[string]bool)
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if !seen[suite.Key.Task] {
				seen[suite.Key.Task] = true
				found = append(found, suite.Key.Task)
			}
		}
	}
	return found
}

func (m Model) testsTaskCount(task string) int {
	count := 0
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if suite.Key.Task == task {
				count++
			}
		}
	}
	return count
}

func (m *Model) ensureTestsTask() {
	available := m.testsTasks()
	if len(available) == 0 {
		m.testState.activeTask = ""
		m.testState.activeSet = false
		return
	}
	if !m.testState.activeSet || !testsTaskAvailable(available, m.testState.activeTask) {
		m.testState.activeTask = available[0]
		m.testState.activeSet = true
	}
	m.ensureTestsSelection()
}

func testsTaskAvailable(tasks []string, task string) bool {
	for _, candidate := range tasks {
		if candidate == task {
			return true
		}
	}
	return false
}

func (m *Model) ensureTestsSelection() {
	if m.testState.selected == nil {
		m.testState.selected = make(map[string]string)
	}
	for _, task := range m.testsTasks() {
		suites := m.testsSuites(task)
		if len(suites) == 0 {
			delete(m.testState.selected, task)
			continue
		}
		key := m.testState.selected[task]
		found := false
		for _, suite := range suites {
			if suite.Key.String() == key {
				found = true
				break
			}
		}
		if !found {
			m.testState.selected[task] = suites[0].Key.String()
		}
	}
}

func (m Model) selectedTestsSuite(task string) (tests.Suite, bool) {
	suites := m.testsSuites(task)
	key := m.testState.selected[task]
	for _, suite := range suites {
		if suite.Key.String() == key {
			return suite, true
		}
	}
	if len(suites) > 0 {
		return suites[0], true
	}
	return tests.Suite{}, false
}

func (m *Model) selectTestsSuite(suite tests.Suite) {
	if m.testState.selected == nil {
		m.testState.selected = make(map[string]string)
	}
	m.testState.selected[suite.Key.Task] = suite.Key.String()
	m.testState.activeTask = suite.Key.Task
	m.testState.activeSet = true
	m.testState.blocker = nil
}

func (m *Model) moveTestsSelection(delta int) {
	suites := m.testsSuites(m.testState.activeTask)
	if len(suites) == 0 {
		return
	}
	current, _ := m.selectedTestsSuite(m.testState.activeTask)
	index := 0
	for i, suite := range suites {
		if suite.Key == current.Key {
			index = i
			break
		}
	}
	if m.testState.selected == nil {
		m.testState.selected = make(map[string]string)
	}
	next := clamp(index+delta, 0, len(suites)-1)
	m.testState.selected[m.testState.activeTask] = suites[next].Key.String()
	m.testState.blocker = nil
}

func (m *Model) selectTestsTask(task string) {
	if !testsTaskAvailable(m.testsTasks(), task) {
		return
	}
	m.testState.activeTask = task
	m.testState.activeSet = true
	m.testState.blocker = nil
	m.ensureTestsSelection()
}

func (m *Model) cycleTestsTask(reverse bool) {
	available := m.testsTasks()
	if len(available) < 2 {
		return
	}
	index := 0
	for i, candidate := range available {
		if candidate == m.testState.activeTask {
			index = i
			break
		}
	}
	step := 1
	if reverse {
		step = -1
	}
	next := (index + step + len(available)) % len(available)
	m.testState.activeTask = available[next]
	m.testState.activeSet = true
	m.testState.blocker = nil
	m.ensureTestsSelection()
}

func (m *Model) startTestsDiscovery() tea.Cmd {
	m.testState.discoveryGen++
	generation := m.testState.discoveryGen
	m.testState.discoveryStatus = tests.DiscoveryRunning
	m.testState.discoveryErr = ""
	path := m.report.GradlewPath
	dir := m.projectDir
	env := android.GradleEnv(m.report, os.Environ())
	return func() tea.Msg {
		discovery, err := tests.Discover(tests.DiscoverOptions{
			Dir:         dir,
			GradlewPath: path,
			Env:         env,
		})
		return testsDiscoveryMsg{generation: generation, discovery: discovery, err: err}
	}
}

func (m Model) handleTestsDiscovery(msg testsDiscoveryMsg) (tea.Model, tea.Cmd) {
	if msg.generation != m.testState.discoveryGen {
		return m, nil
	}
	m.testState.discoveryVisible = true
	if msg.err != nil {
		log.Printf("discover tests failed: %v", msg.err)
		m.testState.discoveryStatus = tests.DiscoveryFailed
		m.testState.discoveryErr = msg.err.Error()
		m.testState.blocker = nil
		return m, nil
	}
	m.testState.discovery = msg.discovery
	m.testState.discoveryStatus = tests.DiscoveryReady
	m.testState.discoveryErr = ""
	m.testState.blocker = nil
	m.testSession.Keep(msg.discovery.Suites())
	m.ensureTestsTask()
	return m, nil
}

func (m Model) testsRunBlocker(plan tests.Plan) *testsBlocker {
	block := func(title, reason, fix string) *testsBlocker {
		return &testsBlocker{title: title, reason: reason, fix: fix}
	}
	if !m.envChecked {
		return block(testsUnavailableTitle, testsReasonEnvCheck, testsFixEnvCheck)
	}
	if !m.report.IsProject {
		return block(testsBlockedTitle, testsReasonNotProject, testsFixNotProject)
	}
	switch m.testsDiscoveryStatus() {
	case tests.DiscoveryRunning:
		return block(testsBlockedTitle, testsReasonDiscovery, testsFixDiscovery)
	case tests.DiscoveryFailed:
		return block(testsBlockedTitle, testsReasonFailed, testsFixFailed)
	case tests.DiscoveryNotStarted:
		return block(testsUnavailableTitle, testsDiscoveryNotStarted, testsDiscoverySyncFix)
	}
	if plan.Empty() {
		if len(m.testsSuites(m.testState.activeTask)) == 0 {
			return block(testsUnavailableTitle, testsReasonNoSuites, testsFixNoSuites)
		}
		return block(testsUnavailableTitle, testsReasonNoSelection, testsFixNoSelection)
	}
	if ok, reason := m.report.GradleReady(); !ok {
		return block(testsBlockedTitle, reason, fixOpenEnvironment)
	}
	return nil
}

func (m *Model) pressTestsRun(all bool) tea.Cmd {
	if m.running {
		return nil
	}
	var plan tests.Plan
	if all {
		plan = tests.PlanSuites(m.testState.activeTask, m.testsSuites(m.testState.activeTask))
	} else if suite, ok := m.selectedTestsSuite(m.testState.activeTask); ok {
		plan = tests.PlanSuite(suite)
	}
	if b := m.testsRunBlocker(plan); b != nil {
		m.testState.blocker = b
		return nil
	}
	m.testState.blocker = nil
	return m.startTestsRun(plan)
}

func (m *Model) startTestsRun(plan tests.Plan) tea.Cmd {
	m.freezeActions()
	m.running = true
	m.taskPanel = panelTestsRun
	m.testRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.testState.progressIndex = 0
	m.testState.progressTotal = len(plan.Suites)
	m.testState.progressSuite = tests.SuiteKey{}
	m.output = nil
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	path := m.report.GradlewPath
	dir := m.projectDir
	env := android.GradleEnv(m.report, os.Environ())
	session := m.testSession
	return tea.Batch(func() tea.Msg {
		run, err := tests.Start(tests.Options{
			Dir:         dir,
			GradlewPath: path,
			Env:         env,
			Plan:        plan,
			Session:     session,
		})
		if err != nil {
			log.Printf("start tests failed: %v", err)
		}
		return testsRunStartedMsg{run: run, err: err}
	}, spinnerTickCmd())
}

func waitTestsRunCmd(run *tests.Run) tea.Cmd {
	return func() tea.Msg {
		event, ok := run.Next()
		return testsRunEventMsg{event: event, ok: ok}
	}
}

func cancelTestsRunCmd(run *tests.Run) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func (m Model) handleTestsRunStarted(msg testsRunStartedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if !m.running || m.taskPanel != panelTestsRun {
			return m, nil
		}
		return m, m.finishTestsRun(nil, errors.New(testsRunStartFailed(msg.err)))
	}
	if !m.running || m.taskPanel != panelTestsRun {
		if msg.run != nil {
			return m, cancelTestsRunCmd(msg.run)
		}
		return m, nil
	}
	m.testRun = msg.run
	cmds := []tea.Cmd{waitTestsRunCmd(msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelTestsRunCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleTestsRunEvent(msg testsRunEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelTestsRun || m.testRun == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishTestsRun(nil, errors.New(testsRunClosedUnexpected))
	}
	event := msg.event
	switch event.Kind {
	case tests.EventOutput:
		m.appendOutput(event.Line)
		return m, waitTestsRunCmd(m.testRun)
	case tests.EventSuiteStarted:
		m.testState.progressIndex = event.Index
		m.testState.progressTotal = event.Total
		m.testState.progressSuite = event.Suite
		return m, waitTestsRunCmd(m.testRun)
	case tests.EventSuiteFinished:
		m.testState.progressIndex = event.Index
		m.testState.progressTotal = event.Total
		m.testState.progressSuite = event.Suite
		return m, waitTestsRunCmd(m.testRun)
	case tests.EventFinished:
		return m, m.finishTestsRun(event.Summary, event.Err)
	}
	return m, waitTestsRunCmd(m.testRun)
}

func testsActionStatus(status tests.Status) actionStatus {
	switch status {
	case tests.StatusPassed:
		return actionSuccess
	case tests.StatusFailed:
		return actionFailure
	case tests.StatusCancelled:
		return actionCanceled
	}
	return actionIdle
}

func (m *Model) finishTestsRun(summary *tests.Summary, err error) tea.Cmd {
	m.running = false
	m.frozenActions = nil
	m.testRun = nil
	m.cancelRequested = false
	m.endTask()
	m.testState.progressIndex = 0
	m.testState.progressTotal = 0
	m.testState.progressSuite = tests.SuiteKey{}
	status := tests.StatusFailed
	if summary != nil {
		status = summary.Status
	}
	if err != nil {
		m.appendOutput(err.Error())
	}
	m.testState.lastStatus = status
	m.testState.haveRun = true
	log.Printf("tests finished: status=%s err=%v", status, err)
	m.finishOutput(status == tests.StatusPassed)
	return m.completionSound(testsActionStatus(status))
}

func (m *Model) pressTestsTaskSwitch(reverse bool) {
	if len(m.testsTasks()) < 2 {
		m.testState.blocker = &testsBlocker{
			title:  testsTaskSwitchTitle,
			reason: testsReasonSingleTask,
			fix:    testsFixSingleTask,
		}
		return
	}
	m.cycleTestsTask(reverse)
}

func (m *Model) pressTestsRescan() tea.Cmd {
	if m.testsDiscoveryStatus() == tests.DiscoveryRunning {
		m.testState.blocker = &testsBlocker{
			title:  testsDiscoveryRescan,
			reason: testsReasonDiscovery,
			fix:    testsDiscoveryWaitingFix,
		}
		return nil
	}
	m.testState.blocker = nil
	return m.startTestsDiscovery()
}

func (m *Model) openTestsPage() tea.Cmd {
	m.page = pageTests
	m.blocker = nil
	m.testState.blocker = nil
	m.ensureTestsTask()
	return nil
}

func (m *Model) handleTestsKey(key string) tea.Cmd {
	if m.outputMode == outputFullscreen && m.hasOutput() {
		switch key {
		case "q", "ctrl+c":
			return m.quitCmd()
		case "u":
			if m.updateLatest != "" {
				return m.copyUpdateCommand()
			}
		case "esc", "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return nil
	}
	switch key {
	case "q", "ctrl+c":
		return m.quitCmd()
	case "esc":
		m.page = pageDashboard
		m.testState.blocker = nil
	case "l":
		if !m.hasOutput() {
			m.testState.blocker = &testsBlocker{
				title:  testsLogTitle,
				reason: testsReasonNoOutput,
				fix:    testsFixNoOutput,
			}
			return nil
		}
		m.toggleFullscreen()
	case "tab":
		m.pressTestsTaskSwitch(false)
	case "shift+tab":
		m.pressTestsTaskSwitch(true)
	case "right":
		m.pressTestsTaskSwitch(false)
	case "left":
		m.pressTestsTaskSwitch(true)
	case "up":
		m.moveTestsSelection(-1)
	case "down":
		m.moveTestsSelection(1)
	case "pgup":
		m.moveTestsSelection(-10)
	case "pgdown":
		m.moveTestsSelection(10)
	case "home":
		m.moveTestsSelection(-len(m.testsSuites(m.testState.activeTask)))
	case "end":
		m.moveTestsSelection(len(m.testsSuites(m.testState.activeTask)))
	case "enter":
		return m.pressTestsRun(false)
	case "a":
		return m.pressTestsRun(true)
	case "R":
		return m.pressTestsRescan()
	}
	return nil
}

func (m Model) activeTestsRun() bool {
	return m.running && m.taskPanel == panelTestsRun
}

func (m Model) testsProgressText() string {
	if !m.activeTestsRun() || m.testState.progressIndex <= 0 {
		return ""
	}
	taskPath := m.testState.progressSuite.TaskPath()
	if taskPath == "" || taskPath == ":" {
		return ""
	}
	return testsProgress(m.testState.progressIndex, m.testState.progressTotal, taskPath)
}

func (m Model) testsDiscoveryErrorText() string {
	if m.testsDiscoveryStatus() != tests.DiscoveryFailed {
		return ""
	}
	reason := sanitizeText(m.testState.discoveryErr)
	if reason == "" {
		return testsDiscoveryFailed
	}
	return testsDiscoveryFailed + ": " + reason
}

func testsSuiteStatusText(result tests.Result) string {
	switch result.Status {
	case tests.StatusRunning:
		return testsSuiteRunning
	case tests.StatusPassed:
		line := testsSuitePassed(result.Passed)
		if duration := testsDuration(result.Duration); duration != "" {
			line += " · " + duration
		}
		return line
	case tests.StatusFailed:
		line := testsSuiteFailed(result.Failed)
		if duration := testsDuration(result.Duration); duration != "" {
			line += " · " + duration
		}
		return line
	case tests.StatusCancelled:
		line := testsSuiteCancelled
		if duration := testsDuration(result.Duration); duration != "" {
			line += " · " + duration
		}
		return line
	}
	return testsSuiteNotRun
}

func testsSummaryTone(status tests.Status) textKind {
	switch status {
	case tests.StatusPassed:
		return textOK
	case tests.StatusFailed:
		return textError
	case tests.StatusCancelled:
		return textWarning
	}
	return textMuted
}

func testsStatusTone(status tests.Status) textKind {
	switch status {
	case tests.StatusPassed:
		return textOK
	case tests.StatusFailed:
		return textError
	case tests.StatusRunning:
		return textWarning
	case tests.StatusCancelled:
		return textWarning
	}
	return textMuted
}
