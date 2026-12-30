package ui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
)

func readyRunReport() android.Report {
	report := readyReport()
	report.AdbPath = "/fake/adb"
	report.EmulatorPath = "/fake/emulator"
	return report
}

func readyRunModel() Model {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyRunReport()})
	return next.(Model)
}

func TestDeviceDrawerShowsStatesAndDedupesRunningAVD(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "R58M12345", State: "unauthorized"},
		{Serial: "offline-device", State: "offline"},
	}
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}, {Name: "Medium_Phone"}}
	m.avdNames = map[string]string{"emulator-5554": "Pixel_8_API_34"}
	m.rebuildRunItems()

	next, _ := m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice {
		t.Fatal("R should open the device drawer")
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{
		"Pixel_8_API_34 (emulator)",
		"R58M12345 (unauthorized) · accept the debugging prompt",
		"offline-device (offline)",
		"Medium_Phone (AVD)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("device drawer missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Pixel_8_API_34 (AVD)") {
		t.Errorf("running AVD should be deduplicated from stopped AVDs:\n%s", text)
	}
}

func TestRunSelectsSoleOnlineDeviceByDefault(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{
		{Serial: "AAA", State: "unauthorized"},
		{Serial: "OFF", State: "offline"},
		{Serial: "emulator-5554", State: "device"},
	}
	m.avds = []run.AVD{{Name: "Medium_Phone"}}
	m.rebuildRunItems()
	if m.runSelTarget().serial != "emulator-5554" {
		t.Fatalf("default selection = %+v", m.runSelTarget())
	}
	order := []string{}
	for _, item := range m.runTargets {
		order = append(order, m.runItemLabel(item))
	}
	joined := strings.Join(order, "|")
	readyAt := strings.Index(joined, "emulator-5554")
	unauthAt := strings.Index(joined, "AAA")
	avdAt := strings.Index(joined, "Medium_Phone")
	if readyAt < 0 || unauthAt < 0 || avdAt < 0 || readyAt > unauthAt || unauthAt > avdAt {
		t.Fatalf("device order should put ready devices before other devices and AVDs: %s", joined)
	}

	m = readyRunModel()
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "BBB", State: "device"},
	}
	m.avds = []run.AVD{{Name: "Medium_Phone"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice {
		t.Fatal("R should open the device drawer")
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.runSelTarget().serial != "BBB" || !m.runSelManual {
		t.Fatalf("manual selection = %+v", m.runSelTarget())
	}
	m.setDevices([]run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "BBB", State: "device"},
	})
	if m.runSelTarget().serial != "BBB" {
		t.Fatalf("manual selection should survive refresh: %+v", m.runSelTarget())
	}
}

func (m Model) runSelTarget() runItem {
	if m.runSel < 0 || m.runSel >= len(m.runTargets) {
		return runItem{}
	}
	return m.runTargets[m.runSel]
}

func TestRunRequiresDiscovery(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyRunReport()})
	m = next.(Model)
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("run must not start before discovery")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "Sync must discover") {
		t.Fatalf("run before discovery should explain itself: %+v", m.blocker)
	}
}

func TestRunBlockedShowsMissingAdb(t *testing.T) {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	report := readyRunReport()
	report.Checks[4] = android.Check{ID: android.CheckAdb, Label: "adb", OK: false, Hint: "Install platform-tools"}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()

	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("run must not start without adb")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "adb") || !strings.Contains(m.blocker.reason, "Install platform-tools") {
		t.Fatalf("run should explain missing adb: %+v", m.blocker)
	}
}

func TestRunUnauthorizedDeviceExplains(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "R58M12345", State: "unauthorized"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.running {
		t.Fatalf("run should open the device drawer: drawer=%v running=%v", m.drawer, m.running)
	}
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("unauthorized device must not launch")
	}
	if m.drawer != drawerDevice || !strings.Contains(m.deviceNotice, "Unauthorized") || !strings.Contains(m.deviceNotice, "debugging prompt") {
		t.Fatalf("drawer notice = %q, drawer=%v", m.deviceNotice, m.drawer)
	}
}

func TestRunAVDRequiresEmulator(t *testing.T) {
	m := readyRunModel()
	m.report.EmulatorPath = ""
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice {
		t.Fatal("run should open the device drawer")
	}
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("AVD must not start without emulator")
	}
	if m.runStates[keyForSelection(m.selection)] == nil || !strings.Contains(m.runStates[keyForSelection(m.selection)].summary, "emulator") {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
}

func TestRunStartsForSelectedDeviceAndCancels(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("run should start")
	}
	if m.taskPanel != panelRun {
		t.Errorf("task panel = %v, want run", m.taskPanel)
	}
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionRunning {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}

	next, _ = m.Update(key("q"))
	m = next.(Model)
	if !m.running {
		t.Error("q must be ignored while running")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !m.cancelRequested {
		t.Error("esc should request cancellation")
	}
}

func TestRunEnterSelectsReadyDeviceInDrawer(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "BBB", State: "device"},
	}
	m.rebuildRunItems()
	next, _ := m.Update(key("R"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("selecting a ready device should not launch immediately")
	}
	if m.drawer != drawerNone || m.runSelTarget().serial != "BBB" || !m.runSelManual {
		t.Fatalf("selection = %+v, drawer=%v", m.runSelTarget(), m.drawer)
	}
}

