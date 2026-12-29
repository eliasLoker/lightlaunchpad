package sync

import (
	"fmt"
	"strings"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

const (
	markerPrefix       = "@@LIGHLLAUNCHPAD_SYNC@@"
	maxRetainedOutput  = 1000
	phaseMarkerStarted = "started"
	phaseMarkerDone    = "done"
	phaseMarkerFailed  = "failed"
	phaseMarkerRunning = "running"
	phaseMarkerPending = "pending"
	markerTypePhase    = "phase"
	markerTypeModules  = "modules"
	markerTypeVariants = "variants"
	markerTypeTarget   = "target"
	markerTypeNoTarget = "no_target"
)

type marker struct {
	Type     string           `json:"type"`
	Phase    Phase            `json:"phase"`
	Status   string           `json:"status"`
	Count    int              `json:"count"`
	Reason   string           `json:"reason"`
	Modules  []markerModule   `json:"modules"`
	Variants []markerVariants `json:"variants"`
	Module   string           `json:"module"`
	Platform string           `json:"platform"`
	Variant  string           `json:"variant"`
}

type markerModule struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type markerVariants struct {
	Module   string   `json:"module"`
	Variants []string `json:"variants"`
}

type phaseEntry struct {
	status PhaseStatus
	count  int
}

type parserState struct {
	phases         map[Phase]phaseEntry
	modules        []project.Module
	model          project.Model
	target         project.Target
	hasTarget      bool
	noTarget       bool
	noTargetReason string
	failedPhase    Phase
	hasFailed      bool
	markerFailure  string
	lines          []string
}

func newParserState() *parserState {
	p := &parserState{phases: make(map[Phase]phaseEntry, len(Phases()))}
	for _, phase := range Phases() {
		p.phases[phase] = phaseEntry{status: PhasePending}
	}
	p.phases[PhaseConfigure] = phaseEntry{status: PhaseRunning}
	return p
}

func markerPayload(line string) ([]byte, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, markerPrefix) {
		return nil, false
	}
	return []byte(strings.TrimSpace(strings.TrimPrefix(trimmed, markerPrefix))), true
}

func (p *parserState) addOutput(line string) {
	p.lines = append(p.lines, line)
	if len(p.lines) > maxRetainedOutput {
		p.lines = p.lines[len(p.lines)-maxRetainedOutput:]
	}
}

func (p *parserState) apply(m marker) (Event, bool) {
	switch m.Type {
	case markerTypePhase:
		update, ok := p.applyPhase(m)
		if !ok {
			return Event{}, false
		}
		return Event{Kind: EventPhase, Phase: update}, true
	case markerTypeModules:
		modules := make([]project.Module, 0, len(m.Modules))
		for _, item := range m.Modules {
			modules = append(modules, project.NewModule(item.Path, item.Name, project.ParseKind(item.Kind)))
		}
		p.modules = modules
		p.rebuildModel()
		return Event{Kind: EventModel, Model: p.model}, true
	case markerTypeVariants:
		byPath := make(map[string][]project.Variant, len(m.Variants))
		for _, row := range m.Variants {
			seen := make(map[string]bool, len(row.Variants))
			var variants []project.Variant
			for _, name := range row.Variants {
				if name == "" || seen[name] {
					continue
				}
				seen[name] = true
				variants = append(variants, project.Variant{Name: name})
			}
			byPath[row.Module] = variants
		}
		for i := range p.modules {
			if variants, ok := byPath[p.modules[i].Path]; ok {
				p.modules[i].Variants = variants
			}
		}
		p.rebuildModel()
		return Event{Kind: EventModel, Model: p.model}, true
	case markerTypeTarget:
		p.target = project.Target{Module: m.Module, Platform: project.ParsePlatform(m.Platform), Variant: m.Variant}
		p.hasTarget = true
		return Event{Kind: EventTarget, Target: p.target}, true
	case markerTypeNoTarget:
		p.noTarget = true
		p.noTargetReason = firstLine(m.Reason)
		return Event{}, false
	default:
		return Event{}, false
	}
}

