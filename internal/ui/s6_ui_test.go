package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/runner"
)

func TestDeviceDrawerShowsEveryStateAndRefreshes(t *testing.T) {
	m := androidWithDevices([]run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "R58M12345", State: "device"},
		{Serial: "UNAUTH", State: "unauthorized"},
		{Serial: "OFFLINE", State: "offline"},
		{Serial: "BOOTING", State: "booting"},
	}, []run.AVD{{Name: "Pixel_8_API_34"}, {Name: "Medium_Phone"}})
	m.avdNames = map[string]string{"emulator-5554": "Pixel_8_API_34"}
	m.rebuildRunItems()

	gen := m.runRefreshGen
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice || cmd == nil || m.runRefreshGen != gen+1 {
		t.Fatalf("R should open the drawer and refresh: drawer=%v cmd=%v gen=%d", m.drawer, cmd, m.runRefreshGen)
	}

	text := plain(renderDashboard(m, 120, 28))
	for _, want := range []string{
		"Devices",
		"Pixel_8_API_34 (emulator)",
		"R58M12345 (ready)",
		"UNAUTH (unauthorized) · accept the debugging prompt",
		"OFFLINE (offline)",
		"BOOTING (booting)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("device drawer missing %q:\n%s", want, text)
		}
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 28))
	for _, want := range []string{"Medium_Phone (AVD) · stopped · [Enter] starts it"} {
		if !strings.Contains(text, want) {
			t.Errorf("scrolled device drawer missing %q:\n%s", want, text)
		}
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 28))
	if strings.Contains(text, "Pixel_8_API_34 (AVD)") {
		t.Errorf("running AVD should not be listed as stopped:\n%s", text)
	}
	if strings.Contains(text, "· selected") {
		t.Errorf("no device should be marked selected before one is chosen:\n%s", text)
	}

	m.deviceCursor = 1
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if cmd != nil || m.running || m.drawer != drawerNone || !m.runSelManual || m.runSelTarget().serial != "R58M12345" {
		t.Fatalf("selecting a ready device failed: drawer=%v running=%v sel=%+v", m.drawer, m.running, m.runSelTarget())
	}

	next, _ = m.Update(runRefreshMsg{
		gen:       m.runRefreshGen,
		devices:   []run.Device{{Serial: "R58M12345", State: "device"}},
		devicesOK: true,
		avds:      []run.AVD{{Name: "Medium_Phone"}},
		avdsOK:    true,
	})
	m = next.(Model)
	if m.runSelTarget().serial != "R58M12345" {
		t.Fatalf("manual selection should survive refresh: %+v", m.runSelTarget())
	}
}

func TestDeviceDrawerEmptyAndNotice(t *testing.T) {
	m := androidWithDevices(nil, nil)
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.running || cmd == nil {
		t.Fatalf("Run without devices should open the drawer: drawer=%v running=%v cmd=%v", m.drawer, m.running, cmd)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{
		"Devices",
		"No devices or AVDs",
		"Connect a device or start an emulator",
		"No ready device",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("empty device drawer missing %q:\n%s", want, text)
		}
	}
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil || m.drawer != drawerDevice {
		t.Fatal("confirming an empty device drawer must not start a run")
	}
}

func TestRunReadinessMatchesImmediateRunForSoleReadyDevice(t *testing.T) {
	m := androidWithDevices(
		[]run.Device{{Serial: "AAA", State: "device"}},
		[]run.AVD{{Name: "Pixel"}},
	)
	avdIndex := -1
	for i, item := range m.runTargets {
		if item.kind == runItemAVD {
			avdIndex = i
			break
		}
	}
	if avdIndex == -1 {
		t.Fatal("expected a stopped AVD in the run targets")
	}
	m.runSelManual = true
	m.runSel = avdIndex
	m.syncRunSelKey()

	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "● RUN AAA") {
		t.Fatalf("readiness should show the sole ready device: %q", summary)
	}
	if status, _ := m.runTileStatus(); !strings.Contains(status, "AAA") {
		t.Fatalf("run tile should show the sole ready device: %q", status)
	}

	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil || m.drawer != drawerNone || m.activeAction() != actionRun {
		t.Fatalf("sole ready device should launch immediately: running=%v drawer=%v", m.running, m.drawer)
	}
}

