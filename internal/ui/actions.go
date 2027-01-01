package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
)

type actionSpec struct {
	action         actionKind
	key            string
	label          string
	subtitle       string
	status         actionStatus
	disabled       bool
	visual         controlVisual
	statusText     string
	statusTextKind textKind
}

func actionKey(a actionKind) string {
	switch a {
	case actionSync:
		return "s"
	case actionBuild:
		return "b"
	case actionRun:
		return "r"
	case actionStop:
		return "esc"
	case actionRefresh:
		return "d"
	case actionCLITools:
		return "c"
	case actionTests:
		return "T"
	}
	return ""
}

func (m Model) actionKinds() []actionKind {
	if m.running && len(m.frozenActions) > 0 {
		return append([]actionKind(nil), m.frozenActions...)
	}
	if !m.projectModel.TargetValid(m.selection) {
		kinds := []actionKind{actionSync}
		if m.showTestsTile() {
			kinds = append(kinds, actionTests)
		}
		if m.showCLIToolsTile() {
			kinds = append(kinds, actionCLITools)
		}
		return kinds
	}
	runAction := actionRun
	if m.selection.Platform == project.PlatformDesktop && m.desktopRunning() {
		runAction = actionStop
	}
	kinds := []actionKind{actionSync, actionBuild, runAction, actionRefresh}
	if m.showTestsTile() {
		kinds = append(kinds, actionTests)
	}
	if m.showCLIToolsTile() {
		kinds = append(kinds, actionCLITools)
	}
	return kinds
}

func (m *Model) freezeActions() {
	if len(m.frozenActions) == 0 {
		m.frozenActions = m.actionKinds()
	}
}

func (m Model) actionState(a actionKind) (actionStatus, string) {
	key := keyForSelection(m.selection)
	switch a {
	case actionSync:
		if st := m.targetStates[key]; st != nil {
			return st.status, st.summary
		}
	case actionRefresh:
		if st := m.refreshStates[key]; st != nil {
			return st.status, st.summary
		}
	case actionBuild:
		if st := m.buildStates[key]; st != nil {
			return st.status, st.summary
		}
	case actionRun:
		if m.selection.Platform == project.PlatformDesktop {
			if st := m.desktopStates[key]; st != nil {
				return st.status, st.summary
			}
		} else if st := m.runStates[key]; st != nil {
			return st.status, st.summary
		}
	case actionStop:
		return actionRunning, actionStopRunningSummary
	case actionTests:
		return testsActionStatus(m.testState.lastStatus), ""
	}
	return actionIdle, ""
}

func (m Model) actionSpecFor(a actionKind) actionSpec {
	spec := actionSpec{
		action:   a,
		key:      actionKey(a),
		label:    actionShortLabel(a),
		subtitle: m.actionSubtitle(a),
	}
	if m.running {
		if m.activeAction() == a {
			spec.status = actionRunning
		} else {
			spec.disabled = true
		}
		return spec
	}
	if ok, _ := m.actionAvailability(a); !ok {
		spec.disabled = true
		return spec
	}
	spec.status, _ = m.actionState(a)
	return spec
}

func (m Model) actionSpecs() []actionSpec {
	kinds := m.actionKinds()
	specs := make([]actionSpec, 0, len(kinds))
	for _, kind := range kinds {
		spec := m.actionSpecFor(kind)
		spec.visual = m.visualFor(actionControlID(kind))
		specs = append(specs, spec)
	}
	return specs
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
	if h >= 16 && cw >= 72 {
		return m.actionTileRows(cw, h)
	}
	return m.actionCompactRows(cw)
}

