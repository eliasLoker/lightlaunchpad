package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type actionGroupKind int

const (
	groupTarget actionGroupKind = iota
	groupProject
	groupMaintenance
)

type actionGroupSpec struct {
	kind  actionGroupKind
	label string
	specs []actionSpec
}

type actionLayoutMode int

const (
	actionLayoutCompact actionLayoutMode = iota
	actionLayoutMixed
	actionLayoutFull
)

func actionGroupOf(a actionKind) actionGroupKind {
	switch a {
	case actionSync, actionBuild, actionRun, actionStop:
		return groupTarget
	case actionTests, actionADBTools, actionCLITools:
		return groupProject
	default:
		return groupMaintenance
	}
}

func (m Model) actionGroups() []actionGroupSpec {
	specs := m.actionSpecs()
	groups := []actionGroupSpec{
		{kind: groupTarget, label: actionGroupTargetLabel},
		{kind: groupProject, label: actionGroupProjectLabel},
		{kind: groupMaintenance, label: actionGroupMaintenanceLabel},
	}
	for _, spec := range specs {
		kind := actionGroupOf(spec.action)
		for i := range groups {
			if groups[i].kind == kind {
				groups[i].specs = append(groups[i].specs, spec)
				break
			}
		}
	}
	out := groups[:0]
	for _, group := range groups {
		if len(group.specs) > 0 {
			out = append(out, group)
		}
	}
	return out
}

func actionMode(cw, h int) actionLayoutMode {
	if cw >= 80 && h >= 30 {
		return actionLayoutFull
	}
	if cw >= 72 && h >= 22 {
		return actionLayoutMixed
	}
	return actionLayoutCompact
}

func (m Model) actionLines(cw, h int) []string {
	rows := m.actionRows(cw, h)
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}
	return lines
}

func (m Model) actionRows(cw, h int) []screenRow {
	return m.actionRowsFor(cw, h, max(h-2, 0))
}

func (m Model) actionRowsFor(cw, h, bodyH int) []screenRow {
	groups := m.actionGroups()
	if len(groups) == 0 {
		return []screenRow{{kind: rowContent}}
	}
	mode := actionMode(cw, h)
	blocks := make([][]screenRow, 0, len(groups))
	for _, group := range groups {
		if mode == actionLayoutFull || (mode == actionLayoutMixed && group.kind == groupTarget) {
			blocks = append(blocks, m.framedGroupBlock(group, cw))
			continue
		}
		blocks = append(blocks, m.inlineGroupBlock(group, cw))
	}
	gapped := false
	for len(blocks) > 1 && actionBlocksHeight(blocks, gapped) > bodyH {
		blocks = blocks[:len(blocks)-1]
	}
	return flattenActionBlocks(blocks, gapped)
}

func actionBlocksHeight(blocks [][]screenRow, gapped bool) int {
	height := 0
	for i, rows := range blocks {
		height += len(rows)
		if gapped && i < len(blocks)-1 {
			height++
		}
	}
	return height
}

func flattenActionBlocks(blocks [][]screenRow, gapped bool) []screenRow {
	var rows []screenRow
	for i, block := range blocks {
		rows = append(rows, block...)
		if gapped && i < len(blocks)-1 {
			rows = append(rows, screenRow{kind: rowContent})
		}
	}
	return rows
}

func groupPanelStyle(kind actionGroupKind) lipgloss.Style {
	switch kind {
	case groupProject:
		return GroupPanelProject
	case groupMaintenance:
		return GroupPanelMaintenance
	}
	return GroupPanelTarget
}

func groupButtonStyle(kind actionGroupKind) lipgloss.Style {
	switch kind {
	case groupProject:
		return GroupButtonProject
	case groupMaintenance:
		return GroupButtonMaintenance
	}
	return GroupButtonTarget
}

func groupButtonBackground(kind actionGroupKind) color.Color {
	switch kind {
	case groupProject:
		return GroupButtonProjectBg
	case groupMaintenance:
		return GroupButtonMaintenanceBg
	}
	return GroupButtonTargetBg
}

func groupFrameStyles(kind actionGroupKind) (lipgloss.Style, lipgloss.Style) {
	switch kind {
	case groupProject:
		return GroupFrameProject, GroupTitleProject
	case groupMaintenance:
		return GroupFrameMaintenance, GroupTitleMaintenance
	}
	return GroupFrameTarget, GroupTitleTarget
}

