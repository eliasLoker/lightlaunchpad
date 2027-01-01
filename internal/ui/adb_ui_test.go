package ui

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/adbtools"
	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/sound"
)

func TestADBToolsTileVisibilityAndNavigation(t *testing.T) {
	before := dashboardModel()
	if before.showADBToolsTile() {
		t.Fatal("ADB tools tile should be hidden before discovery")
	}
	next, _ := before.Update(key("a"))
	if next.(Model).page != pageDashboard {
		t.Fatal("a must not open ADB tools while the tile is hidden")
	}
	if text := plain(renderDashboard(before, 120, 40)); strings.Contains(text, "ADB TOOLS") || strings.Contains(text, "a ADB tools") {
		t.Errorf("pre-discovery dashboard should not show ADB tools:\n%s", text)
	}

	desktop := dashboardModel()
	desktop.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	}))
	if desktop.showADBToolsTile() {
		t.Fatal("desktop-only project should hide the ADB tools tile")
	}
	if text := plain(renderDashboard(desktop, 120, 40)); strings.Contains(text, "ADB TOOLS") || strings.Contains(text, "a ADB tools") {
		t.Errorf("desktop-only dashboard should not show ADB tools:\n%s", text)
	}

	lib := dashboardModel()
	lib.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
	}))
	if !lib.showADBToolsTile() {
		t.Fatal("Android library module should show the ADB tools tile")
	}

	m := discoveredAndroidModel()
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"[A] ADB TOOLS", "device screenshots", "✓ found", "a ADB tools"} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("a"))
	m = next.(Model)
	if m.page != pageADBTools {
		t.Fatal("a should open the ADB tools page")
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageDashboard {
		t.Fatal("esc should return from ADB tools to the dashboard")
	}
}

func TestADBToolsTileStatusFollowsEnvironmentAdbCheck(t *testing.T) {
	m := discoveredAndroidModel()
	m = sizedModel(m, 120, 40)
	report := reportWithCheck(m.report, android.CheckAdb, "adb", "Install platform-tools", false)
	report.AdbPath = ""
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)

	if status, _ := m.adbTileStatus(); status != tileStatusAdbMissing {
		t.Fatalf("adb tile status = %q, want %q", status, tileStatusAdbMissing)
	}
	text := plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "[A] ADB TOOLS") || !strings.Contains(text, "✗ not found") {
		t.Errorf("missing adb dashboard state:\n%s", text)
	}
	next, _ = m.Update(key("a"))
	if next.(Model).page != pageADBTools {
		t.Fatal("ADB tools page should stay reachable when adb is missing")
	}
}

func TestADBToolsShortcutDoesNotOverrideTestsPage(t *testing.T) {
	m := discoveredAndroidModel()
	m.page = pageTests
	next, _ := m.Update(key("a"))
	if got := next.(Model); got.page != pageTests {
		t.Fatal("a on the Tests page must not open ADB tools")
	}
}

func modelWithADB(report adbtools.Report) Model {
	m := discoveredAndroidModel()
	m.detectADB = func() adbtools.Report { return report }
	next, _ := m.Update(adbMsg{report: report})
	return next.(Model)
}

func applyADBMsg(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	msg := cmd()
	if _, ok := msg.(adbMsg); !ok {
		t.Fatalf("expected adbMsg, got %T", msg)
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

func missingADBReport() adbtools.Report {
	return adbtools.Report{
		Status:      adbtools.StatusMissing,
		OS:          "linux",
		Arch:        "amd64",
		InstallHint: adbtools.InstallHint("linux"),
		DocsURL:     adbtools.DocsURL,
	}
}

func foundADBReport() adbtools.Report {
	return adbtools.Report{
		Status:      adbtools.StatusFound,
		Path:        "/sdk/platform-tools/adb",
		Version:     "35.0.2-12147458",
		OS:          "linux",
		Arch:        "amd64",
		InstallHint: adbtools.InstallHint("linux"),
		DocsURL:     adbtools.DocsURL,
	}
}

func TestADBToolsMissingStateScreen(t *testing.T) {
	report := missingADBReport()
	m := modelWithADB(report)
	next, _ := m.Update(key("a"))
	m = next.(Model)
	if m.page != pageADBTools {
		t.Fatal("a should open the ADB tools page")
	}
	if m.adbScreenshotsEnabled() {
		t.Fatal("Screenshots should be disabled when adb is missing")
	}
	content := m.renderADBTools(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, unwanted := range []string{":app · Debug", "[T]"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("ADB tools screen should not show the target drawer control %q:\n%s", unwanted, text)
		}
	}
	for _, want := range []string{
		"ADB tools",
		"adb",
		"✗ adb not found",
		"Install:",
		"platform-tools",
		"Docs:",
		adbtools.DocsURL,
		"Tools",
		"SCREENSHOTS",
		"device & emulator",
		"disabled",
		"adb is not installed",
		"adb is required for device screenshots",
		"press [R] to recheck",
		"enter capture",
		"o open folder",
		"R refresh",
		"esc back",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("ADB tools missing screen missing %q:\n%s", want, text)
		}
	}
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd != nil || m.running || m.page != pageADBTools {
		t.Fatal("enter must not start a capture when adb is missing")
	}
	next, _ = m.Update(key("esc"))
	if next.(Model).page != pageDashboard {
		t.Fatal("esc should return to the dashboard")
	}
}

func TestADBToolsCheckOnEntryAndRecheck(t *testing.T) {
	calls := 0
	report := missingADBReport()
	m := discoveredAndroidModel()
	m.report.AdbPath = ""
	m.report.EmulatorPath = ""
	m.detectADB = func() adbtools.Report {
		calls++
		return report
	}

	next, cmd := m.Update(key("a"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("entering the screen should check adb when not checked yet")
	}
	if m.adbChecked {
		t.Fatal("adb should stay unchecked until the probe returns")
	}
	m = applyADBMsg(t, m, cmd)
	if calls != 1 || !m.adbChecked || m.adbReport.Status != adbtools.StatusMissing {
		t.Fatalf("entry check calls=%d checked=%v report=%+v", calls, m.adbChecked, m.adbReport)
	}

	next, _ = m.Update(key("esc"))
	m = next.(Model)
	next, cmd = m.Update(key("a"))
	m = next.(Model)
	if cmd != nil || calls != 1 {
		t.Fatalf("re-entering should reuse the session adb check: calls=%d cmd=%v", calls, cmd != nil)
	}

	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("R should force a fresh adb check")
	}
	if m.adbChecked {
		t.Fatal("R should mark adb as checking before the probe returns")
	}
	m = applyADBMsg(t, m, cmd)
	if calls != 2 || !m.adbChecked {
		t.Fatalf("R check calls=%d checked=%v", calls, m.adbChecked)
	}
}

func TestADBToolsFoundStateShowsPathVersionAndDeviceStatus(t *testing.T) {
	m := modelWithADB(foundADBReport())
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("a"))
	m = next.(Model)
	if !m.adbScreenshotsEnabled() {
		t.Fatal("Screenshots should be enabled when adb is found")
	}
	content := m.renderADBTools(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"✓ adb found · 35.0.2-12147458 · /sdk/platform-tools/adb",
		"SCREENSHOTS",
		"device & emulator",
		"● emulator-5554",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("found adb screen missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"disabled", "adb is not installed", "adb is required for device screenshots"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("found adb screen should not show %q:\n%s", unwanted, text)
		}
	}
}

