package main

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type screenRowKind int

const (
	rowContent screenRowKind = iota
	rowDivider
)

type screenRow struct {
	kind   screenRowKind
	text   string
	label  string
	marker string
}

type framePlan struct {
	w              int
	h              int
	header         []screenRow
	footerH        int
	footerDivider  bool
	footerText     string
	body           []screenRow
	outputViewport int
	envViewport    int
}

func (m *Model) View() tea.View {
	w, h := m.screenSize()
	content := m.renderScreen(w, h)
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "LightLaunchpad spike — " + scenarioName(m.scenario)
	v.BackgroundColor = Background
	return v
}

func (m *Model) screenSize() (int, int) {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

func (m *Model) contentWidth() int {
	w, _ := m.screenSize()
	return max(w-4, 2)
}

func (m *Model) hasOutput() bool {
	return m.outputMode != outputHidden && len(m.output) > 0
}

func (m *Model) renderScreen(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	p := m.computePlan(w, h)
	innerCount := h - 2
	lines := make([]string, 0, h)
	lines = append(lines, renderBorderTop(w))
	idx := 0
	for _, row := range p.header {
		if idx >= innerCount {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for _, row := range p.body {
		if idx >= innerCount {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for idx < innerCount-p.footerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	if p.footerH == 2 {
		lines = append(lines, renderDividerRow(w, "", ""))
		idx++
	}
	if p.footerH > 0 && idx < innerCount {
		lines = append(lines, renderContentRow(w, p.footerText))
		idx++
	}
	for len(lines) < h-1 {
		lines = append(lines, renderContentRow(w, ""))
	}
	lines = append(lines, renderBorderBottom(w))
	for len(lines) < h {
		lines = append(lines, "")
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderTiny(w, h int) string {
	rows := make([]string, h)
	for i := range rows {
		rows[i] = Fill.Width(w).Render("")
	}
	if h > 0 && w > 0 {
		rows[0] = fillWidth(ansi.Truncate(m.readiness().primary, max(w, 0), "…"), w)
	}
	return strings.Join(rows, "\n")
}

func (m *Model) computePlan(w, h int) framePlan {
	p := framePlan{w: w, h: h}
	innerH := h - 2
	cw := max(w-4, 2)

	if innerH >= 9 {
		p.footerH = 2
	} else if innerH >= 4 {
		p.footerH = 1
	}
	p.header = m.headerRows(cw, h)
	if len(p.header) == 1 && innerH-1-p.footerH < 4 {
		p.header = nil
	}
	if len(p.header) > 1 && innerH-len(p.header)-p.footerH < 2 {
		p.header = nil
	}
	bodyH := max(innerH-len(p.header)-p.footerH, 0)

	footerHints := renderHints(m.footerHints(), cw)
	if p.footerH > 0 {
		p.footerText = footerHints
	}

	if m.fullscreen {
		p.body, p.outputViewport = m.planFullscreenBody(bodyH)
		return p
	}

	switch m.drawer {
	case drawerTargets, drawerDevices:
		p.body, p.outputViewport = m.planSelectionDrawerBody(cw, bodyH)
		return p
	case drawerEnv:
		p.body, p.outputViewport, p.envViewport = m.planEnvBody(cw, bodyH)
		return p
	}

	p.body, p.outputViewport = m.planMainBody(cw, bodyH)
	return p
}

func (m *Model) planFullscreenBody(bodyH int) ([]screenRow, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0
	}
	blockH := bodyH
	div, content, viewport, _, _ := m.outputBlock(blockH)
	rows = append(rows, div)
	rows = append(rows, content...)
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent, text: ""})
	}
	return rows, viewport
}

func (m *Model) planSelectionDrawerBody(cw, bodyH int) ([]screenRow, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0
	}
	var content []styledText
	var cursorRow int
	var label string
	if m.drawer == drawerTargets {
		content, cursorRow, label = m.targetDrawerData()
	} else {
		content, cursorRow, label = m.deviceDrawerData()
	}

	hasOut := m.hasOutput()
	drawerBlock := 1 + len(content)
	outBlock := 0
	if hasOut {
		reserve := 2
		if bodyH >= 6 {
			reserve = 3
		}
		if m.outputMode == outputExpanded && bodyH >= 8 {
			reserve = max(3, bodyH/2)
		}
		maxDrawer := bodyH - reserve
		if maxDrawer < 2 {
			maxDrawer = min(bodyH, 2)
		}
		if maxDrawer < 1 {
			maxDrawer = 1
		}
		if drawerBlock > maxDrawer {
			drawerBlock = maxDrawer
		}
		if drawerBlock < 1 {
			drawerBlock = 1
		}
		outAvail := bodyH - drawerBlock
		if outAvail >= 2 {
			if m.outputMode == outputExpanded {
				outBlock = outAvail
			} else {
				outBlock = min(3, outAvail)
			}
		}
	} else {
		drawerBlock = min(drawerBlock, bodyH)
		if drawerBlock < 1 {
			drawerBlock = 1
		}
	}

	viewport := max(drawerBlock-1, 0)
	start := 0
	if viewport > 0 && len(content) > viewport {
		if cursorRow >= 0 {
			start = clamp(cursorRow-viewport/2, 0, len(content)-viewport)
			if cursorRow < start {
				start = cursorRow
			}
			if cursorRow >= start+viewport {
				start = cursorRow - viewport + 1
			}
			start = clamp(start, 0, len(content)-viewport)
		}
	}
	visible := content
	if start < len(content) {
		end := min(start+viewport, len(content))
		visible = content[start:end]
	} else {
		visible = nil
	}
	above := start > 0
	below := start+viewport < len(content)
	rows = append(rows, screenRow{kind: rowDivider, label: label, marker: overflowMarker(above, below)})
	for _, line := range visible {
		rows = append(rows, screenRow{kind: rowContent, text: styleText(line)})
	}

	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent, text: ""})
			}
		}
		div, contentRows, viewport, _, _ := m.outputBlock(outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent, text: ""})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport
}

