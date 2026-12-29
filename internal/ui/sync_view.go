package ui

import (
	"fmt"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

type targetKey struct {
	Module  string
	Variant string
}

type targetState struct {
	status      actionStatus
	summary     string
	phases      []sync.PhaseResult
	failedPhase sync.Phase
}

func keyForSelection(selection project.Selection) targetKey {
	return targetKey{Module: selection.Module, Variant: selection.Variant}
}

func pendingPhaseResults() []sync.PhaseResult {
	phases := sync.Phases()
	out := make([]sync.PhaseResult, len(phases))
	for i, phase := range phases {
		out[i] = sync.PhaseResult{Phase: phase, Status: sync.PhasePending}
	}
	return out
}

func initialPhaseResults() []sync.PhaseResult {
	out := pendingPhaseResults()
	if len(out) > 0 {
		out[0].Status = sync.PhaseRunning
	}
	return out
}

func phaseLabel(phase sync.Phase) string {
	switch phase {
	case sync.PhaseConfigure:
		return "Configure project"
	case sync.PhaseDiscoverModules:
		return "Discover modules"
	case sync.PhaseDiscoverVariants:
		return "Discover variants"
	case sync.PhaseResolveDependencies:
		return "Resolve dependencies"
	default:
		return string(phase)
	}
}

func phaseText(result sync.PhaseResult) string {
	text := phaseLabel(result.Phase)
	if result.Count > 0 {
		text += fmt.Sprintf(" (%d)", result.Count)
	}
	return text
}

func phaseIcon(status sync.PhaseStatus, frame int) string {
	switch status {
	case sync.PhaseDone:
		return CheckOK.Render("✓")
	case sync.PhaseFailed:
		return CheckFail.Render("✗")
	case sync.PhaseRunning:
		return AccentText.Render(spinnerFrames[frame%len(spinnerFrames)])
	default:
		return Hint.Render("·")
	}
}

func syncPanelTitle(m Model) string {
	if m.selection.Module == "" {
		return "Sync"
	}
	name := m.moduleName(m.selection.Module)
	if m.selection.Variant != "" {
		if module, ok := m.selectedModule(); !ok || module.Kind == project.KindAndroidApp {
			return "Sync · " + name + ":" + displayVariant(m.selection.Variant)
		}
	}
	return "Sync · " + name
}

func (m Model) selectedTargetState() *targetState {
	if m.running && m.taskPanel == panelSync {
		if state := m.targetStates[m.activeKey]; state != nil {
			return state
		}
	}
	return m.targetStates[keyForSelection(m.selection)]
}

func syncPanelLines(m Model) []string {
	if module, ok := m.selectedModule(); ok && module.Kind == project.KindDesktopApp {
		return []string{Hint.Render(unsupportedReason(module.Kind))}
	}
	state := m.selectedTargetState()
	phases := pendingPhaseResults()
	if state != nil && len(state.phases) > 0 {
		phases = state.phases
	}
	lines := make([]string, 0, len(phases)+2)
	for _, result := range phases {
		line := phaseIcon(result.Status, m.spinnerFrame) + Fill.Render(" ") + PanelText.Render(phaseText(result))
		lines = append(lines, line)
	}
	if m.running && m.taskPanel == panelSync {
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		lines = append(lines, AccentText.Render(frame+" Syncing…"))
		return lines
	}
	if state == nil || state.status == actionIdle {
		lines = append(lines, Hint.Render("Sync needed"))
		return lines
	}
	switch state.status {
	case actionSuccess:
		lines = append(lines, CheckOK.Render("✓")+Fill.Render(" ")+PanelText.Render(state.summary))
	case actionFailure:
		lines = append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render(state.summary))
		hint := "See Output"
		if state.failedPhase != "" {
			hint += " · " + phaseLabel(state.failedPhase)
		}
		lines = append(lines, Hint.Render(hint))
	case actionCanceled:
		lines = append(lines, Hint.Render("■ "+state.summary))
	default:
		lines = append(lines, Hint.Render("Sync needed"))
	}
	return lines
}

func renderSyncPanel(m Model, width, height int) string {
	lines := syncPanelLines(m)
	innerH := panelInnerH(height)
	win := windowLines(lines, m.syncScroll, innerH)
	return renderPanel(panelView{
		title:   syncPanelTitle(m),
		lines:   win.lines,
		focused: m.focus == areaSync,
		above:   win.above,
		below:   win.below,
	}, width, height)
}