func TestADBToolsScreenshotStatusReflectsReadyDevices(t *testing.T) {
	m := modelWithADB(foundADBReport())
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	m.rebuildRunItems()
	status, kind := m.adbDeviceStatus()
	if status != tileStatusChooseDevice || kind != textWarning {
		t.Fatalf("multiple ready devices status = %q/%v, want %q/%v", status, kind, tileStatusChooseDevice, textWarning)
	}

	m = modelWithADB(foundADBReport())
	status, kind = m.adbDeviceStatus()
	if status != tileStatusNoDevice || kind != textError {
		t.Fatalf("no devices status = %q/%v, want %q/%v", status, kind, tileStatusNoDevice, textError)
	}

	m.devices = nil
	m.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	m.rebuildRunItems()
	status, kind = m.adbDeviceStatus()
	if status != tileStatusNoReadyDevice || kind != textWarning {
		t.Fatalf("stopped AVD status = %q/%v, want %q/%v", status, kind, tileStatusNoReadyDevice, textWarning)
	}

	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	status, kind = m.adbDeviceStatus()
	if status != "● emulator-5554" || kind != textAccent {
		t.Fatalf("single ready device status = %q/%v", status, kind)
	}
}

func TestADBToolsScreenSizes(t *testing.T) {
	m := modelWithADB(missingADBReport())
	m.page = pageADBTools
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {20, 6}, {4, 2}, {3, 1}} {
		content := m.renderADBTools(size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestADBToolsScreenshotMouseHoverPressAndClick(t *testing.T) {
	w, h := 120, 40
	m := sizedModel(modelWithADB(foundADBReport()), w, h)
	m.page = pageADBTools
	id := adbScreenshotsControlID()
	if !m.mouseCaptured() {
		t.Fatal("ADB tools page should capture the mouse")
	}
	region := regionByID(t, m, id)
	x, y := centerOf(region)

	hovered := mouseMotion(m, x, y)
	if hovered.visualFor(id) != controlHovered {
		t.Fatalf("hover visual = %v, want hovered", hovered.visualFor(id))
	}
	if plain(m.renderADBTools(w, h)) != plain(hovered.renderADBTools(w, h)) {
		t.Fatal("hover must not change layout or text")
	}
	if m.renderADBTools(w, h) == hovered.renderADBTools(w, h) {
		t.Fatal("hover should change the rendered style")
	}

	pressed := mousePress(hovered, x, y)
	if pressed.visualFor(id) != controlPressed {
		t.Fatalf("pressed visual = %v, want pressed", pressed.visualFor(id))
	}
	if plain(m.renderADBTools(w, h)) != plain(pressed.renderADBTools(w, h)) {
		t.Fatal("pressed state must not change layout or text")
	}

	released, _ := mouseRelease(pressed, x, y)
	if released.page != pageADBTools {
		t.Fatalf("clicking Screenshots left the page: %v", released.page)
	}
	if released.hoveredControl.kind != controlNone || released.pressedControl.kind != controlNone {
		t.Fatal("activation should clear hover and pressed state")
	}
}

func TestADBToolsDeviceHintsForUnresolvedDevices(t *testing.T) {
	multiple := modelWithADB(foundADBReport())
	multiple.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	multiple.rebuildRunItems()
	multiple.page = pageADBTools
	text := plain(multiple.renderADBTools(120, 40))
	for _, want := range []string{"! choose device", adbMultipleDeviceHint} {
		if !strings.Contains(text, want) {
			t.Errorf("multiple ready devices screen missing %q:\n%s", want, text)
		}
	}

	stopped := modelWithADB(foundADBReport())
	stopped.devices = []run.Device{{Serial: "R58M12345", State: "unauthorized"}}
	stopped.avds = []run.AVD{{Name: "Pixel_8_API_34"}}
	stopped.rebuildRunItems()
	stopped.page = pageADBTools
	text = plain(stopped.renderADBTools(120, 40))
	for _, want := range []string{"! no ready device", adbNoReadyDeviceHint} {
		if !strings.Contains(text, want) {
			t.Errorf("no ready device screen missing %q:\n%s", want, text)
		}
	}

	empty := modelWithADB(foundADBReport())
	empty.page = pageADBTools
	text = plain(empty.renderADBTools(120, 40))
	for _, want := range []string{"✗ no device", adbNoDeviceHint} {
		if !strings.Contains(text, want) {
			t.Errorf("no device screen missing %q:\n%s", want, text)
		}
	}
}

func TestADBToolsUsesSharedRunSelection(t *testing.T) {
	m := modelWithADB(foundADBReport())
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	m.rebuildRunItems()
	if status, _ := m.adbDeviceStatus(); status != tileStatusChooseDevice {
		t.Fatalf("status before selection = %q", status)
	}
	m.runSelManual = true
	m.runSel = 1
	m.syncRunSelKey()
	next, _ := m.Update(key("a"))
	m = next.(Model)
	text := plain(m.renderADBTools(120, 40))
	if !strings.Contains(text, "● emulator-5556") {
		t.Fatalf("ADB tools should show the device selected in Run:\n%s", text)
	}

	m.runRefreshGen = 1
	next, _ = m.Update(runRefreshMsg{
		gen:       1,
		devices:   []run.Device{{Serial: "emulator-5554", State: "device"}, {Serial: "emulator-5556", State: "device"}},
		devicesOK: true,
	})
	m = next.(Model)
	if !m.runSelManual || m.runSelTarget().serial != "emulator-5556" {
		t.Fatalf("shared manual selection was not preserved: %+v", m.runSelTarget())
	}
	if status, _ := m.adbDeviceStatus(); status != "● emulator-5556" {
		t.Fatalf("ADB status after refresh = %q", status)
	}
}

func TestADBToolsRRefreshDevicesAndAdb(t *testing.T) {
	calls := 0
	m := modelWithADB(missingADBReport())
	m.detectADB = func() adbtools.Report {
		calls++
		return missingADBReport()
	}
	next, _ := m.Update(key("a"))
	m = next.(Model)
	beforeGen := m.runRefreshGen
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("R should return refresh work")
	}
	if m.adbChecked {
		t.Fatal("R should mark adb as checking")
	}
	if m.runRefreshGen != beforeGen+1 {
		t.Fatalf("R run refresh generation = %d, want %d", m.runRefreshGen, beforeGen+1)
	}
	if calls != 0 {
		t.Fatal("R should start the adb probe as a command")
	}
	m = applyADBMsg(t, m, m.detectADBCmd())
	if calls != 1 || !m.adbChecked {
		t.Fatalf("adb probe after refresh calls=%d checked=%v", calls, m.adbChecked)
	}
}

func TestADBToolsEnterWithoutResolvedDeviceStaysOnPage(t *testing.T) {
	m := modelWithADB(foundADBReport())
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	m.rebuildRunItems()
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd != nil || m.running || m.drawer != drawerNone || m.page != pageADBTools {
		t.Fatalf("enter without a resolved device must not capture or open a drawer: cmd=%v running=%v drawer=%v page=%v", cmd != nil, m.running, m.drawer, m.page)
	}
}

func TestADBToolsDeviceDisappearingBeforeCaptureUpdatesState(t *testing.T) {
	m := modelWithADB(foundADBReport())
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	next, _ := m.Update(key("a"))
	m = next.(Model)
	if status, _ := m.adbDeviceStatus(); status != "● emulator-5554" {
		t.Fatalf("initial ADB status = %q", status)
	}
	m.runRefreshGen = 1
	next, _ = m.Update(runRefreshMsg{gen: 1, devicesOK: true})
	m = next.(Model)
	if status, _ := m.adbDeviceStatus(); status != tileStatusNoDevice {
		t.Fatalf("ADB status after device disappeared = %q", status)
	}
	text := plain(m.renderADBTools(120, 40))
	if !strings.Contains(text, "✗ no device") || !strings.Contains(text, adbNoDeviceHint) {
		t.Fatalf("ADB screen should explain the missing device:\n%s", text)
	}
}

func TestADBToolsDeviceBecomingUnavailableBeforeCaptureUpdatesState(t *testing.T) {
	for _, state := range []string{"unauthorized", "offline"} {
		t.Run(state, func(t *testing.T) {
			m := modelWithADB(foundADBReport())
			m.devices = []run.Device{
				{Serial: "emulator-5554", State: "device"},
				{Serial: "emulator-5556", State: "device"},
			}
			m.rebuildRunItems()
			m.runSelManual = true
			m.runSel = 1
			m.syncRunSelKey()
			next, _ := m.Update(key("a"))
			m = next.(Model)

			m.runRefreshGen = 1
			next, _ = m.Update(runRefreshMsg{
				gen: 1,
				devices: []run.Device{
					{Serial: "emulator-5554", State: "device"},
					{Serial: "emulator-5556", State: state},
				},
				devicesOK: true,
			})
			m = next.(Model)
			if _, ok := m.adbResolvedDevice(); !ok {
				t.Fatal("the remaining ready device should be resolved")
			}
			if status, _ := m.adbDeviceStatus(); status != "● emulator-5554" {
				t.Fatalf("ADB status = %q, want remaining ready device", status)
			}

			m.devices = []run.Device{{Serial: "emulator-5556", State: state}}
			m.rebuildRunItems()
			if _, ok := m.adbResolvedDevice(); ok {
				t.Fatal("an unavailable device must not resolve for capture")
			}
			if status, kind := m.adbDeviceStatus(); status != tileStatusNoReadyDevice || kind != textWarning {
				t.Fatalf("ADB status = %q/%v, want %q/%v", status, kind, tileStatusNoReadyDevice, textWarning)
			}
			text := plain(m.renderADBTools(120, 40))
			if !strings.Contains(text, "! no ready device") || !strings.Contains(text, adbNoReadyDeviceHint) {
				t.Fatalf("ADB screen should explain the unavailable device (%s):\n%s", state, text)
			}
			next, cmd := m.Update(key("enter"))
			m = next.(Model)
			if cmd != nil || m.running || m.drawer != drawerNone || m.page != pageADBTools {
				t.Fatalf("enter with unavailable device must stay on the page without capture: cmd=%v running=%v drawer=%v page=%v", cmd != nil, m.running, m.drawer, m.page)
			}
		})
	}
}

func TestADBToolsResolvedDeviceRequiresAdb(t *testing.T) {
	m := modelWithADB(missingADBReport())
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	if _, ok := m.adbResolvedDevice(); ok {
		t.Fatal("a ready device must not resolve while adb is missing")
	}
}

func adbCaptureTestModel(t *testing.T, report adbtools.Report) (Model, string) {
	t.Helper()
	cache := t.TempDir()
	m := modelWithADB(report)
	m.userCacheDir = func() (string, error) { return cache, nil }
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.rebuildRunItems()
	return m, cache
}

func writeUIFakeAdb(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("UI capture tests use POSIX shell scripts")
	}
	path := filepath.Join(t.TempDir(), "adb")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestADBToolsCaptureSuccessSavesFileAndOpensFolder(t *testing.T) {
	payload := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("ui")...)
	payloadPath := filepath.Join(t.TempDir(), "payload.png")
	if err := os.WriteFile(payloadPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	report := foundADBReport()
	report.Path = writeUIFakeAdb(t, "exec cat '"+payloadPath+"'")
	m, cache := adbCaptureTestModel(t, report)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	m.now = func() time.Time { return now }
	var opened []string
	m.openFolder = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	var played []sound.Kind
	m.playSound = func(kind sound.Kind) error {
		played = append(played, kind)
		return nil
	}

	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, startCmd := m.Update(key("enter"))
	m = next.(Model)
	if startCmd == nil || !m.running || m.taskPanel != panelADBCapture || m.page != pageADBTools {
		t.Fatalf("capture should start: cmd=%v running=%v panel=%v page=%v", startCmd != nil, m.running, m.taskPanel, m.page)
	}
	if m.outputMode != outputExpanded || len(m.output) != 1 || m.output[0] != "$ adb -s emulator-5554 exec-out screencap -p" {
		t.Fatalf("capture initial output = mode %v lines %q", m.outputMode, m.output)
	}
	if m.adbStatus != adbCapturingStatus || m.adbStatusKind != textAccent {
		t.Fatalf("capture status = %q/%v", m.adbStatus, m.adbStatusKind)
	}
	screen := plain(m.renderADBTools(120, 40))
	for _, want := range []string{"Capturing screenshot", "cancel", "log"} {
		if !strings.Contains(screen, want) {
			t.Errorf("capture progress screen missing %q:\n%s", want, screen)
		}
	}
	if m.mouseCaptured() {
		t.Fatal("capture task should lock the page controls")
	}

	options, ok := m.adbCaptureOptions("emulator-5554")
	if !ok {
		t.Fatal("capture options should be available")
	}
	capture, err := adbtools.StartCapture(options)
	if err != nil {
		t.Fatal(err)
	}
	next, waitCmd := m.Update(adbCaptureStartedMsg{capture: capture})
	m = next.(Model)
	if waitCmd == nil {
		t.Fatal("starting capture should schedule event waits")
	}
	for m.running {
		msg := waitCmd()
		next, waitCmd = m.Update(msg)
		m = next.(Model)
		if m.running && waitCmd == nil {
			t.Fatal("running capture lost its event wait")
		}
	}
	if m.adbCapture != nil {
		t.Fatal("finished capture should clear the active capture")
	}
	wantName := "20260102-030405.png"
	wantPath := filepath.Join(cache, "lightlaunchpad", "screenshots", "emulator-5554", wantName)
	if m.adbStatus != adbSavedStatus(wantName) || m.adbStatusKind != textOK {
		t.Fatalf("success status = %q/%v, want %q/%v", m.adbStatus, m.adbStatusKind, adbSavedStatus(wantName), textOK)
	}
	if m.page != pageADBTools || m.outputMode != outputCompact {
		t.Fatalf("success page/output = %v/%v", m.page, m.outputMode)
	}
	output := strings.Join(m.output, "\n")
	for _, want := range []string{"$ adb -s emulator-5554 exec-out screencap -p", adbSavedOutputPrefix + wantPath} {
		if !strings.Contains(output, want) {
			t.Errorf("capture output missing %q:\n%s", want, output)
		}
	}
	got, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("saved screenshot = %q, want payload", got)
	}
	if waitCmd == nil {
		t.Fatal("successful capture should open the screenshots folder")
	}
	next, _ = m.Update(waitCmd())
	m = next.(Model)
	if len(opened) != 1 || opened[0] != filepath.Dir(wantPath) {
		t.Fatalf("opened folders = %v, want [%s]", opened, filepath.Dir(wantPath))
	}
	if m.adbStatus != adbSavedStatus(wantName) || m.adbStatusKind != textOK {
		t.Fatalf("saved status changed after opening folder: %q/%v", m.adbStatus, m.adbStatusKind)
	}
	if len(played) != 0 {
		t.Fatalf("capture must be silent, played %v", played)
	}
	text := plain(m.renderADBTools(120, 40))
	for _, want := range []string{adbSavedStatus(wantName), adbSavedOutputPrefix, "screenshots", wantName, "l log"} {
		if !strings.Contains(text, want) {
			t.Errorf("finished capture screen missing %q:\n%s", want, text)
		}
	}
}

