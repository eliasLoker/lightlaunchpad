package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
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

func TestRunPanelShowsStatesAndDedupesRunningAVD(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "R58M12345", State: "unauthorized"},
		{Serial: "offline-device", State: "offline"},
	}
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}, {Name: "Medium_Phone"}}
	m.avdNames = map[string]string{"emulator-5554": "Pixel_8_API_34"}
	m.rebuildRunItems()

	lines, _ := runPanelLines(m)
	text := plain(strings.Join(lines, "\n"))
	for _, want := range []string{
		"Pixel_8_API_34 (emulator)",
		"R58M12345 (unauthorized) · accept the debugging prompt",
		"offline-device (offline)",
		"Medium_Phone (AVD)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("run panel missing %q:\n%s", want, text)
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
		{Serial: "emulator-5554", State: "device"},
	}
	m.avds = []run.AVD{{Name: "Medium_Phone"}}
	m.rebuildRunItems()
	if m.runSelTarget().serial != "emulator-5554" {
		t.Fatalf("default selection = %+v", m.runSelTarget())
	}

	m.focus = areaRun
	for i, item := range m.runTargets {
		if item.kind == runItemAVD {
			m.setSelection(i)
			break
		}
	}
	if m.runSelTarget().kind != runItemAVD {
		t.Fatalf("manual selection = %+v", m.runSelTarget())
	}
	m.setDevices([]run.Device{
		{Serial: "AAA", State: "unauthorized"},
		{Serial: "emulator-5554", State: "device"},
	})
	if m.runSelTarget().kind != runItemAVD {
		t.Fatalf("manual AVD selection should survive refresh: %+v", m.runSelTarget())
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
	text := plain(strings.Join(m.runPanelDisplayLines(), "\n"))
	if !strings.Contains(text, "Sync first to discover the project") {
		t.Errorf("run panel should ask for sync first:\n%s", text)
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
	text := plain(strings.Join(m.runPanelDisplayLines(), "\n"))
	if !strings.Contains(text, "adb") || !strings.Contains(text, "Install platform-tools") {
		t.Errorf("run panel should show missing adb:\n%s", text)
	}
}

func TestRunUnauthorizedDeviceExplains(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "R58M12345", State: "unauthorized"}}
	m.rebuildRunItems()
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("unauthorized device must not launch")
	}
	text := plain(strings.Join(m.runPanelDisplayLines(), "\n"))
	for _, want := range []string{"✗", "unauthorized", "accept the debugging prompt"} {
		if !strings.Contains(text, want) {
			t.Errorf("run panel missing %q:\n%s", want, text)
		}
	}
}

func TestRunAVDRequiresEmulator(t *testing.T) {
	m := readyRunModel()
	m.report.EmulatorPath = ""
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()
	next, cmd := m.Update(key("r"))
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

func TestRunEnterStartsFromFocusedPanel(t *testing.T) {
	m := readyRunModel()
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	m.focus = areaRun
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("enter in run panel should start run")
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
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Installing…") {
		t.Errorf("run panel should show stage:\n%s", text)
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
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "Launched · 1.5s") {
		t.Errorf("run panel missing success:\n%s", text)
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
	text := plain(strings.Join(m.runPanelDisplayLines(), "\n"))
	for _, want := range []string{"✗", "Installation failed", "See Output"} {
		if !strings.Contains(text, want) {
			t.Errorf("run panel missing %q:\n%s", want, text)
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
	if text := plain(strings.Join(m.runPanelDisplayLines(), "\n")); !strings.Contains(text, "■ Canceled") {
		t.Errorf("run panel should show cancellation:\n%s", text)
	}
}

func TestRunStartsSelectedAVD(t *testing.T) {
	m := readyRunModel()
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()
	if m.runSelTarget().kind != runItemAVD {
		t.Fatalf("selection = %+v", m.runSelTarget())
	}
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("run should start selected AVD")
	}
	if m.runStates[keyForSelection(m.selection)] == nil || m.runStates[keyForSelection(m.selection)].status != actionRunning {
		t.Fatalf("run state = %+v", m.runStates[keyForSelection(m.selection)])
	}
}

func TestRunRefreshOnFocusAndManualRefresh(t *testing.T) {
	m := readyRunModel()
	m.focus = areaBuild
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = next.(Model)
	if m.focus != areaRun || cmd == nil {
		t.Fatalf("focus = %v, cmd=%v; focusing Run should refresh", m.focus, cmd)
	}

	m.focus = areaRun
	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Error("R in Run panel should refresh")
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
