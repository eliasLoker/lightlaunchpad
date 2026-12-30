package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/sync"
)

func discoveredAndroidModel() Model {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyRunReport()})
	return next.(Model)
}

func androidWithDevices(devices []run.Device, avds []run.AVD) Model {
	m := discoveredAndroidModel()
	m.devices = append([]run.Device(nil), devices...)
	m.avds = append([]run.AVD(nil), avds...)
	m.rebuildRunItems()
	return m
}

func desktopModelWithEnv() Model {
	model := project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	})
	m := dashboardModel()
	m.applyDiscoveredModel(model)
	m.selection = project.ReconcileSelection(model, project.Target{Module: ":desktop"}, m.remembered)
	next, _ := m.Update(envMsg{report: readyReport()})
	return next.(Model)
}

func TestMainActionKeysStartSelectedTargetTasks(t *testing.T) {
	for _, tt := range []struct {
		key    string
		action actionKind
		panel  panel
	}{
		{"s", actionSync, panelSync},
		{"b", actionBuild, panelBuild},
		{"d", actionRefresh, panelSync},
	} {
		m := discoveredAndroidModel()
		next, cmd := m.Update(key(tt.key))
		m = next.(Model)
		if !m.running || cmd == nil {
			t.Fatalf("%q should start a task", tt.key)
		}
		if m.activeAction() != tt.action || m.taskPanel != tt.panel {
			t.Errorf("%q active = %v panel = %v", tt.key, m.activeAction(), m.taskPanel)
		}
		if m.outputMode != outputExpanded {
			t.Errorf("%q output mode = %v, want expanded", tt.key, m.outputMode)
		}
	}

	m := androidWithDevices([]run.Device{{Serial: "emulator-5554", State: "device"}}, nil)
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil || m.activeAction() != actionRun || m.taskPanel != panelRun {
		t.Fatalf("run should start for the sole ready device: running=%v active=%v", m.running, m.activeAction())
	}
	if m.drawer != drawerNone {
		t.Fatalf("run should launch immediately with one ready device, drawer=%v", m.drawer)
	}
}

func TestUnavailableActionsExplainThemselves(t *testing.T) {
	for _, k := range []string{"s", "b", "r", "d"} {
		m := dashboardModel()
		next, cmd := m.Update(key(k))
		m = next.(Model)
		if m.running || cmd != nil {
			t.Fatalf("%q before environment check must not start", k)
		}
		if m.blocker == nil || !strings.Contains(m.blocker.reason, "Environment check is still running") {
			t.Errorf("%q blocker = %+v", k, m.blocker)
		}
	}

	m := dashboardModel()
	next, _ := m.Update(envMsg{report: android.Report{Checks: []android.Check{{ID: android.CheckProject, Label: "settings.gradle", Hint: "Run from an Android project root"}}}})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	if m.running || m.blocker == nil || !strings.Contains(m.blocker.reason, "Not an Android project") {
		t.Fatalf("non-project blocker = %+v", m.blocker)
	}

	m = dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	report := readyReport()
	report.Checks[1] = android.Check{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"}
	next, _ = m.Update(envMsg{report: report})
	m = next.(Model)
	next, _ = m.Update(key("b"))
	m = next.(Model)
	if m.running || m.blocker == nil || m.blocker.title != "Build blocked" || !strings.Contains(m.blocker.reason, "gradlew") || !strings.Contains(m.blocker.reason, "Generate the Gradle wrapper") {
		t.Fatalf("missing gradlew blocker = %+v", m.blocker)
	}

	m = dashboardModel()
	next, _ = m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("d"))
	m = next.(Model)
	if m.running || m.blocker == nil || m.blocker.title != "Refresh dependencies unavailable" || !strings.Contains(m.blocker.reason, "Sync must discover the project first") {
		t.Fatalf("refresh before discovery blocker = %+v", m.blocker)
	}

	for _, k := range []string{"b", "r"} {
		m = dashboardModel()
		next, _ = m.Update(envMsg{report: readyRunReport()})
		m = next.(Model)
		next, _ = m.Update(key(k))
		m = next.(Model)
		if m.running || m.blocker == nil || !strings.Contains(m.blocker.reason, "Sync must discover the project first") {
			t.Errorf("%q before discovery blocker = %+v", k, m.blocker)
		}
	}

	m = dashboardModel()
	m.applyDiscoveredModel(project.NewModel([]project.Module{project.NewModule(":lib", "lib", project.KindAndroidLibrary)}))
	next, _ = m.Update(envMsg{report: readyRunReport()})
	m = next.(Model)
	next, _ = m.Update(key("d"))
	m = next.(Model)
	if m.running || m.blocker == nil || !strings.Contains(m.blocker.reason, "No launchable target is selected") {
		t.Fatalf("no launchable target blocker = %+v", m.blocker)
	}

	m = discoveredAndroidModel()
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || m.drawer != drawerDevice || m.deviceNotice == "" || cmd == nil {
		t.Fatalf("no devices should open the device drawer: drawer=%v notice=%q cmd=%v", m.drawer, m.deviceNotice, cmd)
	}

	m = desktopModelWithEnv()
	m.desktopRun = &run.Desktop{}
	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil || m.blocker == nil || !strings.Contains(m.blocker.reason, "Desktop app is already running") {
		t.Fatalf("running desktop should block another run: blocker=%+v cmd=%v", m.blocker, cmd)
	}

	m = discoveredAndroidModel()
	m.setBlocker(blocker{title: "old", reason: "old", fix: "old"})
	next, _ = m.Update(key("b"))
	m = next.(Model)
	if !m.running || m.blocker != nil {
		t.Fatal("starting an action should clear a previous blocker")
	}
}

