package ui

import (
	"strings"
	"time"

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
	parts := []string{spinnerFrames[m.spinnerFrame%len(spinnerFrames)] + " " + actionTag(active)}
	stage := ""
	switch active {
	case actionSync, actionRefresh:
		if state := m.targetStates[m.activeKey]; state != nil {
			for _, phase := range state.phases {
				if phase.Status == sync.PhaseRunning {
					stage = phaseLabel(phase.Phase)
					break
				}
			}
		}
	case actionBuild:
	case actionRun:
		if m.selection.Platform == project.PlatformDesktop {
			if state := m.desktopStates[m.activeKey]; state != nil {
				stage = state.stage
			}
		} else if state := m.runStates[m.activeKey]; state != nil {
			stage = state.stage
		}
	default:
		stage = active.title()
	}
	if stage != "" {
		parts = append(parts, stage)
	}
	parts = append(parts, shortDuration(m.taskElapsed))
	return strings.Join(parts, " · ")
}

func stateDuration(summary string, duration time.Duration) time.Duration {
	if duration > 0 {
		return duration
	}
	if i := strings.LastIndex(summary, " · "); i >= 0 {
		if parsed, err := time.ParseDuration(summary[i+3:]); err == nil {
			return parsed
		}
	}
	return 0
}

func (m Model) selectedPlatform() (project.Platform, bool) {
	if m.projectModel.TargetValid(m.selection) {
		return m.selection.Platform, true
	}
	return "", false
}

func (m Model) effectiveBlocker() *blocker {
	if m.blocker == nil {
		return nil
	}
	if m.blocker.action == actionNone {
		return m.blocker
	}
	if ok, b := m.actionAvailability(m.blocker.action); ok {
		return nil
	} else {
		return &b
	}
}

func (m Model) actionBlockers() []blocker {
	if m.running {
		return nil
	}
	kinds := m.actionKinds()
	out := make([]blocker, 0, len(kinds))
	for _, a := range kinds {
		if ok, b := m.actionAvailability(a); !ok {
			out = append(out, b)
		}
	}
	return out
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
	showBlocker := func(b blocker) {
		add("✗ "+b.title+" · "+b.reason, textError)
		add("Fix: "+b.fix, textMuted)
	}

	if m.running {
		add(m.runningReadinessText(), textWarning)
		return out
	}
	if b := m.effectiveBlocker(); b != nil {
		showBlocker(*b)
		return out
	}
	if !m.projectModel.TargetValid(m.selection) {
		if !m.envChecked {
			add("Checking environment…", textMuted)
			return out
		}
		if ok, b := m.actionAvailability(actionSync); !ok {
			showBlocker(b)
			return out
		}
		if len(m.projectModel.Modules) == 0 {
			add("●SYNC ready · discovers modules and targets", textAccent)
			return out
		}
		if len(m.projectModel.Launchable()) == 0 {
			add("✗ No launchable targets discovered", textError)
			add("Fix: Add an Android app, desktop app, or Compose Multiplatform module, then Sync again (s)", textMuted)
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
	if blockers := m.actionBlockers(); len(blockers) > 0 {
		showBlocker(blockers[0])
	}
	return out
}

func (m Model) readinessSummary() (string, textKind) {
	key := keyForSelection(m.selection)
	var parts []string
	kind := textAccent
	merge := func(part string, partKind textKind) {
		parts = append(parts, part)
		if partKind == textError {
			kind = textError
		} else if partKind == textWarning && kind != textError {
			kind = textWarning
		} else if partKind == textOK && kind == textAccent {
			kind = textOK
		}
	}

	syncPart, syncKind := "!SYNC needed", textWarning
	if st := m.targetStates[key]; st != nil {
		switch st.status {
		case actionSuccess:
			syncPart = "●SYNC synced"
			if d := stateDuration(st.summary, st.duration); d > 0 {
				syncPart += " " + shortDuration(d)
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
	if ok, _ := m.actionAvailability(actionSync); !ok {
		syncPart, syncKind = "✗SYNC blocked", textError
	}
	merge(syncPart, syncKind)

	buildPart, buildKind := "!BUILD not built", textMuted
	if st := m.buildStates[key]; st != nil {
		switch st.status {
		case actionSuccess:
			buildPart, buildKind = "●BUILD", textOK
			if d := stateDuration(st.summary, st.duration); d > 0 {
				buildPart += " " + shortDuration(d)
			} else {
				buildPart += " built"
			}
		case actionFailure:
			buildPart, buildKind = "✗BUILD failed", textError
		case actionCanceled:
			buildPart, buildKind = "■BUILD cancelled", textWarning
		case actionRunning:
			buildPart, buildKind = "●BUILD running", textWarning
		}
	}
	if ok, _ := m.actionAvailability(actionBuild); !ok {
		buildPart, buildKind = "✗BUILD blocked", textError
	}
	merge(buildPart, buildKind)

	runPart, runKind := m.runReadinessPart()
	if ok, _ := m.actionAvailability(actionRun); !ok && (runKind == textAccent || runKind == textOK) {
		runPart, runKind = "✗RUN blocked", textError
	}
	merge(runPart, runKind)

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
				if d := stateDuration(st.summary, st.duration); d > 0 {
					return "●RUN exited " + shortDuration(d), textOK
				}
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
			if d := stateDuration(st.summary, st.duration); d > 0 {
				return "●RUN launched " + shortDuration(d), textOK
			}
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
	pipelineFailure := ""
	if st := m.targetStates[key]; st != nil && st.status == actionFailure && st.summary != "" {
		label := "Sync"
		if st.action == actionRefresh {
			label = "Refresh"
		}
		out = append(out, styledText{text: label + ": " + sanitizeText(st.summary), kind: textError})
		pipelineFailure = st.summary
	}
	if rs := m.refreshStates[key]; rs != nil {
		switch {
		case rs.status == actionFailure && rs.summary != "" && rs.summary != pipelineFailure:
			out = append(out, styledText{text: "Refresh: " + sanitizeText(rs.summary), kind: textError})
		case rs.status == actionSuccess && rs.summary != "":
			if pipeline := m.targetStates[key]; pipeline != nil && pipeline.action == actionRefresh && pipeline.status == actionSuccess {
				out = append(out, styledText{text: sanitizeText(rs.summary), kind: textOK})
			}
		}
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
	if b := m.effectiveBlocker(); b != nil {
		return b.title + " · " + b.reason
	}
	if m.projectModel.TargetValid(m.selection) {
		summary, _ := m.readinessSummary()
		return summary
	}
	if blockers := m.actionBlockers(); len(blockers) > 0 {
		return blockers[0].title + " · " + blockers[0].reason
	}
	return AppName
}
