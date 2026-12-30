package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
)

func sizedModel(m Model, w, h int) Model {
	m.width = w
	m.height = h
	return m
}

func regionByID(t *testing.T, m Model, id controlID) controlRegion {
	t.Helper()
	for _, region := range m.controlRegions() {
		if region.id == id {
			return region
		}
	}
	t.Fatalf("control %+v has no region", id)
	return controlRegion{}
}

func centerOf(region controlRegion) (int, int) {
	return region.x + region.width/2, region.y + region.height/2
}

func mouseMotion(m Model, x, y int) Model {
	next, _ := m.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseNone})
	return next.(Model)
}

func mousePress(m Model, x, y int) Model {
	next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return next.(Model)
}

func mouseRelease(m Model, x, y int) (Model, tea.Cmd) {
	next, cmd := m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	return next.(Model), cmd
}

func mouseClick(m Model, x, y int) (Model, tea.Cmd) {
	return mouseRelease(mousePress(m, x, y), x, y)
}

func TestMouseActionHoverPressAndRelease(t *testing.T) {
	w, h := 120, 40
	base := sizedModel(richModel(), w, h)
	if got := base.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("idle dashboard mouse mode = %v, want all motion", got)
	}
	id := actionControlID(actionBuild)
	region := regionByID(t, base, id)
	x, y := centerOf(region)

	hovered := mouseMotion(base, x, y)
	if hovered.visualFor(id) != controlHovered {
		t.Fatalf("hover visual = %v, want hovered", hovered.visualFor(id))
	}
	if plain(renderDashboard(base, w, h)) != plain(renderDashboard(hovered, w, h)) {
		t.Fatal("hover must not change layout or text")
	}
	if renderDashboard(base, w, h) == renderDashboard(hovered, w, h) {
		t.Fatal("hover should change the rendered style")
	}

	pressed := mousePress(hovered, x, y)
	if pressed.visualFor(id) != controlPressed {
		t.Fatalf("pressed visual = %v, want pressed", pressed.visualFor(id))
	}
	if plain(renderDashboard(base, w, h)) != plain(renderDashboard(pressed, w, h)) {
		t.Fatal("pressed state must not change layout or text")
	}

	released, cmd := mouseRelease(pressed, x, y)
	if !released.running || cmd == nil || released.activeAction() != actionBuild {
		t.Fatalf("click should start Build: running=%v active=%v cmd=%v", released.running, released.activeAction(), cmd != nil)
	}
	if released.hoveredControl.kind != controlNone || released.pressedControl.kind != controlNone {
		t.Fatal("activation should clear hover and pressed state")
	}

	keyboard := sizedModel(richModel(), w, h)
	keyNext, keyCmd := keyboard.Update(key("b"))
	keyboard = keyNext.(Model)
	if keyboard.running != released.running || keyboard.activeAction() != released.activeAction() || (keyCmd != nil) != (cmd != nil) {
		t.Fatalf("click result differs from keyboard: click=%v/%v keyboard=%v/%v", released.running, released.activeAction(), keyboard.running, keyboard.activeAction())
	}
	if got := released.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("running task mouse mode = %v, want all motion for the sound button", got)
	}
	regions := released.controlRegions()
	if len(regions) != 1 || regions[0].id.kind != controlSound {
		t.Fatalf("running task should expose only the sound control: %+v", regions)
	}
}

func TestMouseDragOutsideCancelsAction(t *testing.T) {
	m := sizedModel(richModel(), 120, 40)
	region := regionByID(t, m, actionControlID(actionBuild))
	x, y := centerOf(region)
	m = mousePress(m, x, y)
	m = mouseMotion(m, 0, 0)
	released, cmd := mouseRelease(m, 0, 0)
	if released.running || cmd != nil {
		t.Fatal("releasing outside the button must not start the action")
	}
}

func TestMouseUnavailableActionShowsBlocker(t *testing.T) {
	m := sizedModel(dashboardModel(), 120, 40)
	region := regionByID(t, m, actionControlID(actionSync))
	x, y := centerOf(region)
	clicked, cmd := mouseClick(m, x, y)
	if clicked.running || cmd != nil {
		t.Fatal("unavailable action must not start")
	}
	if clicked.blocker == nil || !strings.Contains(clicked.blocker.reason, "Environment check is still running") {
		t.Fatalf("blocker = %+v", clicked.blocker)
	}
}

