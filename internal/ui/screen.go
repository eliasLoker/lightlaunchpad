package ui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type screenRowKind int

const (
	rowContent screenRowKind = iota
	rowDivider
)

type screenRow struct {
	kind     screenRowKind
	text     string
	label    string
	marker   string
	controls []controlSpan
}

type framePlan struct {
	w                      int
	h                      int
	header                 []screenRow
	footerH                int
	footerText             string
	footerControls         []controlSpan
	body                   []screenRow
	outputViewport         int
	envViewport            int
	drawerViewport         int
	confirmMessageViewport int
	confirmCard            controlRegion
	confirmRows            []screenRow
}

func (m Model) hasOutput() bool {
	return m.outputMode != outputHidden && len(m.output) > 0
}

func (m Model) renderDashboard(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	p := m.computeScreenPlan(w, h)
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
	if len(p.confirmRows) > 0 {
		applyConfirmOverlay(lines, p)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderTiny(w, h int) string {
	rows := make([]string, h)
	for i := range rows {
		rows[i] = Fill.Width(w).Render("")
	}
	if h > 0 && w > 0 {
		status := sanitizeText(m.tinyStatus())
		rows[0] = fillWidth(ansi.Truncate(status, w, "…"), w)
	}
	return strings.Join(rows, "\n")
}

func (m Model) computeScreenPlan(w, h int) framePlan {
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

	if p.footerH > 0 {
		layout := m.layoutHints(m.footerHints(), cw)
		p.footerText = layout.text
		p.footerControls = layout.controls
	}

	if m.outputMode == outputFullscreen && m.hasOutput() {
		p.body, p.outputViewport = m.planFullscreenBody(cw, bodyH)
		return p
	}

	switch m.drawer {
	case drawerTarget, drawerDevice:
		p.body, p.outputViewport, p.drawerViewport = m.planSelectionDrawerBody(cw, bodyH, h)
		return p
	case drawerEnvironment:
		p.body, p.outputViewport, p.envViewport = m.planEnvBody(cw, bodyH, h)
		return p
	}

	p.body, p.outputViewport = m.planMainBody(cw, bodyH, h)
	if m.confirm != nil {
		rows, viewport, cardH := m.planConfirmOverlay(cw, bodyH)
		cardW := m.confirmCardWidth(cw)
		if len(rows) > 0 {
			p.confirmRows = rows
			p.confirmMessageViewport = viewport
			p.confirmCard = controlRegion{
				x:      2 + max((cw-cardW)/2, 0),
				y:      1 + len(p.header) + max((bodyH-cardH)/2, 0),
				width:  cardW,
				height: cardH,
			}
		}
	}
	return p
}

func (m Model) planFullscreenBody(cw, bodyH int) ([]screenRow, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0
	}
	div, content, viewport := m.outputBlock(cw, bodyH)
	rows = append(rows, div)
	rows = append(rows, content...)
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	return rows, viewport
}

func (m Model) mainActionRows(cw, bodyH, h int, ready []styledText) []screenRow {
	reserve := min(len(ready), 3)
	if m.hasOutput() {
		reserve += 2
	}
	actionBudget := bodyH - reserve
	if actionBudget < 1 {
		actionBudget = 1
	}
	return m.actionRowsFor(cw, h, actionBudget)
}

func (m Model) mainReadyHeight(remaining, readyLen int, hasOut bool) int {
	if remaining <= 0 {
		return 0
	}
	readyH := min(readyLen, remaining)
	if hasOut && remaining-readyH < 2 && remaining >= 3 {
		readyH = min(1, remaining)
	}
	return readyH
}

func (m Model) mainContentHeight(cw, bodyH, h int) int {
	ready := m.readinessRows(cw)
	actions := m.mainActionRows(cw, bodyH, h, ready)
	actionsShown := min(len(actions), bodyH)
	remaining := bodyH - actionsShown
	readyH := m.mainReadyHeight(remaining, len(ready), m.hasOutput())
	return actionsShown + readyH
}

func (m Model) planSelectionDrawerBody(cw, bodyH, h int) ([]screenRow, int, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0, 0
	}
	var content []styledText
	cursorRow := -1
	var label string
	if m.drawer == drawerTarget {
		content, cursorRow, label = m.targetDrawerContent(cw)
	} else {
		content, cursorRow, label = m.deviceDrawerContent(cw)
	}

	hasOut := m.hasOutput()
	drawerBlock := m.mainContentHeight(cw, bodyH, h)
	if drawerBlock < 2 {
		drawerBlock = min(bodyH, 2)
	}
	outBlock := 0
	if hasOut {
		drawerBlock = min(drawerBlock, bodyH)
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
		visible = content[start:min(start+viewport, len(content))]
	} else {
		visible = nil
	}
	aboveCount := start
	belowCount := max(len(content)-(start+viewport), 0)
	rows = append(rows, screenRow{kind: rowDivider, label: label, marker: drawerOverflowMarker(aboveCount, belowCount)})
	for i, line := range visible {
		row := screenRow{kind: rowContent}
		row.text = styleText(line)
		if id, ok := m.drawerRowControl(m.drawer, start+i); ok {
			row.controls = []controlSpan{{id: id, x: 0, width: cw}}
			if visual := m.visualFor(id); visual != controlIdle {
				line.kind = drawerRowVisualKind(visual)
				row.text = renderStyledRow(line, cw)
			}
		}
		rows = append(rows, row)
	}
	for len(rows) < drawerBlock {
		rows = append(rows, screenRow{kind: rowContent})
	}

	outBlock = m.fitOutputBlock(cw, outBlock)
	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent})
			}
		}
		div, contentRows, viewport := m.outputBlock(cw, outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport, viewport
}

