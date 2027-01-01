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
	case actionADBTools:
		return "a"
	case actionTests:
		return "T"
	case actionStopDaemon:
		return "g"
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
		if m.showADBToolsTile() {
			kinds = append(kinds, actionADBTools)
		}
		if m.showCLIToolsTile() {
			kinds = append(kinds, actionCLITools)
		}
		return append(kinds, actionStopDaemon)
	}
	runAction := actionRun
	if m.selection.Platform == project.PlatformDesktop && m.desktopRunning() {
		runAction = actionStop
	}
	kinds := []actionKind{actionSync, actionBuild, runAction}
	if m.showTestsTile() {
		kinds = append(kinds, actionTests)
	}
	if m.showADBToolsTile() {
		kinds = append(kinds, actionADBTools)
	}
	if m.showCLIToolsTile() {
		kinds = append(kinds, actionCLITools)
	}
	return append(kinds, actionRefresh, actionStopDaemon)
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
	case actionStopDaemon:
		return m.daemonStatus, ""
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
		case actionStopDaemon:
			return tileStatusDone, textOK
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
	case actionADBTools:
		return m.adbTileStatus()
	case actionTests:
		return tileStatusTestsNotRun, textMuted
	case actionStopDaemon:
		return tileStatusDaemonIdle, textMuted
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

func renderCompactButton(spec actionSpec) string {
	return renderCompactButtonForGroup(spec, actionGroupOf(spec.action), 0)
}

func compactStyles(spec actionSpec, group actionGroupKind) (lipgloss.Style, lipgloss.Style) {
	keyStyle := CompactKeyPrimary
	btnStyle := CompactBtnPrimary
	switch group {
	case groupProject:
		keyStyle = CompactKeyProject
		btnStyle = CompactBtnProject
	case groupMaintenance:
		keyStyle = CompactKeyMaintenance
		btnStyle = CompactBtnMaintenance
	}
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
	}
	if spec.visual == controlHovered {
		keyStyle = CompactKeyHover
		btnStyle = CompactBtnHover
	}
	if spec.visual == controlPressed {
		keyStyle = CompactKeyPressed
		btnStyle = CompactBtnPressed
	}
	return keyStyle, btnStyle
}

func renderCompactButtonForGroup(spec actionSpec, group actionGroupKind, maxWidth int) string {
	keycap := tileKeycap(spec.key)
	base := compactButtonBase(spec)
	suffix := compactButtonSuffix(spec)
	btnText := " " + base + suffix + " "
	if maxWidth > 0 {
		btnW := maxWidth - ansi.StringWidth(keycap)
		if btnW < 1 {
			btnW = 1
		}
		if ansi.StringWidth(btnText) > btnW {
			labelW := btnW - 2 - ansi.StringWidth(suffix)
			if suffix == "…" {
				labelW = btnW - 2
			}
			if labelW < 1 {
				labelW = 1
			}
			base = ansi.Truncate(base, labelW, "…")
			suffixText := suffix
			if suffix == "…" {
				suffixText = ""
			}
			btnText = " " + base + suffixText + " "
			if ansi.StringWidth(btnText) > maxWidth-ansi.StringWidth(keycap) {
				btnText = base + suffixText
			}
		}
	}
	keyStyle, btnStyle := compactStyles(spec, group)
	return keyStyle.Render(keycap) + btnStyle.Render(btnText)
}

func compactButtonBase(spec actionSpec) string {
	base := strings.ToUpper(spec.label)
	switch spec.action {
	case actionRefresh:
		base = compactRefreshLabel
	case actionRun:
		base = compactRunLabel
	case actionStop:
		return compactStopLabel
	case actionStopDaemon:
		base = actionStopDaemonShort
	}
	return base
}

func compactButtonSuffix(spec actionSpec) string {
	if spec.disabled || spec.action == actionStop {
		return ""
	}
	switch spec.status {
	case actionRunning:
		return "…"
	case actionSuccess:
		return " ✓"
	case actionFailure:
		return " ✗"
	case actionCanceled:
		return " ■"
	}
	return ""
}

func compactButtonLabel(spec actionSpec) string {
	return compactButtonBase(spec) + compactButtonSuffix(spec)
}
