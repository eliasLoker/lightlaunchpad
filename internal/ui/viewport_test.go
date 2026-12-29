package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

func TestWindowLines(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e"}

	win := windowLines(lines, 0, 3)
	if got := strings.Join(win.lines, ""); got != "abc" || win.above || !win.below {
		t.Errorf("top window = %+v", win)
	}

	win = windowLines(lines, 2, 3)
	if got := strings.Join(win.lines, ""); got != "cde" || !win.above || win.below {
		t.Errorf("bottom window = %+v", win)
	}

	win = windowLines(lines, 99, 3)
	if got := strings.Join(win.lines, ""); got != "cde" || !win.above || win.below {
		t.Errorf("clamped window = %+v", win)
	}

	win = windowLines(lines, 0, 10)
	if len(win.lines) != 5 || win.above || win.below {
		t.Errorf("full window = %+v", win)
	}

	win = windowLines(nil, 0, 3)
	if len(win.lines) != 0 || win.above || win.below {
		t.Errorf("empty window = %+v", win)
	}
}

func TestSelectionOffset(t *testing.T) {
	tests := []struct {
		selected, total, height, want int
	}{
		{0, 10, 4, 0},
		{3, 10, 4, 0},
		{4, 10, 4, 1},
		{9, 10, 4, 6},
		{2, 3, 4, 0},
		{0, 10, 0, 0},
		{-1, 10, 4, 0},
	}
	for _, tt := range tests {
		if got := selectionOffset(tt.selected, tt.total, tt.height); got != tt.want {
			t.Errorf("selectionOffset(%d, %d, %d) = %d, want %d", tt.selected, tt.total, tt.height, got, tt.want)
		}
	}
}

func readyReport() android.Report {
	return android.Report{
		IsProject:    true,
		SettingsFile: "settings.gradle.kts",
		GradlewPath:  "/proj/gradlew",
		Checks: []android.Check{
			{ID: android.CheckProject, Label: "settings.gradle.kts", OK: true},
			{ID: android.CheckGradlew, Label: "gradlew", OK: true},
			{ID: android.CheckJDK, Label: "JDK", OK: true, Detail: "17", Source: "JAVA_HOME"},
			{ID: android.CheckSDK, Label: "SDK", OK: true, Source: "local.properties"},
			{ID: android.CheckAdb, Label: "adb", OK: true, Source: "SDK"},
			{ID: android.CheckEmulator, Label: "emulator", OK: true, Source: "SDK"},
		},
	}
}

func TestSetupViewShowsEnvironmentChecks(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"Environment", "✓ settings.gradle.kts", "✓ gradlew", "JDK 17", "JAVA_HOME", "SDK", "local.properties", "✓ adb", "✓ emulator"} {
		if !strings.Contains(text, want) {
			t.Errorf("setup view missing %q:\n%s", want, text)
		}
	}
}

func TestSetupViewNotAProject(t *testing.T) {
	m := dashboardModel()
	report := android.Report{Checks: []android.Check{{ID: android.CheckProject, Label: "settings.gradle", Hint: "Run from an Android project root"}}}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"Not an Android project", "settings.gradle", "Run from an Android project root"} {
		if !strings.Contains(text, want) {
			t.Errorf("setup view missing %q:\n%s", want, text)
		}
	}
}

func TestSetupViewMissingToolsShowHints(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	report := android.Report{
		IsProject:    true,
		SettingsFile: "settings.gradle.kts",
		Checks: []android.Check{
			{ID: android.CheckProject, Label: "settings.gradle.kts", OK: true},
			{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"},
			{ID: android.CheckJDK, Label: "JDK", OK: true, Detail: "17", Source: "JAVA_HOME"},
			{ID: android.CheckSDK, Label: "SDK", OK: true, Source: "ANDROID_HOME"},
			{ID: android.CheckAdb, Label: "adb", OK: false, Hint: "Install platform-tools"},
			{ID: android.CheckEmulator, Label: "emulator", OK: true, Source: "SDK"},
		},
	}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✗ gradlew", "Generate the Gradle wrapper", "✗ adb", "Install platform-tools"} {
		if !strings.Contains(text, want) {
			t.Errorf("setup view missing %q:\n%s", want, text)
		}
	}
}