func (m *Model) planEnvBody(cw, bodyH int) ([]screenRow, int, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0, 0
	}
	actions := m.actionLines(cw)
	actionsShown := min(len(actions), bodyH)
	for i := 0; i < actionsShown; i++ {
		rows = append(rows, screenRow{kind: rowContent, text: actions[i]})
	}
	remaining := bodyH - actionsShown
	if remaining <= 0 {
		return rows, 0, 0
	}
	envLines := m.envLines()
	hasOut := m.hasOutput()
	envBlock := 1 + len(envLines)
	outBlock := 0
	if hasOut {
		reserve := 2
		if remaining >= 6 {
			reserve = 3
		}
		if m.outputMode == outputExpanded && remaining >= 8 {
			reserve = max(3, remaining/2)
		}
		maxEnv := remaining - reserve
		if maxEnv < 2 {
			maxEnv = min(remaining, 2)
		}
		if maxEnv < 1 {
			maxEnv = 1
		}
		if envBlock > maxEnv {
			envBlock = maxEnv
		}
		if envBlock < 1 {
			envBlock = 1
		}
		outAvail := remaining - envBlock
		if outAvail >= 2 {
			if m.outputMode == outputExpanded {
				outBlock = outAvail
			} else {
				outBlock = min(3, outAvail)
			}
		}
	} else {
		envBlock = min(envBlock, remaining)
		if envBlock < 1 {
			envBlock = 1
		}
	}

	viewport := max(envBlock-1, 0)
	start := clamp(m.envScroll, 0, max(len(envLines)-viewport, 0))
	visible := envLines
	if start < len(envLines) && viewport > 0 {
		visible = envLines[start:min(start+viewport, len(envLines))]
	} else if viewport == 0 {
		visible = nil
	}
	above := start > 0
	below := start+viewport < len(envLines)
	rows = append(rows, screenRow{kind: rowDivider, label: m.envLabel(), marker: overflowMarker(above, below)})
	for _, line := range visible {
		rows = append(rows, screenRow{kind: rowContent, text: styleText(line)})
	}
	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent, text: ""})
			}
		}
		div, contentRows, viewport, _, _ := m.outputBlock(outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent, text: ""})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport, viewport
}

func (m *Model) planMainBody(cw, bodyH int) ([]screenRow, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0
	}
	actions := m.actionLines(cw)
	actionsShown := min(len(actions), bodyH)
	for i := 0; i < actionsShown; i++ {
		rows = append(rows, screenRow{kind: rowContent, text: actions[i]})
	}
	remaining := bodyH - actionsShown
	if remaining <= 0 {
		return rows, 0
	}
	ready := m.readinessRows(cw)
	hasOut := m.hasOutput()
	readyH := 0
	outBlock := 0
	if hasOut {
		readyH = min(len(ready), remaining)
		if remaining-readyH < 2 && remaining >= 3 {
			readyH = min(1, remaining)
		}
		outAvail := remaining - readyH
		if outAvail >= 2 {
			if m.outputMode == outputExpanded {
				outBlock = outAvail
			} else {
				outBlock = min(3, outAvail)
			}
		}
	} else {
		readyH = min(len(ready), remaining)
	}
	for i := 0; i < readyH; i++ {
		rows = append(rows, screenRow{kind: rowContent, text: styleText(ready[i])})
	}
	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent, text: ""})
			}
		}
		div, contentRows, viewport, _, _ := m.outputBlock(outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent, text: ""})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport
}

func (m *Model) outputBlock(blockH int) (screenRow, []screenRow, int, bool, bool) {
	if blockH < 1 {
		return screenRow{}, nil, 0, false, false
	}
	contentH := max(blockH-1, 0)
	rows := m.wrappedOutput()
	viewport := contentH
	start := 0
	if len(rows) > 0 && contentH > 0 {
		maxStart := max(len(rows)-contentH, 0)
		if m.outputFollow {
			start = maxStart
		} else {
			start = clamp(m.outputScroll, 0, maxStart)
		}
	}
	visible := []styledText(nil)
	if contentH > 0 && start < len(rows) {
		visible = rows[start:min(start+contentH, len(rows))]
	}
	above := start > 0
	below := contentH > 0 && start+contentH < len(rows)
	div := screenRow{kind: rowDivider, label: m.outputLabel(), marker: overflowMarker(above, below)}
	content := make([]screenRow, 0, len(visible))
	for _, line := range visible {
		content = append(content, screenRow{kind: rowContent, text: styleText(line)})
	}
	return div, content, viewport, above, below
}

func overflowMarker(above, below bool) string {
	switch {
	case above && below:
		return "▲▼"
	case above:
		return "▲"
	case below:
		return "▼"
	}
	return ""
}

func (m *Model) outputViewport() int {
	w, h := m.screenSize()
	p := m.computePlan(w, h)
	return p.outputViewport
}