func framedGroupTop(label string, frameW int, border, title lipgloss.Style) string {
	innerW := max(frameW-2, 0)
	labelW := ansi.StringWidth(label)
	remaining := innerW - labelW - 3
	if remaining < 0 {
		label = ansi.Truncate(label, max(innerW-3, 0), "…")
		labelW = ansi.StringWidth(label)
		remaining = max(innerW-labelW-3, 0)
	}
	return border.Render("╭─ ") + title.Render(label) + border.Render(" "+strings.Repeat("─", remaining)+"╮")
}

func (m Model) framedGroupBlock(group actionGroupSpec, cw int) []screenRow {
	const indent = "  "
	const gapW = 2
	frameW := max(cw-2, 8)
	innerW := max(frameW-2, 6)
	contentW := max(innerW-2, 4)
	colW := max((contentW-2*gapW)/3, 1)
	leftover := contentW - 3*colW - 2*gapW
	widths := [3]int{colW, colW, colW}
	border, title := groupFrameStyles(group.kind)
	panel := groupPanelStyle(group.kind)
	rows := make([]screenRow, 0, 5)
	rows = append(rows, screenRow{
		kind: rowContent,
		text: indent + framedGroupTop(group.label, frameW, border, title),
	})
	indentW := ansi.StringWidth(indent)
	for line := 0; line < 3; line++ {
		var b strings.Builder
		b.WriteString(indent)
		b.WriteString(border.Render("│"))
		b.WriteString(panel.Render(" "))
		x := indentW + 1 + 1
		controls := []controlSpan{}
		for col := 0; col < 3; col++ {
			if col > 0 {
				b.WriteString(panel.Render(strings.Repeat(" ", gapW)))
				x += gapW
			}
			if col < len(group.specs) {
				spec := group.specs[col]
				b.WriteString(m.renderGroupCell(spec, group.kind, widths[col], line))
				controls = append(controls, controlSpan{
					id:    actionControlID(spec.action),
					x:     x,
					width: widths[col],
				})
			} else {
				b.WriteString(panel.Render(strings.Repeat(" ", widths[col])))
			}
			x += widths[col]
		}
		b.WriteString(panel.Render(strings.Repeat(" ", 1+leftover)))
		b.WriteString(border.Render("│"))
		rows = append(rows, screenRow{kind: rowContent, text: b.String(), controls: controls})
	}
	rows = append(rows, screenRow{
		kind: rowContent,
		text: indent + border.Render("╰"+strings.Repeat("─", innerW)+"╯"),
	})
	return rows
}

type groupTilePalette struct {
	base     lipgloss.Style
	key      lipgloss.Style
	label    lipgloss.Style
	subtitle lipgloss.Style
	status   lipgloss.Style
}

func (m Model) groupTilePalette(spec actionSpec, group actionGroupKind, tone textKind) groupTilePalette {
	buttonBg := groupButtonBackground(group)
	p := groupTilePalette{
		base:     GroupButtonTarget,
		key:      TileKeyPrimary,
		label:    GroupLabelTarget,
		subtitle: GroupSubtitleTarget,
		status:   GroupStatusTarget,
	}
	switch group {
	case groupProject:
		p.base = GroupButtonProject
		p.key = TileKeyProject
		p.label = TileLabelProject
		p.subtitle = TileSubtitleProject
		p.status = TileStatusProject
	case groupMaintenance:
		p.base = GroupButtonMaintenance
		p.key = TileKeyMaintenance
		p.label = TileLabelMaintenance
		p.subtitle = TileSubtitleMaintenance
		p.status = TileStatusMaintenance
	}
	switch {
	case spec.disabled:
		p.key = TileKeyDisabled
		p.label = TileLabelDisabled.Background(buttonBg)
		p.subtitle = TileSubtitleDisabled.Background(buttonBg)
		p.status = TileStatusDisabled.Background(buttonBg)
	case spec.status == actionRunning:
		p.base = TileRunning
		p.key = TileRunningKey
		p.label = TileRunning
		p.subtitle = TileSubtitleRunning
		p.status = TileRunningStatus
	case spec.status == actionSuccess:
		p.key = TileKeySuccess
		p.status = tileStatusStyle(textOK).Background(buttonBg)
	case spec.status == actionFailure:
		p.key = TileKeyFail
		p.status = tileStatusStyle(textError).Background(buttonBg)
	case spec.status == actionCanceled:
		p.key = TileKeyCancel
		p.status = tileStatusStyle(textWarning).Background(buttonBg)
	default:
		if tone != textMuted {
			p.status = tileStatusStyle(tone).Background(buttonBg)
		}
	}
	switch spec.visual {
	case controlHovered:
		p.key = TileKeyHover
		p.label = TileLabelHover.Background(buttonBg)
		p.subtitle = TileSubtitleHover.Background(buttonBg)
		p.status = TileStatusHover.Background(buttonBg)
	case controlPressed:
		p.base = lipgloss.NewStyle().Foreground(Foreground).Background(HoverVioletDeep)
		p.key = TileKeyPressed
		p.label = TileLabelPressed
		p.subtitle = TileSubtitlePressed
		p.status = TileStatusPressed
	}
	return p
}