func (m Model) drawerRowControl(drawer drawerKind, index int) (controlID, bool) {
	switch drawer {
	case drawerTarget:
		entries := m.targetDrawerEntries()
		if index < 0 || index >= len(entries) || !entries[index].selectable {
			return controlID{}, false
		}
		return targetRowControlID(entries[index]), true
	case drawerDevice:
		if index < 0 || index >= len(m.runTargets) {
			return controlID{}, false
		}
		return deviceRowControlID(m.runTargets[index]), true
	}
	return controlID{}, false
}

func renderStyledRow(line styledText, width int) string {
	style := styleForKind(line.kind)
	gap := max(width-ansi.StringWidth(line.text), 0)
	return style.Render(line.text) + style.Render(strings.Repeat(" ", gap))
}

func drawerRowVisualKind(visual controlVisual) textKind {
	if visual == controlPressed {
		return textPressed
	}
	return textHover
}

func (m Model) planEnvBody(cw, bodyH, h int) ([]screenRow, int, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0, 0
	}
	ready := m.readinessRows(cw)
	actions := m.mainActionRows(cw, bodyH, h, ready)
	actionsShown := min(len(actions), bodyH)
	for i := 0; i < actionsShown; i++ {
		row := actions[i]
		row.controls = nil
		rows = append(rows, row)
	}
	remaining := bodyH - actionsShown
	if remaining <= 0 {
		return rows, 0, 0
	}
	envLines := m.environmentRows(cw)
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
	outBlock = m.fitOutputBlock(cw, outBlock)
	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent})
			}
		}
		div, contentRows, viewport := m.outputBlock(cw, outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport, viewport
}