func (m *Model) envViewport() int {
	w, h := m.screenSize()
	p := m.computePlan(w, h)
	return p.envViewport
}

func (m *Model) maxOutputScroll() int {
	rows := m.wrappedOutput()
	viewport := m.outputViewport()
	if viewport <= 0 {
		viewport = 1
	}
	return max(len(rows)-viewport, 0)
}

func (m *Model) wrappedOutput() []styledText {
	capacity := max(m.contentWidth()-2, 4)
	rows := make([]styledText, 0, len(m.output))
	inWrong := false
	for _, line := range m.output {
		line = strings.ReplaceAll(line, "\t", "  ")
		trimmed := strings.TrimSpace(line)
		if strings.Contains(line, "What went wrong") {
			inWrong = true
		}
		kind := textNormal
		if strings.HasPrefix(line, "$ ") {
			kind = textAccent
		}
		if strings.Contains(line, "FAILED") {
			kind = textError
		}
		if inWrong {
			kind = textError
		}
		wrapped := ansi.Wrap(line, capacity, "")
		for _, row := range strings.Split(wrapped, "\n") {
			rows = append(rows, styledText{text: "  " + row, kind: kind})
		}
		if inWrong && strings.HasPrefix(trimmed, "* ") {
			inWrong = false
		}
	}
	return rows
}

func (m *Model) outputLabel() string {
	label := "Output"
	if m.outputTitle != "" {
		label += " · " + m.outputTitle
	}
	if m.fullscreen {
		label += " · full-screen"
	}
	return label
}

func (m *Model) envLabel() string {
	label := "Environment"
	if t, ok := m.selectedTarget(); ok {
		if t.platform == platformDesktop {
			label += " · Desktop"
		} else {
			label += " · Android"
		}
	}
	if m.envRechecked > 0 {
		label += " · rechecked"
	}
	return label
}

func (m *Model) envRawLines() []styledText {
	lines := []styledText{
		{text: "✓ Project root · settings.gradle.kts", kind: textOK},
		{text: "✓ Gradle wrapper · ./gradlew 8.10.2", kind: textOK},
	}
	if m.missingJDK {
		lines = append(lines,
			styledText{text: "✗ JDK 17+ · not found", kind: textError},
			styledText{text: "    Fix: install a JDK and set JAVA_HOME (JAVA_HOME is not set)", kind: textMuted},
		)
	} else {
		lines = append(lines, styledText{text: "✓ JDK 17 · /Library/Java/.../temurin-17 (JAVA_HOME)", kind: textOK})
	}
	t, ok := m.selectedTarget()
	if !ok {
		lines = append(lines, styledText{text: "Platform checks appear after Sync discovers a target.", kind: textMuted})
		return lines
	}
	if t.platform == platformDesktop {
		lines = append(lines,
			styledText{text: "✓ Compose Desktop · plugin and runtime resolved", kind: textOK},
		)
		return lines
	}
	lines = append(lines,
		styledText{text: "✓ Android SDK · ~/Library/Android/sdk (ANDROID_HOME)", kind: textOK},
		styledText{text: "✓ adb · ~/Library/Android/sdk/platform-tools/adb", kind: textOK},
		styledText{text: "✓ emulator · ~/Library/Android/sdk/emulator/emulator", kind: textOK},
	)
	return lines
}

func (m *Model) envLines() []styledText {
	cw := m.contentWidth()
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	var out []styledText
	for _, line := range m.envRawLines() {
		out = append(out, wrapStyledLine(line.text, width, indent, line.kind)...)
	}
	return out
}

func (m *Model) targetDrawerData() ([]styledText, int, string) {
	if len(m.targets) == 0 {
		rows := []styledText{{text: "  No launchable targets", kind: textWarning}}
		rows = append(rows, styledText{text: "  Modules", kind: textMuted})
		for _, mod := range m.modules {
			rows = append(rows, styledText{text: "  " + mod.name + " · " + mod.kind + " · not launchable", kind: textMuted})
		}
		return rows, -1, "Targets · none launchable"
	}
	rows := make([]styledText, 0, 12)
	cursorRow := -1
	m.targetCur = clamp(m.targetCur, 0, len(m.targets)-1)
	cursorID := m.targets[m.targetCur].id
	for _, mod := range m.modules {
		rows = append(rows, styledText{text: "  " + mod.name + " · " + mod.kind, kind: textMuted})
		if len(mod.targetIDs) == 0 {
			rows = append(rows, styledText{text: "    not launchable", kind: textMuted})
			continue
		}
		for _, id := range mod.targetIDs {
			t, ok := m.targetByID(id)
			if !ok {
				continue
			}
			cursor := id == cursorID
			selected := id == m.selected
			prefix := "    "
			if cursor {
				prefix = "  › "
			}
			mark := "  "
			if selected {
				mark = "● "
			}
			status := " · sync needed"
			if s := m.sessions[id]; s != nil {
				if s.built {
					status = " · built"
				} else if s.synced {
					status = " · synced"
				}
			}
			line := prefix + mark + t.name + " · " + t.detail + status
			kind := textNormal
			if selected {
				kind = textAccent
			}
			if cursor {
				kind = textSelected
				if cursorRow == -1 {
					cursorRow = len(rows)
				}
			}
			rows = append(rows, styledText{text: line, kind: kind})
		}
	}
	return rows, cursorRow, "Targets"
}