func TestADBToolsCaptureStartFailureAndDeviceError(t *testing.T) {
	t.Run("start failure", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, foundADBReport())
		next, _ := m.Update(key("a"))
		m = next.(Model)
		next, _ = m.Update(key("enter"))
		m = next.(Model)
		next, cmd := m.Update(adbCaptureStartedMsg{err: errors.New("cannot start adb")})
		m = next.(Model)
		if m.running || m.page != pageADBTools {
			t.Fatalf("start failure state: running=%v page=%v", m.running, m.page)
		}
		if m.adbStatus != adbCaptureFailedPrefix+"cannot start adb" || m.adbStatusKind != textError {
			t.Fatalf("start failure status = %q/%v", m.adbStatus, m.adbStatusKind)
		}
		if !strings.Contains(strings.Join(m.output, "\n"), "cannot start adb") {
			t.Fatalf("start failure output = %q", m.output)
		}
		if m.outputMode != outputExpanded {
			t.Fatalf("start failure output mode = %v, want expanded", m.outputMode)
		}
		if cmd == nil {
			t.Fatal("failed capture should refresh the device state")
		}
	})

	t.Run("device error", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, foundADBReport())
		next, _ := m.Update(key("a"))
		m = next.(Model)
		next, _ = m.Update(key("enter"))
		m = next.(Model)
		next, _ = m.Update(adbCaptureStartedMsg{capture: &adbtools.Capture{}})
		m = next.(Model)
		next, _ = m.Update(adbCaptureEventMsg{
			event: adbtools.CaptureEvent{Kind: adbtools.CaptureOutputLine, Line: "error: device 'emulator-5554' not found"},
			ok:    true,
		})
		m = next.(Model)
		next, cmd := m.Update(adbCaptureEventMsg{
			event: adbtools.CaptureEvent{
				Kind: adbtools.CaptureFinished,
				Result: adbtools.CaptureResult{
					ExitCode: 1,
					Err:      errors.New("error: device 'emulator-5554' not found"),
				},
			},
			ok: true,
		})
		m = next.(Model)
		if m.running || m.page != pageADBTools {
			t.Fatalf("device error state: running=%v page=%v", m.running, m.page)
		}
		wantStatus := adbCaptureFailedPrefix + "error: device 'emulator-5554' not found"
		if m.adbStatus != wantStatus || m.adbStatusKind != textError {
			t.Fatalf("device error status = %q/%v, want %q", m.adbStatus, m.adbStatusKind, wantStatus)
		}
		output := strings.Join(m.output, "\n")
		if strings.Count(output, "error: device 'emulator-5554' not found") != 1 {
			t.Fatalf("stderr detail should appear once in output:\n%s", output)
		}
		if !strings.Contains(output, "$ adb -s emulator-5554 exec-out screencap -p") {
			t.Fatalf("capture command missing from output:\n%s", output)
		}
		if m.outputMode != outputExpanded {
			t.Fatalf("device error output mode = %v, want expanded", m.outputMode)
		}
		if cmd == nil {
			t.Fatal("device error should refresh the device list")
		}
		text := plain(m.renderADBTools(120, 40))
		if !strings.Contains(text, wantStatus) {
			t.Errorf("device error screen missing status %q:\n%s", wantStatus, text)
		}
	})

	t.Run("missing result path", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, foundADBReport())
		next, _ := m.Update(key("a"))
		m = next.(Model)
		next, _ = m.Update(key("enter"))
		m = next.(Model)
		next, _ = m.Update(adbCaptureStartedMsg{capture: &adbtools.Capture{}})
		m = next.(Model)
		next, _ = m.Update(adbCaptureEventMsg{
			event: adbtools.CaptureEvent{Kind: adbtools.CaptureFinished, Result: adbtools.CaptureResult{}},
			ok:    true,
		})
		m = next.(Model)
		if m.running || m.adbStatus != adbCaptureFailedPrefix+adbCaptureEmptyPath || m.adbStatusKind != textError {
			t.Fatalf("empty path state = running %v status %q/%v", m.running, m.adbStatus, m.adbStatusKind)
		}
	})
}