func TestMouseCompactActionButtons(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 50, 14)
	region := regionByID(t, m, actionControlID(actionBuild))
	x, y := centerOf(region)
	clicked, cmd := mouseClick(m, x, y)
	if !clicked.running || cmd == nil || clicked.activeAction() != actionBuild {
		t.Fatalf("compact Build click: running=%v active=%v cmd=%v", clicked.running, clicked.activeAction(), cmd != nil)
	}
	if got := plain(renderDashboard(clicked, 50, 14)); !strings.Contains(got, "BUILD…") {
		t.Fatalf("running compact button not rendered:\n%s", got)
	}
}

func TestMouseTargetChipAndTargetRows(t *testing.T) {
	w, h := 120, 40
	base := sizedModel(richModel(), w, h)
	chipID := targetChipControlID()
	chip := regionByID(t, base, chipID)
	chipX, chipY := centerOf(chip)

	hovered := mouseMotion(base, chipX, chipY)
	if hovered.visualFor(chipID) != controlHovered {
		t.Fatalf("chip hover visual = %v", hovered.visualFor(chipID))
	}
	if plain(renderDashboard(base, w, h)) != plain(renderDashboard(hovered, w, h)) {
		t.Fatal("chip hover must not change layout or text")
	}
	if renderDashboard(base, w, h) == renderDashboard(hovered, w, h) {
		t.Fatal("chip hover should change the rendered style")
	}

	opened, cmd := mouseClick(hovered, chipX, chipY)
	if opened.drawer != drawerTarget || cmd != nil {
		t.Fatalf("chip click should open target drawer: drawer=%v cmd=%v", opened.drawer, cmd != nil)
	}
	closed, _ := mouseClick(opened, chipX, chipY)
	if closed.drawer != drawerNone {
		t.Fatalf("second chip click should close target drawer: drawer=%v", closed.drawer)
	}

	m := opened
	entries := m.targetDrawerEntries()
	var release project.Target
	found := false
	for _, entry := range entries {
		if entry.selectable && entry.target.Module == ":app" && entry.target.Variant == "release" {
			release = entry.target
			found = true
			break
		}
	}
	if !found {
		t.Fatal("sample model should include :app release target")
	}
	rowID := controlID{kind: controlTargetRow, target: keyForSelection(release)}
	row := regionByID(t, m, rowID)
	rowX, rowY := centerOf(row)
	oldCursor := m.targetCursor
	oldSelection := m.selection
	hoveredRow := mouseMotion(m, rowX, rowY)
	if hoveredRow.targetCursor != oldCursor || hoveredRow.selection != oldSelection {
		t.Fatal("hover must not move the drawer cursor or change selection")
	}
	if plain(renderDashboard(m, w, h)) != plain(renderDashboard(hoveredRow, w, h)) {
		t.Fatal("row hover must not change layout or text")
	}
	if renderDashboard(m, w, h) == renderDashboard(hoveredRow, w, h) {
		t.Fatal("row hover should change the rendered style")
	}
	chosen, cmd := mouseClick(hoveredRow, rowX, rowY)
	if chosen.selection != release || chosen.drawer != drawerNone || cmd != nil {
		t.Fatalf("row click selection = %+v drawer=%v cmd=%v, want %+v closed", chosen.selection, chosen.drawer, cmd != nil, release)
	}
}

func TestMouseCompactBrandTargetChip(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 36, 8)
	chip := regionByID(t, m, targetChipControlID())
	x, y := centerOf(chip)
	clicked, _ := mouseClick(m, x, y)
	if clicked.drawer != drawerTarget {
		t.Fatalf("compact header chip should open target drawer: drawer=%v", clicked.drawer)
	}
}

func TestMouseDeviceRowClick(t *testing.T) {
	m := sizedModel(readyRunModel(), 120, 40)
	m.devices = []run.Device{
		{Serial: "R58M12345", State: "unauthorized"},
		{Serial: "emulator-5554", State: "device"},
	}
	m.rebuildRunItems()
	next, _ := m.Update(key("R"))
	m = next.(Model)
	if m.drawer != drawerDevice {
		t.Fatalf("device drawer should open: drawer=%v", m.drawer)
	}
	var item runItem
	for _, target := range m.runTargets {
		if target.serial == "R58M12345" {
			item = target
			break
		}
	}
	if item.serial == "" {
		t.Fatal("unauthorized device should be listed")
	}
	region := regionByID(t, m, deviceRowControlID(item))
	x, y := centerOf(region)
	clicked, _ := mouseClick(m, x, y)
	if clicked.drawer != drawerDevice || !strings.Contains(clicked.deviceNotice, "Unauthorized") {
		t.Fatalf("clicking unauthorized device should explain it: drawer=%v notice=%q", clicked.drawer, clicked.deviceNotice)
	}
}