func (m *Model) deviceDrawerData() ([]styledText, int, string) {
	rows := make([]styledText, 0, len(m.devices)+2)
	cursorRow := -1
	if len(m.devices) == 0 {
		rows = append(rows,
			styledText{text: "  No devices or AVDs", kind: textWarning},
			styledText{text: "  Connect a device or start an emulator, then press R to refresh", kind: textMuted},
		)
	} else {
		m.deviceCursor = clamp(m.deviceCursor, 0, len(m.devices)-1)
	}
	for i, d := range m.devices {
		cursor := i == m.deviceCursor
		prefix := "  "
		if cursor {
			prefix = "  › "
		}
		icon := "●"
		stateLabel := "ready"
		kind := textOK
		detail := d.detail
		switch d.state {
		case deviceStopped:
			icon = "◌"
			stateLabel = "stopped"
			kind = textMuted
			if detail == "" {
				detail = "enter starts it"
			}
		case deviceUnauthorized:
			icon = "!"
			stateLabel = "unauthorized"
			kind = textWarning
		case deviceOffline:
			icon = "✗"
			stateLabel = "offline"
			kind = textError
		}
		line := prefix + icon + " " + d.name + " · " + stateLabel
		if d.state == deviceReady && m.selectedDevice == i {
			line += " · selected"
		}
		if detail != "" {
			line += " · " + detail
		}
		if cursor {
			kind = textSelected
			cursorRow = len(rows)
		}
		rows = append(rows, styledText{text: line, kind: kind})
	}
	if m.deviceNotice != "" {
		rows = append(rows, styledText{text: "  ! " + m.deviceNotice, kind: textWarning})
	}
	label := "Devices"
	if m.deviceRefreshes == 1 {
		label += " · refreshed just now"
	} else if m.deviceRefreshes > 1 {
		label += fmt.Sprintf(" · refreshed (%d)", m.deviceRefreshes)
	}
	return rows, cursorRow, label
}

func (m *Model) headerRows(cw, h int) []screenRow {
	if h >= 20 {
		rows := []screenRow{{kind: rowContent, text: ""}}
		rows = append(rows, m.brandLockupRows(cw)...)
		if meta, ok := m.headerMetaRow(cw); ok {
			rows = append(rows, screenRow{kind: rowContent, text: meta})
		}
		return rows
	}
	if h >= 13 && cw >= 24 {
		rows := m.brandLockupRows(cw)
		if meta, ok := m.headerMetaRow(cw); ok {
			rows = append(rows, screenRow{kind: rowContent, text: meta})
		}
		return rows
	}
	return []screenRow{{kind: rowContent, text: m.compactBrandLine(cw)}}
}

func (m *Model) brandLockupRows(cw int) []screenRow {
	mark := styledAndroidHead()
	maxText := max(cw-7, 6)
	title := ansi.Truncate(renderBrandTitle(), maxText, "…")
	version := ansi.Truncate(AccentText.Render(AppVersion), maxText, "…")
	path := ansi.Truncate(renderBrandPath("~/projects/app"), maxText, "…")
	textLines := []string{title, version, path}
	textW := 0
	for _, line := range textLines {
		if w := ansi.StringWidth(line); w > textW {
			textW = w
		}
	}
	rows := make([]screenRow, 3)
	for i := 0; i < 3; i++ {
		pad := textW - ansi.StringWidth(textLines[i])
		line := mark[i] + Fill.Render("  ") + textLines[i] + Fill.Render(strings.Repeat(" ", max(pad, 0)))
		rows[i] = screenRow{kind: rowContent, text: centerContent(line, cw)}
	}
	return rows
}

func (m *Model) headerMetaRow(cw int) (string, bool) {
	parts := []string{}
	if m.updateLatest != "" {
		parts = append(parts, UpdateBadge.Render("↑ v"+m.updateLatest))
	}
	if t, ok := m.selectedTarget(); ok {
		parts = append(parts, TargetBadge.Render(" "+t.display()+" ▾ "))
	} else if m.noLaunch {
		parts = append(parts, MutedText.Render("no launchable target"))
	}
	if len(parts) == 0 {
		return "", false
	}
	line := strings.Join(parts, "   ")
	if ansi.StringWidth(line) > cw {
		line = ansi.Truncate(line, cw, "…")
	}
	return centerContent(line, cw), true
}

func (m *Model) compactBrandLine(cw int) string {
	brand := Brand.Render("▰ LLP")
	path := renderBrandPath("~/projects/app")
	version := AccentText.Render(AppVersion)
	update := ""
	if m.updateLatest != "" {
		update = UpdateBadge.Render("↑ v" + m.updateLatest)
	}
	target := ""
	if t, ok := m.selectedTarget(); ok {
		target = TargetBadge.Render(" " + t.display() + " ▾ ")
	} else if m.noLaunch {
		target = MutedText.Render("no launchable target")
	}
	candidates := [][]string{
		{brand, path, version, update, target},
		{brand, version, update, target},
		{brand, version, target},
		{version, target},
		{version},
	}
	for _, candidate := range candidates {
		parts := make([]string, 0, len(candidate))
		for _, part := range candidate {
			if part != "" {
				parts = append(parts, part)
			}
		}
		line := strings.Join(parts, "  ")
		if ansi.StringWidth(line) <= cw {
			return centerContent(line, cw)
		}
	}
	return centerContent(ansi.Truncate(version, cw, "…"), cw)
}

