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

func TestContextBarAndSetupShowDiscoveredProject(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"app (Android)", "Debug", "Setup ✓"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard context missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{
		"Environment", "Modules", ":app", "Android app", "Debug, Release",
		":lib", "Android library", ":wear", "Sync needed",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("setup view missing %q:\n%s", want, text)
		}
	}
}

func TestContextPickerChangesTargetAndRemembersVariants(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.focus = areaContext
	m.contextColumn = contextColumnModule

	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.pickerOpen {
		t.Fatal("enter should open module picker")
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":wear" || m.pickerOpen {
		t.Fatalf("selection after module picker = %+v, pickerOpen=%v", m.selection, m.pickerOpen)
	}

	next, _ = m.Update(specialKey(tea.KeyRight))
	m = next.(Model)
	if m.contextColumn != contextColumnVariant {
		t.Fatalf("context column = %d, want variant", m.contextColumn)
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":wear" || m.selection.Variant != "qa" {
		t.Fatalf("selection after variant picker = %+v", m.selection)
	}

	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":app" || m.selection.Variant != "debug" {
		t.Fatalf("switching back to app = %+v", m.selection)
	}

	next, _ = m.Update(specialKey(tea.KeyRight))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":app" || m.selection.Variant != "release" {
		t.Fatalf("app variant selection = %+v", m.selection)
	}

	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":wear" || m.selection.Variant != "qa" {
		t.Fatalf("wear variant should be remembered, selection = %+v", m.selection)
	}

	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection.Module != ":app" || m.selection.Variant != "release" {
		t.Fatalf("app variant should be remembered, selection = %+v", m.selection)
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
		Target:    project.Selection{Module: ":app", Variant: "debug"},
		Phases: []sync.PhaseResult{
			{Phase: sync.PhaseConfigure, Status: sync.PhaseDone},
			{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseDone, Count: 3},
			{Phase: sync.PhaseDiscoverVariants, Status: sync.PhaseDone, Count: 3},
			{Phase: sync.PhaseResolveDependencies, Status: sync.PhaseDone},
		},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)

	text := plain(strings.Join(syncPanelLines(m), "\n"))
	for _, want := range []string{"✓", "Discover modules (3)", "Synced · 2s"} {
		if !strings.Contains(text, want) {
			t.Errorf("sync panel missing %q:\n%s", want, text)
		}
	}

	m.selection = project.Selection{Module: ":app", Variant: "release"}
	text = plain(strings.Join(syncPanelLines(m), "\n"))
	if !strings.Contains(text, "Sync needed") {
		t.Errorf("unsynced variant should show Sync needed:\n%s", text)
	}
	if strings.Contains(text, "Synced · 2s") {
		t.Errorf("unsynced variant should not inherit status:\n%s", text)
	}

	m.selection = project.Selection{Module: ":wear", Variant: "debug"}
	text = plain(strings.Join(syncPanelLines(m), "\n"))
	if !strings.Contains(text, "Sync needed") {
		t.Errorf("unsynced module should show Sync needed:\n%s", text)
	}

	m.selection = project.Selection{Module: ":app", Variant: "debug"}
	text = plain(strings.Join(syncPanelLines(m), "\n"))
	if !strings.Contains(text, "Synced · 2s") {
		t.Errorf("synced target should keep status:\n%s", text)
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
	for _, want := range []string{"app (Android)", "FreeDebug", "Sync needed"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}

	m.targetStates[keyForSelection(m.selection)] = &targetState{
		status:  actionSuccess,
		summary: "Synced · 1s",
		phases:  initialPhaseResults(),
	}
	m.selection = project.Selection{Module: ":app", Variant: "paidDebug"}
	text = plain(strings.Join(syncPanelLines(m), "\n"))
	if !strings.Contains(text, "Sync needed") || strings.Contains(text, "Synced") {
		t.Errorf("paidDebug should need sync:\n%s", text)
	}
	if got := plain(m.contextLine(120)); !strings.Contains(got, "PaidDebug") {
		t.Errorf("context line should show flavored variant: %q", got)
	}

	m.selection = project.Selection{Module: ":app", Variant: "freeDebug"}
	if text := plain(strings.Join(syncPanelLines(m), "\n")); !strings.Contains(text, "Synced · 1s") {
		t.Errorf("freeDebug should keep status:\n%s", text)
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	setup := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"FreeDebug", "FreeRelease", "PaidDebug", "PaidRelease", "QaDebug", "QaRelease"} {
		if !strings.Contains(setup, want) {
			t.Errorf("setup missing flavored variant %q:\n%s", want, setup)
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
		Target: project.Selection{Module: ":app", Variant: "debug"},
	}, ok: true})
	m = next.(Model)
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{
		Kind:  sync.EventPhase,
		Phase: sync.PhaseUpdate{Phase: sync.PhaseDiscoverModules, Status: sync.PhaseRunning},
	}, ok: true})
	m = next.(Model)

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"Sync · app:Debug", "app (Android)", "Discover modules", "Syncing…"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q while syncing:\n%s", want, text)
		}
	}
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil || state.status != actionRunning {
		t.Fatalf("running state moved incorrectly: %+v, active=%+v", state, m.activeKey)
	}
}

func TestDesktopModuleShowsUnsupported(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.selection = project.ReconcileSelection(model, project.Selection{Module: ":desktop"}, m.remembered)
	if m.selection.Module != ":desktop" || m.selection.Variant != "" {
		t.Fatalf("desktop selection = %+v", m.selection)
	}

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"desktop (Desktop)", "—", "Desktop modules not supported yet"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q for desktop module:\n%s", want, text)
		}
	}
	buildLines, _ := buildPanelLines(m)
	if !strings.Contains(plain(strings.Join(buildLines, "\n")), "Desktop modules not supported yet") {
		t.Error("build panel should explain desktop is unsupported")
	}
	runLines, _ := runPanelLines(m)
	if !strings.Contains(plain(strings.Join(runLines, "\n")), "Desktop modules not supported yet") {
		t.Error("run panel should explain desktop is unsupported")
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "desktop") || !strings.Contains(text, "Desktop app") {
		t.Errorf("setup should list desktop module:\n%s", text)
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("desktop sync must not start")
	}
}

func TestSetupToggleAndRefresh(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	next, _ = m.Update(key("e"))
	m = next.(Model)
	if !m.setupOpen {
		t.Fatal("e should open setup")
	}
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("R should schedule environment checks")
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.setupOpen {
		t.Fatal("esc should close setup")
	}
	next, _ = m.Update(key("e"))
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.setupOpen {
		t.Fatal("e should close setup")
	}
}
