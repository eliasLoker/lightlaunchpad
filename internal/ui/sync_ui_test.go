package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

func sampleModel() project.Model {
	return project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}, project.Variant{Name: "release"}),
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
		project.NewModule(":wear", "wear", project.KindAndroidApp, project.Variant{Name: "debug"}, project.Variant{Name: "qa"}),
	})
}

func specialKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

func TestSingleFrameShowsTargetAndEnvironment(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{":app · Debug", "SYNC", "BUILD", "RUN", "REFRESH", "! SYNC needed"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{
		"Environment · Android", "settings.gradle.kts", "gradlew", "JDK 17", "JAVA_HOME", "SDK", "adb", "emulator",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("environment drawer missing %q:\n%s", want, text)
		}
	}
}

func TestTargetDrawerChangesTargetAndRemembersSelection(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("t should open the target drawer")
	}
	if m.targetCursor != 0 {
		t.Fatalf("cursor = %d, want current target", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.selection != (project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"}) {
		t.Fatalf("selection after target drawer = %+v, drawer=%v", m.selection, m.drawer)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.targetCursor != 1 {
		t.Fatalf("cursor should follow current selection, got %d", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerTarget || m.selection.Variant != "release" {
		t.Fatalf("non-launchable module must not be selected: selection=%+v drawer=%v", m.selection, m.drawer)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection != (project.Target{Module: ":wear", Platform: project.PlatformAndroid, Variant: "qa"}) {
		t.Fatalf("selection after target drawer = %+v", m.selection)
	}
	if m.remembered[":wear"].Variant != "qa" || m.remembered[":app"].Variant != "release" {
		t.Fatalf("remembered targets = %+v", m.remembered)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection != (project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"}) {
		t.Fatalf("selection after home = %+v", m.selection)
	}
	if m.remembered[":wear"].Variant != "qa" || m.remembered[":app"].Variant != "debug" {
		t.Fatalf("remembered targets = %+v", m.remembered)
	}
}

func TestPerTargetSyncStatesAndSyncNeeded(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:  sync.EventPhase,
		Phase: sync.PhaseUpdate{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseDone, Count: 3},
	}, ok: true})
	m = next.(Model)
	done := sync.Result{
		Succeeded: true,
		Duration:  2 * time.Second,
		Target:    project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"},
		Phases: []sync.PhaseResult{
			{Phase: sync.PhaseConfigure, Status: sync.PhaseDone},
			{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseDone, Count: 3},
			{Phase: sync.PhaseDiscoverVariants, Status: sync.PhaseDone, Count: 3},
			{Phase: sync.PhaseResolveDependencies, Status: sync.PhaseDone},
		},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✓ synced", "● SYNC synced 2s"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}

	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"}
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "! SYNC needed") {
		t.Errorf("unsynced variant should show Sync needed:\n%s", text)
	}
	if strings.Contains(text, "● SYNC synced 2s") {
		t.Errorf("unsynced variant should not inherit status:\n%s", text)
	}

	m.selection = project.Target{Module: ":wear", Platform: project.PlatformAndroid, Variant: "debug"}
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "! SYNC needed") {
		t.Errorf("unsynced module should show Sync needed:\n%s", text)
	}

	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"}
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "● SYNC synced 2s") {
		t.Errorf("synced target should keep status:\n%s", text)
	}
}

func TestSyncingTargetKeepsOtherTargetSyncState(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	appKey := keyForSelection(project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"})
	m.targetStates[appKey] = &targetState{status: actionSuccess, summary: "Synced · 1s", action: actionSync}
	m.selection = project.Target{Module: ":wear", Platform: project.PlatformAndroid, Variant: "debug"}
	m.remembered[":wear"] = m.selection

	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	modulesOnly := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp),
		project.NewModule(":wear", "wear", project.KindAndroidApp),
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
	})
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventModel, Model: modulesOnly}, ok: true})
	m = next.(Model)
	if m.selection.Module != ":wear" {
		t.Fatalf("running sync must keep selection during partial discovery: %+v", m.selection)
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventModel, Model: sampleModel()}, ok: true})
	m = next.(Model)
	target := project.Target{Module: ":wear", Platform: project.PlatformAndroid, Variant: "debug"}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventTarget, Target: target}, ok: true})
	m = next.(Model)
	done := sync.Result{Succeeded: true, Duration: time.Second, Target: target}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)

	if st := m.targetStates[appKey]; st == nil || st.status != actionSuccess {
		t.Fatalf("other target sync state lost: %+v", st)
	}
	if st := m.targetStates[keyForSelection(target)]; st == nil || st.status != actionSuccess {
		t.Fatalf("synced target state missing: %+v", st)
	}
}

