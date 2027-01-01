package tests

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
)

//go:embed run.gradle
var runScript []byte

type EventKind int

const (
	EventOutput EventKind = iota
	EventSuiteStarted
	EventSuiteFinished
	EventFinished
)

type Event struct {
	Kind    EventKind
	Line    string
	Suite   SuiteKey
	Index   int
	Total   int
	Result  *Result
	Summary *Summary
	Err     error
}

type Options struct {
	Dir         string
	GradlewPath string
	Env         []string
	Plan        Plan
	Session     *Session
}

type Run struct {
	options    Options
	plan       Plan
	session    *Session
	scriptPath string
	tempDir    string
	events     chan Event
	canceled   atomic.Bool

	mu      sync.Mutex
	current *runner.Session
}

func Start(options Options) (*Run, error) {
	if options.Dir == "" {
		return nil, errors.New("start tests: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start tests: gradlew path is empty")
	}
	plan, err := normalizePlan(options.Plan)
	if err != nil {
		return nil, fmt.Errorf("start tests: %w", err)
	}
	tempDir, err := os.MkdirTemp("", "lightlaunchpad-tests-run-*")
	if err != nil {
		return nil, fmt.Errorf("start tests: create temp directory: %w", err)
	}
	scriptPath := filepath.Join(tempDir, "run.gradle")
	if err := os.WriteFile(scriptPath, runScript, 0o600); err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("start tests: write init script: %w", err)
	}
	session := options.Session
	if session == nil {
		session = NewSession()
	}
	run := &Run{
		options:    options,
		plan:       plan,
		session:    session,
		scriptPath: scriptPath,
		tempDir:    tempDir,
		events:     make(chan Event, 64),
	}
	go run.execute()
	return run, nil
}

func (r *Run) Session() *Session {
	return r.session
}

func (r *Run) Next() (Event, bool) {
	event, ok := <-r.events
	return event, ok
}

func (r *Run) Cancel() {
	r.canceled.Store(true)
	r.mu.Lock()
	session := r.current
	r.mu.Unlock()
	if session != nil {
		session.Cancel()
	}
}

func (r *Run) setCurrent(session *runner.Session) {
	r.mu.Lock()
	r.current = session
	canceled := r.canceled.Load()
	r.mu.Unlock()
	if canceled && session != nil {
		session.Cancel()
	}
}

func (r *Run) clearCurrent() {
	r.mu.Lock()
	r.current = nil
	r.mu.Unlock()
}

func (r *Run) emit(event Event) {
	r.events <- event
}

func (r *Run) execute() {
	defer close(r.events)
	defer os.RemoveAll(r.tempDir)

	total := len(r.plan.Suites)
	summary := Summary{Type: r.plan.Type}
	var firstErr error
	canceled := false
	for index, suite := range r.plan.Suites {
		if r.canceled.Load() {
			canceled = true
			break
		}
		position := index + 1
		r.session.SetResult(suite.Key, Result{Status: StatusRunning})
		r.emit(Event{Kind: EventSuiteStarted, Suite: suite.Key, Index: position, Total: total})
		r.emit(Event{Kind: EventOutput, Line: "$ " + CommandLine(suite)})

		result, err := r.executeSuite(suite)
		if err != nil && firstErr == nil {
			firstErr = err
		}
		summary.Duration += result.Duration
		summary.TestsPassed += result.Passed
		summary.TestsFailed += result.Failed
		summary.TestsSkipped += result.Skipped
		switch result.Status {
		case StatusPassed:
			summary.SuitesPassed++
		case StatusFailed:
			summary.SuitesFailed++
		case StatusCancelled:
			summary.SuitesCancelled++
		}
		r.session.SetResult(suite.Key, result)
		r.emit(Event{Kind: EventSuiteFinished, Suite: suite.Key, Index: position, Total: total, Result: &result})
		if result.Status == StatusCancelled {
			canceled = true
			break
		}
	}
	switch {
	case canceled:
		summary.Status = StatusCancelled
	case summary.SuitesFailed > 0:
		summary.Status = StatusFailed
	default:
		summary.Status = StatusPassed
	}
	r.session.SetSummary(r.plan.Type, summary)
	r.emit(Event{Kind: EventFinished, Summary: &summary, Err: firstErr})
}

func (r *Run) executeSuite(suite Suite) (Result, error) {
	started := time.Now()
	commandPath, commandArgs := android.GradleCommand(r.options.GradlewPath, runArgs(r.scriptPath, suite))
	session, err := runner.Start(runner.Spec{
		Name: "Tests",
		Path: commandPath,
		Args: commandArgs,
		Dir:  r.options.Dir,
		Env:  r.options.Env,
	})
	if err != nil {
		r.emit(Event{Kind: EventOutput, Line: "error: " + err.Error()})
		return Result{Status: StatusFailed, Duration: time.Since(started)}, err
	}
	r.setCurrent(session)
	defer r.clearCurrent()

	parser := newRunParser()
	var exited runner.Result
	for event := range session.Events() {
		switch event.Kind {
		case runner.KindLine:
			if parser.addLine(event.Line) {
				continue
			}
			r.emit(Event{Kind: EventOutput, Line: event.Line})
		case runner.KindExited:
			exited = event.Result
		}
	}
	result, reason := parser.result(exited)
	if result.Duration <= 0 {
		result.Duration = time.Since(started)
	}
	if result.Status == StatusFailed && reason != "" && exited.ExitCode == 0 {
		r.emit(Event{Kind: EventOutput, Line: "error: " + reason})
	}
	return result, exited.Err
}