func TestTaskLockAllowsOnlyOutputAndCancellation(t *testing.T) {
	m := androidWithDevices([]run.Device{{Serial: "emulator-5554", State: "device"}}, nil)
	m.updateLatest = "9.9.9"
	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = nil
	outputLen := len(m.output)

	locked := []tea.KeyPressMsg{
		key("b"), key("r"), key("d"), key("t"), key("e"), key("R"), key("u"), key("q"),
		specialKey(tea.KeyEnter), tea.KeyPressMsg{Code: tea.KeyTab},
	}
	for _, msg := range locked {
		next, cmd := m.Update(msg)
		m = next.(Model)
		if !m.running || m.activeAction() != actionSync || m.taskPanel != panelSync {
			t.Fatalf("%v should not change the active task: active=%v", msg, m.activeAction())
		}
		if m.drawer != drawerNone || m.blocker != nil {
			t.Fatalf("%v should not change drawers or blockers", msg)
		}
		if len(m.output) != outputLen {
			t.Fatalf("%v should not change output while running", msg)
		}
		if msg == key("q") && cmd != nil {
			t.Fatal("q must be ignored while running")
		}
	}

	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen {
		t.Fatal("l should open fullscreen while running")
	}
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputExpanded {
		t.Fatal("l should return from fullscreen while running")
	}

	m.output = nil
	for i := 0; i < 30; i++ {
		m.output = append(m.output, fmt.Sprintf("log %02d", i+1))
	}
	m.width, m.height = 80, 24
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("scrolling should detach output while running")
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("end should reattach output while running")
	}

	m.outputMode = outputFullscreen
	m.fullscreenReturn = outputExpanded
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if !m.cancelRequested {
		t.Fatal("esc while running should cancel the task")
	}
	if m.outputMode != outputFullscreen {
		t.Fatal("esc while running must cancel before closing fullscreen")
	}

	canceled := discoveredAndroidModel()
	next, _ = canceled.Update(key("s"))
	canceled = next.(Model)
	canceled.outputMode = outputFullscreen
	canceled.fullscreenReturn = outputExpanded
	next, _ = canceled.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	canceled = next.(Model)
	if !canceled.cancelRequested || !canceled.running {
		t.Fatal("ctrl+c while running should request cancellation, not quit")
	}
	if canceled.outputMode != outputFullscreen {
		t.Fatal("ctrl+c while running must not close fullscreen")
	}
}