func TestADBToolsCaptureCancellation(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	var opened []string
	m.openFolder = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	var played []sound.Kind
	m.playSound = func(kind sound.Kind) error {
		played = append(played, kind)
		return nil
	}
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, _ = m.Update(key("enter"))
	m = next.(Model)
	next, _ = m.Update(adbCaptureStartedMsg{capture: &adbtools.Capture{}})
	m = next.(Model)
	next, cancelCmd := m.Update(key("esc"))
	m = next.(Model)
	if cancelCmd == nil || !m.running {
		t.Fatalf("esc should request cancellation while keeping the task active: cmd=%v running=%v", cancelCmd != nil, m.running)
	}
	if msg := cancelCmd(); msg != nil {
		t.Fatalf("cancel command returned %T", msg)
	}
	next, cmd := m.Update(adbCaptureEventMsg{
		event: adbtools.CaptureEvent{Kind: adbtools.CaptureFinished, Result: adbtools.CaptureResult{Canceled: true}},
		ok:    true,
	})
	m = next.(Model)
	if m.running || m.page != pageADBTools {
		t.Fatalf("cancel state: running=%v page=%v", m.running, m.page)
	}
	if m.adbStatus != adbCaptureCanceled || m.adbStatusKind != textMuted {
		t.Fatalf("cancel status = %q/%v", m.adbStatus, m.adbStatusKind)
	}
	if !strings.Contains(strings.Join(m.output, "\n"), adbCaptureCanceled) {
		t.Fatalf("cancel output = %q", m.output)
	}
	if cmd != nil {
		t.Fatal("user cancellation should not refresh or open anything")
	}
	if len(opened) != 0 || len(played) != 0 {
		t.Fatalf("cancel should not open folders or play sound: opened=%v played=%v", opened, played)
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("cancel output mode = %v, want expanded", m.outputMode)
	}
}

