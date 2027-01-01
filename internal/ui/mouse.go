package ui

import (
	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/tests"
)

type controlKind int

const (
	controlNone controlKind = iota
	controlAction
	controlTargetChip
	controlTargetRow
	controlDeviceRow
	controlCLIScreenshots
	controlADBScreenshots
	controlSound
	controlTestTab
	controlTestRow
	controlTestKey
	controlConfirmCancel
	controlConfirmConfirm
	controlConfirmOutside
)

type controlID struct {
	kind      controlKind
	action    actionKind
	target    targetKey
	device    string
	testsTask string
	suite     string
	key       string
}

type controlVisual int

const (
	controlIdle controlVisual = iota
	controlHovered
	controlPressed
)

type controlSpan struct {
	id    controlID
	x     int
	width int
}

type controlRegion struct {
	id     controlID
	x      int
	y      int
	width  int
	height int
}

func actionControlID(action actionKind) controlID {
	return controlID{kind: controlAction, action: action}
}

func targetChipControlID() controlID {
	return controlID{kind: controlTargetChip}
}

func targetRowControlID(entry targetDrawerEntry) controlID {
	return controlID{kind: controlTargetRow, target: keyForSelection(entry.target)}
}

func deviceRowControlID(item runItem) controlID {
	return controlID{kind: controlDeviceRow, device: item.key()}
}

func cliScreenshotsControlID() controlID {
	return controlID{kind: controlCLIScreenshots}
}

func adbScreenshotsControlID() controlID {
	return controlID{kind: controlADBScreenshots}
}

func soundControlID() controlID {
	return controlID{kind: controlSound}
}

func testsTabControlID(task string) controlID {
	return controlID{kind: controlTestTab, testsTask: task}
}

func testsRowControlID(key tests.SuiteKey) controlID {
	return controlID{kind: controlTestRow, suite: key.String()}
}

func testsKeyControlID(key string) controlID {
	return controlID{kind: controlTestKey, key: key}
}

func (m Model) mouseCaptured() bool {
	if m.phase != phaseDashboard || m.running {
		return false
	}
	if m.page != pageDashboard && m.page != pageCLITools && m.page != pageADBTools && m.page != pageTests {
		return false
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		return false
	}
	w, h := m.screenSize()
	return w >= 4 && h >= 2
}

func (m Model) soundControlVisible(w, h int) bool {
	if m.phase != phaseDashboard || m.page != pageDashboard || w < 4 || h < 2 {
		return false
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		return false
	}
	for _, span := range m.computeScreenPlan(w, h).footerControls {
		if span.id.kind == controlSound {
			return true
		}
	}
	return false
}

func (m Model) visualFor(id controlID) controlVisual {
	if id.kind == controlNone {
		return controlIdle
	}
	if id.kind != controlSound && !m.mouseCaptured() {
		return controlIdle
	}
	if m.pressedControl == id && m.hoveredControl == id {
		return controlPressed
	}
	if m.hoveredControl == id {
		return controlHovered
	}
	return controlIdle
}

func (m *Model) clearMouse() {
	m.hoveredControl = controlID{}
	m.pressedControl = controlID{}
}

func (m Model) controlRegions() []controlRegion {
	if m.phase != phaseDashboard {
		return nil
	}
	w, h := m.screenSize()
	if w < 4 || h < 2 {
		return nil
	}
	if m.page == pageCLITools {
		if !m.mouseCaptured() {
			return nil
		}
		return m.cliControlRegions(w, h)
	}
	if m.page == pageADBTools {
		if !m.mouseCaptured() {
			return nil
		}
		return m.adbControlRegions(w, h)
	}
	if m.page == pageTests {
		if !m.mouseCaptured() {
			return nil
		}
		return m.testsControlRegions(w, h)
	}
	if m.page != pageDashboard {
		return nil
	}
	p := m.computeScreenPlan(w, h)
	innerH := h - 2
	cw := max(w-4, 2)
	regions := []controlRegion{}
	idx := 0
	addRows := func(rows []screenRow) {
		for _, row := range rows {
			if idx >= innerH {
				break
			}
			if row.kind == rowContent {
				for _, span := range row.controls {
					start := max(span.x, 0)
					end := min(span.x+span.width, cw)
					if end <= start {
						continue
					}
					regions = append(regions, controlRegion{
						id:     span.id,
						x:      2 + start,
						y:      1 + idx,
						width:  end - start,
						height: 1,
					})
				}
			}
			idx++
		}
	}
	if m.confirm != nil {
		if !m.mouseCaptured() {
			return nil
		}
		card := p.confirmCard
		for i, row := range p.confirmRows {
			y := card.y + i
			for _, span := range row.controls {
				start := max(span.x, 0)
				end := min(span.x+span.width, card.width)
				if end <= start {
					continue
				}
				regions = append(regions, controlRegion{
					id:     span.id,
					x:      card.x + start,
					y:      y,
					width:  end - start,
					height: 1,
				})
			}
		}
		return regions
	}
	if m.mouseCaptured() {
		addRows(p.header)
		addRows(p.body)
	}
	for _, span := range p.footerControls {
		start := max(span.x, 0)
		end := min(span.x+span.width, cw)
		if end <= start {
			continue
		}
		regions = append(regions, controlRegion{
			id:     span.id,
			x:      2 + start,
			y:      h - 2,
			width:  end - start,
			height: 1,
		})
	}
	return regions
}

