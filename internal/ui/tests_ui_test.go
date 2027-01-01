package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sound"
	"lightlaunchpad/internal/sync"
	"lightlaunchpad/internal/tests"
)

func mustTestSuite(t *testing.T, module, task string) tests.Suite {
	t.Helper()
	suite, err := tests.NewSuite(tests.SuiteKey{Module: module, Task: task})
	if err != nil {
		t.Fatal(err)
	}
	return suite
}

func mustTestsDiscovery(t *testing.T, modules []tests.Module) tests.Discovery {
	t.Helper()
	discovery, err := tests.NewDiscovery(modules)
	if err != nil {
		t.Fatal(err)
	}
	return discovery
}

func installTestsDiscovery(m Model, discovery tests.Discovery) Model {
	m.testState.discovery = discovery
	m.testState.discoveryStatus = tests.DiscoveryReady
	m.testState.discoveryVisible = true
	m.testState.discoveryErr = ""
	m.testSession = tests.NewSession()
	m.ensureTestsTask()
	return m
}

func testsFixture(t *testing.T) Model {
	t.Helper()
	m := discoveredAndroidModel()
	m.projectModel = project.NewModel([]project.Module{
		project.NewModule(":feature", "feature", project.KindAndroidLibrary),
		project.NewModule(":data", "data", project.KindAndroidLibrary),
		project.NewModule(":broken", "broken", project.KindAndroidLibrary),
	})
	m.selection = project.Target{}
	discovery := mustTestsDiscovery(t, []tests.Module{
		{Path: ":broken", Error: "failed to inspect test tasks"},
		{Path: ":data", Suites: []tests.Suite{
			mustTestSuite(t, ":data", "jvmTest"),
			mustTestSuite(t, ":data", "integrationTest"),
		}},
		{Path: ":feature", Suites: []tests.Suite{
			mustTestSuite(t, ":feature", "jvmTest"),
		}},
	})
	m = installTestsDiscovery(m, discovery)
	m.width, m.height = 120, 40
	return m
}

func openTestsFixture(t *testing.T) Model {
	t.Helper()
	m := testsFixture(t)
	next, _ := m.Update(key("T"))
	m = next.(Model)
	if m.page != pageTests {
		t.Fatal("T should open the Tests page")
	}
	return m
}

func applyTestsCommand(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func beginTestsRun(t *testing.T, m Model, eventTotal int) Model {
	t.Helper()
	next, cmd := m.Update(testsRunStartedMsg{run: &tests.Run{}})
	m = next.(Model)
	if !m.running || m.taskPanel != panelTestsRun || cmd == nil {
		t.Fatalf("run did not start: running=%v panel=%v cmd=%v", m.running, m.taskPanel, cmd != nil)
	}
	if eventTotal > 0 && m.testState.progressTotal != eventTotal {
		t.Fatalf("progress total = %d, want %d", m.testState.progressTotal, eventTotal)
	}
	return m
}

func finishTestsWithSummary(m Model, summary tests.Summary) (Model, tea.Cmd) {
	next, cmd := m.Update(testsRunEventMsg{
		event: tests.Event{Kind: tests.EventFinished, Summary: &summary},
		ok:    true,
	})
	return next.(Model), cmd
}

func TestTestsTileVisibilityAndFooter(t *testing.T) {
	before := discoveredAndroidModel()
	if before.showTestsTile() {
		t.Fatal("Tests tile should be hidden before test discovery completes")
	}
	next, _ := before.Update(key("T"))
	if next.(Model).page != pageDashboard {
		t.Fatal("T must not open Tests while the tile is hidden")
	}
	if text := plain(before.renderHints(before.footerHints(), 160)); strings.Contains(text, "T tests") {
		t.Fatalf("hidden Tests tile should not appear in footer: %q", text)
	}

	m := discoveredAndroidModel()
	m = installTestsDiscovery(m, mustTestsDiscovery(t, []tests.Module{
		{Path: ":app", Suites: []tests.Suite{
			mustTestSuite(t, ":app", "testDebugUnitTest"),
		}},
	}))
	m.width, m.height = 120, 40
	if !m.showTestsTile() {
		t.Fatal("Tests tile should be visible after discovery")
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"[T] TESTS", "○ not run"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing Tests tile text %q:\n%s", want, text)
		}
	}
	if footer := plain(m.renderHints(m.footerHints(), 160)); !strings.Contains(footer, "T tests") {
		t.Fatalf("footer missing Tests hint: %q", footer)
	}

	m.testState.haveRun = true
	m.testState.lastStatus = tests.StatusPassed
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "✓ passed") {
		t.Errorf("dashboard missing passed Tests state:\n%s", text)
	}
	m.testState.lastStatus = tests.StatusFailed
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "✗ failed") {
		t.Errorf("dashboard missing failed Tests state:\n%s", text)
	}
	m.testState.lastStatus = tests.StatusCancelled
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "■ cancelled") {
		t.Errorf("dashboard missing cancelled Tests state:\n%s", text)
	}
}