func TestSetupViewScrolls(t *testing.T) {
	m := dashboardModel()
	m.width, m.height = 60, 16
	report := readyReport()
	for i := 0; i < 8; i++ {
		label, hint := "extra", "extra hint"
		if i == 7 {
			label, hint = "last check", "last hint"
		}
		report.Checks = append(report.Checks, android.Check{ID: "extra", Label: label, OK: false, Hint: hint})
	}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)

	before := plain(renderDashboard(m, 60, 16))
	if !strings.Contains(before, "▼") {
		t.Fatalf("expected overflow marker before scrolling:\n%s", before)
	}
	if strings.Contains(before, "last hint") {
		t.Fatalf("expected last hint hidden before scrolling:\n%s", before)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = next.(Model)
	if m.envScroll == 0 {
		t.Fatal("end should scroll setup view")
	}
	after := plain(renderDashboard(m, 60, 16))
	if !strings.Contains(after, "last hint") || !strings.Contains(after, "▲") {
		t.Errorf("expected tail and top marker after scrolling:\n%s", after)
	}
}

func TestOutputFollowsTailAndScrollsFullscreen(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	for i := 0; i < 20; i++ {
		m.output = append(m.output, "line "+string(rune('a'+i)))
	}
	m.width, m.height = 80, 24
	m.outputMode = outputFullscreen

	text := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(text, "line t") {
		t.Errorf("follow mode should show tail:\n%s", text)
	}
	if strings.Contains(text, "line a") {
		t.Errorf("follow mode should not show head:\n%s", text)
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("pgup should detach from tail")
	}
	text = plain(renderDashboard(m, 80, 24))
	if strings.Contains(text, "line t") {
		t.Errorf("scrolled output should not show tail:\n%s", text)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("end should reattach to tail")
	}
}

func TestOutputPanelShowsMoreLinesAndScrollsInPlace(t *testing.T) {
	m := dashboardModel()
	for i := 1; i <= 30; i++ {
		m.output = append(m.output, fmt.Sprintf("log %02d", i))
	}
	m.width, m.height = 80, 24
	viewport := m.computeScreenPlan(80, 24).outputViewport
	if viewport < 2 {
		t.Fatalf("output viewport = %d", viewport)
	}

	text := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(text, "log 30") {
		t.Errorf("output panel should show the tail:\n%s", text)
	}
	firstVisible := 30 - viewport + 1
	if !strings.Contains(text, fmt.Sprintf("log %02d", firstVisible)) {
		t.Errorf("output panel should show line %d:\n%s", firstVisible, text)
	}
	if firstVisible > 1 && strings.Contains(text, fmt.Sprintf("log %02d", firstVisible-1)) {
		t.Errorf("output panel should not show lines above the viewport:\n%s", text)
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("pgup should detach output from tail")
	}
	text = plain(renderDashboard(m, 80, 24))
	if strings.Contains(text, "log 30") {
		t.Errorf("pgup should scroll output panel in place:\n%s", text)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("end should reattach output to tail")
	}
}

func TestRunningTaskScrollsOutputFromAnyFocus(t *testing.T) {
	m := dashboardModel()
	for i := 1; i <= 30; i++ {
		m.output = append(m.output, fmt.Sprintf("log %02d", i))
	}
	m.width, m.height = 80, 24
	m.running = true

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("pgup during a task should detach output from tail")
	}
	text := plain(renderDashboard(m, 80, 24))
	if strings.Contains(text, "log 30") {
		t.Errorf("output should scroll while a task is running:\n%s", text)
	}
}

func TestStartSyncBlockedShowsReason(t *testing.T) {
	m := dashboardModel()
	report := readyReport()
	report.Checks[1] = android.Check{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("blocked sync should not start")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "gradlew") || !strings.Contains(m.blocker.reason, "Generate the Gradle wrapper") {
		t.Errorf("sync blocker = %+v", m.blocker)
	}
}

func TestStartSyncLocksActionsWhileRunning(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("sync should start")
	}
	if len(m.output) != 1 || m.output[0] != "$ ./gradlew llpSync --console=plain" {
		t.Errorf("output = %q", m.output)
	}

	next, cmd = m.Update(key("q"))
	m = next.(Model)
	if !m.running || cmd != nil {
		t.Error("q must be ignored while running")
	}

	next, _ = m.Update(key("b"))
	m = next.(Model)
	if m.activeAction() != actionSync {
		t.Errorf("action keys must be ignored while running, active = %v", m.activeAction())
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !m.cancelRequested {
		t.Error("esc should request cancellation")
	}
}