func (p *parserState) applyPhase(m marker) (PhaseUpdate, bool) {
	if !knownPhase(m.Phase) {
		return PhaseUpdate{}, false
	}
	var status PhaseStatus
	switch m.Status {
	case phaseMarkerStarted, phaseMarkerRunning:
		status = PhaseRunning
	case phaseMarkerPending:
		status = PhasePending
	case phaseMarkerDone:
		status = PhaseDone
	case phaseMarkerFailed:
		status = PhaseFailed
	default:
		return PhaseUpdate{}, false
	}
	if status == PhaseFailed {
		p.hasFailed = true
		p.failedPhase = m.Phase
		p.markerFailure = firstLine(m.Reason)
	}
	entry := p.phases[m.Phase]
	entry.status = status
	if m.Count > 0 || status == PhaseDone {
		entry.count = m.Count
	}
	p.phases[m.Phase] = entry
	return PhaseUpdate{Phase: m.Phase, Status: status, Count: entry.count}, true
}

func (p *parserState) rebuildModel() {
	p.model = project.NewModel(p.modules)
}

func (p *parserState) snapshot() []PhaseResult {
	order := Phases()
	out := make([]PhaseResult, 0, len(order))
	for _, phase := range order {
		entry := p.phases[phase]
		out = append(out, PhaseResult{Phase: phase, Status: entry.status, Count: entry.count})
	}
	return out
}

func (p *parserState) nextUnfinishedPhase() Phase {
	order := Phases()
	for _, phase := range order {
		if p.phases[phase].status == PhaseRunning {
			return phase
		}
	}
	for _, phase := range order {
		if p.phases[phase].status == PhasePending {
			return phase
		}
	}
	return PhaseResolveDependencies
}

func (p *parserState) fail(phase Phase, reason string) {
	entry := p.phases[phase]
	entry.status = PhaseFailed
	p.phases[phase] = entry
	p.failedPhase = phase
	p.hasFailed = true
	p.markerFailure = reason
}

func (p *parserState) finish(run runner.Result) Result {
	res := Result{
		Model:    p.model,
		Target:   p.target,
		ExitCode: run.ExitCode,
		Duration: run.Duration,
		Err:      run.Err,
	}

	switch {
	case run.Canceled:
		res.Canceled = true
		phase := p.nextUnfinishedPhase()
		if p.hasFailed {
			phase = p.failedPhase
		} else {
			p.fail(phase, "Canceled")
		}
		res.FailedPhase = phase
		res.Reason = "Canceled"
	case run.Err != nil:
		reason := firstLine(run.Err.Error())
		phase := p.nextUnfinishedPhase()
		if p.hasFailed {
			phase = p.failedPhase
			if p.markerFailure != "" {
				reason = p.markerFailure
			}
		} else {
			if reason == "" {
				reason = "Sync failed"
			}
			p.fail(phase, reason)
		}
		res.FailedPhase = phase
		res.Reason = reason
	case run.ExitCode != 0:
		phase := p.nextUnfinishedPhase()
		reason := p.failureReason(run.ExitCode)
		if p.hasFailed {
			phase = p.failedPhase
			if p.markerFailure != "" {
				reason = p.markerFailure
			}
		} else {
			p.fail(phase, reason)
		}
		res.FailedPhase = phase
		res.Reason = reason
	case p.hasFailed:
		res.FailedPhase = p.failedPhase
		res.Reason = p.markerFailure
		if res.Reason == "" {
			res.Reason = p.failureReason(run.ExitCode)
		}
	case p.noTarget:
		res.NoTarget = true
		res.Reason = p.noTargetReason
		if res.Reason == "" {
			res.Reason = "No syncable target"
		}
	case !p.hasTarget:
		reason := "Sync ended without a target"
		p.fail(PhaseResolveDependencies, reason)
		res.FailedPhase = PhaseResolveDependencies
		res.Reason = reason
	case p.phases[PhaseResolveDependencies].status != PhaseDone:
		reason := "Sync ended before dependencies were resolved"
		p.fail(PhaseResolveDependencies, reason)
		res.FailedPhase = PhaseResolveDependencies
		res.Reason = reason
	default:
		res.Succeeded = true
	}

	res.Phases = p.snapshot()
	return res
}

func (p *parserState) failureReason(exitCode int) string {
	if p.hasFailed && p.markerFailure != "" {
		return p.markerFailure
	}
	for i, line := range p.lines {
		if !strings.Contains(line, "What went wrong") {
			continue
		}
		for j := i + 1; j < len(p.lines); j++ {
			trimmed := strings.TrimSpace(p.lines[j])
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "*") {
				break
			}
			return trimmed
		}
	}
	if exitCode != 0 {
		return fmt.Sprintf("Exit code %d", exitCode)
	}
	return "Sync failed"
}

func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}