func TestSyncSuccessShowsTestsTileAndStartsDiscovery(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	result := sync.Result{Succeeded: true, Duration: time.Second, Target: m.selection}
	next, _ = m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &result},
		ok:    true,
	})
	m = next.(Model)
	if !m.showTestsTile() || m.testsDiscoveryStatus() != tests.DiscoveryRunning {
		t.Fatalf("after Sync: tile=%v discovery=%q", m.showTestsTile(), m.testsDiscoveryStatus())
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "[T] TESTS") || !strings.Contains(text, "○ not run") {
		t.Errorf("dashboard should show the Tests tile while discovery runs:\n%s", text)
	}
	next, _ = m.Update(key("T"))
	m = next.(Model)
	if m.page != pageTests || !strings.Contains(plain(m.renderTests(120, 40)), "Discovering tests…") {
		t.Errorf("Tests page should show discovery state:\n%s", plain(m.renderTests(120, 40)))
	}

	discovery := mustTestsDiscovery(t, []tests.Module{
		{Path: ":app", Suites: []tests.Suite{
			mustTestSuite(t, ":app", "testDebugUnitTest"),
		}},
	})
	next, _ = m.Update(testsDiscoveryMsg{generation: m.testState.discoveryGen, discovery: discovery})
	m = next.(Model)
	if m.testsDiscoveryStatus() != tests.DiscoveryReady {
		t.Fatalf("discovery status = %q, want ready", m.testsDiscoveryStatus())
	}
	text := plain(m.renderTests(120, 40))
	if !strings.Contains(text, "Last run · testDebugUnitTest") || !strings.Contains(text, "testDebugUnitTest") {
		t.Errorf("Tests page did not update after discovery:\n%s", text)
	}
}

func TestTestsPageTabsSummaryAndSelection(t *testing.T) {
	m := openTestsFixture(t)
	m.output = nil
	m.outputMode = outputHidden
	m.testSession.SetSummary("integrationTest", tests.Summary{
		Task:         "integrationTest",
		Status:       tests.StatusPassed,
		SuitesPassed: 1,
		TestsPassed:  7,
		TestsSkipped: 1,
		Duration:     1500 * time.Millisecond,
	})
	text := plain(m.renderTests(120, 40))
	for _, want := range []string{
		"[jvmTest 2]", "[integrationTest 1]",
		"Last run · jvmTest", "○ not run",
		":data", "jvmTest", "○ not run",
		":broken", "failed to inspect test tasks",
		"enter run suite", "a run all", "←→ task", "R rescan", "esc back",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Tests page missing %q:\n%s", want, text)
		}
	}

	next, _ := m.Update(key("tab"))
	m = next.(Model)
	if m.testState.activeTask != "integrationTest" {
		t.Fatalf("active task = %q, want integrationTest", m.testState.activeTask)
	}
	text = plain(m.renderTests(120, 40))
	for _, want := range []string{
		"Last run · integrationTest", "✓ passed",
		"Suites: 1 passed · 0 failed · 0 cancelled",
		"Tests: 7 passed · 0 failed · 1 skipped",
		"Duration: 1.5s",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("integration summary missing %q:\n%s", want, text)
		}
	}
	brokenRow := strings.Index(text, ":broken")
	dataRow := strings.Index(text, ":data")
	if dataRow < 0 || brokenRow < 0 || brokenRow > dataRow {
		t.Errorf("module groups should follow project model order (:broken before :data):\n%s", text)
	}

	integrationKey := tests.SuiteKey{Module: ":data", Task: "integrationTest"}
	if selected, _ := m.selectedTestsSuite("integrationTest"); selected.Key != integrationKey {
		t.Fatalf("initial integration selection = %+v", selected.Key)
	}
	next, _ = m.Update(key("down"))
	m = next.(Model)
	if selected, _ := m.selectedTestsSuite("integrationTest"); selected.Key != integrationKey {
		t.Fatal("down must not select a non-selectable module header or leave the list")
	}

	next, _ = m.Update(key("shift+tab"))
	m = next.(Model)
	if m.testState.activeTask != "jvmTest" {
		t.Fatalf("shift+tab should return to jvmTest, got %q", m.testState.activeTask)
	}
	dataKey := tests.SuiteKey{Module: ":data", Task: "jvmTest"}
	if selected, _ := m.selectedTestsSuite("jvmTest"); selected.Key != dataKey {
		t.Fatalf("selection was not preserved across tabs: %+v", selected.Key)
	}
	next, _ = m.Update(key("down"))
	m = next.(Model)
	featureKey := tests.SuiteKey{Module: ":feature", Task: "jvmTest"}
	if selected, _ := m.selectedTestsSuite("jvmTest"); selected.Key != featureKey {
		t.Fatalf("down should select the next suite, got %+v", selected.Key)
	}
}

