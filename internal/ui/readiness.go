package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

func actionTag(a actionKind) string {
	switch a {
	case actionSync:
		return "SYNC"
	case actionRefresh:
		return "REFRESH"
	case actionBuild:
		return "BUILD"
	case actionRun:
		return "RUN"
	}
	return "TASK"
}

func (m Model) runningReadinessText() string {
	active := m.activeAction()
	label := active.title()
	switch active {
	case actionSync:
		if state := m.targetStates[m.activeKey]; state != nil {
			for _, phase := range state.phases {
				if phase.Status == sync.PhaseRunning {
					label += " · " + phaseLabel(phase.Phase)
					break
				}
			}
		}
	case actionBuild:
		label = "Build"
	case actionRun:
		if m.selection.Platform == project.PlatformDesktop {
			if state := m.desktopStates[m.activeKey]; state != nil && state.stage != "" {
				label += " · " + state.stage
			}
		} else if state := m.runStates[m.activeKey]; state != nil && state.stage != "" {
			label += " · " + state.stage
		}
	default:
		label = active.title()
	}
	frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
	return frame + " " + actionTag(active) + " · " + label + "…"
}

func (m Model) readinessRows(cw int) []styledText {
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	var out []styledText
	add := func(text string, kind textKind) {
		out = append(out, wrapStyledLine(sanitizeText(text), width, indent, kind)...)
	}

	if m.running {
		add(m.runningReadinessText(), textWarning)
		return out
	}
	if m.blocker != nil {
		add("✗ "+m.blocker.title+" · "+m.blocker.reason, textError)
		add("Fix: "+m.blocker.fix, textMuted)
		return out
	}
	if !m.projectModel.TargetValid(m.selection) {
		if len(m.projectModel.Modules) == 0 {
			if m.envChecked && !m.report.IsProject {
				add("✗ Sync blocked · Not an Android project", textError)
				add("Fix: Run from the project root containing settings.gradle or settings.gradle.kts", textMuted)
				return out
			}
			add("●SYNC ready · discovers modules and targets", textAccent)
			return out
		}
		add("! No launchable target selected · press t to choose or Sync again", textWarning)
		return out
	}

	primary, kind := m.readinessSummary()
	add(primary, kind)
	for _, detail := range m.readinessDetails() {
		add(detail.text, detail.kind)
	}
	return out
}

func (m Model) readinessSummary() (string, textKind) {
	key := keyForSelection(m.selection)
	var parts []string
	kind := textAccent

	syncPart, syncKind := "!SYNC needed", textWarning
	if st := m.targetStates[key]; st != nil {
		switch st.status {
		case actionSuccess:
			switch {
			case strings.HasPrefix(st.summary, "Dependencies refreshed"):
				syncPart = "●SYNC refreshed"
			default:
				syncPart = "●SYNC synced"
			}
			syncKind = textOK
		case actionFailure:
			syncPart, syncKind = "✗SYNC failed", textError
		case actionCanceled:
			syncPart, syncKind = "■SYNC cancelled", textWarning
		case actionRunning:
			syncPart, syncKind = "●SYNC running", textWarning
		}
	}
	parts = append(parts, syncPart)
	if syncKind == textError {
		kind = textError
	} else if syncKind == textWarning && kind == textAccent {
		kind = textWarning
	}

	buildPart, buildKind := "!BUILD not built", textMuted
	if st := m.buildStates[key]; st != nil {
		switch st.status {
		case actionSuccess:
			buildPart, buildKind = "●BUILD "+sanitizeText(st.summary), textOK
		case actionFailure:
			buildPart, buildKind = "✗BUILD failed", textError
		case actionCanceled:
			buildPart, buildKind = "■BUILD cancelled", textWarning
		case actionRunning:
			buildPart, buildKind = "●BUILD running", textWarning
		}
	}
	parts = append(parts, buildPart)
	if buildKind == textError {
		kind = textError
	} else if buildKind == textWarning && kind != textError {
		kind = textWarning
	}

	runPart, runKind := m.runReadinessPart()
	parts = append(parts, runPart)
	if runKind == textError {
		kind = textError
	} else if runKind == textWarning && kind != textError {
		kind = textWarning
	} else if runKind == textOK && kind == textAccent {
		kind = textOK
	}

	return strings.Join(parts, "   "), kind
}

func (m Model) runReadinessPart() (string, textKind) {
	key := keyForSelection(m.selection)
	if m.selection.Platform == project.PlatformDesktop {
		if m.desktopRun != nil {
			return "●RUN running", textWarning
		}
		if st := m.desktopStates[key]; st != nil {
			switch st.status {
			case actionSuccess:
				return "●RUN " + sanitizeText(st.summary), textOK
			case actionFailure:
				return "✗RUN failed", textError
			case actionCanceled:
				return "■RUN stopped", textWarning
			case actionRunning:
				return "●RUN starting", textWarning
			}
		}
		return "●RUN ready", textAccent
	}
	if st := m.runStates[key]; st != nil {
		switch st.status {
		case actionSuccess:
			return "●RUN " + sanitizeText(st.summary), textOK
		case actionFailure:
			return "✗RUN failed", textError
		case actionCanceled:
			return "■RUN cancelled", textWarning
		case actionRunning:
			return "●RUN running", textWarning
		}
	}
	if item, ok := m.selectedRunItem(); ok && item.kind == runItemDevice && item.state == "device" {
		return "●RUN " + sanitizeText(runItemDisplayName(item)), textAccent
	}
	if len(m.readyDeviceIndexes()) > 0 {
		return "!RUN choose device", textWarning
	}
	if len(m.runTargets) > 0 {
		return "!RUN no ready device", textWarning
	}
	return "✗RUN no device", textError
}

func (m Model) readinessDetails() []styledText {
	key := keyForSelection(m.selection)
	var out []styledText
	if st := m.targetStates[key]; st != nil && st.status == actionFailure && st.summary != "" {
		out = append(out, styledText{text: "Sync: " + sanitizeText(st.summary), kind: textError})
	}
	if st := m.buildStates[key]; st != nil && st.status == actionFailure && st.summary != "" {
		out = append(out, styledText{text: "Build: " + sanitizeText(st.summary), kind: textError})
	}
	if m.selection.Platform == project.PlatformDesktop {
		if st := m.desktopStates[key]; st != nil && st.status == actionFailure && st.summary != "" {
			out = append(out, styledText{text: "Run: " + sanitizeText(st.summary), kind: textError})
		}
	} else if st := m.runStates[key]; st != nil && st.status == actionFailure && st.summary != "" {
		out = append(out, styledText{text: "Run: " + sanitizeText(st.summary), kind: textError})
	}
	return out
}

func (m Model) tinyStatus() string {
	if m.running {
		return m.runningReadinessText()
	}
	if m.blocker != nil {
		return m.blocker.title + " · " + m.blocker.reason
	}
	if m.projectModel.TargetValid(m.selection) {
		summary, _ := m.readinessSummary()
		return summary
	}
	return AppName
}