func TestADBToolsOpenFolderKeyMissingAndExisting(t *testing.T) {
	m, cache := adbCaptureTestModel(t, foundADBReport())
	var opened []string
	m.openFolder = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	next, _ := m.Update(key("a"))
	m = next.(Model)

	next, cmd := m.Update(key("o"))
	m = next.(Model)
	if cmd != nil || len(opened) != 0 {
		t.Fatalf("o without screenshots should not open anything: cmd=%v opened=%v", cmd != nil, opened)
	}
	if m.adbStatus != adbOpenMissing || m.adbStatusKind != textWarning {
		t.Fatalf("missing folder status = %q/%v", m.adbStatus, m.adbStatusKind)
	}
	if text := plain(m.renderADBTools(120, 40)); !strings.Contains(text, adbOpenMissing) {
		t.Errorf("missing folder screen should explain enter:\n%s", text)
	}

	dir := filepath.Join(cache, "lightlaunchpad", "screenshots", "emulator-5554")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	shot := filepath.Join(dir, "20260102-030405.png")
	if err := os.WriteFile(shot, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	next, cmd = m.Update(key("o"))
	m = next.(Model)
	if cmd == nil || m.adbStatus != adbOpeningFolder || m.adbStatusKind != textAccent {
		t.Fatalf("o with screenshots should open folder: cmd=%v status=%q/%v", cmd != nil, m.adbStatus, m.adbStatusKind)
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if len(opened) != 1 || opened[0] != dir {
		t.Fatalf("opened folders = %v, want [%s]", opened, dir)
	}
	if m.adbStatus != adbFolderOpened || m.adbStatusKind != textOK {
		t.Fatalf("folder open status = %q/%v", m.adbStatus, m.adbStatusKind)
	}
}

func TestADBToolsFolderOpenFailureReportedAndFilesKept(t *testing.T) {
	m, cache := adbCaptureTestModel(t, foundADBReport())
	m.openFolder = func(string) error { return errors.New("boom") }
	next, _ := m.Update(key("a"))
	m = next.(Model)
	dir := filepath.Join(cache, "lightlaunchpad", "screenshots", "emulator-5554")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	shot := filepath.Join(dir, "20260102-030405.png")
	if err := os.WriteFile(shot, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	next, cmd := m.Update(key("o"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("o should try to open the existing folder")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	want := adbOpenFailedPrefix + "boom"
	if m.adbStatus != want || m.adbStatusKind != textError {
		t.Fatalf("open failure status = %q/%v, want %q", m.adbStatus, m.adbStatusKind, want)
	}
	if _, err := os.Stat(shot); err != nil {
		t.Fatalf("saved screenshot should stay intact: %v", err)
	}

	next, _ = m.Update(key("enter"))
	m = next.(Model)
	next, _ = m.Update(adbCaptureStartedMsg{capture: &adbtools.Capture{}})
	m = next.(Model)
	next, openCmd := m.Update(adbCaptureEventMsg{
		event: adbtools.CaptureEvent{
			Kind: adbtools.CaptureFinished,
			Result: adbtools.CaptureResult{
				Path:     filepath.Join(dir, "20260102-030406.png"),
				FileName: "20260102-030406.png",
			},
		},
		ok: true,
	})
	m = next.(Model)
	if m.adbStatus != adbSavedStatus("20260102-030406.png") || m.adbStatusKind != textOK {
		t.Fatalf("capture success status = %q/%v", m.adbStatus, m.adbStatusKind)
	}
	if openCmd == nil {
		t.Fatal("capture success should try to open the folder")
	}
	next, _ = m.Update(openCmd())
	m = next.(Model)
	if m.adbStatus != want || m.adbStatusKind != textError {
		t.Fatalf("capture open failure status = %q/%v, want %q", m.adbStatus, m.adbStatusKind, want)
	}
	output := strings.Join(m.output, "\n")
	if !strings.Contains(output, adbSavedOutputPrefix+filepath.Join(dir, "20260102-030406.png")) {
		t.Fatalf("capture failure to open folder should keep saved path in output:\n%s", output)
	}
	if _, err := os.Stat(shot); err != nil {
		t.Fatalf("earlier screenshot should stay intact: %v", err)
	}
}

func TestADBToolsLogFullscreenAndEscapeOrder(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	m.output = []string{"$ adb -s emulator-5554 exec-out screencap -p", "Saved: /tmp/shot.png"}
	m.outputMode = outputCompact
	next, _ := m.Update(key("a"))
	m = next.(Model)

	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.page != pageADBTools || m.outputMode != outputFullscreen {
		t.Fatalf("l should open the full log on ADB tools: page=%v mode=%v", m.page, m.outputMode)
	}
	text := plain(m.renderADBTools(120, 40))
	for _, want := range []string{"Output · full-screen", "esc close", "Saved: /tmp/shot.png"} {
		if !strings.Contains(text, want) {
			t.Errorf("full-screen log missing %q:\n%s", want, text)
		}
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageADBTools || m.outputMode != outputCompact {
		t.Fatalf("first esc should close only the log: page=%v mode=%v", m.page, m.outputMode)
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageDashboard {
		t.Fatalf("second esc should return to the dashboard, page=%v", m.page)
	}
}

func TestADBToolsMouseClickStartsCaptureWithResolvedDevice(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	m = sizedModel(m, 120, 40)
	next, _ := m.Update(key("a"))
	m = next.(Model)
	region := regionByID(t, m, adbScreenshotsControlID())
	x, y := centerOf(region)
	clicked, cmd := mouseClick(m, x, y)
	if cmd == nil || !clicked.running || clicked.taskPanel != panelADBCapture || clicked.page != pageADBTools {
		t.Fatalf("clicking Screenshots should start capture: cmd=%v running=%v panel=%v page=%v", cmd != nil, clicked.running, clicked.taskPanel, clicked.page)
	}
	if len(clicked.output) == 0 || !strings.Contains(clicked.output[0], "emulator-5554") {
		t.Fatalf("clicked capture output = %q", clicked.output)
	}
}

func TestADBToolsCaptureUsesSharedSelectedDevice(t *testing.T) {
	report := foundADBReport()
	m, _ := adbCaptureTestModel(t, report)
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	m.rebuildRunItems()
	m.runSelManual = true
	m.runSel = 1
	m.syncRunSelKey()
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd == nil || !m.running {
		t.Fatal("enter with a shared selected ready device should start capture")
	}
	if len(m.output) == 0 || !strings.Contains(m.output[0], "-s emulator-5556") {
		t.Fatalf("capture should target the shared selected device, output=%q", m.output)
	}
}

func TestADBToolsActionsIgnoredWhenDisabledOrUnresolved(t *testing.T) {
	t.Run("missing adb", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, missingADBReport())
		opened := false
		m.openFolder = func(string) error {
			opened = true
			return nil
		}
		next, _ := m.Update(key("a"))
		m = next.(Model)
		for _, k := range []string{"enter", "o"} {
			next, cmd := m.Update(key(k))
			m = next.(Model)
			if cmd != nil || m.running || m.drawer != drawerNone || m.page != pageADBTools {
				t.Fatalf("%s with missing adb should do nothing: cmd=%v running=%v drawer=%v page=%v", k, cmd != nil, m.running, m.drawer, m.page)
			}
		}
		if opened {
			t.Fatal("o with missing adb must not open a folder")
		}
	})

	t.Run("several devices without selection", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, foundADBReport())
		m.devices = []run.Device{
			{Serial: "emulator-5554", State: "device"},
			{Serial: "emulator-5556", State: "device"},
		}
		m.rebuildRunItems()
		opened := false
		m.openFolder = func(string) error {
			opened = true
			return nil
		}
		next, _ := m.Update(key("a"))
		m = next.(Model)
		for _, k := range []string{"enter", "o"} {
			next, cmd := m.Update(key(k))
			m = next.(Model)
			if cmd != nil || m.running || m.page != pageADBTools || m.adbStatus != "" {
				t.Fatalf("%s without a resolved device should do nothing: cmd=%v running=%v page=%v status=%q", k, cmd != nil, m.running, m.page, m.adbStatus)
			}
		}
		if opened {
			t.Fatal("o without a resolved device must not open a folder")
		}
	})

	t.Run("no device", func(t *testing.T) {
		m, _ := adbCaptureTestModel(t, foundADBReport())
		m.devices = nil
		m.avds = nil
		m.rebuildRunItems()
		next, _ := m.Update(key("a"))
		m = next.(Model)
		next, cmd := m.Update(key("enter"))
		m = next.(Model)
		if cmd != nil || m.running || m.page != pageADBTools {
			t.Fatalf("enter without devices should do nothing: cmd=%v running=%v page=%v", cmd != nil, m.running, m.page)
		}
	})
}

func TestADBToolsMouseClickIgnoredWithoutResolvedDevice(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	m.devices = []run.Device{
		{Serial: "emulator-5554", State: "device"},
		{Serial: "emulator-5556", State: "device"},
	}
	m.rebuildRunItems()
	m = sizedModel(m, 120, 40)
	next, _ := m.Update(key("a"))
	m = next.(Model)
	region := regionByID(t, m, adbScreenshotsControlID())
	x, y := centerOf(region)
	clicked, cmd := mouseClick(m, x, y)
	if cmd != nil || clicked.running || clicked.page != pageADBTools {
		t.Fatalf("clicking Screenshots without a resolved device should do nothing: cmd=%v running=%v page=%v", cmd != nil, clicked.running, clicked.page)
	}
}

func TestADBToolsCaptureCanceledBeforeStart(t *testing.T) {
	report := foundADBReport()
	report.Path = writeUIFakeAdb(t, "printf '\\211PNG\\r\\n\\032\\npartial'\nsleep 30")
	m, _ := adbCaptureTestModel(t, report)
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, startCmd := m.Update(key("enter"))
	m = next.(Model)
	if startCmd == nil || !m.running {
		t.Fatal("capture should start")
	}
	next, cancelCmd := m.Update(key("esc"))
	m = next.(Model)
	if cancelCmd != nil || !m.running || !m.cancelRequested {
		t.Fatalf("esc before capture starts should request cancellation: cmd=%v running=%v cancelRequested=%v", cancelCmd != nil, m.running, m.cancelRequested)
	}
	options, ok := m.adbCaptureOptions("emulator-5554")
	if !ok {
		t.Fatal("capture options should be available")
	}
	capture, err := adbtools.StartCapture(options)
	if err != nil {
		t.Fatal(err)
	}
	next, batchCmd := m.Update(adbCaptureStartedMsg{capture: capture})
	m = next.(Model)
	if batchCmd == nil {
		t.Fatal("starting a canceled capture should schedule wait and cancel commands")
	}
	batch, ok := batchCmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("cancel batch = %#v, want two commands", batchCmd())
	}
	if msg := batch[1](); msg != nil {
		t.Fatalf("cancel command returned %T", msg)
	}
	wait := batch[0]
	for m.running {
		next, nextCmd := m.Update(wait())
		m = next.(Model)
		if m.running {
			if nextCmd == nil {
				t.Fatal("running capture lost its event wait")
			}
			wait = nextCmd
		}
	}
	if m.running || m.adbStatus != adbCaptureCanceled || m.adbStatusKind != textMuted {
		t.Fatalf("canceled before start state: running=%v status=%q/%v", m.running, m.adbStatus, m.adbStatusKind)
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("canceled capture output mode = %v, want expanded", m.outputMode)
	}
}

func TestADBToolsScreenSizesWithCaptureOutput(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	m.output = []string{
		"$ adb -s emulator-5554 exec-out screencap -p",
		"error: device offline",
	}
	m.outputMode = outputExpanded
	m.page = pageADBTools
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {20, 6}, {4, 2}, {3, 1}} {
		content := m.renderADBTools(size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
	atDefault := plain(m.renderADBTools(80, 24))
	if !strings.Contains(atDefault, "Output") || !strings.Contains(atDefault, "error: device offline") {
		t.Fatalf("default size should show expanded capture output:\n%s", atDefault)
	}
	m.outputMode = outputCompact
	atDefault = plain(m.renderADBTools(80, 24))
	if !strings.Contains(atDefault, "Output") {
		t.Fatalf("default size should show compact capture output:\n%s", atDefault)
	}
}

func TestADBToolsFolderOpenedMessageIgnoredDuringNewCapture(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, _ = m.Update(key("enter"))
	m = next.(Model)
	next, _ = m.Update(adbFolderOpenedMsg{err: errors.New("boom"), keepStatus: true})
	m = next.(Model)
	if !m.running || m.adbStatus != adbCapturingStatus || m.adbStatusKind != textAccent {
		t.Fatalf("late folder opener error overrode capture status: status=%q/%v running=%v", m.adbStatus, m.adbStatusKind, m.running)
	}
}

func TestADBToolsArrowKeysScrollOutput(t *testing.T) {
	m, _ := adbCaptureTestModel(t, foundADBReport())
	m = sizedModel(m, 120, 40)
	m.output = make([]string, 0, 20)
	for i := 0; i < 20; i++ {
		m.output = append(m.output, "adb output line")
	}
	m.outputMode = outputCompact
	m.outputFollow = true
	next, _ := m.Update(key("a"))
	m = next.(Model)
	next, _ = m.Update(key("up"))
	m = next.(Model)
	if m.outputMode != outputExpanded || m.outputFollow {
		t.Fatalf("up on compact ADB output should expand and detach follow: mode=%v follow=%v", m.outputMode, m.outputFollow)
	}
	before := m.outputScroll
	next, _ = m.Update(key("down"))
	m = next.(Model)
	if m.outputScroll <= before && before != 0 {
		t.Fatalf("down should scroll ADB output: before=%d after=%d", before, m.outputScroll)
	}
	if m.page != pageADBTools {
		t.Fatalf("scrolling should stay on ADB tools, page=%v", m.page)
	}
}