func TestTestsArrowKeysSwitchTabs(t *testing.T) {
	m := openTestsFixture(t)
	next, _ := m.Update(key("right"))
	m = next.(Model)
	if m.testState.activeTask != "integrationTest" {
		t.Fatalf("right should select integrationTest, got %q", m.testState.activeTask)
	}
	next, _ = m.Update(key("right"))
	m = next.(Model)
	if m.testState.activeTask != "jvmTest" {
		t.Fatalf("right should wrap to jvmTest, got %q", m.testState.activeTask)
	}
	next, _ = m.Update(key("left"))
	m = next.(Model)
	if m.testState.activeTask != "integrationTest" {
		t.Fatalf("left should wrap to integrationTest, got %q", m.testState.activeTask)
	}
	next, _ = m.Update(key("left"))
	m = next.(Model)
	if m.testState.activeTask != "jvmTest" {
		t.Fatalf("left should select jvmTest, got %q", m.testState.activeTask)
	}

	singleTask := installTestsDiscovery(testsFixture(t), mustTestsDiscovery(t, []tests.Module{
		{Path: ":data", Suites: []tests.Suite{mustTestSuite(t, ":data", "jvmTest")}},
	}))
	singleTask.openTestsPage()
	next, _ = singleTask.Update(key("right"))
	singleTask = next.(Model)
	if !strings.Contains(plain(singleTask.renderTests(120, 40)), "Only one test task was discovered") {
		t.Error("right with one task should explain why switching is unavailable")
	}
}

func TestTestsSingleTaskHidesTabsAndEmptyState(t *testing.T) {
	m := testsFixture(t)
	discovery := mustTestsDiscovery(t, []tests.Module{
		{Path: ":data", Suites: []tests.Suite{
			mustTestSuite(t, ":data", "jvmTest"),
		}},
	})
	m = installTestsDiscovery(m, discovery)
	m.openTestsPage()
	text := plain(m.renderTests(120, 40))
	if strings.Contains(text, "[jvmTest 1]") || strings.Contains(text, "[integrationTest") {
		t.Errorf("single discovered task should hide the tab strip:\n%s", text)
	}
	if !strings.Contains(text, "Last run · jvmTest") {
		t.Errorf("single task summary missing:\n%s", text)
	}

	empty := testsFixture(t)
	empty = installTestsDiscovery(empty, tests.Discovery{})
	empty.openTestsPage()
	text = plain(empty.renderTests(120, 40))
	for _, want := range []string{"No tests found", "Add tests", "[R]"} {
		if !strings.Contains(text, want) {
			t.Errorf("empty Tests page missing %q:\n%s", want, text)
		}
	}
}