func (m Model) renderGroupCell(spec actionSpec, group actionGroupKind, width, line int) string {
	status, tone := m.actionStatusLine(spec)
	p := m.groupTilePalette(spec, group, tone)
	var content string
	switch line {
	case 0:
		keycap := tileKeycap(spec.key)
		label := strings.ToUpper(spec.label)
		content = " " + p.key.Render(keycap) + " " + p.label.Render(label)
		if ansi.StringWidth(content) > width {
			content = p.key.Render(keycap) + " " + p.label.Render(label)
		}
		if ansi.StringWidth(content) > width {
			content = p.key.Render(keycap) + p.label.Render(label)
		}
	case 1:
		content = " " + p.subtitle.Render(spec.subtitle)
	default:
		content = " " + p.status.Render(status)
	}
	return fillTile(content, width, p.base)
}

func inlineGroupIndent(cw int) string {
	if cw < 46 {
		return ""
	}
	return "  "
}

func compactGroupButtons(specs []actionSpec, kind actionGroupKind, budget, gapW int) ([]string, []int, int) {
	buttons := make([]string, len(specs))
	widths := make([]int, len(specs))
	total := 0
	for i, spec := range specs {
		buttons[i] = renderCompactButtonForGroup(spec, kind, budget)
		widths[i] = ansi.StringWidth(buttons[i])
		total += widths[i]
	}
	if len(buttons) > 1 {
		total += gapW * (len(buttons) - 1)
	}
	return buttons, widths, total
}

func (m Model) inlineGroupBlock(group actionGroupSpec, cw int) []screenRow {
	indent := inlineGroupIndent(cw)
	indentW := ansi.StringWidth(indent)
	title := groupTitleStyle(group.kind)
	labelW := ansi.StringWidth(group.label)
	gapW := 2
	separateLabel := cw < 46
	budget := cw - indentW - labelW - gapW
	if separateLabel {
		budget = cw - indentW
	}
	budget = max(budget, 8)
	specs := group.specs
	buttons, widths, total := compactGroupButtons(specs, group.kind, budget, gapW)
	if group.kind == groupProject {
		for len(specs) > 1 && total > budget {
			specs = specs[:len(specs)-1]
			buttons, widths, total = compactGroupButtons(specs, group.kind, budget, gapW)
		}
	}
	singleLine := total <= budget || group.kind == groupProject
	rows := []screenRow{}
	if separateLabel {
		rows = append(rows, screenRow{
			kind: rowContent,
			text: indent + title.Render(group.label),
		})
	}
	linePrefix := func(first bool) (string, int) {
		if separateLabel {
			return indent, indentW
		}
		if first {
			prefix := indent + title.Render(group.label) + "  "
			return prefix, indentW + labelW + gapW
		}
		return indent + strings.Repeat(" ", labelW+gapW), indentW + labelW + gapW
	}
	if singleLine {
		prefix, x := linePrefix(true)
		var b strings.Builder
		b.WriteString(prefix)
		controls := make([]controlSpan, 0, len(specs))
		for i, spec := range specs {
			if i > 0 {
				b.WriteString(Fill.Render(strings.Repeat(" ", gapW)))
				x += gapW
			}
			b.WriteString(buttons[i])
			controls = append(controls, controlSpan{
				id:    actionControlID(spec.action),
				x:     x,
				width: widths[i],
			})
			x += widths[i]
		}
		rows = append(rows, screenRow{kind: rowContent, text: b.String(), controls: controls})
		return rows
	}
	for i, spec := range specs {
		prefix, x := linePrefix(i == 0)
		rows = append(rows, screenRow{
			kind: rowContent,
			text: prefix + buttons[i],
			controls: []controlSpan{{
				id:    actionControlID(spec.action),
				x:     x,
				width: widths[i],
			}},
		})
	}
	return rows
}

func groupTitleStyle(kind actionGroupKind) lipgloss.Style {
	_, title := groupFrameStyles(kind)
	return title
}