func centerContent(content string, width int) string {
	w := ansi.StringWidth(content)
	if w >= width {
		return fitLine(content, width)
	}
	gap := width - w
	left := gap / 2
	right := gap - left
	return Fill.Render(strings.Repeat(" ", left)) + content + Fill.Render(strings.Repeat(" ", right))
}

func (m *Model) readinessRows(cw int) []styledText {
	info := m.readiness()
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	out := wrapStyledLine(info.primary, width, indent, info.primaryKind)
	for _, d := range info.details {
		out = append(out, wrapStyledLine(d.text, width, indent, d.kind)...)
	}
	return out
}

func (m *Model) actionButtons() []buttonSpec {
	hasTarget := m.discovered && !m.noLaunch && m.selected != ""
	if !hasTarget {
		return []buttonSpec{m.makeButton(actionSync)}
	}
	t, _ := m.selectedTarget()
	specs := []buttonSpec{
		m.makeButton(actionSync),
		m.makeButton(actionBuild),
	}
	if t.platform == platformDesktop && m.desktopTarget == t.id {
		stop := buttonSpec{key: "esc", label: "Stop app", action: actionRun, stop: true}
		if m.running {
			stop.disabled = true
			stop.stop = false
		}
		specs = append(specs, stop)
	} else {
		specs = append(specs, m.makeButton(actionRun))
	}
	specs = append(specs, m.makeButton(actionRefresh))
	return specs
}

type buttonSpec struct {
	key      string
	label    string
	action   actionKey
	stop     bool
	disabled bool
	state    string
}

func (m *Model) makeButton(a actionKey) buttonSpec {
	spec := buttonSpec{action: a}
	switch a {
	case actionSync:
		spec.key = "s"
		spec.label = "Sync"
	case actionBuild:
		spec.key = "b"
		spec.label = "Build"
	case actionRun:
		spec.key = "r"
		spec.label = "Run"
	case actionRefresh:
		spec.key = "d"
		spec.label = "Refresh dependencies"
	}
	state := m.actionVisualState(a)
	spec.state = state
	if m.running {
		if m.taskKind == a {
			spec.state = "running"
		} else {
			spec.disabled = true
			spec.state = ""
		}
	} else {
		ok, _ := m.availability(a)
		if !ok {
			spec.disabled = true
			spec.state = ""
		}
	}
	switch spec.state {
	case "running":
		spec.label = runningLabel(a)
	case "success":
		spec.label += " ✓"
	case "fail":
		spec.label += " ✗"
	case "cancelled":
		spec.label += " ■"
	}
	return spec
}

func (m *Model) actionVisualState(a actionKey) string {
	if m.running {
		if m.taskKind == a {
			return "running"
		}
		return ""
	}
	s := m.currentSession()
	switch a {
	case actionSync:
		return s.syncState
	case actionRefresh:
		return s.refreshState
	case actionBuild:
		return s.buildState
	case actionRun:
		return s.runState
	}
	return ""
}

func runningLabel(a actionKey) string {
	switch a {
	case actionSync:
		return "Sync…"
	case actionRefresh:
		return "Refreshing…"
	case actionBuild:
		return "Building…"
	case actionRun:
		return "Running…"
	}
	return "Working…"
}

func (m *Model) actionLines(cw int) []string {
	_, h := m.screenSize()
	if h >= 16 && cw >= 72 {
		return m.actionTiles(cw)
	}
	return m.actionCompactLines(cw)
}

func (m *Model) actionTiles(cw int) []string {
	specs := m.actionButtons()
	if len(specs) == 1 {
		indent := "  "
		tw := min(26, cw-2)
		if tw < 10 {
			indent = ""
			tw = max(cw, 8)
		}
		tile := m.renderTile(specs[0], tw)
		lines := make([]string, len(tile))
		for i := range tile {
			lines[i] = indent + tile[i]
		}
		return lines
	}
	if len(specs) != 4 {
		return m.actionCompactLines(cw)
	}
	indent := "  "
	gap := "  "
	gapW := 2
	secW := 23
	if cw < 74 {
		secW = 20
	}
	primaryW := (cw - 2 - 3*gapW - secW) / 3
	if primaryW < 12 {
		primaryW = 12
	}
	leftover := cw - 2 - 3*gapW - secW - 3*primaryW
	if leftover > 0 {
		secW += leftover
	}
	widths := []int{primaryW, primaryW, primaryW, secW}
	tiles := make([][]string, len(specs))
	height := 0
	for i, spec := range specs {
		tiles[i] = m.renderTile(spec, widths[i])
		if len(tiles[i]) > height {
			height = len(tiles[i])
		}
	}
	lines := make([]string, height)
	for row := 0; row < height; row++ {
		line := indent
		for i := range tiles {
			if i > 0 {
				line += Fill.Render(gap)
			}
			content := ""
			if row < len(tiles[i]) {
				content = tiles[i][row]
			}
			line += fitLine(content, widths[i])
		}
		lines[row] = line
	}
	return lines
}