func (m Model) planMainBody(cw, bodyH, h int) ([]screenRow, int) {
	rows := make([]screenRow, 0, bodyH)
	if bodyH <= 0 {
		return rows, 0
	}
	ready := m.readinessRows(cw)
	reserve := min(len(ready), 3)
	if m.hasOutput() {
		reserve += 2
	}
	actionBudget := bodyH - reserve
	if actionBudget < 1 {
		actionBudget = 1
	}
	actions := m.actionRowsFor(cw, h, actionBudget)
	actionsShown := min(len(actions), bodyH)
	for i := 0; i < actionsShown; i++ {
		rows = append(rows, actions[i])
	}
	remaining := bodyH - actionsShown
	if remaining <= 0 {
		return rows, 0
	}
	hasOut := m.hasOutput()
	readyH := 0
	outBlock := 0
	if hasOut {
		readyH = m.mainReadyHeight(remaining, len(ready), true)
		outAvail := remaining - readyH
		if outAvail >= 2 {
			if m.outputMode == outputExpanded {
				outBlock = outAvail
			} else {
				outBlock = min(3, outAvail)
			}
		}
	} else {
		readyH = m.mainReadyHeight(remaining, len(ready), false)
	}
	for i := 0; i < readyH; i++ {
		rows = append(rows, screenRow{kind: rowContent, text: styleText(ready[i])})
	}
	outBlock = m.fitOutputBlock(cw, outBlock)
	outViewport := 0
	if outBlock >= 2 {
		if m.outputMode == outputCompact {
			blank := bodyH - len(rows) - outBlock
			for i := 0; i < blank; i++ {
				rows = append(rows, screenRow{kind: rowContent})
			}
		}
		div, contentRows, viewport := m.outputBlock(cw, outBlock)
		outViewport = viewport
		rows = append(rows, div)
		rows = append(rows, contentRows...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows, outViewport
}

func (m Model) drawerViewportRows() int {
	w, h := m.screenSize()
	return m.computeScreenPlan(w, h).drawerViewport
}

func (m Model) outputViewportHeight() int {
	w, h := m.screenSize()
	p := m.computeScreenPlan(w, h)
	return p.outputViewport
}

func (m Model) environmentViewportHeight() int {
	w, h := m.screenSize()
	p := m.computeScreenPlan(w, h)
	return p.envViewport
}

func (m Model) contentWidth() int {
	w, _ := m.screenSize()
	return max(w-4, 2)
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

func drawerOverflowMarker(above, below int) string {
	parts := make([]string, 0, 2)
	if above > 0 {
		parts = append(parts, "▲ "+strconv.Itoa(above))
	}
	if below > 0 {
		parts = append(parts, "▼ "+strconv.Itoa(below))
	}
	return strings.Join(parts, " ")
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

type infoLine struct {
	text string
	kind textKind
}

func infoBorderStyle(tone textKind) lipgloss.Style {
	switch tone {
	case textOK:
		return InfoBorderOK
	case textWarning:
		return InfoBorderWarning
	case textError:
		return InfoBorderError
	}
	return InfoBorder
}

func infoKindStyle(kind textKind) lipgloss.Style {
	switch kind {
	case textMuted:
		return InfoMuted
	case textOK:
		return InfoOK
	case textError:
		return InfoError
	case textWarning:
		return InfoWarning
	case textAccent:
		return InfoAccent
	}
	return InfoText
}

func renderInfoBox(width int, tone textKind, lines []infoLine) []string {
	if len(lines) == 0 {
		return nil
	}
	if width < 8 {
		out := make([]string, 0, len(lines))
		for _, line := range lines {
			out = append(out, styleText(styledText{text: line.text, kind: line.kind}))
		}
		return out
	}
	innerW := width - 4
	border := infoBorderStyle(tone)
	rows := []string{border.Render("╭" + strings.Repeat("─", width-2) + "╮")}
	for _, line := range lines {
		wrapped := strings.Split(ansi.Wrap(sanitizeText(line.text), innerW, ""), "\n")
		for _, part := range wrapped {
			gap := max(innerW-ansi.StringWidth(part), 0)
			row := border.Render("│") +
				InfoBase.Render(" ") +
				infoKindStyle(line.kind).Render(part) +
				InfoBase.Render(strings.Repeat(" ", gap+1)) +
				border.Render("│")
			rows = append(rows, row)
		}
	}
	rows = append(rows, border.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return rows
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
	inner += BorderStyle.Render(strings.Repeat("─", max(g, 0)))
	if marker != "" {
		inner += BorderStyle.Render(" ") + Marker.Render(marker) + BorderStyle.Render(" ")
	}
	inner += BorderStyle.Render("─")
	return BorderStyle.Render("├") + inner + BorderStyle.Render("┤")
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

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