func TestEscapePrecedence(t *testing.T) {
	idle := dashboardModel()
	next, cmd := idle.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd != nil || next.(Model).drawer != drawerNone || next.(Model).outputMode != outputExpanded {
		t.Fatal("esc with nothing open should do nothing")
	}

	keyVal := targetKey{Module: ":app", Platform: project.PlatformAndroid, Variant: "Debug"}
	m := dashboardModel()
	m.outputMode = outputFullscreen
	m.fullscreenReturn = outputExpanded
	m.drawer = drawerEnvironment
	m.desktopRun = &run.Desktop{}
	m.desktopKey = keyVal
	m.desktopStates[keyVal] = &desktopState{status: actionRunning}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.outputMode != outputExpanded {
		t.Fatalf("esc should close fullscreen first, mode=%v", m.outputMode)
	}
	if m.drawer != drawerEnvironment || m.desktopStates[keyVal].stage == "Stopping" {
		t.Fatal("esc must not close the drawer or stop the app before fullscreen")
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatalf("esc should close the drawer next, drawer=%v", m.drawer)
	}
	if m.desktopStates[keyVal].stage == "Stopping" {
		t.Fatal("esc must not stop the app before the drawer closes")
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.desktopStates[keyVal].stage != "Stopping" {
		t.Fatalf("esc should stop the desktop app last, state=%+v", m.desktopStates[keyVal])
	}
}

func TestTargetDrawerKeys(t *testing.T) {
	m := discoveredAndroidModel()
	m.width = 140
	m.height = 40
	m.blocker = &blocker{title: "x", reason: "y", fix: "z"}
	m.deviceNotice = "notice"
	next, _ := m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget || m.blocker != nil || m.deviceNotice != "" {
		t.Fatalf("t should open target drawer and clear blockers: drawer=%v blocker=%+v", m.drawer, m.blocker)
	}
	if m.targetCursor != 0 {
		t.Fatalf("cursor = %d, want current selection", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	if m.targetCursor != 0 {
		t.Fatal("cursor should clamp at the top")
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	if m.targetCursor != len(m.targetDrawerEntries())-1 {
		t.Fatalf("end cursor = %d", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyPgDown))
	m = next.(Model)
	if m.targetCursor != 4 {
		t.Fatalf("pgdown cursor = %d, want 4", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.targetCursor != 0 {
		t.Fatalf("pgup cursor = %d, want 0", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.selection != (project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "release"}) {
		t.Fatalf("selection = %+v drawer=%v", m.selection, m.drawer)
	}
	if m.remembered[":app"] != m.selection {
		t.Fatalf("remembered = %+v", m.remembered)
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.targetCursor != 1 {
		t.Fatalf("cursor should follow selection, got %d", m.targetCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	selectionBefore := m.selection
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerTarget || m.selection != selectionBefore {
		t.Fatalf("non-launchable row must not be selected: selection=%+v drawer=%v", m.selection, m.drawer)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.drawer != drawerNone || m.selection != selectionBefore {
		t.Fatal("esc should close the drawer without changing selection")
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("t should toggle the target drawer")
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd != nil || m.drawer != drawerTarget {
		t.Fatalf("R inside the target drawer should be ignored: drawer=%v cmd=%v", m.drawer, cmd)
	}
	for _, k := range []string{"s", "b", "r", "d"} {
		next, _ = m.Update(key(k))
		m = next.(Model)
		if m.running || m.drawer != drawerTarget {
			t.Fatalf("%q should be ignored in the target drawer", k)
		}
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatal("e from the target drawer should open Environment")
	}
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("t from Environment should open the target drawer")
	}

	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen || m.drawer != drawerTarget {
		t.Fatalf("l from a drawer should open fullscreen over it: mode=%v drawer=%v", m.outputMode, m.drawer)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.outputMode != outputExpanded || m.drawer != drawerTarget {
		t.Fatalf("esc should close fullscreen and keep the drawer: mode=%v drawer=%v", m.outputMode, m.drawer)
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("esc should close the drawer")
	}

	fresh := dashboardModel()
	next, _ = fresh.Update(envMsg{report: readyReport()})
	fresh = next.(Model)
	next, _ = fresh.Update(key("t"))
	fresh = next.(Model)
	if fresh.drawer != drawerNone || fresh.blocker == nil || !strings.Contains(fresh.blocker.reason, "No targets discovered yet") {
		t.Fatalf("target drawer before discovery: drawer=%v blocker=%+v", fresh.drawer, fresh.blocker)
	}
}

func TestEnvironmentDrawerKeys(t *testing.T) {
	m := discoveredAndroidModel()
	report := readyRunReport()
	for i := 0; i < 10; i++ {
		report.Checks = append(report.Checks, android.Check{ID: "extra", Label: "extra", OK: false, Hint: "extra hint"})
	}
	m.width, m.height = 60, 16
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	m.blocker = &blocker{title: "x", reason: "y", fix: "z"}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment || m.blocker != nil || m.envScroll != 0 {
		t.Fatalf("e should open Environment: drawer=%v blocker=%+v scroll=%d", m.drawer, m.blocker, m.envScroll)
	}
	outputScroll, outputFollow := m.outputScroll, m.outputFollow

	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	if m.envScroll != 0 {
		t.Fatal("up should clamp Environment scroll at top")
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	if m.envScroll == 0 {
		t.Fatal("end should scroll Environment")
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	if m.envScroll != 0 {
		t.Fatal("home should scroll Environment to top")
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	if m.envScroll != 1 {
		t.Fatalf("down scroll = %d, want 1", m.envScroll)
	}
	next, _ = m.Update(specialKey(tea.KeyPgDown))
	m = next.(Model)
	if m.envScroll <= 1 {
		t.Fatalf("pgdown scroll = %d, want > 1", m.envScroll)
	}
	before := m.envScroll
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.envScroll >= before {
		t.Fatalf("pgup scroll = %d, want < %d", m.envScroll, before)
	}
	if m.outputScroll != outputScroll || m.outputFollow != outputFollow {
		t.Fatal("Environment scrolling must not scroll Output")
	}

	for _, k := range []string{"s", "b", "r", "d"} {
		next, _ = m.Update(key(k))
		m = next.(Model)
		if m.running || m.drawer != drawerEnvironment {
			t.Fatalf("%q should be ignored in Environment", k)
		}
	}

	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd == nil || m.drawer != drawerEnvironment {
		t.Fatalf("R in Environment should recheck without closing: drawer=%v cmd=%v", m.drawer, cmd)
	}

	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen || m.drawer != drawerEnvironment {
		t.Fatal("l from Environment should open fullscreen over it")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.outputMode != outputExpanded || m.drawer != drawerEnvironment {
		t.Fatal("esc should close fullscreen and keep Environment")
	}
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("e should close Environment")
	}

	next, _ = m.Update(key("t"))
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatal("e from the target drawer should open Environment")
	}
	next, _ = m.Update(key("t"))
	m = next.(Model)
	m.drawer = drawerDevice
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatal("e from the device drawer should open Environment")
	}
}

func TestRunSelectionAndDeviceDrawer(t *testing.T) {
	multiple := func() Model {
		m := androidWithDevices([]run.Device{
			{Serial: "AAA", State: "device"},
			{Serial: "BBB", State: "device"},
		}, []run.AVD{{Name: "Medium_Phone"}})
		m.width = 140
		m.height = 40
		return m
	}
	m := multiple()
	next, cmd := m.Update(key("r"))
	m = next.(Model)
	if m.running || m.drawer != drawerDevice || cmd == nil {
		t.Fatalf("several ready devices should open the device drawer: drawer=%v running=%v", m.drawer, m.running)
	}
	if m.deviceNotice != "" {
		t.Fatalf("ready devices should not show a no-device notice: %q", m.deviceNotice)
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	if m.deviceCursor != len(m.runTargets)-1 {
		t.Fatalf("end cursor = %d, want %d", m.deviceCursor, len(m.runTargets)-1)
	}
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.deviceCursor != 0 {
		t.Fatalf("pgup cursor = %d, want 0", m.deviceCursor)
	}
	next, _ = m.Update(specialKey(tea.KeyPgDown))
	m = next.(Model)
	if m.deviceCursor != len(m.runTargets)-1 {
		t.Fatalf("pgdown cursor = %d, want %d", m.deviceCursor, len(m.runTargets)-1)
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	if m.deviceCursor != 0 {
		t.Fatal("up should clamp at the top")
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.drawer != drawerNone || m.running || cmd != nil || m.runSelTarget().serial != "BBB" || !m.runSelManual {
		t.Fatalf("selecting a ready device failed: sel=%+v drawer=%v running=%v", m.runSelTarget(), m.drawer, m.running)
	}
	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if !m.running || cmd == nil || m.activeAction() != actionRun || m.drawer != drawerNone {
		t.Fatal("Run should use the valid manual device selection")
	}

	m = androidWithDevices([]run.Device{{Serial: "U", State: "unauthorized"}, {Serial: "O", State: "offline"}}, []run.AVD{{Name: "AVD"}})
	next, _ = m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.deviceNotice == "" {
		t.Fatalf("no ready device should open the drawer with a notice: drawer=%v notice=%q", m.drawer, m.deviceNotice)
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || m.drawer != drawerDevice || !strings.Contains(m.deviceNotice, "Unauthorized") {
		t.Fatalf("unauthorized row: drawer=%v notice=%q", m.drawer, m.deviceNotice)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || m.drawer != drawerDevice || !strings.Contains(m.deviceNotice, "Offline") {
		t.Fatalf("offline row: drawer=%v notice=%q", m.drawer, m.deviceNotice)
	}
	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil || m.drawer != drawerDevice || m.deviceNotice != "" {
		t.Fatalf("R in device drawer: drawer=%v notice=%q cmd=%v", m.drawer, m.deviceNotice, cmd)
	}

	m = androidWithDevices(nil, []run.AVD{{Name: "Pixel"}})
	next, _ = m.Update(key("r"))
	m = next.(Model)
	if m.drawer != drawerDevice || m.running {
		t.Fatalf("stopped AVD should open the drawer: drawer=%v running=%v", m.drawer, m.running)
	}
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.running || cmd == nil || m.activeAction() != actionRun || m.drawer != drawerNone {
		t.Fatalf("confirming a stopped AVD should start it: running=%v active=%v", m.running, m.activeAction())
	}
	if state := m.runStates[keyForSelection(m.selection)]; state == nil || state.status != actionRunning {
		t.Fatalf("run state = %+v", state)
	}

	m = androidWithDevices(nil, []run.AVD{{Name: "Pixel"}})
	m.report.EmulatorPath = ""
	next, _ = m.Update(key("r"))
	m = next.(Model)
	next, cmd = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("AVD without emulator must not start")
	}
	if state := m.runStates[keyForSelection(m.selection)]; state == nil || !strings.Contains(state.summary, "emulator") {
		t.Fatalf("run state = %+v", state)
	}

	m = multiple()
	next, _ = m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice {
		t.Fatal("R should open the device drawer")
	}
	for _, k := range []string{"s", "b", "r", "d"} {
		next, _ = m.Update(key(k))
		m = next.(Model)
		if m.running || m.drawer != drawerDevice {
			t.Fatalf("%q should be ignored in the device drawer", k)
		}
	}
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen || m.drawer != drawerDevice {
		t.Fatal("l from the device drawer should open fullscreen over it")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.outputMode != outputExpanded || m.drawer != drawerDevice {
		t.Fatal("esc should close fullscreen and keep the device drawer")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("esc should close the device drawer")
	}

	next, _ = m.Update(key("R"))
	m = next.(Model)
	next, _ = m.Update(key("e"))
	m = next.(Model)
	if m.drawer != drawerEnvironment {
		t.Fatal("e from the device drawer should open Environment")
	}
	next, _ = m.Update(key("R"))
	m = next.(Model)
	next, _ = m.Update(key("t"))
	m = next.(Model)
	if m.drawer != drawerTarget {
		t.Fatal("t from Environment should open the target drawer")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.drawer != drawerNone {
		t.Fatal("esc should close the target drawer opened from Environment")
	}

	fresh := dashboardModel()
	next, _ = fresh.Update(envMsg{report: readyRunReport()})
	fresh = next.(Model)
	next, cmd = fresh.Update(key("R"))
	fresh = next.(Model)
	if fresh.drawer != drawerNone || cmd != nil || fresh.blocker == nil || !strings.Contains(fresh.blocker.reason, "No targets discovered yet") {
		t.Fatalf("R before discovery: drawer=%v blocker=%+v cmd=%v", fresh.drawer, fresh.blocker, cmd)
	}
}

func TestDesktopRunControlsAndStop(t *testing.T) {
	m := desktopModelWithEnv()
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
	m = next.(Model)
	if m.running || !m.desktopRunning() || m.activeAction() != actionNone {
		t.Fatalf("desktop app should run in background: running=%v active=%v", m.running, m.activeAction())
	}

	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerNone || cmd != nil {
		t.Fatalf("desktop R device should do nothing: drawer=%v cmd=%v", m.drawer, cmd)
	}

	next, cmd = m.Update(key("r"))
	m = next.(Model)
	if m.running || cmd != nil || m.blocker == nil || !strings.Contains(m.blocker.reason, "Desktop app is already running") {
		t.Fatalf("run should not start a second desktop session: blocker=%+v cmd=%v", m.blocker, cmd)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if state := m.desktopStates[keyVal]; state == nil || state.stage != "Stopping" {
		t.Fatalf("esc should stop the running desktop app: %+v", state)
	}
	next, _ = m.Update(desktopEventMsg{key: keyVal, run: desktop, event: run.Event{
		Kind:   run.EventFinished,
		Result: &run.Result{Canceled: true},
	}, ok: true})
	m = next.(Model)
	if m.desktopRunning() {
		t.Fatal("desktop app should stop after cancellation")
	}
	if state := m.desktopStates[keyVal]; state == nil || state.status != actionCanceled || state.summary != "Stopped" {
		t.Fatalf("desktop state = %+v", state)
	}
}

func TestScrollAcceleratesOnRepeatedKey(t *testing.T) {
	m := dashboardModel()
	for i := 0; i < 200; i++ {
		m.output = append(m.output, fmt.Sprintf("log %03d", i+1))
	}
	m.width, m.height = 80, 40
	m.outputMode = outputFullscreen
	m.outputFollow = true

	now := time.Unix(1000, 0)
	m.now = func() time.Time { return now }
	press := func(key tea.KeyPressMsg) {
		t.Helper()
		next, _ := m.Update(key)
		m = next.(Model)
	}

	m.outputScroll = 100
	m.outputFollow = false
	press(specialKey(tea.KeyUp))
	if m.outputScroll != 99 {
		t.Fatalf("first up scroll = %d, want 99", m.outputScroll)
	}
	now = now.Add(100 * time.Millisecond)
	press(specialKey(tea.KeyUp))
	if m.outputScroll != 97 {
		t.Fatalf("accelerated up scroll = %d, want 97", m.outputScroll)
	}
	now = now.Add(100 * time.Millisecond)
	press(specialKey(tea.KeyUp))
	if m.outputScroll != 93 {
		t.Fatalf("accelerated up scroll = %d, want 93", m.outputScroll)
	}
	now = now.Add(100 * time.Millisecond)
	press(specialKey(tea.KeyUp))
	if m.outputScroll != 87 {
		t.Fatalf("capped up scroll = %d, want 87", m.outputScroll)
	}
	now = now.Add(time.Second)
	press(specialKey(tea.KeyDown))
	if m.outputScroll != 88 {
		t.Fatalf("direction change should reset scroll step: got %d, want 88", m.outputScroll)
	}
}

func TestMainScreenScrollKeys(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	for i := 0; i < 30; i++ {
		m.output = append(m.output, fmt.Sprintf("log %02d", i+1))
	}
	m.width, m.height = 80, 24

	next, _ := m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("pgup should detach output on the main screen")
	}
	maxOffset := m.outputScroll
	if maxOffset == 0 {
		t.Fatal("pgup should move the output offset")
	}
	next, _ = m.Update(specialKey(tea.KeyHome))
	m = next.(Model)
	if m.outputScroll != 0 || m.outputFollow {
		t.Fatalf("home should scroll to top and detach: scroll=%d follow=%v", m.outputScroll, m.outputFollow)
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	if m.outputScroll != 1 {
		t.Fatalf("down scroll = %d, want 1", m.outputScroll)
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("end should reattach output")
	}
	next, _ = m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("up at the tail should detach output")
	}
	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("down back to the tail should reattach output")
	}
	next, _ = m.Update(specialKey(tea.KeyPgDown))
	m = next.(Model)
	if !m.outputFollow {
		t.Fatal("pgdown at the tail should stay attached")
	}
}

func TestFullscreenTransitionsAndIgnoredKeys(t *testing.T) {
	m := dashboardModel()
	m.outputMode = outputCompact
	next, _ := m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen {
		t.Fatal("l should open fullscreen from compact")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(Model)
	if m.outputMode != outputCompact {
		t.Fatalf("esc should restore compact, mode=%v", m.outputMode)
	}

	next, _ = m.Update(key("l"))
	m = next.(Model)
	for _, msg := range []tea.KeyPressMsg{
		key("s"), key("b"), key("r"), key("d"), key("t"), key("e"), key("R"),
		specialKey(tea.KeyEnter), tea.KeyPressMsg{Code: tea.KeyTab},
	} {
		next, cmd := m.Update(msg)
		m = next.(Model)
		if m.outputMode != outputFullscreen || m.running || m.drawer != drawerNone || m.blocker != nil || cmd != nil {
			t.Fatalf("%v should be ignored in fullscreen", msg)
		}
	}
	next, cmd := m.Update(key("q"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("q should quit from fullscreen")
	}

	fresh := New("/tmp/app", "/tmp")
	fresh.phase = phaseDashboard
	next, _ = fresh.Update(key("l"))
	if next.(Model).outputMode != outputHidden {
		t.Fatal("l without output should not open fullscreen")
	}
}

func TestOutputModeAcrossTaskOutcome(t *testing.T) {
	finishSync := func(m Model, res sync.Result, setup func(*Model)) Model {
		next, _ := m.Update(key("s"))
		m = next.(Model)
		m.syncRun = &sync.Run{}
		if setup != nil {
			setup(&m)
		}
		next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &res}, ok: true})
		return next.(Model)
	}
	success := sync.Result{
		Succeeded: true,
		Duration:  time.Second,
		Target:    project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"},
	}
	m := finishSync(discoveredAndroidModel(), success, nil)
	if m.outputMode != outputCompact {
		t.Fatalf("success while following should collapse, mode=%v", m.outputMode)
	}
	m = finishSync(discoveredAndroidModel(), success, func(m *Model) {
		m.outputFollow = false
	})
	if m.outputMode != outputExpanded {
		t.Fatalf("success after scrolling away should stay expanded, mode=%v", m.outputMode)
	}
	m = finishSync(discoveredAndroidModel(), success, func(m *Model) {
		m.outputMode = outputFullscreen
		m.fullscreenReturn = outputExpanded
	})
	if m.outputMode != outputFullscreen || m.fullscreenReturn != outputCompact {
		t.Fatalf("success in fullscreen: mode=%v return=%v", m.outputMode, m.fullscreenReturn)
	}
	next, _ := m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputCompact {
		t.Fatalf("closing fullscreen after success: mode=%v", m.outputMode)
	}

	failure := sync.Result{
		ExitCode: 1,
		Reason:   "SDK location not found.",
		Target:   project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"},
	}
	m = finishSync(discoveredAndroidModel(), failure, nil)
	if m.outputMode != outputExpanded {
		t.Fatalf("failure should expand output, mode=%v", m.outputMode)
	}
}

func TestUpdateQuitAndDesktopCleanupKeys(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.1.0"
	before := len(m.output)
	next, cmd := m.Update(key("u"))
	m = next.(Model)
	if cmd == nil || len(m.output) <= before {
		t.Fatal("u with an update should copy and write to output")
	}

	next, _ = m.Update(key("e"))
	m = next.(Model)
	next, cmd = m.Update(key("u"))
	m = next.(Model)
	if cmd == nil || m.drawer != drawerEnvironment {
		t.Fatal("u should work while a drawer is open")
	}

	running := discoveredAndroidModel()
	next, _ = running.Update(key("s"))
	running = next.(Model)
	outputLen := len(running.output)
	running.updateLatest = "0.1.0"
	next, cmd = running.Update(key("u"))
	running = next.(Model)
	if cmd != nil || len(running.output) != outputLen {
		t.Fatal("u should be ignored while a task runs")
	}

	keyVal := targetKey{Module: ":desktop", Platform: project.PlatformDesktop}
	quitting := dashboardModel()
	quitting.desktopKey = keyVal
	quitting.desktopStates[keyVal] = &desktopState{status: actionRunning}
	quitting.desktopRun = &run.Desktop{}
	next, cmd = quitting.Update(key("q"))
	quitting = next.(Model)
	if cmd == nil {
		t.Fatal("q idle should quit")
	}
	if quitting.desktopStates[keyVal].stage != "Stopping" {
		t.Fatal("quitting should stop a running desktop app")
	}

	for _, msg := range []tea.KeyPressMsg{
		key("q"),
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		next, cmd = dashboardModel().Update(msg)
		if cmd == nil {
			t.Fatalf("%v idle should quit", msg)
		}
	}

	drawer := dashboardModel()
	next, _ = drawer.Update(key("e"))
	drawer = next.(Model)
	next, cmd = drawer.Update(key("q"))
	if cmd == nil {
		t.Fatal("q should quit from a drawer")
	}
}
