package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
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
		},
	}
}

func TestEnvMsgPopulatesSyncPanel(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✓ settings.gradle.kts", "✓ gradlew", "JDK 17", "JAVA_HOME", "SDK", "local.properties", "✓ adb"} {
		if !strings.Contains(text, want) {
			t.Errorf("sync panel missing %q:\n%s", want, text)
		}
	}
}

func TestSyncPanelNotAProject(t *testing.T) {
	m := dashboardModel()
	report := android.Report{Checks: []android.Check{{ID: android.CheckProject, Label: "settings.gradle", Hint: "Run from an Android project root"}}}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "Not an Android project") {
		t.Errorf("missing not-a-project state:\n%s", text)
	}
}

func TestSyncPanelMissingToolsShowHints(t *testing.T) {
	m := dashboardModel()
	report := android.Report{
		IsProject:    true,
		SettingsFile: "settings.gradle.kts",
		Checks: []android.Check{
			{ID: android.CheckProject, Label: "settings.gradle.kts", OK: true},
			{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"},
			{ID: android.CheckJDK, Label: "JDK", OK: true, Detail: "17", Source: "JAVA_HOME"},
			{ID: android.CheckSDK, Label: "SDK", OK: true, Source: "ANDROID_HOME"},
			{ID: android.CheckAdb, Label: "adb", OK: false, Hint: "Install platform-tools"},
		},
	}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✗ gradlew", "Generate the Gradle wrapper", "✗ adb", "Install platform-tools"} {
		if !strings.Contains(text, want) {
			t.Errorf("sync panel missing %q:\n%s", want, text)
		}
	}
}

func TestSyncScrollsWhenFocused(t *testing.T) {
	m := dashboardModel()
	m.width, m.height = 60, 24
	m.focus = panelSync
	report := readyReport()
	report.Checks = append(report.Checks,
		android.Check{ID: "extra1", Label: "extra", OK: false, Hint: "hint one"},
		android.Check{ID: "extra2", Label: "extra", OK: false, Hint: "hint two"},
	)
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)

	before := plain(renderDashboard(m, 60, 24))
	if !strings.Contains(before, "▼") {
		t.Fatalf("expected overflow marker before scrolling:\n%s", before)
	}
	if strings.Contains(before, "hint two") {
		t.Fatalf("expected last hint hidden before scrolling:\n%s", before)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	m = next.(Model)
	if m.syncScroll == 0 {
		t.Fatal("end should scroll sync panel")
	}
	after := plain(renderDashboard(m, 60, 24))
	if !strings.Contains(after, "hint two") || !strings.Contains(after, "▲") {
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
	m.outputFullscreen = true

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
	if m.states[panelSync].status != actionFailure || !strings.Contains(m.states[panelSync].summary, "gradlew") {
		t.Errorf("sync state = %+v", m.states[panelSync])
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
	if len(m.output) != 1 || m.output[0] != "$ ./gradlew help --console=plain" {
		t.Errorf("output = %q", m.output)
	}

	next, cmd = m.Update(key("q"))
	m = next.(Model)
	if !m.running || cmd != nil {
		t.Error("q must be ignored while running")
	}

	next, _ = m.Update(key("b"))
	m = next.(Model)
	if m.focus != panelSync {
		t.Errorf("action keys must be ignored while running, focus = %v", m.focus)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !m.cancelRequested {
		t.Error("esc should request cancellation")
	}
}

func TestTaskEventsUpdateOutputAndFinish(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.session = &runner.Session{}

	next, _ = m.Update(taskEventMsg{panel: panelSync, event: runner.Event{Kind: runner.KindLine, Line: "Welcome to Gradle"}})
	m = next.(Model)
	if got := m.output[len(m.output)-1]; got != "Welcome to Gradle" {
		t.Errorf("output line = %q", got)
	}

	next, _ = m.Update(taskEventMsg{panel: panelSync, event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Duration: 1500 * 1e6}}})
	m = next.(Model)
	if m.running {
		t.Error("task should stop running")
	}
	st := m.states[panelSync]
	if st.status != actionSuccess || st.summary != "Synced · 1.5s" {
		t.Errorf("sync state = %+v", st)
	}
}

func TestTaskFailureUsesWhatWentWrong(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.session = &runner.Session{}

	for _, line := range []string{
		"FAILURE: Build failed with an exception.",
		"",
		"* What went wrong:",
		"SDK location not found.",
		"* Try:",
		"Run with --info",
	} {
		next, _ = m.Update(taskEventMsg{panel: panelSync, event: runner.Event{Kind: runner.KindLine, Line: line}})
		m = next.(Model)
	}
	next, _ = m.Update(taskEventMsg{panel: panelSync, event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}}})
	m = next.(Model)

	st := m.states[panelSync]
	if st.status != actionFailure || st.summary != "SDK location not found." {
		t.Errorf("sync state = %+v", st)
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
	m.session = &runner.Session{}

	next, _ = m.Update(taskEventMsg{panel: panelSync, event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}}})
	m = next.(Model)
	if st := m.states[panelSync]; st.status != actionCanceled {
		t.Errorf("sync state = %+v", st)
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

func TestLongLinesDoNotWrapOutOfPanels(t *testing.T) {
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

func TestLongOutputFullscreenDoesNotWrap(t *testing.T) {
	m := dashboardModel()
	m.output = []string{strings.Repeat("word ", 300), "tab\there"}
	m.outputFullscreen = true
	for _, size := range [][2]int{{80, 24}, {40, 20}, {20, 10}} {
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