func (m Model) actionTileRows(cw, h int) []screenRow {
	specs := m.actionSpecs()
	if len(specs) == 1 {
		return m.singleTileRows(specs[0], actionControlID(specs[0].action), cw)
	}
	if len(specs) != 4 && len(specs) != 5 && len(specs) != 6 {
		return m.actionCompactRows(cw)
	}
	if len(specs) == 6 {
		if cw < 100 || h < 30 {
			return m.actionCompactRows(cw)
		}
		width := (cw - 2 - 4) / 3
		rows := m.tileGrid(specs[:3], width, width, width)
		rows = append(rows, m.tileGrid(specs[3:], width, width, width)...)
		return rows
	}
	secondary := len(specs) - 3
	secW := 23
	if cw < 76 || secondary > 1 {
		secW = 19
	}
	primaryW := (cw - 2 - (len(specs)-1)*2 - secondary*secW) / 3
	if len(specs) == 5 && primaryW < 16 {
		secW4 := 23
		if cw < 76 {
			secW4 = 19
		}
		primaryW4 := (cw - 2 - 3*2 - secW4) / 3
		leftover := cw - 2 - 3*2 - secW4 - 3*primaryW4
		if leftover > 0 {
			secW4 += leftover
		}
		rows := m.tileGrid(specs[:4], primaryW4, primaryW4, primaryW4, secW4)
		spec := specs[4]
		button := renderCompactButton(spec)
		indent := "  "
		rows = append(rows, screenRow{
			kind: rowContent,
			text: indent + button,
			controls: []controlSpan{{
				id:    actionControlID(spec.action),
				x:     ansi.StringWidth(indent),
				width: ansi.StringWidth(button),
			}},
		})
		return rows
	}
	if primaryW < 16 {
		return m.actionCompactRows(cw)
	}
	leftover := cw - 2 - (len(specs)-1)*2 - secondary*secW - 3*primaryW
	if leftover > 0 {
		secW += leftover / secondary
	}
	widths := []int{primaryW, primaryW, primaryW}
	for i := 0; i < secondary; i++ {
		widths = append(widths, secW)
	}
	return m.tileGrid(specs, widths...)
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

func (m Model) tileGrid(specs []actionSpec, widths ...int) []screenRow {
	indent := "  "
	gap := "  "
	gapW := 2
	tiles := make([][]string, len(specs))
	height := 0
	for i, spec := range specs {
		tiles[i] = m.renderTile(spec, widths[i])
		if len(tiles[i]) > height {
			height = len(tiles[i])
		}
	}
	indentW := ansi.StringWidth(indent)
	rows := make([]screenRow, height)
	for row := 0; row < height; row++ {
		line := indent
		x := indentW
		controls := []controlSpan{}
		for i := range tiles {
			if i > 0 {
				line += Fill.Render(gap)
				x += gapW
			}
			content := ""
			if row < len(tiles[i]) {
				content = tiles[i][row]
				controls = append(controls, controlSpan{
					id:    actionControlID(specs[i].action),
					x:     x,
					width: widths[i],
				})
			}
			line += fitLine(content, widths[i])
			x += widths[i]
		}
		rows[row] = screenRow{kind: rowContent, text: line, controls: controls}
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
	case spec.action == actionRefresh || spec.action == actionCLITools || spec.action == actionTests:
		borderStyle = TileBorderSecondary
		keyStyle = TileKeySecondary
		labelStyle = TileLabelSecondary
		statusStyle = TileStatusMuted
	}
	status, tone := m.actionStatusLine(spec)
	if spec.status != actionRunning && !spec.disabled {
		statusStyle = tileStatusStyle(tone)
	}
	if (spec.action == actionRefresh || spec.action == actionCLITools || spec.action == actionTests) && spec.status == actionIdle && !spec.disabled {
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

func tileKeycap(key string) string {
	return "[" + strings.ToUpper(key) + "]"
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

func (m Model) actionStatusLine(spec actionSpec) (string, textKind) {
	if spec.statusText != "" {
		return spec.statusText, spec.statusTextKind
	}
	if spec.disabled {
		if m.running {
			return tileStatusLocked, textMuted
		}
		return tileStatusBlocked, textMuted
	}
	if spec.action == actionStop {
		return tileStatusStopRunning, textWarning
	}
	switch spec.status {
	case actionRunning:
		return tileStatusRunning, textWarning
	case actionSuccess:
		switch spec.action {
		case actionSync:
			return tileStatusSynced, textOK
		case actionBuild:
			return tileStatusBuilt, textOK
		case actionRun:
			if m.selection.Platform == project.PlatformDesktop {
				return tileStatusExited, textOK
			}
			return tileStatusLaunched, textOK
		case actionRefresh:
			return tileStatusRefreshed, textOK
		case actionTests:
			return tileStatusTestsPassed, textOK
		}
		return tileStatusDone, textOK
	case actionFailure:
		return tileStatusFailed, textError
	case actionCanceled:
		return tileStatusCancelled, textWarning
	}
	switch spec.action {
	case actionSync:
		if len(m.projectModel.Modules) == 0 {
			return tileStatusDiscover, textAccent
		}
		return tileStatusNeedsSync, textWarning
	case actionBuild:
		return tileStatusNotBuilt, textMuted
	case actionRun:
		return m.runTileStatus()
	case actionRefresh:
		return tileStatusNotRefreshed, textMuted
	case actionCLITools:
		return m.cliTileStatus()
	case actionTests:
		return tileStatusTestsNotRun, textMuted
	}
	return tileStatusReady, textAccent
}

func (m Model) cliTileStatus() (string, textKind) {
	if !m.cliChecked {
		return tileStatusCLINotChecked, textMuted
	}
	switch m.cliReport.Status {
	case androidcli.StatusFound:
		return tileStatusCLIFound, textOK
	case androidcli.StatusUnsupported:
		return tileStatusCLIUnsupported, textError
	}
	return tileStatusCLIMissing, textError
}

func (m Model) runTileStatus() (string, textKind) {
	if m.selection.Platform == project.PlatformDesktop {
		if m.desktopRun != nil {
			return tileStatusStopRunning, textWarning
		}
		return tileStatusReady, textAccent
	}
	if item, ok := m.readyRunItem(); ok {
		return "● " + runItemDisplayName(item), textAccent
	}
	if len(m.readyDeviceIndexes()) > 1 {
		return tileStatusChooseDevice, textWarning
	}
	if len(m.runTargets) > 0 {
		return tileStatusNoReadyDevice, textWarning
	}
	return tileStatusNoDevice, textError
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

func (m Model) actionCompactRows(cw int) []screenRow {
	specs := m.actionSpecs()
	indent := "  "
	gap := "  "
	if cw < 46 {
		indent = ""
	}
	indentW := ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	rows := []screenRow{}
	controls := []controlSpan{}
	cur := indent
	curW := indentW
	has := false
	flush := func() {
		rows = append(rows, screenRow{kind: rowContent, text: cur, controls: controls})
		cur = indent
		curW = indentW
		has = false
		controls = nil
	}
	for _, spec := range specs {
		btn := renderCompactButton(spec)
		bw := ansi.StringWidth(btn)
		if has && curW+gapW+bw > cw {
			flush()
		}
		if has {
			cur += Fill.Render(gap)
			curW += gapW
		}
		controls = append(controls, controlSpan{
			id:    actionControlID(spec.action),
			x:     curW,
			width: bw,
		})
		cur += btn
		curW += bw
		has = true
	}
	if has {
		flush()
	}
	if len(rows) == 0 {
		rows = append(rows, screenRow{kind: rowContent})
	}
	return rows
}

func renderCompactButton(spec actionSpec) string {
	keyStyle := CompactKeyPrimary
	btnStyle := CompactBtnPrimary
	label := compactButtonLabel(spec)
	switch {
	case spec.disabled:
		keyStyle = CompactKeyDisabled
		btnStyle = CompactBtnDisabled
	case spec.action == actionStop:
		keyStyle = CompactKeyStop
		btnStyle = CompactBtnStop
	case spec.status == actionRunning:
		keyStyle = CompactKeyRunning
		btnStyle = CompactBtnRunning
	case spec.status == actionSuccess:
		keyStyle = CompactKeySuccess
		btnStyle = CompactBtnSuccess
	case spec.status == actionFailure:
		keyStyle = CompactKeyFail
		btnStyle = CompactBtnFail
	case spec.status == actionCanceled:
		keyStyle = CompactKeyCancel
		btnStyle = CompactBtnCancel
	case spec.action == actionRefresh || spec.action == actionCLITools || spec.action == actionTests:
		keyStyle = CompactKeySecondary
		btnStyle = CompactBtnSecondary
	}
	if spec.visual == controlHovered {
		keyStyle = CompactKeyHover
		btnStyle = CompactBtnHover
	}
	if spec.visual == controlPressed {
		keyStyle = CompactKeyPressed
		btnStyle = CompactBtnPressed
	}
	return keyStyle.Render(tileKeycap(spec.key)) + btnStyle.Render(" "+label+" ")
}

func compactButtonLabel(spec actionSpec) string {
	base := strings.ToUpper(spec.label)
	switch spec.action {
	case actionRefresh:
		base = compactRefreshLabel
	case actionRun:
		base = compactRunLabel
	case actionStop:
		return compactStopLabel
	}
	if spec.disabled {
		return base
	}
	switch spec.status {
	case actionRunning:
		return base + "…"
	case actionSuccess:
		return base + " ✓"
	case actionFailure:
		return base + " ✗"
	case actionCanceled:
		return base + " ■"
	}
	return base
}
