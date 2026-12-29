package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

func readyBuildModel() Model {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	return next.(Model)
}

func TestBuildRequiresDiscovery(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	text := plain(strings.Join(buildPanelLines(m), "\n"))
	if !strings.Contains(text, "Sync first to discover the project") {
		t.Errorf("build panel should ask for sync first:\n%s", text)
	}
	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("build must not start before discovery")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "Sync must discover") {
		t.Fatalf("build before discovery should explain itself: %+v", m.blocker)
	}
}

func TestBuildBlockedShowsEnvironmentReason(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	report := readyReport()
	report.Checks[1] = android.Check{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)

	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("blocked build should not start")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "gradlew") || !strings.Contains(m.blocker.reason, "Generate the Gradle wrapper") {
		t.Fatalf("build should explain the missing requirement: %+v", m.blocker)
	}
}

func TestBuildStartsForSelectedTarget(t *testing.T) {
	m := readyBuildModel()
	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("build should start")
	}
	if m.taskPanel != panelBuild {
		t.Errorf("task panel = %v, want build", m.taskPanel)
	}
	if len(m.output) != 1 || m.output[0] != "$ ./gradlew :app:assembleDebug --console=plain" {
		t.Errorf("output = %q", m.output)
	}
	state := m.buildStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionRunning {
		t.Fatalf("build state = %+v", state)
	}
	if text := plain(strings.Join(buildPanelLines(m), "\n")); !strings.Contains(text, "Building…") {
		t.Errorf("build panel should show spinner:\n%s", text)
	}
	if text := plain(strings.Join(syncPanelLines(m), "\n")); strings.Contains(text, "Syncing…") {
		t.Errorf("sync panel must not show syncing during build:\n%s", text)
	}

	next, _ = m.Update(key("q"))
	m = next.(Model)
	if !m.running {
		t.Error("q must be ignored while building")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !m.cancelRequested {
		t.Error("esc should request cancellation")
	}
}

func TestBuildEnterDoesNotStartFromMain(t *testing.T) {
	m := readyBuildModel()
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("enter outside a drawer should not start build")
	}
}

func TestBuildUsesDifferentModuleAndFlavor(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":mobile", "mobile", project.KindAndroidApp, project.Variant{Name: "freeDebug"}, project.Variant{Name: "paidDebug"}),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":mobile"}, m.remembered)

	next, _ = m.Update(key("b"))
	m = next.(Model)
	if !m.running {
		t.Fatal("build should start for named module")
	}
	if m.output[0] != "$ ./gradlew :mobile:assembleFreeDebug --console=plain" {
		t.Errorf("output = %q", m.output[0])
	}
}

func TestBuildEventsSuccessAndPerTargetState(t *testing.T) {
	m := readyBuildModel()
	next, _ := m.Update(key("b"))
	m = next.(Model)
	m.buildRun = &build.Run{}

	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: runner.Event{Kind: runner.KindLine, Line: "> Task :app:assembleDebug"}, ok: true})
	m = next.(Model)
	if got := m.output[len(m.output)-1]; got != "> Task :app:assembleDebug" {
		t.Errorf("output line = %q", got)
	}

	exited := runner.Event{
		Kind:   runner.KindExited,
		Result: runner.Result{Duration: 1500 * time.Millisecond},
	}
	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: exited, ok: true})
	m = next.(Model)
	if m.running {
		t.Error("build should stop running")
	}
	text := plain(strings.Join(buildPanelLines(m), "\n"))
	for _, want := range []string{"app · Debug", "Built · 1.5s"} {
		if !strings.Contains(text, want) {
			t.Errorf("build panel missing %q:\n%s", want, text)
		}
	}

	m.selection = project.Target{Module: ":app", Variant: "release"}
	text = plain(strings.Join(buildPanelLines(m), "\n"))
	if !strings.Contains(text, "Not built yet") || strings.Contains(text, "Built · 1.5s") {
		t.Errorf("other variant should not inherit build result:\n%s", text)
	}

	m.selection = project.Target{Module: ":app", Variant: "debug"}
	if text := plain(strings.Join(buildPanelLines(m), "\n")); !strings.Contains(text, "Built · 1.5s") {
		t.Errorf("original target should keep build result:\n%s", text)
	}
}

func TestBuildFailureUsesWhatWentWrong(t *testing.T) {
	m := readyBuildModel()
	next, _ := m.Update(key("b"))
	m = next.(Model)
	m.buildRun = &build.Run{}

	for _, line := range []string{
		"FAILURE: Build failed with an exception.",
		"* What went wrong:",
		"Execution failed for task ':app:compileDebugKotlin'.",
		"* Try:",
		"Run with --stacktrace",
	} {
		next, _ = m.Update(buildEventMsg{panel: panelBuild, event: runner.Event{Kind: runner.KindLine, Line: line}, ok: true})
		m = next.(Model)
	}
	exited := runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1, Duration: time.Second}}
	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: exited, ok: true})
	m = next.(Model)

	state := m.buildStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionFailure || state.summary != "Execution failed for task ':app:compileDebugKotlin'." {
		t.Fatalf("build state = %+v", state)
	}
	text := plain(strings.Join(buildPanelLines(m), "\n"))
	for _, want := range []string{"✗", "Execution failed", "See Output"} {
		if !strings.Contains(text, want) {
			t.Errorf("build panel missing %q:\n%s", want, text)
		}
	}
}

func TestBuildFailureWithoutReasonUsesExitCode(t *testing.T) {
	m := readyBuildModel()
	next, _ := m.Update(key("b"))
	m = next.(Model)
	m.buildRun = &build.Run{}

	exited := runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 3}}
	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: exited, ok: true})
	m = next.(Model)

	state := m.buildStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionFailure || state.summary != "Exit code 3" {
		t.Fatalf("build state = %+v", state)
	}
}

func TestBuildCanceledState(t *testing.T) {
	m := readyBuildModel()
	next, _ := m.Update(key("b"))
	m = next.(Model)
	m.buildRun = &build.Run{}

	exited := runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}}
	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: exited, ok: true})
	m = next.(Model)
	if m.running {
		t.Error("task should stop running")
	}
	state := m.buildStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionCanceled || state.summary != "Canceled" {
		t.Fatalf("build state = %+v", state)
	}
	if text := plain(strings.Join(buildPanelLines(m), "\n")); !strings.Contains(text, "■ Canceled") {
		t.Errorf("build panel should show cancellation:\n%s", text)
	}
}

func TestBuildDesktopStarts(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, m.remembered)

	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("desktop build should start")
	}
	text := plain(strings.Join(buildPanelLines(m), "\n"))
	if !strings.Contains(text, "desktop · Desktop") {
		t.Errorf("build panel should show desktop target:\n%s", text)
	}
}