func TestFlavoredVariantsSelectionAndPerTargetStatus(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp,
			project.Variant{Name: "freeDebug"},
			project.Variant{Name: "freeRelease"},
			project.Variant{Name: "paidDebug"},
			project.Variant{Name: "paidRelease"},
		),
		project.NewModule(":wear", "wear", project.KindAndroidApp,
			project.Variant{Name: "qaDebug"},
			project.Variant{Name: "qaRelease"},
		),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	if m.selection.Module != ":app" || m.selection.Variant != "freeDebug" {
		t.Fatalf("default flavored selection = %+v", m.selection)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{":app · FreeDebug", "! SYNC needed"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}

	m.targetStates[keyForSelection(m.selection)] = &targetState{
		status:  actionSuccess,
		summary: "Synced · 1s",
		phases:  initialPhaseResults(),
	}
	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "paidDebug"}
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "! SYNC needed") || strings.Contains(text, "● SYNC synced") {
		t.Errorf("paidDebug should need sync:\n%s", text)
	}
	if got, ok := m.selectedTargetDisplay(); !ok || !strings.Contains(got, "PaidDebug") {
		t.Errorf("target display should show flavored variant: %q", got)
	}

	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "freeDebug"}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "● SYNC synced 1s") {
		t.Errorf("freeDebug should keep status:\n%s", text)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	drawer := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"FreeDebug", "FreeRelease", "PaidDebug", "PaidRelease", "QaDebug", "app (Android app)", "▼ 1"} {
		if !strings.Contains(drawer, want) {
			t.Errorf("target drawer missing flavored variant %q:\n%s", want, drawer)
		}
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	drawer = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"QaRelease", "wear (Android app)", "▲ 1"} {
		if !strings.Contains(drawer, want) {
			t.Errorf("scrolled target drawer missing %q:\n%s", want, drawer)
		}
	}
}

func TestSyncEventsStreamPhasesAndModel(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}

	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:  sync.EventPhase,
		Phase: sync.PhaseUpdate{Phase: sync.PhaseConfigure, Status: sync.PhaseDone},
	}, ok: true})
	m = next.(Model)
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:  sync.EventModel,
		Model: sampleModel(),
	}, ok: true})
	m = next.(Model)
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:   sync.EventTarget,
		Target: project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"},
	}, ok: true})
	m = next.(Model)
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:  sync.EventPhase,
		Phase: sync.PhaseUpdate{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseRunning},
	}, ok: true})
	m = next.(Model)

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{":app · Debug", "SYNC", "Discover modules", "running…"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q while syncing:\n%s", want, text)
		}
	}
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionRunning {
		t.Fatalf("running state moved incorrectly: %+v, active=%+v", state, m.activeKey)
	}
}

func TestDesktopModuleIsSupportedTarget(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, m.remembered)
	if m.selection.Module != ":desktop" || m.selection.Platform != project.PlatformDesktop || m.selection.Variant != "" {
		t.Fatalf("desktop selection = %+v", m.selection)
	}

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{":desktop · Desktop", "Desktop", "! SYNC needed", "! BUILD not built", "● RUN ready"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q for desktop module:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "desktop (Desktop app) · Desktop") {
		t.Errorf("target drawer should list desktop module:\n%s", text)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("desktop sync should start")
	}
}

func TestEnvironmentDrawerToggleAndRefresh(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatal("e should open the environment drawer")
	}
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("R should schedule environment checks")
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("esc should close the environment drawer")
	}
	next, _ = m.Update(key("e"))
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("e should close the environment drawer")
	}
}