func (m *Model) renderTile(spec buttonSpec, width int) []string {
	if width < 8 {
		return []string{renderCompactButton(spec)}
	}
	innerW := width - 2
	borderStyle := TileBorderPrimary
	baseStyle := TileBase
	keyStyle := TileKeyPrimary
	labelStyle := TileLabel
	statusStyle := TileStatusBlue

	switch {
	case spec.disabled:
		borderStyle = TileBorderDisabled
		keyStyle = TileKeyDisabled
		labelStyle = TileLabelDisabled
		statusStyle = TileStatusDisabled
	case spec.stop:
		borderStyle = TileBorderRunning
		keyStyle = TileKeyCancel
		labelStyle = TileLabel
		statusStyle = TileStatusOrange
	case spec.state == "running":
		borderStyle = TileBorderRunning
		baseStyle = TileRunning
		keyStyle = TileRunningKey
		labelStyle = TileRunning
		statusStyle = TileRunningStatus
	case spec.state == "success":
		borderStyle = TileBorderSuccess
		keyStyle = TileKeySuccess
		labelStyle = TileLabel
		statusStyle = TileStatusGreen
	case spec.state == "fail":
		borderStyle = TileBorderFail
		keyStyle = TileKeyFail
		labelStyle = TileLabel
		statusStyle = TileStatusRed
	case spec.state == "cancelled":
		borderStyle = TileBorderCancel
		keyStyle = TileKeyCancel
		labelStyle = TileLabel
		statusStyle = TileStatusOrange
	case spec.action == actionRefresh:
		borderStyle = TileBorderSecondary
		keyStyle = TileKeySecondary
		labelStyle = TileLabelSecondary
		statusStyle = TileStatusMuted
	}

	status, tone := m.tileStatus(spec)
	if spec.state != "running" && !spec.disabled {
		statusStyle = tileStatusStyle(tone)
	}
	if spec.action == actionRefresh && spec.state == "" && !spec.disabled {
		statusStyle = TileStatusMuted
	}

	keycap := tileKeycap(spec.key)
	label := tileLabel(spec)

	row1 := " " + keyStyle.Render(keycap) + " " + labelStyle.Render(label)
	row2 := " " + statusStyle.Render(status)
	borderTop := borderStyle.Render("╭" + strings.Repeat("─", innerW) + "╮")
	borderBottom := borderStyle.Render("╰" + strings.Repeat("─", innerW) + "╯")
	borderSide := borderStyle.Render("│")
	return []string{
		borderTop,
		borderSide + fillTile(row1, innerW, baseStyle) + borderSide,
		borderSide + fillTile(row2, innerW, baseStyle) + borderSide,
		borderBottom,
	}
}

func tileKeycap(key string) string {
	upper := strings.ToUpper(key)
	if len([]rune(upper)) == 1 {
		return " " + upper + " "
	}
	return upper
}

func tileLabel(spec buttonSpec) string {
	if spec.stop {
		return "STOP APP"
	}
	switch spec.action {
	case actionSync:
		return "SYNC"
	case actionBuild:
		return "BUILD"
	case actionRun:
		return "RUN"
	case actionRefresh:
		return "REFRESH"
	}
	return strings.ToUpper(spec.label)
}

func tileStatusStyle(kind textKind) lipgloss.Style {
	switch kind {
	case textOK:
		return TileStatusGreen
	case textWarning:
		return TileStatusOrange
	case textError:
		return TileStatusRed
	case textMuted:
		return TileStatusMuted
	}
	return TileStatusBlue
}

func (m *Model) tileStatus(spec buttonSpec) (string, textKind) {
	if spec.stop {
		if spec.disabled {
			return "task running", textMuted
		}
		return "esc stops it", textWarning
	}
	if spec.disabled {
		if m.running {
			return "locked", textMuted
		}
		return "blocked", textMuted
	}
	if spec.state == "running" {
		return "running…", textWarning
	}
	if spec.state == "success" {
		switch spec.action {
		case actionSync:
			return "✓ synced", textOK
		case actionBuild:
			return "✓ built " + m.currentSession().buildTime, textOK
		case actionRefresh:
			return "✓ refreshed", textOK
		case actionRun:
			return "✓ launched", textOK
		}
		return "✓ done", textOK
	}
	if spec.state == "fail" {
		return "✗ failed", textError
	}
	if spec.state == "cancelled" {
		return "■ cancelled", textWarning
	}
	s := m.currentSession()
	switch spec.action {
	case actionSync:
		if !m.discovered {
			return "● discover", textAccent
		}
		return "! needs sync", textWarning
	case actionBuild:
		if s.built {
			return "● built " + s.buildTime, textAccent
		}
		return "○ not built", textMuted
	case actionRun:
		t, ok := m.selectedTarget()
		if !ok {
			return "no target", textMuted
		}
		if t.platform == platformDesktop {
			if m.desktopTarget == t.id {
				return "● running", textWarning
			}
			return "● ready", textAccent
		}
		if idx, ok := m.selectedReadyDevice(); ok && idx < len(m.devices) {
			return "● " + m.devices[idx].name, textAccent
		}
		if len(m.readyDeviceIndexes()) > 0 {
			return "! choose device", textWarning
		}
		return "! no ready device", textWarning
	case actionRefresh:
		return "dependencies", textMuted
	}
	return "● ready", textAccent
}

func fillTile(text string, width int, base lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	gap := width - ansi.StringWidth(text)
	if gap < 0 {
		gap = 0
	}
	return text + base.Render(strings.Repeat(" ", gap))
}