func TestRunReadinessReflectsManualDeviceSelection(t *testing.T) {
	m := androidWithDevices([]run.Device{
		{Serial: "AAA", State: "device"},
		{Serial: "BBB", State: "device"},
	}, nil)

	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "! RUN choose device") {
		t.Fatalf("multiple devices without a manual selection should ask to choose: %q", summary)
	}
	if status, _ := m.runTileStatus(); !strings.Contains(status, "choose device") {
		t.Fatalf("run tile should ask to choose a device: %q", status)
	}

	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.running || cmd == nil {
		t.Fatalf("Run with several devices should open the drawer: drawer=%v running=%v", m.drawer, m.running)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil || m.drawer != drawerNone || m.runSelTarget().serial != "BBB" {
		t.Fatalf("manual selection failed: sel=%+v drawer=%v", m.runSelTarget(), m.drawer)
	}
	if summary, _ := m.readinessSummary(); !strings.Contains(summary, "● RUN BBB") {
		t.Fatalf("readiness should show the manual selection: %q", summary)
	}
	if status, _ := m.runTileStatus(); !strings.Contains(status, "BBB") {
		t.Fatalf("run tile should show the manual selection: %q", status)
	}

	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil || m.activeAction() != actionRun {
		t.Fatal("Run should launch the manually selected device")
	}
}

func startDesktopForTest(t *testing.T, m Model) (Model, *run.Desktop) {
	t.Helper()
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil || m.taskPanel != panelRun {
		t.Fatal("desktop run should start")
	}
	keyVal := keyForSelection(m.selection)
	desktop := &run.Desktop{}
	next, _ = m.Update(desktopStartMsg{key: keyVal, run: desktop})
	m = next.(Model)
	next, _ = m.Update(desktopEventMsg{key: keyVal, run: desktop, event: run.Event{Kind: run.EventStarted}, ok: true})
	return next.(Model), desktop
}