func TestRefreshDependenciesStartsSyncWithRefreshFlag(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	next, cmd := m.Update(key("d"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("refresh dependencies should start")
	}
	if m.activeAction() != actionRefresh || !m.syncRefresh {
		t.Errorf("active = %v, syncRefresh = %v", m.activeAction(), m.syncRefresh)
	}
	wantCommand := "$ ./gradlew llpSync --console=plain --refresh-dependencies"
	if len(m.output) != 1 || m.output[0] != wantCommand {
		t.Errorf("output = %q, want %q", m.output, wantCommand)
	}
	if text := plain(strings.Join(syncPanelLines(m), "\n")); !strings.Contains(text, "Refreshing dependencies…") {
		t.Errorf("sync panel should show refresh progress:\n%s", text)
	}

	m.syncRun = &sync.Run{}
	done := sync.Result{
		Succeeded: true,
		Duration:  1500 * time.Millisecond,
		Target:    project.Target{Module: ":app", Variant: "Debug"},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionSuccess || state.summary != "Dependencies refreshed · 1.5s" {
		t.Errorf("sync state = %+v", state)
	}
	if m.syncRefresh {
		t.Error("syncRefresh should be reset after the task")
	}
}

func TestTaskEventsUpdateOutputAndFinish(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventOutput, Line: "Welcome to Gradle"}, ok: true})
	m = next.(Model)
	if got := m.output[len(m.output)-1]; got != "Welcome to Gradle" {
		t.Errorf("output line = %q", got)
	}

	done := sync.Result{
		Succeeded: true,
		Duration:  1500 * time.Millisecond,
		Target:    project.Target{Module: ":app", Variant: "Debug"},
		Phases: []sync.PhaseResult{
			{Phase: sync.PhaseConfigure, Status: sync.PhaseDone},
			{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseDone, Count: 4},
			{Phase: sync.PhaseDiscoverVariants, Status: sync.PhaseDone, Count: 4},
			{Phase: sync.PhaseResolveDependencies, Status: sync.PhaseDone},
		},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)
	if m.running {
		t.Error("task should stop running")
	}
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionSuccess || state.summary != "Synced · 1.5s" {
		t.Errorf("sync state = %+v", state)
	}
}

func TestTaskFailureUsesPhaseReason(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	for _, line := range []string{
		"FAILURE: Build failed with an exception.",
		"",
		"* What went wrong:",
		"SDK location not found.",
		"* Try:",
		"Run with --info",
	} {
		next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventOutput, Line: line}, ok: true})
		m = next.(Model)
	}
	failed := sync.Result{
		ExitCode:    1,
		FailedPhase: sync.PhaseConfigure,
		Reason:      "SDK location not found.",
		Target:      project.Target{Module: ":app", Variant: "Debug"},
		Phases: []sync.PhaseResult{
			{Phase: sync.PhaseConfigure, Status: sync.PhaseFailed},
			{Phase: sync.PhaseDiscoverModules, Status: sync.PhasePending},
			{Phase: sync.PhaseDiscoverVariants, Status: sync.PhasePending},
			{Phase: sync.PhaseResolveDependencies, Status: sync.PhasePending},
		},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &failed}, ok: true})
	m = next.(Model)

	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionFailure || state.summary != "SDK location not found." {
		t.Errorf("sync state = %+v", state)
	}
	panel := plain(strings.Join(syncPanelLines(m), "\n"))
	for _, want := range []string{"Configure project", "SDK location not found.", "See Output"} {
		if !strings.Contains(panel, want) {
			t.Errorf("sync panel missing %q:\n%s", want, panel)
		}
	}
	styled := strings.Join(outputStyledLines(m.output), "\n")
	if !strings.Contains(styled, "SDK location not found.") {
		t.Error("failure reason missing from output")
	}
}

func TestTaskCanceledState(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	canceled := sync.Result{
		Canceled: true,
		Reason:   "Canceled",
		Target:   project.Target{Module: ":app", Variant: "Debug"},
		Phases: []sync.PhaseResult{
			{Phase: sync.PhaseConfigure, Status: sync.PhaseFailed},
			{Phase: sync.PhaseDiscoverModules, Status: sync.PhasePending},
			{Phase: sync.PhaseDiscoverVariants, Status: sync.PhasePending},
			{Phase: sync.PhaseResolveDependencies, Status: sync.PhasePending},
		},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &canceled}, ok: true})
	m = next.(Model)
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionCanceled {
		t.Errorf("sync state = %+v", state)
	}
	if m.running {
		t.Error("task should stop running")
	}
}

