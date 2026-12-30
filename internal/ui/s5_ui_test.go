package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
)

func TestTargetDrawerShowsModuleInfoAndSyncStatus(t *testing.T) {
	model := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp,
			project.Variant{Name: "debug"}, project.Variant{Name: "release"}),
		project.NewModule(":feature:pay", "payments", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	m.targetStates[keyForSelection(project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"})] = &targetState{
		status:  actionSuccess,
		summary: "Synced · 1s",
	}
	m.refreshStates[keyForSelection(project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"})] = &refreshState{
		status:  actionSuccess,
		summary: "Dependencies refreshed · 1s",
	}
	m.targetStates[keyForSelection(project.Target{Module: ":feature:pay", Platform: project.PlatformAndroid, Variant: "debug"})] = &targetState{
		status:  actionFailure,
		summary: "boom",
	}
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)

	text := plain(renderDashboard(m, 140, 40))
	for _, want := range []string{
		":app (Android app) · Debug · Synced",
		":app (Android app) · Release · Refreshed",
		":feature:pay payments (Android app) · Debug · Failed",
		":lib (Android library) · not launchable",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("target drawer missing %q:\n%s", want, text)
		}
	}
}

func TestTargetDrawerSelectionRefreshesReadinessPerTarget(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	debugTarget := project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"}
	m.targetStates[keyForSelection(debugTarget)] = &targetState{
		status:  actionSuccess,
		summary: "Synced · 2s",
	}
	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "● SYNC synced") {
		t.Fatalf("debug readiness = %q", summary)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.blocker != nil {
		t.Fatalf("selection should close drawer and clear blocker: drawer=%v blocker=%+v", m.drawer, m.blocker)
	}
	if m.selection != (project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"}) {
		t.Fatalf("selection = %+v", m.selection)
	}
	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "! SYNC needed") {
		t.Errorf("release readiness kept debug state: %q", summary)
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "! SYNC needed") {
		t.Errorf("main screen did not refresh readiness:\n%s", text)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.selection != debugTarget {
		t.Fatalf("selection after returning = %+v", m.selection)
	}
	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "● SYNC synced") {
		t.Errorf("debug readiness not restored: %q", summary)
	}
}

func TestTargetDrawerDesktopOnlyAndRememberedDesktop(t *testing.T) {
	desktop := project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(desktop)
	if m.selection != (project.Target{Module: ":desktop", Platform: project.PlatformDesktop}) {
		t.Fatalf("single desktop target not auto-selected: %+v", m.selection)
	}
	next, _ := m.Update(envMsg{report: desktopOnlyReport()})
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("target drawer should open")
	}
	text := plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, ":desktop (Desktop app) · Desktop · Sync needed") {
		t.Errorf("desktop target row missing:\n%s", text)
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.selection.Platform != project.PlatformDesktop {
		t.Fatalf("selection = %+v drawer = %v", m.selection, m.drawer)
	}

	mixed := dashboardModel()
	mixed.applyDiscoveredModel(mixedModel())
	mixed.selection = project.Target{Module: ":composeApp", Platform: project.PlatformDesktop}
	mixed.remembered = map[string]project.Target{}
	mixed.applyDiscoveredModel(mixedModel())
	if mixed.selection.Platform != project.PlatformDesktop {
		t.Fatalf("desktop selection lost after discovery: %+v", mixed.selection)
	}
	if got := mixed.remembered[":composeApp"]; got.Platform != project.PlatformDesktop {
		t.Errorf("desktop target not remembered after discovery: %+v", got)
	}
}

func TestTargetDrawerRecoversAfterVariantVanishes(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"}
	m.remembered[":app"] = m.selection

	shrunk := project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":wear", "wear", project.KindAndroidApp, project.Variant{Name: "qa"}),
	})
	m.applyDiscoveredModel(shrunk)
	if m.selection != (project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"}) {
		t.Fatalf("vanished variant selection = %+v", m.selection)
	}
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget || m.targetCursor != 0 {
		t.Fatalf("drawer should focus surviving selection: drawer=%v cursor=%d", m.drawer, m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.selection.Variant != "debug" {
		t.Fatalf("selection changed to vanished target: %+v", m.selection)
	}
}
