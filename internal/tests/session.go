package tests

import (
	"sync"
	"time"
)

type Status string

const (
	StatusNotRun    Status = ""
	StatusRunning   Status = "running"
	StatusPassed    Status = "passed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

type Result struct {
	Status   Status
	Passed   int
	Failed   int
	Skipped  int
	Duration time.Duration
}

func (s Status) Finished() bool {
	return s == StatusPassed || s == StatusFailed || s == StatusCancelled
}

type Summary struct {
	Task            string
	Status          Status
	SuitesPassed    int
	SuitesFailed    int
	SuitesCancelled int
	TestsPassed     int
	TestsFailed     int
	TestsSkipped    int
	Duration        time.Duration
}

type Session struct {
	mu        sync.RWMutex
	results   map[SuiteKey]Result
	summaries map[string]Summary
}

func NewSession() *Session {
	return &Session{
		results:   make(map[SuiteKey]Result),
		summaries: make(map[string]Summary),
	}
}

func (s *Session) Result(key SuiteKey) Result {
	if s == nil {
		return Result{Status: StatusNotRun}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result, ok := s.results[key]
	if !ok {
		return Result{Status: StatusNotRun}
	}
	return result
}

func (s *Session) SetResult(key SuiteKey, result Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.results == nil {
		s.results = make(map[SuiteKey]Result)
	}
	s.results[key] = result
}

func (s *Session) ResetResult(key SuiteKey) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.results, key)
}

func (s *Session) Summary(task string) Summary {
	if s == nil {
		return Summary{Task: task, Status: StatusNotRun}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	summary, ok := s.summaries[task]
	if !ok {
		return Summary{Task: task, Status: StatusNotRun}
	}
	return summary
}

func (s *Session) SetSummary(task string, summary Summary) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.summaries == nil {
		s.summaries = make(map[string]Summary)
	}
	summary.Task = task
	s.summaries[task] = summary
}

func (s *Session) Keep(suites []Suite) {
	keep := make(map[SuiteKey]bool, len(suites))
	for _, suite := range suites {
		keep[suite.Key] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.results {
		if !keep[key] {
			delete(s.results, key)
		}
	}
}