func (m Model) singleTileRows(spec actionSpec, id controlID, cw int) []screenRow {
	indent := "  "
	tw := min(26, cw-2)
	if tw < 10 {
		indent = ""
		tw = max(cw, 8)
	}
	indentW := ansi.StringWidth(indent)
	tile := m.renderTile(spec, tw)
	rows := make([]screenRow, len(tile))
	for i := range tile {
		rows[i] = screenRow{
			kind:     rowContent,
			text:     indent + tile[i],
			controls: []controlSpan{{id: id, x: indentW, width: tw}},
		}
	}
	return rows
}

func (m Model) renderTile(spec actionSpec, width int) []string {
	if width < 8 {
		return []string{renderCompactButton(spec)}
	}
	innerW := width - 2
	borderStyle := TileBorderPrimary
	baseStyle := TileBase
	keyStyle := TileKeyPrimary
	labelStyle := TileLabel
	subtitleStyle := TileSubtitle
	statusStyle := TileStatusBlue

	switch {
	case spec.disabled:
		borderStyle = TileBorderDisabled
		keyStyle = TileKeyDisabled
		labelStyle = TileLabelDisabled
		subtitleStyle = TileSubtitleDisabled
		statusStyle = TileStatusDisabled
	case spec.status == actionRunning:
		borderStyle = TileBorderRunning
		baseStyle = TileRunning
		keyStyle = TileRunningKey
		labelStyle = TileRunning
		subtitleStyle = TileSubtitleRunning
		statusStyle = TileRunningStatus
	case spec.status == actionSuccess:
		borderStyle = TileBorderSuccess
		keyStyle = TileKeySuccess
		labelStyle = TileLabel
		statusStyle = TileStatusGreen
	case spec.status == actionFailure:
		borderStyle = TileBorderFail
		keyStyle = TileKeyFail
		labelStyle = TileLabel
		statusStyle = TileStatusRed
	case spec.status == actionCanceled:
		borderStyle = TileBorderCancel
		keyStyle = TileKeyCancel
		labelStyle = TileLabel
		statusStyle = TileStatusOrange
	case spec.action == actionRefresh || spec.action == actionCLITools || spec.action == actionADBTools || spec.action == actionTests || spec.action == actionStopDaemon:
		borderStyle = TileBorderSecondary
		keyStyle = TileKeySecondary
		labelStyle = TileLabelSecondary
		statusStyle = TileStatusMuted
	}
	status, tone := m.actionStatusLine(spec)
	if spec.status != actionRunning && !spec.disabled {
		statusStyle = tileStatusStyle(tone)
	}
	if (spec.action == actionRefresh || spec.action == actionCLITools || spec.action == actionADBTools || spec.action == actionTests || spec.action == actionStopDaemon) && spec.status == actionIdle && !spec.disabled {
		statusStyle = TileStatusMuted
	}
	switch spec.visual {
	case controlHovered:
		borderStyle = TileBorderHover
		keyStyle = TileKeyHover
		labelStyle = TileLabelHover
		subtitleStyle = TileSubtitleHover
		statusStyle = TileStatusHover
	case controlPressed:
		borderStyle = TileBorderPressed
		keyStyle = TileKeyPressed
		labelStyle = TileLabelPressed
		subtitleStyle = TileSubtitlePressed
		statusStyle = TileStatusPressed
	}

	keycap := tileKeycap(spec.key)
	label := strings.ToUpper(spec.label)
	row1 := " " + keyStyle.Render(keycap) + " " + labelStyle.Render(label)
	if ansi.StringWidth(row1) > innerW {
		row1 = keyStyle.Render(keycap) + " " + labelStyle.Render(label)
	}
	if ansi.StringWidth(row1) > innerW {
		row1 = keyStyle.Render(keycap) + labelStyle.Render(label)
	}
	row2 := " " + subtitleStyle.Render(spec.subtitle)
	row3 := " " + statusStyle.Render(status)
	borderTop := borderStyle.Render("╭" + strings.Repeat("─", innerW) + "╮")
	borderBottom := borderStyle.Render("╰" + strings.Repeat("─", innerW) + "╯")
	borderSide := borderStyle.Render("│")
	return []string{
		borderTop,
		borderSide + fillTile(row1, innerW, baseStyle) + borderSide,
		borderSide + fillTile(row2, innerW, baseStyle) + borderSide,
		borderSide + fillTile(row3, innerW, baseStyle) + borderSide,
		borderBottom,
	}
}
