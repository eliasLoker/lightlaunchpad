package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

func firstRunModel(report android.Report) Model {
	m := New("/Users/dev/projects/app", "/Users/dev")
	m.phase = phaseDashboard
	next, _ := m.Update(envMsg{report: report})
	return next.(Model)
}

func reportWithCheck(report android.Report, id, label, hint string, ok bool) android.Report {
	for i := range report.Checks {
		if report.Checks[i].ID == id {
			report.Checks[i].OK = ok
			report.Checks[i].Label = label
			report.Checks[i].Hint = hint
			return report
		}
	}
	return report
}

func desktopReadyModel(report android.Report) Model {
	m := New("/Users/dev/projects/desktop", "/Users/dev")
	m.phase = phaseDashboard
	model := project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m.applyDiscoveredModel(model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, nil)
	next, _ := m.Update(envMsg{report: report})
	return next.(Model)
}

func TestFirstRunScreenShowsOnlySyncWithoutOutput(t *testing.T) {
	m := firstRunModel(readyReport())
	content := renderDashboard(m, 100, 24)
	assertScreenSize(t, content, 100, 24)
	text := plain(content)
	for _, want := range []string{"SYNC", "Initial sync needed", "press [S] or click SYNC", "analyze the project & find targets"} {
		if !strings.Contains(text, want) {
			t.Errorf("first-run screen missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"Output", "BUILD", "RUN", "REFRESH"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("first-run screen should not show %q:\n%s", unwanted, text)
		}
	}
	if kinds := m.actionKinds(); len(kinds) != 2 || kinds[0] != actionSync || kinds[1] != actionStopDaemon {
		t.Fatalf("first-run actions = %v, want Sync and Stop Gradle daemon", kinds)
	}
}

func TestFirstRunBlockedSyncNamesRequirementAndFix(t *testing.T) {
	for _, tt := range []struct {
		id    string
		label string
		hint  string
	}{
		{android.CheckGradlew, "gradlew", "Generate the Gradle wrapper"},
		{android.CheckJDK, "JDK", "Set JAVA_HOME or install a JDK"},
	} {
		report := reportWithCheck(readyReport(), tt.id, tt.label, tt.hint, false)
		m := firstRunModel(report)
		text := plain(renderDashboard(m, 100, 24))
		for _, want := range []string{"Sync blocked", tt.label, tt.hint, "Fix:"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s blocker readiness missing %q:\n%s", tt.id, want, text)
			}
		}
		next, cmd := m.Update(key("s"))
		m = next.(Model)
		if m.running || cmd != nil {
			t.Fatalf("%s: blocked sync must not start", tt.id)
		}
		if m.blocker == nil || !strings.Contains(m.blocker.reason, tt.hint) {
			t.Errorf("%s: blocker = %+v", tt.id, m.blocker)
		}
	}
}

func TestFirstRunSyncAndEnvironmentIgnoreAndroidTools(t *testing.T) {
	report := readyReport()
	report = reportWithCheck(report, android.CheckSDK, "SDK", "Set ANDROID_HOME", false)
	report = reportWithCheck(report, android.CheckAdb, "adb", "Install platform-tools", false)
	report = reportWithCheck(report, android.CheckEmulator, "emulator", "Install emulator", false)
	m := firstRunModel(report)

	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Initial sync needed", "press [S] or click SYNC", "analyze the project & find targets"} {
		if !strings.Contains(text, want) {
			t.Errorf("first-run readiness missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Sync blocked") {
		t.Errorf("first-run sync must not require Android tools:\n%s", text)
	}

	next, _ := m.Update(key("e"))
	m = next.(Model)
	envText := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Environment", "settings.gradle.kts", "gradlew", "JDK 17"} {
		if !strings.Contains(envText, want) {
			t.Errorf("first-run environment missing %q:\n%s", want, envText)
		}
	}
	for _, unwanted := range []string{"SDK", "adb", "emulator"} {
		if strings.Contains(envText, unwanted) {
			t.Errorf("first-run environment should not list %q:\n%s", unwanted, envText)
		}
	}

	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatalf("first-run sync should start without Android tools: running=%v cmd=%v", m.running, cmd)
	}
}