func (m *Model) actionCompactLines(cw int) []string {
	specs := m.actionButtons()
	indent := "  "
	gap := "  "
	if cw < 46 {
		indent = ""
	}
	indentW := ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	lines := []string{}
	cur := indent
	curW := indentW
	has := false
	for _, spec := range specs {
		btn := renderCompactButton(spec)
		bw := ansi.StringWidth(btn)
		if has && curW+gapW+bw > cw {
			lines = append(lines, cur)
			cur = indent
			curW = indentW
			has = false
		}
		if has {
			cur += Fill.Render(gap)
			curW += gapW
		}
		cur += btn
		curW += bw
		has = true
	}
	if has {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

func renderCompactButton(spec buttonSpec) string {
	keyStyle := CompactKeyPrimary
	btnStyle := CompactBtnPrimary
	label := compactButtonLabel(spec)
	switch {
	case spec.disabled:
		keyStyle = CompactKeyDisabled
		btnStyle = CompactBtnDisabled
	case spec.stop:
		keyStyle = CompactKeyStop
		btnStyle = CompactBtnStop
	case spec.state == "running":
		keyStyle = CompactKeyRunning
		btnStyle = CompactBtnRunning
	case spec.state == "success":
		keyStyle = CompactKeySuccess
		btnStyle = CompactBtnSuccess
	case spec.state == "fail":
		keyStyle = CompactKeyFail
		btnStyle = CompactBtnFail
	case spec.state == "cancelled":
		keyStyle = CompactKeyCancel
		btnStyle = CompactBtnCancel
	case spec.action == actionRefresh:
		keyStyle = CompactKeySecondary
		btnStyle = CompactBtnSecondary
	}
	keycap := tileKeycap(spec.key)
	return keyStyle.Render(keycap) + btnStyle.Render(" "+label+" ")
}

func compactButtonLabel(spec buttonSpec) string {
	switch spec.action {
	case actionRefresh:
		switch spec.state {
		case "running":
			return "REFRESHING…"
		case "success":
			return "REFRESH ✓"
		case "fail":
			return "REFRESH ✗"
		case "cancelled":
			return "REFRESH ■"
		}
		return "REFRESH DEPS"
	case actionRun:
		if spec.stop {
			return "STOP APP"
		}
		if spec.state == "running" {
			return "RUN…"
		}
	case actionSync:
		if spec.state == "running" {
			return "SYNC…"
		}
	case actionBuild:
		if spec.state == "running" {
			return "BUILD…"
		}
	}
	return strings.ToUpper(spec.label)
}

type hint struct {
	key      string
	label    string
	priority int
}

func (m *Model) footerHints() []hint {
	hints := []hint{}
	addUpdate := func() {
		if m.updateLatest != "" {
			hints = append(hints, hint{key: "u", label: "copy update", priority: 1})
		}
	}
	addLog := func() {
		if m.hasOutput() {
			hints = append(hints, hint{key: "l", label: "log", priority: 1})
		}
	}
	if m.running {
		addLog()
		hints = append(hints,
			hint{key: "esc", label: "cancel", priority: 1},
			hint{key: "↑↓", label: "scroll", priority: 3},
			hint{key: "pgup pgdn", label: "page", priority: 4},
		)
		return hints
	}
	if m.fullscreen {
		addUpdate()
		addLog()
		hints = append(hints,
			hint{key: "esc", label: "close", priority: 1},
			hint{key: "l", label: "toggle", priority: 2},
			hint{key: "↑↓", label: "scroll", priority: 2},
			hint{key: "pgup pgdn", label: "page", priority: 3},
			hint{key: "home end", label: "top / tail", priority: 4},
		)
		return hints
	}
	if m.drawer != drawerNone {
		addUpdate()
		addLog()
		hints = append(hints, hint{key: "esc", label: "close", priority: 1})
		switch m.drawer {
		case drawerTargets:
			if len(m.targets) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: "select", priority: 1},
					hint{key: "enter", label: "choose target", priority: 2},
				)
			}
		case drawerDevices:
			if len(m.devices) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: "select", priority: 1},
					hint{key: "enter", label: "open", priority: 2},
				)
			}
			hints = append(hints, hint{key: "R", label: "refresh", priority: 2})
		case drawerEnv:
			hints = append(hints,
				hint{key: "↑↓", label: "scroll", priority: 1},
				hint{key: "R", label: "recheck", priority: 2},
				hint{key: "pgup pgdn", label: "page", priority: 3},
			)
		}
		return hints
	}
	if m.noLaunch {
		hints = append(hints,
			hint{key: "s", label: "sync", priority: 2},
			hint{key: "t", label: "targets", priority: 3},
			hint{key: "e", label: "env", priority: 3},
		)
		addUpdate()
		addLog()
		hints = append(hints, hint{key: "q", label: "quit", priority: 2})
		return hints
	}
	if !m.discovered {
		hints = append(hints,
			hint{key: "s", label: "sync", priority: 2},
			hint{key: "e", label: "env", priority: 3},
		)
		addUpdate()
		hints = append(hints, hint{key: "q", label: "quit", priority: 2})
		return hints
	}
	t, ok := m.selectedTarget()
	desktopRunning := ok && t.platform == platformDesktop && m.desktopTarget == t.id
	hints = append(hints,
		hint{key: "s", label: "sync", priority: 4},
		hint{key: "b", label: "build", priority: 4},
	)
	if desktopRunning {
		hints = append(hints, hint{key: "esc", label: "stop app", priority: 1})
	} else {
		hints = append(hints, hint{key: "r", label: "run", priority: 4})
	}
	hints = append(hints, hint{key: "t", label: "target", priority: 3})
	if ok && t.platform == platformAndroid {
		hints = append(hints, hint{key: "R", label: "device", priority: 3})
	}
	hints = append(hints, hint{key: "e", label: "env", priority: 3})
	addUpdate()
	addLog()
	hints = append(hints, hint{key: "q", label: "quit", priority: 2})
	return hints
}