func TestTestsFocusedAndAllRunProgressAndOutputLifecycle(t *testing.T) {
	m := testsFixture(t)
	m.openTestsPage()

	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd == nil || !m.running || m.taskPanel != panelTestsRun {
		t.Fatal("enter should start the focused suite")
	}
	if m.testState.progressTotal != 1 {
		t.Fatalf("focused run contains %d suites, want 1", m.testState.progressTotal)
	}
	m = beginTestsRun(t, m, 1)
	runningSuite, _ := m.selectedTestsSuite("jvmTest")
	runningKey := runningSuite.Key
	m.testSession.SetResult(runningKey, tests.Result{Status: tests.StatusRunning})
	next, _ = m.Update(testsRunEventMsg{
		event: tests.Event{Kind: tests.EventSuiteStarted, Suite: runningKey, Index: 1, Total: 1},
		ok:    true,
	})
	m = next.(Model)
	next, _ = m.Update(testsRunEventMsg{event: tests.Event{Kind: tests.EventOutput, Line: "$ ./gradlew :feature:jvmTest"}, ok: true})
	m = next.(Model)
	text := plain(m.renderTests(120, 40))
	for _, want := range []string{testsProgress(1, 1, runningKey.TaskPath()), "Output", "running…", "$ ./gradlew :feature:jvmTest"} {
		if !strings.Contains(text, want) {
			t.Errorf("running Tests page missing %q:\n%s", want, text)
		}
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("running output mode = %v, want expanded", m.outputMode)
	}
	m.testSession.SetResult(tests.SuiteKey{Module: ":feature", Task: "jvmTest"}, tests.Result{
		Status: tests.StatusPassed, Passed: 3, Duration: time.Second,
	})
	m.testSession.SetSummary("jvmTest", tests.Summary{
		Task: "jvmTest", Status: tests.StatusPassed, SuitesPassed: 1, TestsPassed: 3, Duration: time.Second,
	})
	m, soundCmd := finishTestsWithSummary(m, tests.Summary{
		Task: "jvmTest", Status: tests.StatusPassed, SuitesPassed: 1, TestsPassed: 3, Duration: time.Second,
	})
	if m.running || m.outputMode != outputCompact {
		t.Fatalf("after successful run: running=%v output=%v, want compact", m.running, m.outputMode)
	}
	if soundCmd == nil {
		t.Fatal("successful run should play the completion click")
	}
	if m.testState.lastStatus != tests.StatusPassed {
		t.Fatalf("project status = %q, want passed", m.testState.lastStatus)
	}

	next, _ = m.Update(key("a"))
	m = next.(Model)
	if !m.running || m.testState.progressTotal != 2 {
		t.Fatalf("a should run all suites of the active task, total=%d running=%v", m.testState.progressTotal, m.running)
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if !m.cancelRequested {
		t.Fatal("esc before the run starts should request cancellation")
	}
	m = beginTestsRun(t, m, 2)
	m, _ = finishTestsWithSummary(m, tests.Summary{Task: "jvmTest", Status: tests.StatusCancelled})
	if m.outputMode != outputExpanded {
		t.Fatalf("cancelled run output mode = %v, want expanded", m.outputMode)
	}
}

func TestTestsRunCompletionStatesAndSounds(t *testing.T) {
	cases := []struct {
		name      string
		status    tests.Status
		wantMode  outputMode
		wantSound bool
		soundKind sound.Kind
	}{
		{name: "passed", status: tests.StatusPassed, wantMode: outputCompact, wantSound: true, soundKind: sound.KindSuccess},
		{name: "failed", status: tests.StatusFailed, wantMode: outputExpanded, wantSound: true, soundKind: sound.KindError},
		{name: "cancelled", status: tests.StatusCancelled, wantMode: outputExpanded, wantSound: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := testsFixture(t)
			var played []sound.Kind
			m.playSound = func(kind sound.Kind) error {
				played = append(played, kind)
				return nil
			}
			m.openTestsPage()
			next, _ := m.Update(key("enter"))
			m = next.(Model)
			m = beginTestsRun(t, m, 1)
			m, cmd := finishTestsWithSummary(m, tests.Summary{Task: "jvmTest", Status: tc.status})
			if cmd != nil {
				cmd()
			}
			if m.outputMode != tc.wantMode {
				t.Fatalf("output mode = %v, want %v", m.outputMode, tc.wantMode)
			}
			if tc.wantSound {
				if len(played) != 1 || played[0] != tc.soundKind {
					t.Fatalf("played = %v, want [%v]", played, tc.soundKind)
				}
			} else if len(played) != 0 {
				t.Fatalf("cancelled run played %v, want silence", played)
			}
		})
	}
}