func TestDesktopTargetWithoutAndroidToolsRemainsReady(t *testing.T) {
	report := readyReport()
	report = reportWithCheck(report, android.CheckSDK, "SDK", "Set ANDROID_HOME", false)
	report = reportWithCheck(report, android.CheckAdb, "adb", "Install platform-tools", false)
	report = reportWithCheck(report, android.CheckEmulator, "emulator", "Install emulator", false)
	m := desktopReadyModel(report)

	for _, action := range []actionKind{actionSync, actionBuild, actionRun, actionRefresh} {
		if ok, b := m.actionAvailability(action); !ok {
			t.Errorf("%v should be available for desktop without Android tools: %+v", action, b)
		}
	}
	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"RUN ready"} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop readiness missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "blocked") {
		t.Errorf("desktop readiness should not be blocked:\n%s", text)
	}
}

func TestDesktopReadinessShowsMissingJdkBlocker(t *testing.T) {
	report := reportWithCheck(readyReport(), android.CheckJDK, "JDK", "Set JAVA_HOME or install a JDK", false)
	m := desktopReadyModel(report)

	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Sync blocked", "RUN blocked", "JDK", "Set JAVA_HOME", "Fix:"} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop readiness missing %q:\n%s", want, text)
		}
	}
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("desktop run should be blocked without JDK")
	}
	if m.blocker == nil || m.blocker.title != "Run blocked" || !strings.Contains(m.blocker.reason, "JDK") {
		t.Fatalf("desktop run blocker = %+v", m.blocker)
	}
}

func TestReadinessShowsEnvironmentBlockerWithoutKeyPress(t *testing.T) {
	report := reportWithCheck(readyReport(), android.CheckGradlew, "gradlew", "Generate the Gradle wrapper", false)
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)

	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"SYNC blocked", "Sync blocked", "gradlew", "Generate the Gradle wrapper", "Fix:"} {
		if !strings.Contains(text, want) {
			t.Errorf("readiness missing %q without key press:\n%s", want, text)
		}
	}
	next, _ = m.Update(key("b"))
	m = next.(Model)
	text = plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, "Build blocked") || !strings.Contains(text, "gradlew") {
		t.Errorf("pressed blocker should override readiness:\n%s", text)
	}
}

func TestEnvironmentRecheckClearsStaleBlocker(t *testing.T) {
	report := reportWithCheck(readyReport(), android.CheckJDK, "JDK", "Set JAVA_HOME or install a JDK", false)
	m := desktopReadyModel(report)
	next, _ := m.Update(key("b"))
	m = next.(Model)
	if m.blocker == nil {
		t.Fatal("blocked build should set a blocker")
	}
	next, _ = m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	if m.blocker != nil {
		t.Fatalf("environment recheck should clear a resolved blocker: %+v", m.blocker)
	}
	text := plain(renderDashboard(m, 100, 24))
	if strings.Contains(text, "blocked") {
		t.Errorf("readiness should clear after environment recheck:\n%s", text)
	}
}

func TestSyncFailureAfterDiscoveryShowsAllActions(t *testing.T) {
	m := firstRunModel(readyReport())
	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventModel, Model: sampleModel()}, ok: true})
	m = next.(Model)
	failed := sync.Result{
		ExitCode:    1,
		Reason:      "Dependencies failed",
		FailedPhase: sync.PhaseResolveDependencies,
		Target:      project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "Debug"},
		Model:       sampleModel(),
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &failed}, ok: true})
	m = next.(Model)

	if kinds := m.actionKinds(); len(kinds) != 7 || kinds[len(kinds)-1] != actionStopDaemon {
		t.Fatalf("actions after failed discovery = %v, want Sync, Build, Run, Refresh, ADB tools, Android CLI and Stop Gradle daemon", kinds)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"SYNC", "BUILD", "RUN", "REFRESH", "SYNC failed", "Dependencies failed"} {
		if !strings.Contains(text, want) {
			t.Errorf("failed discovery screen missing %q:\n%s", want, text)
		}
	}
}

func TestNoLaunchableTargetsShownExplicitly(t *testing.T) {
	m := New("/Users/dev/projects/lib", "/Users/dev")
	m.phase = phaseDashboard
	m.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
	}))
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	if kinds := m.actionKinds(); len(kinds) != 4 || kinds[0] != actionSync || kinds[1] != actionADBTools || kinds[2] != actionCLITools || kinds[3] != actionStopDaemon {
		t.Fatalf("no-launchable-target actions = %v, want Sync, ADB tools, Android CLI and Stop Gradle daemon", kinds)
	}
	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"No launchable targets discovered", "Fix:", "Compose Multiplatform", "Sync again"} {
		if !strings.Contains(text, want) {
			t.Errorf("no-launchable-target state missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"No launchable target selected", "Output", "BUILD", "RUN", "REFRESH"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("no-launchable-target state should not show %q:\n%s", unwanted, text)
		}
	}
}
