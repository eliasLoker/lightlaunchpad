package sync

import (
	"time"

	"lightlaunchpad/internal/project"
)

type Phase string

const (
	PhaseConfigure           Phase = "configure"
	PhaseDiscoverModules     Phase = "discover_modules"
	PhaseDiscoverVariants    Phase = "discover_variants"
	PhaseResolveDependencies Phase = "resolve_dependencies"
)

func Phases() []Phase {
	return []Phase{
		PhaseConfigure,
		PhaseDiscoverModules,
		PhaseDiscoverVariants,
		PhaseResolveDependencies,
	}
}

func knownPhase(value Phase) bool {
	for _, phase := range Phases() {
		if phase == value {
			return true
		}
	}
	return false
}

type PhaseStatus string

const (
	PhasePending PhaseStatus = "pending"
	PhaseRunning PhaseStatus = "running"
	PhaseDone    PhaseStatus = "done"
	PhaseFailed  PhaseStatus = "failed"
)

type PhaseUpdate struct {
	Phase  Phase
	Status PhaseStatus
	Count  int
}

type PhaseResult struct {
	Phase  Phase
	Status PhaseStatus
	Count  int
}

type EventKind int

const (
	EventOutput EventKind = iota
	EventPhase
	EventModel
	EventTarget
	EventFinished
)

type Event struct {
	Kind   EventKind
	Line   string
	Phase  PhaseUpdate
	Model  project.Model
	Target project.Selection
	Result *Result
}

type Result struct {
	Model       project.Model
	Target      project.Selection
	Phases      []PhaseResult
	Succeeded   bool
	NoTarget    bool
	Canceled    bool
	FailedPhase Phase
	Reason      string
	ExitCode    int
	Duration    time.Duration
	Err         error
}