func TestDesktopRunningShowsStopAppWithoutAndroidControls(t *testing.T) {
	m := desktopModelWithEnv()
	m, desktop := startDesktopForTest(t, m)
	if m.running || !m.desktopRunning() {
		t.Fatalf("desktop app should run in the background: running=%v", m.running)
	}

	kinds := m.actionKinds()
	wantKinds := []actionKind{actionSync, actionBuild, actionStop, actionRefresh, actionStopDaemon}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("action kinds = %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("action kinds = %v, want %v", kinds, wantKinds)
		}
	}
	for _, spec := range m.actionSpecs() {
		switch spec.action {
		case actionSync, actionBuild, actionStop:
			if spec.disabled {
				t.Errorf("%v should be available while the app runs: %+v", spec.action, spec)
			}
		}
		if spec.action == actionStop {
			if spec.key != "esc" || spec.label != "Stop app" {
				t.Errorf("stop action = %+v", spec)
			}
		}
	}

	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"STOP APP", "[ESC]", "● RUN running", "close app"} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop running screen missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"R device", "Devices", "device", "Pixel"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("desktop running screen should not show %q:\n%s", unwanted, text)
		}
	}

	compact := plain(renderDashboard(m, 60, 16))
	assertScreenSize(t, renderDashboard(m, 60, 16), 60, 16)
	for _, want := range []string{"STOP APP", "[ESC]"} {
		if !strings.Contains(compact, want) {
			t.Errorf("compact desktop running screen missing %q:\n%s", want, compact)
		}
	}

	narrowTiles := plain(renderDashboard(m, 76, 24))
	assertScreenSize(t, renderDashboard(m, 76, 24), 76, 24)
	for _, want := range []string{"STOP APP", "[ESC]"} {
		if !strings.Contains(narrowTiles, want) {
			t.Errorf("narrow tile desktop running screen missing %q:\n%s", want, narrowTiles)
		}
	}

	next, cmd := m.Update(key("b"))
	m = next.(Model)
	if !m.running || cmd == nil || m.taskPanel != panelBuild || m.desktopRun != desktop {
		t.Fatalf("Build should stay available while the desktop app runs: running=%v panel=%v", m.running, m.taskPanel)
	}
	m.buildRun = &build.Run{}
	next, _ = m.Update(buildEventMsg{
		panel: panelBuild,
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0, Duration: time.Second}},
		ok:    true,
	})
	m = next.(Model)
	if m.running || !m.desktopRunning() {
		t.Fatalf("build should finish and leave the app running: running=%v app=%v", m.running, m.desktopRun != nil)
	}

	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if cmd != nil || m.running || m.desktopRun != desktop || m.blocker == nil || !strings.Contains(m.blocker.reason, "Desktop app is already running") {
		t.Fatalf("Run must not start a second session: running=%v blocker=%+v", m.running, m.blocker)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	keyVal := keyForSelection(m.selection)
	if state := m.desktopStates[keyVal]; state == nil || state.stage != "Stopping" {
		t.Fatalf("esc should stop the running desktop app: %+v", state)
	}
	next, _ = m.Update(desktopEventMsg{
		key:   keyVal,
		run:   desktop,
		event: run.Event{Kind: run.EventFinished, Result: &run.Result{Canceled: true}},
		ok:    true,
	})
	m = next.(Model)
	if m.desktopRunning() {
		t.Fatal("desktop app should stop after cancellation")
	}
	if kinds := m.actionKinds(); kinds[2] != actionRun {
		t.Fatalf("Run slot should return after stop: %v", kinds)
	}
	text = plain(renderDashboard(m, 120, 40))
	if strings.Contains(text, "STOP APP") {
		t.Errorf("stopped app should not keep the Stop app slot:\n%s", text)
	}
	if strings.Contains(strings.ToLower(text), "device") {
		t.Errorf("desktop screen should not show Android controls:\n%s", text)
	}
}

func TestDesktopExitAndFailureRenderWithoutAndroidControls(t *testing.T) {
	m := desktopModelWithEnv()
	m, desktop := startDesktopForTest(t, m)
	keyVal := keyForSelection(m.selection)
	next, _ := m.Update(desktopEventMsg{
		key:   keyVal,
		run:   desktop,
		event: run.Event{Kind: run.EventFinished, Result: &run.Result{Duration: 1500 * time.Millisecond}},
		ok:    true,
	})
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"RUN exited 1.5s", "✓ exited"} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop exit screen missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(strings.ToLower(text), "device") {
		t.Errorf("desktop exit screen should not show Android controls:\n%s", text)
	}

	m, desktop = startDesktopForTest(t, m)
	next, _ = m.Update(desktopEventMsg{
		key:   keyVal,
		run:   desktop,
		event: run.Event{Kind: run.EventFinished, Result: &run.Result{ExitCode: 1, Reason: "Desktop app crashed"}},
		ok:    true,
	})
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✗ RUN failed", "Run: Desktop app crashed", "✗ failed"} {
		if !strings.Contains(text, want) {
			t.Errorf("desktop failure screen missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(strings.ToLower(text), "device") {
		t.Errorf("desktop failure screen should not show Android controls:\n%s", text)
	}
}

func TestDesktopTargetKeepDesktopSelectionWhenStarting(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	}))
	m.selection = project.Target{Module: ":desktop", Platform: project.PlatformDesktop}
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	text := plain(renderDashboard(m, 120, 40))
	if strings.Contains(text, "R device") || strings.Contains(strings.ToLower(text), "device") {
		t.Errorf("desktop target should not show Android device controls:\n%s", text)
	}
}