func TestOutputStylesWhatWentWrong(t *testing.T) {
	lines := []string{"FAILURE:", "* What went wrong:", "broken thing", "* Try:", "retry"}
	styled := outputStyledLines(lines)
	if styled[2] != ErrorText.Render("broken thing") {
		t.Error("wrong section should use error style")
	}
	if styled[4] != PanelText.Render("retry") {
		t.Error("line after section should use normal style")
	}
}

func TestLongLinesStayInsidePanels(t *testing.T) {
	long := strings.Repeat("word ", 200)
	sizes := [][2]int{{80, 24}, {60, 24}, {40, 20}, {30, 12}, {20, 8}}

	for _, size := range sizes {
		w, h := size[0], size[1]
		m := dashboardModel()
		m.output = []string{long, "tab\there\t" + long}
		m.runItems = []string{long}

		report := readyReport()
		report.Checks[1] = android.Check{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: long}
		next, _ := m.Update(envMsg{report: report})
		m = next.(Model)

		content := renderDashboard(m, w, h)
		assertScreenSize(t, content, w, h)
	}
}

func TestOutputWrapsLongLines(t *testing.T) {
	m := dashboardModel()
	m.output = []string{"$ adb -s emulator-5554 shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER com.example/.MainActivity"}
	m.outputMode = outputFullscreen
	text := plain(renderDashboard(m, 40, 20))
	for _, want := range []string{"$ adb", "resolve-activity", "LAUNCHER", "com.example/.MainActivity"} {
		if !strings.Contains(text, want) {
			t.Errorf("wrapped output missing %q:\n%s", want, text)
		}
	}
}

func TestLongOutputFullscreenStaysInBounds(t *testing.T) {
	m := dashboardModel()
	m.output = []string{strings.Repeat("word ", 300), "tab\there"}
	m.outputMode = outputFullscreen
	for _, size := range [][2]int{{80, 24}, {40, 20}, {20, 10}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func narrowProjectModel() project.Model {
	return project.NewModel([]project.Module{
		project.NewModule(":feature:very-long-module-name", "very-long-module-name", project.KindAndroidApp,
			project.Variant{Name: "freeDebug"},
			project.Variant{Name: "freeRelease"},
			project.Variant{Name: "paidDebug"},
			project.Variant{Name: "paidRelease"},
		),
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
}

func TestNarrowHeaderStaysInBounds(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(narrowProjectModel())
	m.selection = project.Target{Module: ":feature:very-long-module-name", Variant: "freeDebug"}
	m.updateLatest = "9.9.9"
	report := readyReport()
	report.Checks[1].OK = false
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)

	for _, width := range []int{80, 60, 40, 30, 20} {
		content := renderDashboard(m, width, 16)
		assertScreenSize(t, content, width, 16)
	}
}

func TestNarrowTargetDrawerUsesCompactRows(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(narrowProjectModel())
	m.selection = project.Target{Module: ":feature:very-long-module-name", Variant: "freeDebug"}
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)

	for _, size := range [][2]int{{80, 24}, {60, 24}, {50, 20}, {40, 20}, {30, 12}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}

	text := plain(renderDashboard(m, 80, 24))
	for _, want := range []string{
		"very-long-module-name",
		"Android app",
		"FreeDebug",
		"PaidRelease",
		"desktop",
		"Desktop app",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("narrow target drawer missing %q:\n%s", want, text)
		}
	}
}

func TestNarrowTargetDrawerStaysInBounds(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(narrowProjectModel())
	m.selection = project.Target{Module: ":feature:very-long-module-name", Variant: "freeDebug"}
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("target drawer should open")
	}
	for _, size := range [][2]int{{60, 24}, {40, 20}, {30, 12}, {20, 8}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestNormalizeOutputLine(t *testing.T) {
	tests := map[string]string{
		"plain":           "plain",
		"10%\r50%\r100%":  "100%",
		"foo\r":           "foo",
		"\r":              "",
		"no carriage end": "no carriage end",
	}
	for input, want := range tests {
		if got := normalizeOutputLine(input); got != want {
			t.Errorf("normalizeOutputLine(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAppendOutputNormalizesCarriageReturns(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	m.appendOutput("Downloading 10%\rDownloading 100%")
	if len(m.output) != 1 || m.output[0] != "Downloading 100%" {
		t.Errorf("output = %q", m.output)
	}
}

func TestFailureReason(t *testing.T) {
	lines := []string{"* What went wrong:", "", "Reason here", "* Try:"}
	if got := failureReason(lines); got != "Reason here" {
		t.Errorf("failureReason = %q", got)
	}
	if got := failureReason([]string{"nothing"}); got != "" {
		t.Errorf("failureReason without section = %q", got)
	}
}