func renderHints(hints []hint, cw int) string {
	if len(hints) == 0 {
		return ""
	}
	indent := "  "
	gap := "   "
	if cw < 50 {
		indent = ""
		gap = "  "
	}
	avail := cw - ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	order := make([]int, len(hints))
	for i := range hints {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return hints[order[a]].priority < hints[order[b]].priority
	})
	chosen := make([]bool, len(hints))
	used := 0
	for _, idx := range order {
		h := hints[idx]
		w := ansi.StringWidth(h.key) + 1 + ansi.StringWidth(h.label)
		add := w
		if used > 0 {
			add += gapW
		}
		if used+add <= avail {
			chosen[idx] = true
			used += add
		}
	}
	parts := make([]string, 0, len(hints))
	for i, h := range hints {
		if !chosen[i] {
			continue
		}
		parts = append(parts, FooterKey.Render(h.key)+" "+Hint.Render(h.label))
	}
	if len(parts) == 0 {
		return ""
	}
	return indent + strings.Join(parts, Fill.Render(gap))
}

func styleForKind(k textKind) lipgloss.Style {
	switch k {
	case textMuted:
		return MutedText
	case textOK:
		return SuccessText
	case textError:
		return ErrorText
	case textWarning:
		return WarningText
	case textAccent:
		return AccentText
	case textSelected:
		return SelectedItem
	case textCurrent:
		return CurrentItem
	}
	return PanelText
}

func styleText(t styledText) string {
	return styleForKind(t.kind).Render(t.text)
}

func wrapStyledLine(text string, width int, indent string, kind textKind) []styledText {
	if width <= 0 {
		width = 1
	}
	wrapped := ansi.Wrap(text, width, "")
	parts := strings.Split(wrapped, "\n")
	out := make([]styledText, 0, len(parts))
	for _, part := range parts {
		out = append(out, styledText{text: indent + part, kind: kind})
	}
	return out
}

func fitLine(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = strings.ReplaceAll(text, "\n", " ")
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	gap := width - ansi.StringWidth(text)
	if gap < 0 {
		gap = 0
	}
	return text + Fill.Render(strings.Repeat(" ", gap))
}

func fillWidth(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	gap := width - ansi.StringWidth(text)
	if gap < 0 {
		gap = 0
	}
	return text + Fill.Render(strings.Repeat(" ", gap))
}

func renderBorderTop(w int) string {
	if w < 2 {
		return BorderStyle.Render(strings.Repeat("─", max(w, 0)))
	}
	return BorderStyle.Render("╭" + strings.Repeat("─", w-2) + "╮")
}

func renderBorderBottom(w int) string {
	if w < 2 {
		return BorderStyle.Render(strings.Repeat("─", max(w, 0)))
	}
	return BorderStyle.Render("╰" + strings.Repeat("─", w-2) + "╯")
}

func renderContentRow(w int, text string) string {
	if w < 4 {
		return fitLine(text, w)
	}
	cw := w - 4
	return BorderStyle.Render("│") + Fill.Render(" ") + fitLine(text, cw) + Fill.Render(" ") + BorderStyle.Render("│")
}

func renderScreenRow(w int, row screenRow) string {
	if row.kind == rowDivider {
		return renderDividerRow(w, row.label, row.marker)
	}
	return renderContentRow(w, row.text)
}

func renderDividerRow(w int, label, marker string) string {
	if w < 2 {
		return BorderStyle.Render(strings.Repeat("─", max(w, 0)))
	}
	innerW := w - 2
	if innerW <= 0 {
		return BorderStyle.Render("├┤")
	}
	if label == "" && marker == "" {
		return BorderStyle.Render("├" + strings.Repeat("─", innerW) + "┤")
	}
	if label == "" {
		mw := ansi.StringWidth(marker)
		need := 1 + 1 + mw + 1 + 1
		if need > innerW {
			return BorderStyle.Render("├" + strings.Repeat("─", innerW) + "┤")
		}
		g := innerW - need
		inner := BorderStyle.Render("─"+strings.Repeat("─", g)) +
			BorderStyle.Render(" ") + Marker.Render(marker) + BorderStyle.Render(" ") +
			BorderStyle.Render("─")
		return BorderStyle.Render("├") + inner + BorderStyle.Render("┤")
	}
	mw := 0
	if marker != "" {
		mw = ansi.StringWidth(marker)
	}
	markerSection := 0
	if marker != "" {
		markerSection = mw + 2
	}
	maxLabel := innerW - 4 - markerSection
	if maxLabel < 1 {
		return renderDividerRow(w, "", marker)
	}
	if ansi.StringWidth(label) > maxLabel {
		label = ansi.Truncate(label, maxLabel, "…")
	}
	lw := ansi.StringWidth(label)
	g := innerW - 4 - lw - markerSection
	if g < 0 {
		g = 0
	}
	inner := BorderStyle.Render("─ ") + SectionTitle.Render(label) + BorderStyle.Render(" ")
	inner += BorderStyle.Render(strings.Repeat("─", g))
	if marker != "" {
		inner += BorderStyle.Render(" ") + Marker.Render(marker) + BorderStyle.Render(" ")
	}
	inner += BorderStyle.Render("─")
	return BorderStyle.Render("├") + inner + BorderStyle.Render("┤")
}