func (m Model) cliControlRegions(w, h int) []controlRegion {
	header, body, _, _, _ := m.cliLayout(w, h)
	innerH := h - 2
	cw := max(w-4, 2)
	regions := []controlRegion{}
	idx := 0
	addRows := func(rows []screenRow) {
		for _, row := range rows {
			if idx >= innerH {
				break
			}
			if row.kind == rowContent {
				for _, span := range row.controls {
					start := max(span.x, 0)
					end := min(span.x+span.width, cw)
					if end <= start {
						continue
					}
					regions = append(regions, controlRegion{
						id:     span.id,
						x:      2 + start,
						y:      1 + idx,
						width:  end - start,
						height: 1,
					})
				}
			}
			idx++
		}
	}
	addRows(header)
	addRows(body)
	return regions
}

func (m Model) adbControlRegions(w, h int) []controlRegion {
	header, body, _, _, _ := m.adbLayout(w, h)
	innerH := h - 2
	cw := max(w-4, 2)
	regions := []controlRegion{}
	idx := 0
	addRows := func(rows []screenRow) {
		for _, row := range rows {
			if idx >= innerH {
				break
			}
			if row.kind == rowContent {
				for _, span := range row.controls {
					start := max(span.x, 0)
					end := min(span.x+span.width, cw)
					if end <= start {
						continue
					}
					regions = append(regions, controlRegion{
						id:     span.id,
						x:      2 + start,
						y:      1 + idx,
						width:  end - start,
						height: 1,
					})
				}
			}
			idx++
		}
	}
	addRows(header)
	addRows(body)
	return regions
}

func (m Model) testsControlRegions(w, h int) []controlRegion {
	header, body, footer, innerH, cw, footerH := m.testsLayout(w, h)
	regions := []controlRegion{}
	idx := 0
	addRows := func(rows []screenRow) {
		for _, row := range rows {
			if idx >= innerH {
				break
			}
			if row.kind == rowContent {
				for _, span := range row.controls {
					start := max(span.x, 0)
					end := min(span.x+span.width, cw)
					if end <= start {
						continue
					}
					regions = append(regions, controlRegion{
						id:     span.id,
						x:      2 + start,
						y:      1 + idx,
						width:  end - start,
						height: 1,
					})
				}
			}
			idx++
		}
	}
	addRows(header)
	addRows(body)
	for idx < innerH-footerH {
		idx++
	}
	if footerH == 2 {
		idx++
	}
	if footerH > 0 {
		for _, span := range footer.controls {
			start := max(span.x, 0)
			end := min(span.x+span.width, cw)
			if end <= start {
				continue
			}
			regions = append(regions, controlRegion{
				id:     span.id,
				x:      2 + start,
				y:      h - 2,
				width:  end - start,
				height: 1,
			})
		}
	}
	return regions
}

func (m Model) controlAt(x, y int) (controlID, bool) {
	for _, region := range m.controlRegions() {
		if x >= region.x && x < region.x+region.width && y >= region.y && y < region.y+region.height {
			return region.id, true
		}
	}
	return controlID{}, false
}

func (m Model) handleMousePress(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	if m.confirm != nil {
		if !m.confirm.mouseArmed {
			m.clearMouse()
			return m, nil
		}
		if id, ok := m.controlAt(msg.X, msg.Y); ok {
			m.hoveredControl = id
			m.pressedControl = id
			return m, nil
		}
		if !m.confirmPointInside(msg.X, msg.Y) {
			m.hoveredControl = controlID{}
			m.pressedControl = controlID{kind: controlConfirmOutside}
			return m, nil
		}
		m.clearMouse()
		return m, nil
	}
	id, ok := m.controlAt(msg.X, msg.Y)
	if !ok {
		m.clearMouse()
		return m, nil
	}
	m.hoveredControl = id
	m.pressedControl = id
	return m, nil
}

