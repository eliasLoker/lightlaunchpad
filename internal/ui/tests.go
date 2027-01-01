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
	activeType       tests.Type
	activeSet        bool
	selected         map[tests.Type]string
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

func (m Model) testsSuites(testType tests.Type) []tests.Suite {
	var suites []tests.Suite
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if suite.Key.Type == testType {
				suites = append(suites, suite)
			}
		}
	}
	return suites
}

func (m Model) testsTypes() []tests.Type {
	counts := make(map[tests.Type]int)
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			counts[suite.Key.Type]++
		}
	}
	var found []tests.Type
	for _, testType := range tests.Types() {
		if counts[testType] > 0 {
			found = append(found, testType)
		}
	}
	return found
}

func (m Model) testsTypeCount(testType tests.Type) int {
	count := 0
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if suite.Key.Type == testType {
				count++
			}
		}
	}
	return count
}

func (m *Model) ensureTestsType() {
	available := m.testsTypes()
	if len(available) == 0 {
		m.testState.activeType = ""
		m.testState.activeSet = false
		return
	}
	if !m.testState.activeSet || !testsTypeAvailable(available, m.testState.activeType) {
		m.testState.activeType = available[0]
		m.testState.activeSet = true
	}
	m.ensureTestsSelection()
}

func testsTypeAvailable(types []tests.Type, testType tests.Type) bool {
	for _, candidate := range types {
		if candidate == testType {
			return true
		}
	}
	return false
}

func (m *Model) ensureTestsSelection() {
	if m.testState.selected == nil {
		m.testState.selected = make(map[tests.Type]string)
	}
	for _, testType := range m.testsTypes() {
		suites := m.testsSuites(testType)
		if len(suites) == 0 {
			delete(m.testState.selected, testType)
			continue
		}
		key := m.testState.selected[testType]
		found := false
		for _, suite := range suites {
			if suite.Key.String() == key {
				found = true
				break
			}
		}
		if !found {
			m.testState.selected[testType] = suites[0].Key.String()
		}
	}
}

func (m Model) selectedTestsSuite(testType tests.Type) (tests.Suite, bool) {
	suites := m.testsSuites(testType)
	key := m.testState.selected[testType]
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
		m.testState.selected = make(map[tests.Type]string)
	}
	m.testState.selected[suite.Key.Type] = suite.Key.String()
	m.testState.activeType = suite.Key.Type
	m.testState.activeSet = true
	m.testState.blocker = nil
}

func (m *Model) moveTestsSelection(delta int) {
	suites := m.testsSuites(m.testState.activeType)
	if len(suites) == 0 {
		return
	}
	current, _ := m.selectedTestsSuite(m.testState.activeType)
	index := 0
	for i, suite := range suites {
		if suite.Key == current.Key {
			index = i
			break
		}
	}
	if m.testState.selected == nil {
		m.testState.selected = make(map[tests.Type]string)
	}
	next := clamp(index+delta, 0, len(suites)-1)
	m.testState.selected[m.testState.activeType] = suites[next].Key.String()
	m.testState.blocker = nil
}

func (m *Model) selectTestsType(testType tests.Type) {
	if !testsTypeAvailable(m.testsTypes(), testType) {
		return
	}
	m.testState.activeType = testType
	m.testState.activeSet = true
	m.testState.blocker = nil
	m.ensureTestsSelection()
}

func (m *Model) cycleTestsType(reverse bool) {
	available := m.testsTypes()
	if len(available) < 2 {
		return
	}
	index := 0
	for i, candidate := range available {
		if candidate == m.testState.activeType {
			index = i
			break
		}
	}
	step := 1
	if reverse {
		step = -1
	}
	next := (index + step + len(available)) % len(available)
	m.testState.activeType = available[next]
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
	m.ensureTestsType()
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
		if len(m.testsSuites(m.testState.activeType)) == 0 {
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
		plan = tests.PlanType(m.testState.discovery, m.testState.activeType)
	} else if suite, ok := m.selectedTestsSuite(m.testState.activeType); ok {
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

func (m *Model) pressTestsTypeSwitch(reverse bool) {
	if len(m.testsTypes()) < 2 {
		m.testState.blocker = &testsBlocker{
			title:  testsTypeSwitchTitle,
			reason: testsReasonSingleType,
			fix:    testsFixSingleType,
		}
		return
	}
	m.cycleTestsType(reverse)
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
	m.ensureTestsType()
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
		m.pressTestsTypeSwitch(false)
	case "shift+tab":
		m.pressTestsTypeSwitch(true)
	case "up":
		m.moveTestsSelection(-1)
	case "down":
		m.moveTestsSelection(1)
	case "pgup":
		m.moveTestsSelection(-10)
	case "pgdown":
		m.moveTestsSelection(10)
	case "home":
		m.moveTestsSelection(-len(m.testsSuites(m.testState.activeType)))
	case "end":
		m.moveTestsSelection(len(m.testsSuites(m.testState.activeType)))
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
