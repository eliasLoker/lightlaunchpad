package ui

import (
	"time"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

type targetKey struct {
	Module   string
	Platform project.Platform
	Variant  string
}

type targetState struct {
	status      actionStatus
	summary     string
	duration    time.Duration
	action      actionKind
	phases      []sync.PhaseResult
	failedPhase sync.Phase
}

type refreshState struct {
	status   actionStatus
	summary  string
	duration time.Duration
}

func keyForSelection(selection project.Target) targetKey {
	platform := selection.Platform
	if platform == "" {
		platform = project.PlatformAndroid
	}
	variant := selection.Variant
	if platform == project.PlatformDesktop {
		variant = ""
	}
	return targetKey{Module: selection.Module, Platform: platform, Variant: variant}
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
