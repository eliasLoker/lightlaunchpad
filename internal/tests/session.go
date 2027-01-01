package tests

import "time"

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

type Session struct {
	results map[SuiteKey]Result
}

func NewSession() *Session {
	return &Session{results: make(map[SuiteKey]Result)}
}

func (s *Session) Result(key SuiteKey) Result {
	if s == nil {
		return Result{Status: StatusNotRun}
	}
	result, ok := s.results[key]
	if !ok {
		return Result{Status: StatusNotRun}
	}
	return result
}

func (s *Session) SetResult(key SuiteKey, result Result) {
	if s.results == nil {
		s.results = make(map[SuiteKey]Result)
	}
	s.results[key] = result
}

func (s *Session) ResetResult(key SuiteKey) {
	delete(s.results, key)
}

func (s *Session) Keep(suites []Suite) {
	keep := make(map[SuiteKey]bool, len(suites))
	for _, suite := range suites {
		keep[suite.Key] = true
	}
	for key := range s.results {
		if !keep[key] {
			delete(s.results, key)
		}
	}
}