func TestRunEventsStageOutputAndSuccess(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	m.runRun = &run.Run{}

	next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{Kind: run.EventStage, Stage: run.StageInstalling}, ok: true})
	m = next.(Model)
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].stage != "Installing" {
		t.Fatalf("stage = %+v", m.runStates[keyForSelection(m.selection)])
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "RUN") || !strings.Contains(text, "Installing") {
		t.Errorf("dashboard should show the run stage:\n%s", text)
	}
	next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{Kind: run.EventOutput, Line: "Installing app"}, ok: true})
	m = next.(Model)
	if got := m.output[len(m.output)-1]; got != "Installing app" {
		t.Errorf("output line = %q", got)
	}
	next, cmd := m.Update(runEventMsg{panel: panelRun, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Duration: 1500 * time.Millisecond},
	}, ok: true})
	m = next.(Model)
	if m.running {
		t.Error("run should stop")
	}
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionSuccess || m.runStates[keyForSelection(m.selection)].summary != "Launched · 1.5s" {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
	if cmd == nil {
		t.Error("completion should refresh the run panel")
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "● RUN launched 1.5s") || !strings.Contains(text, "✓ launched") {
		t.Errorf("dashboard missing run success:\n%s", text)
	}
}

func TestRunFailureUsesWhatWentWrong(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	m.runRun = &run.Run{}

	for _, line := range []string{
		"FAILURE: Build failed with an exception.",
		"* What went wrong:",
		"Installation failed for ':app:installDebug'.",
		"* Try:",
	} {
		next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{Kind: run.EventOutput, Line: line}, ok: true})
		m = next.(Model)
	}
	next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{ExitCode: 1, Reason: "Installation failed for ':app:installDebug'."},
	}, ok: true})
	m = next.(Model)
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionFailure || m.runStates[keyForSelection(m.selection)].summary != "Installation failed for ':app:installDebug'." {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✗ RUN failed", "Run: Installation failed"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}
}

func TestRunFailureFromEngineError(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	m.runRun = &run.Run{}
	err := errors.New("device emulator-5554 is no longer connected")
	next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Err: err, Reason: err.Error()},
	}, ok: true})
	m = next.(Model)
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionFailure || m.runStates[keyForSelection(m.selection)].summary != err.Error() {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
	if got := m.output[len(m.output)-1]; got != err.Error() {
		t.Errorf("failure should be written to Output, got %q", got)
	}
}

func TestRunCanceledState(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	m.runRun = &run.Run{}

	next, _ = m.Update(runEventMsg{panel: panelRun, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Canceled: true},
	}, ok: true})
	m = next.(Model)
	if m.running {
		t.Error("task should stop")
	}
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionCanceled || m.runStates[keyForSelection(m.selection)].summary != "Canceled" {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "■ RUN cancelled") || !strings.Contains(text, "■ cancelled") {
		t.Errorf("dashboard should show cancellation:\n%s", text)
	}
}

func TestRunStartsSelectedAVD(t *testing.T) {
	m := readyRunModel()
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.running {
		t.Fatalf("run with only a stopped AVD should open the device drawer: drawer=%v running=%v", m.drawer, m.running)
	}
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("confirming a stopped AVD should start it")
	}
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionRunning {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
}

func TestRunDrawerRefreshAndEnvironmentRecheck(t *testing.T) {
	m := readyRunModel()
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice || cmd == nil {
		t.Fatalf("drawer = %v, cmd=%v; R should open the device drawer and refresh", m.drawer, cmd)
	}
	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice || cmd == nil {
		t.Fatalf("R inside the device drawer should refresh: drawer=%v cmd=%v", m.drawer, cmd)
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatalf("e should switch to the environment drawer, got %v", m.drawer)
	}
	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Error("R inside Environment should recheck the environment")
	}

	desktop := readyRunModel()
	desktop.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	}))
	desktop.selection = project.Target{Module: ":desktop", Platform: project.PlatformDesktop}
	next, cmd = desktop.Update(key("R"))
	desktop = next.(Model)
	if desktop.drawer != drawerNone || cmd != nil {
		t.Fatalf("desktop R should do nothing: drawer=%v cmd=%v", desktop.drawer, cmd)
	}
}

func TestRunRefreshUpdatesItems(t *testing.T) {
	m := readyRunModel()
	m.runRefreshGen = 2
	next, _ := m.Update(runRefreshMsg{
		gen:       2,
		devices:   []run.Device{{Serial: "emulator-5554", State: "device"}},
		devicesOK: true,
		avds:      []run.AVD{{Name: "Medium_Phone"}},
		avdsOK:    true,
		names:     map[string]string{"emulator-5554": "Pixel_8_API_34"},
	})
	m = next.(Model)
	if len(m.runTargets) != 2 {
		t.Fatalf("targets = %+v", m.runTargets)
	}
	if m.runTargets[0].avd != "Pixel_8_API_34" || m.runTargets[1].avd != "Medium_Phone" {
		t.Fatalf("targets = %+v", m.runTargets)
	}
}

func TestDesktopJavaPath(t *testing.T) {
	if got := desktopJavaPath("", "windows"); got != "java.exe" {
		t.Errorf("Windows PATH java = %q", got)
	}
	if got, want := desktopJavaPath("/jdk", "windows"), filepath.Join("/jdk", "bin", "java.exe"); got != want {
		t.Errorf("Windows JDK java = %q, want %q", got, want)
	}
	if got := desktopJavaPath("/jdk", "darwin"); got != filepath.Join("/jdk", "bin", "java") {
		t.Errorf("Unix JDK java = %q", got)
	}
}