func TestMouseReleasedInFullscreenOutput(t *testing.T) {
	w, h := 120, 40
	m := sizedModel(richModel(), w, h)
	chip := regionByID(t, m, targetChipControlID())
	chipX, chipY := centerOf(chip)
	m = mouseMotion(m, chipX, chipY)
	next, _ := m.Update(key("l"))
	fullscreen := next.(Model)
	if fullscreen.outputMode != outputFullscreen {
		t.Fatalf("l should open fullscreen output: mode=%v", fullscreen.outputMode)
	}
	if fullscreen.mouseCaptured() {
		t.Fatal("fullscreen output must release mouse capture")
	}
	if got := fullscreen.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("fullscreen mouse mode = %v, want all motion for the sound button", got)
	}
	if fullscreen.hoveredControl.kind != controlNone {
		t.Fatal("opening fullscreen should clear hover state")
	}
	regions := fullscreen.controlRegions()
	if len(regions) != 1 || regions[0].id.kind != controlSound {
		t.Fatalf("fullscreen output should expose only the sound control: %+v", regions)
	}
	clicked, _ := mouseClick(fullscreen, chipX, chipY)
	if clicked.drawer != drawerNone {
		t.Fatal("clicks in fullscreen must be ignored")
	}

	next, _ = fullscreen.Update(key("l"))
	restored := next.(Model)
	if restored.outputMode == outputFullscreen || !restored.mouseCaptured() {
		t.Fatalf("closing fullscreen should restore mouse capture: mode=%v", restored.outputMode)
	}
	if got := restored.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("restored mouse mode = %v, want all motion", got)
	}
	if restored.hoveredControl.kind != controlNone {
		t.Fatal("mouse hover should wait for the next motion after closing fullscreen")
	}
}

func TestMouseIgnoresEnvironmentActionBar(t *testing.T) {
	m := sizedModel(richModel(), 120, 40)
	next, _ := m.Update(key("e"))
	m = next.(Model)
	for _, region := range m.controlRegions() {
		if region.id.kind == controlAction {
			t.Fatalf("environment drawer must not expose clickable action rows: %+v", region.id)
		}
	}
	regionByID(t, m, targetChipControlID())
}

func TestMouseStopDesktopApp(t *testing.T) {
	m := sizedModel(desktopModelWithEnv(), 120, 40)
	keyVal := keyForSelection(m.selection)
	m.desktopRun = &run.Desktop{}
	m.desktopKey = keyVal
	m.desktopStates[keyVal] = &desktopState{status: actionRunning, stage: "Running"}
	region := regionByID(t, m, actionControlID(actionStop))
	x, y := centerOf(region)
	clicked, cmd := mouseClick(m, x, y)
	if cmd != nil || clicked.running || !clicked.desktopRunning() {
		t.Fatalf("Stop app click should keep the desktop session until it exits: running=%v desktop=%v cmd=%v", clicked.running, clicked.desktopRunning(), cmd != nil)
	}
	if state := clicked.desktopStates[keyVal]; state == nil || state.stage != "Stopping" {
		t.Fatalf("Stop app click state = %+v, want Stopping", state)
	}
}

func TestMouseWheelScrollsOutput(t *testing.T) {
	m := sizedModel(richModel(), 120, 40)
	m.output = make([]string, 40)
	for i := range m.output {
		m.output[i] = "output line"
	}
	m.outputMode = outputExpanded
	m.outputFollow = true
	next, _ := m.Update(tea.MouseWheelMsg{X: 60, Y: 20, Button: tea.MouseWheelUp})
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("mouse wheel up should scroll output away from the tail")
	}
	next, _ = m.Update(tea.MouseWheelMsg{X: 60, Y: 20, Button: tea.MouseWheelDown})
	m = next.(Model)
	if !m.outputFollow || m.outputScroll <= 0 {
		t.Fatalf("mouse wheel down should return toward the tail: follow=%v scroll=%d", m.outputFollow, m.outputScroll)
	}
}
