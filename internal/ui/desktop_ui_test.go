package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/runner"
)

func mixedModel() project.Model {
	return project.NewModel([]project.Module{
		project.NewModule(":composeApp", "composeApp", project.KindComposeMultiplatform,
			project.Variant{Name: "debug"}, project.Variant{Name: "release"}),
	})
}

func desktopOnlyReport() android.Report {
	report := readyReport()
	report.Checks = []android.Check{
		{ID: android.CheckProject, Label: "settings.gradle.kts", OK: true},
		{ID: android.CheckGradlew, Label: "gradlew", OK: true},
		{ID: android.CheckJDK, Label: "JDK", OK: true},
		{ID: android.CheckSDK, Label: "SDK", OK: false, Hint: "Set ANDROID_HOME"},
		{ID: android.CheckAdb, Label: "adb", OK: false, Hint: "Install platform-tools"},
		{ID: android.CheckEmulator, Label: "emulator", OK: false, Hint: "Install emulator"},
	}
	return report
}

func TestMixedModuleOffersDesktopAndAndroidTargets(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(mixedModel())
	if m.selection != (project.Target{Module: ":composeApp", Platform: project.PlatformAndroid, Variant: "debug"}) {
		t.Fatalf("default selection = %+v", m.selection)
	}
	next, _ := m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("target drawer should open")
	}
	labels := make([]string, 0, len(m.targetDrawerEntries()))
	for _, entry := range m.targetDrawerEntries() {
		labels = append(labels, entry.label())
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Desktop", "Debug", "Release"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("target drawer missing %q: %q", want, joined)
		}
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection != (project.Target{Module: ":composeApp", Platform: project.PlatformDesktop}) {
		t.Fatalf("desktop selection = %+v", m.selection)
	}
	if got := m.remembered[":composeApp"]; got.Platform != project.PlatformDesktop {
		t.Errorf("remembered target = %+v", got)
	}
}

func TestPerTargetStateStaysSeparateAcrossPlatforms(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(mixedModel())
	androidKey := targetKey{Module: ":composeApp", Platform: project.PlatformAndroid, Variant: "debug"}
	m.targetStates[androidKey] = &targetState{status: actionSuccess, summary: "Synced · 1s", phases: initialPhaseResults()}
	m.buildStates[androidKey] = &buildState{status: actionSuccess, summary: "Built · 1s"}

	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	if text := plain(strings.Join(syncPanelLines(m), "\n")); !strings.Contains(text, "Synced · 1s") {
		t.Fatalf("android sync state missing:\n%s", text)
	}

	m.selection = project.Target{Module: ":composeApp", Platform: project.PlatformDesktop}
	if text := plain(strings.Join(syncPanelLines(m), "\n")); !strings.Contains(text, "Sync needed") {
		t.Errorf("desktop sync state mixed with android:\n%s", text)
	}
	if text := plain(strings.Join(buildPanelLines(m), "\n")); !strings.Contains(text, "Not built yet") {
		t.Errorf("desktop build state mixed with android:\n%s", text)
	}
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Not running") {
		t.Errorf("desktop run panel = %s", text)
	}
}

func TestDesktopBuildAndRunDoNotRequireSDKOrAdb(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: desktopOnlyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, m.remembered)

	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatalf("desktop build should start without SDK: %+v", m.buildStates)
	}
	m.buildRun = &build.Run{}
	next, _ = m.Update(buildEventMsg{panel: panelBuild, event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0, Duration: time.Second}}, ok: true})
	m = next.(Model)
	if m.running {
		t.Fatal("build should finish")
	}

	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatalf("desktop run should start without SDK or adb: %+v", m.desktopStates)
	}
}

func TestDesktopRunStartEventExitAndStop(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: desktopOnlyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, m.remembered)
	targetKeyVal := keyForSelection(m.selection)

	next, _ = m.Update(key("r"))
	m = next.(Model)
	if !m.running {
		t.Fatal("desktop run should start")
	}
	desktop := &run.Desktop{}
	next, _ = m.Update(desktopStartMsg{key: targetKeyVal, run: desktop})
	m = next.(Model)
	next, _ = m.Update(desktopEventMsg{key: targetKeyVal, run: desktop, event: run.Event{Kind: run.EventStarted}, ok: true})
	m = next.(Model)
	if m.running || !m.desktopRunning() {
		t.Fatalf("desktop app should run in the background: running=%v", m.running)
	}
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Running") {
		t.Errorf("panel should show running app:\n%s", text)
	}

	next, _ = m.Update(desktopEventMsg{key: targetKeyVal, run: desktop, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Duration: 1500 * time.Millisecond},
	}, ok: true})
	m = next.(Model)
	if m.desktopRunning() {
		t.Fatal("desktop app should stop after exit")
	}
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Exited · 1.5s") {
		t.Errorf("panel should show exit result:\n%s", text)
	}

	next, _ = m.Update(key("r"))
	m = next.(Model)
	desktop = &run.Desktop{}
	next, _ = m.Update(desktopStartMsg{key: targetKeyVal, run: desktop})
	m = next.(Model)
	next, _ = m.Update(desktopEventMsg{key: targetKeyVal, run: desktop, event: run.Event{Kind: run.EventStarted}, ok: true})
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	next, _ = m.Update(desktopEventMsg{key: targetKeyVal, run: desktop, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Canceled: true},
	}, ok: true})
	m = next.(Model)
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Stopped") {
		t.Errorf("panel should show stop result:\n%s", text)
	}
}

func TestEnvironmentPreconditionsFollowSelectedTarget(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(mixedModel())
	next, _ := m.Update(envMsg{report: desktopOnlyReport()})
	m = next.(Model)
	androidText := plainStyled(m.environmentRows(120))
	for _, want := range []string{"SDK", "adb", "emulator"} {
		if !strings.Contains(androidText, want) {
			t.Errorf("android environment missing %q:\n%s", want, androidText)
		}
	}
	m.selection = project.Target{Module: ":composeApp", Platform: project.PlatformDesktop}
	desktopText := plainStyled(m.environmentRows(120))
	if strings.Contains(desktopText, "SDK") || strings.Contains(desktopText, "adb") || strings.Contains(desktopText, "emulator") {
		t.Errorf("desktop environment should not require Android tools:\n%s", desktopText)
	}
}