func TestTestsFullscreenOutputReturnsToTests(t *testing.T) {
	m := openTestsFixture(t)
	m.output = outputLines(30)
	m.outputMode = outputCompact
	next, _ := m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen || m.page != pageTests {
		t.Fatalf("l should open full-screen Output on Tests: mode=%v page=%v", m.outputMode, m.page)
	}
	if text := plain(m.renderTests(120, 40)); !strings.Contains(text, "esc close") || !strings.Contains(text, "log 30") {
		t.Errorf("full-screen Output missing expected content:\n%s", text)
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.outputMode == outputFullscreen || m.page != pageTests {
		t.Fatalf("esc from full-screen must return to Tests, not dashboard: mode=%v page=%v", m.outputMode, m.page)
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.page != pageDashboard {
		t.Fatal("esc from Tests should return to the dashboard")
	}
}

func TestTestsBlockersAndDiscoveryStates(t *testing.T) {
	m := testsFixture(t)
	m.openTestsPage()
	m.testState.discoveryStatus = tests.DiscoveryRunning
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd != nil || m.running {
		t.Fatal("run must be blocked while discovery is running")
	}
	text := plain(m.renderTests(120, 40))
	for _, want := range []string{"Test discovery is still running", "Fix:", "rescan"} {
		if !strings.Contains(text, want) {
			t.Errorf("discovery blocker missing %q:\n%s", want, text)
		}
	}

	m = testsFixture(t)
	m.openTestsPage()
	m.testState.discoveryStatus = tests.DiscoveryFailed
	m.testState.discoveryErr = "gradle failed"
	next, cmd = m.Update(key("a"))
	m = next.(Model)
	if cmd != nil || m.running {
		t.Fatal("run must be blocked after discovery failure")
	}
	text = plain(m.renderTests(120, 40))
	for _, want := range []string{"Test discovery failed: gradle failed", "Fix:", "[R]"} {
		if !strings.Contains(text, want) {
			t.Errorf("failed discovery state missing %q:\n%s", want, text)
		}
	}

	empty := installTestsDiscovery(testsFixture(t), tests.Discovery{})
	empty.openTestsPage()
	next, cmd = empty.Update(key("a"))
	empty = next.(Model)
	if cmd != nil || empty.running {
		t.Fatal("run must be blocked when the active task has no suites")
	}
	text = plain(empty.renderTests(120, 40))
	if !strings.Contains(text, "No test suites for this task") || !strings.Contains(text, "Fix:") {
		t.Errorf("empty-task blocker missing reason or fix:\n%s", text)
	}

	notChecked := openTestsFixture(t)
	notChecked.envChecked = false
	next, cmd = notChecked.Update(key("enter"))
	notChecked = next.(Model)
	if cmd != nil || notChecked.running {
		t.Fatal("run must be blocked while environment detection is running")
	}
	text = plain(notChecked.renderTests(120, 40))
	if !strings.Contains(text, "Environment check is still running") || !strings.Contains(text, "Fix:") {
		t.Errorf("environment blocker missing reason or fix:\n%s", text)
	}

	noOutput := openTestsFixture(t)
	noOutput.output = nil
	noOutput.outputMode = outputHidden
	next, _ = noOutput.Update(key("l"))
	noOutput = next.(Model)
	if noOutput.outputMode == outputFullscreen || !strings.Contains(plain(noOutput.renderTests(120, 40)), "No test output is available yet") {
		t.Error("l without Output should explain why it is unavailable")
	}

	singleTask := installTestsDiscovery(testsFixture(t), mustTestsDiscovery(t, []tests.Module{
		{Path: ":data", Suites: []tests.Suite{mustTestSuite(t, ":data", "jvmTest")}},
	}))
	singleTask.openTestsPage()
	next, _ = singleTask.Update(key("tab"))
	singleTask = next.(Model)
	if !strings.Contains(plain(singleTask.renderTests(120, 40)), "Only one test task was discovered") {
		t.Error("Tab with one task should explain why switching is unavailable")
	}

	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil || m.testsDiscoveryStatus() != tests.DiscoveryRunning {
		t.Fatal("R should start a rescan")
	}
	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd != nil || !strings.Contains(plain(m.renderTests(120, 40)), "already running") {
		t.Error("second R while discovery runs should explain why it is unavailable")
	}
}

func TestTestsRescanKeepsSelectionAndMatchingResults(t *testing.T) {
	m := openTestsFixture(t)
	keyExisting := tests.SuiteKey{Module: ":data", Task: "jvmTest"}
	keyRemoved := tests.SuiteKey{Module: ":feature", Task: "jvmTest"}
	keyNew := tests.SuiteKey{Module: ":new", Task: "jvmTest"}
	m.testSession.SetResult(keyExisting, tests.Result{Status: tests.StatusPassed, Passed: 2, Duration: time.Second})
	m.testSession.SetResult(keyRemoved, tests.Result{Status: tests.StatusFailed, Failed: 1})
	for _, module := range m.testsModules() {
		for _, suite := range module.Suites {
			if suite.Key == keyExisting {
				m.selectTestsSuite(suite)
			}
		}
	}
	if selected, _ := m.selectedTestsSuite("jvmTest"); selected.Key != keyExisting {
		t.Fatalf("pre-rescan selection = %+v", selected.Key)
	}
	discovery := mustTestsDiscovery(t, []tests.Module{
		{Path: ":data", Suites: []tests.Suite{mustTestSuite(t, ":data", "jvmTest")}},
		{Path: ":new", Suites: []tests.Suite{mustTestSuite(t, ":new", "jvmTest")}},
	})
	m.testState.discoveryGen = 4
	next, _ := m.Update(testsDiscoveryMsg{generation: 4, discovery: discovery})
	m = next.(Model)
	if m.testsDiscoveryStatus() != tests.DiscoveryReady || m.testState.discoveryGen != 4 {
		t.Fatal("matching rescan result should be applied")
	}
	if got := m.testSession.Result(keyExisting); got.Status != tests.StatusPassed || got.Passed != 2 {
		t.Fatalf("existing suite result was not preserved: %+v", got)
	}
	if got := m.testSession.Result(keyRemoved); got.Status != tests.StatusNotRun {
		t.Fatalf("removed suite result was not cleared: %+v", got)
	}
	if got := m.testSession.Result(keyNew); got.Status != tests.StatusNotRun {
		t.Fatalf("new suite should be not run: %+v", got)
	}
	if selected, _ := m.selectedTestsSuite("jvmTest"); selected.Key != keyExisting {
		t.Fatalf("selection was not preserved after rescan: %+v", selected.Key)
	}
}

func TestTestsMouseTabsRowsAndFooter(t *testing.T) {
	m := openTestsFixture(t)
	if !m.mouseCaptured() {
		t.Fatal("Tests page should capture mouse")
	}
	findRegion := func(kind controlKind, match func(controlID) bool) controlRegion {
		for _, region := range m.controlRegions() {
			if region.id.kind == kind && match(region.id) {
				return region
			}
		}
		return controlRegion{}
	}
	click := func(region controlRegion) (Model, tea.Cmd) {
		x := region.x + region.width/2
		y := region.y
		next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		m = next.(Model)
		next, cmd := m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
		return next.(Model), cmd
	}

	row := findRegion(controlTestRow, func(id controlID) bool {
		return id.suite == (tests.SuiteKey{Module: ":data", Task: "jvmTest"}).String()
	})
	if row.width == 0 {
		t.Fatal("missing suite row mouse region")
	}
	m, _ = click(row)
	if selected, _ := m.selectedTestsSuite("jvmTest"); selected.Key.Module != ":data" {
		t.Fatalf("row click did not select suite: %+v", selected.Key)
	}

	tab := findRegion(controlTestTab, func(id controlID) bool {
		return id.testsTask == "integrationTest"
	})
	if tab.width == 0 {
		t.Fatal("missing integrationTest tab mouse region")
	}
	m, _ = click(tab)
	if m.testState.activeTask != "integrationTest" {
		t.Fatalf("tab click active task = %q", m.testState.activeTask)
	}

	footer := findRegion(controlTestKey, func(id controlID) bool { return id.key == "tab" })
	if footer.width == 0 {
		t.Fatal("missing footer Tab mouse region")
	}
	m, _ = click(footer)
	if m.testState.activeTask != "jvmTest" {
		t.Fatalf("footer Tab click active task = %q", m.testState.activeTask)
	}
}

func TestTestsScreensFitEverySize(t *testing.T) {
	m := openTestsFixture(t)
	m.output = outputLines(30)
	m.outputMode = outputExpanded
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {20, 6}, {4, 2}, {3, 1}} {
		content := m.renderTests(size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}