func (m Model) handleMouseMotion(msg tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	if m.confirm != nil {
		m.confirm.mouseArmed = true
		if id, ok := m.controlAt(msg.X, msg.Y); ok {
			m.hoveredControl = id
		} else {
			m.hoveredControl = controlID{}
		}
		return m, nil
	}
	id, ok := m.controlAt(msg.X, msg.Y)
	if ok {
		m.hoveredControl = id
	} else {
		m.hoveredControl = controlID{}
	}
	return m, nil
}

func (m Model) handleMouseRelease(msg tea.MouseReleaseMsg) (tea.Model, tea.Cmd) {
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	if m.confirm != nil {
		if !m.confirm.mouseArmed {
			m.clearMouse()
			return m, nil
		}
		armed := m.pressedControl
		m.pressedControl = controlID{}
		if armed.kind == controlConfirmOutside {
			m.hoveredControl = controlID{}
			if !m.confirmPointInside(msg.X, msg.Y) {
				m.cancelConfirmation()
			}
			return m, nil
		}
		id, ok := m.controlAt(msg.X, msg.Y)
		if !ok {
			m.hoveredControl = controlID{}
			return m, nil
		}
		m.hoveredControl = id
		if armed.kind == controlNone || id != armed {
			return m, nil
		}
		return m.activateControl(id)
	}
	armed := m.pressedControl
	m.pressedControl = controlID{}
	id, ok := m.controlAt(msg.X, msg.Y)
	if !ok {
		m.hoveredControl = controlID{}
		return m, nil
	}
	m.hoveredControl = id
	if armed.kind == controlNone || id != armed {
		return m, nil
	}
	return m.activateControl(id)
}

func (m Model) handleMouseWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if !m.mouseCaptured() {
		return m, nil
	}
	key := ""
	switch msg.Button {
	case tea.MouseWheelUp:
		key = "up"
	case tea.MouseWheelDown:
		key = "down"
	default:
		return m, nil
	}
	if m.confirm != nil {
		m.scrollConfirmation(key)
		return m, nil
	}
	m.clearMouse()
	if m.drawer != drawerNone {
		return m, m.handleDrawerKey(key)
	}
	m.scrollOutputKey(key)
	return m, nil
}

func (m Model) activateControl(id controlID) (tea.Model, tea.Cmd) {
	m.clearMouse()
	if id.kind == controlSound {
		m.toggleSound()
		return m, nil
	}
	if !m.mouseCaptured() {
		return m, nil
	}
	switch id.kind {
	case controlConfirmCancel:
		m.cancelConfirmation()
		return m, nil
	case controlConfirmConfirm:
		if m.confirm == nil || !m.confirm.mouseArmed {
			return m, nil
		}
		return m, m.acceptConfirmation()
	case controlAction:
		if m.drawer != drawerNone {
			return m, nil
		}
		if id.action == actionStop {
			m.stopDesktop()
			return m, nil
		}
		return m, m.pressActionFrom(id.action, true)
	case controlTargetChip:
		m.toggleTargetDrawer()
	case controlTargetRow:
		if m.drawer != drawerTarget {
			return m, nil
		}
		for i, entry := range m.targetDrawerEntries() {
			if entry.selectable && keyForSelection(entry.target) == id.target {
				m.targetCursor = i
				m.handleTargetDrawerKey("enter")
				break
			}
		}
	case controlDeviceRow:
		if m.drawer != drawerDevice {
			return m, nil
		}
		for i, item := range m.runTargets {
			if item.key() == id.device {
				m.deviceCursor = i
				return m, m.confirmDeviceDrawer()
			}
		}
	case controlCLIScreenshots:
		if m.page != pageCLITools {
			return m, nil
		}
		return m, m.handleCLIKey("enter")
	case controlADBScreenshots:
		if m.page != pageADBTools {
			return m, nil
		}
		return m, m.handleADBKey("enter")
	case controlTestTab:
		if m.page != pageTests {
			return m, nil
		}
		m.selectTestsTask(id.testsTask)
	case controlTestRow:
		if m.page != pageTests {
			return m, nil
		}
		for _, suite := range m.testsSuites(m.testState.activeTask) {
			if suite.Key.String() == id.suite {
				m.selectTestsSuite(suite)
				break
			}
		}
	case controlTestKey:
		if m.page != pageTests {
			return m, nil
		}
		return m, m.handleTestsKey(id.key)
	}
	return m, nil
}

func (m Model) confirmPointInside(x, y int) bool {
	if m.confirm == nil {
		return false
	}
	w, h := m.screenSize()
	p := m.computeScreenPlan(w, h)
	card := p.confirmCard
	if card.width <= 0 || card.height <= 0 {
		return false
	}
	return x >= card.x && x < card.x+card.width && y >= card.y && y < card.y+card.height
}
