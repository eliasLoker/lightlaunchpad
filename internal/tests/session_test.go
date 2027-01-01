package tests

import (
	"testing"
	"time"
)

func TestSessionResultDefaultsToNotRun(t *testing.T) {
	var nilSession *Session
	key := suiteKey(":data", "jvmTest", TypeIntegration)
	if got := nilSession.Result(key); got.Status != StatusNotRun {
		t.Fatalf("nil session result = %+v", got)
	}
	session := NewSession()
	if got := session.Result(key); got.Status != StatusNotRun {
		t.Fatalf("empty session result = %+v", got)
	}
}

func TestSessionSummaryDefaultsToNotRun(t *testing.T) {
	var nilSession *Session
	if got := nilSession.Summary(TypeIntegration); got.Type != TypeIntegration || got.Status != StatusNotRun {
		t.Fatalf("nil session summary = %+v", got)
	}
	session := NewSession()
	if got := session.Summary(TypeIntegration); got.Type != TypeIntegration || got.Status != StatusNotRun {
		t.Fatalf("empty session summary = %+v", got)
	}
}

func TestSessionStoresSummaryPerTypeAndKeepsItOnRescan(t *testing.T) {
	session := NewSession()
	summary := Summary{
		Type:         TypeIntegration,
		Status:       StatusFailed,
		SuitesPassed: 1,
		SuitesFailed: 1,
		TestsPassed:  5,
		TestsFailed:  1,
		Duration:     3 * time.Second,
	}
	session.SetSummary(TypeIntegration, summary)
	if got := session.Summary(TypeIntegration); got != summary {
		t.Fatalf("summary = %+v, want %+v", got, summary)
	}
	if got := session.Summary(TypeUnit); got.Type != TypeUnit || got.Status != StatusNotRun {
		t.Fatalf("other type summary = %+v", got)
	}
	session.Keep(nil)
	if got := session.Summary(TypeIntegration); got != summary {
		t.Fatalf("summary after rescan = %+v, want %+v", got, summary)
	}
}

func TestSessionKeepsMatchingResultsOnRescan(t *testing.T) {
	session := NewSession()
	kept := suiteKey(":data", "jvmTest", TypeIntegration)
	removed := suiteKey(":data", "jvmTest", TypeUnit)
	added := suiteKey(":common-presentation", "jvmTest", TypeViewModel)
	result := Result{Status: StatusFailed, Passed: 3, Failed: 1, Skipped: 2, Duration: 2 * time.Second}
	session.SetResult(kept, result)
	session.SetResult(removed, Result{Status: StatusPassed})

	session.Keep([]Suite{
		suite(t, ":data", "jvmTest", TypeIntegration, "CommandsDaoIntegrationTest"),
		suite(t, ":common-presentation", "jvmTest", TypeViewModel, "HomeViewModelTest"),
	})

	if got := session.Result(kept); got != result {
		t.Errorf("kept result = %+v, want %+v", got, result)
	}
	if got := session.Result(removed); got.Status != StatusNotRun {
		t.Errorf("removed result = %+v, want not run", got)
	}
	if got := session.Result(added); got.Status != StatusNotRun {
		t.Errorf("new suite result = %+v, want not run", got)
	}
}

func TestSessionRescanToEmptyClearsResults(t *testing.T) {
	session := NewSession()
	key := suiteKey(":data", "jvmTest", TypeIntegration)
	session.SetResult(key, Result{Status: StatusPassed, Passed: 3})
	session.Keep(nil)
	if got := session.Result(key); got.Status != StatusNotRun {
		t.Fatalf("result after empty rescan = %+v", got)
	}
}

func TestSessionResetResult(t *testing.T) {
	session := NewSession()
	key := suiteKey(":data", "jvmTest", TypeIntegration)
	session.SetResult(key, Result{Status: StatusRunning})
	session.ResetResult(key)
	if got := session.Result(key); got.Status != StatusNotRun {
		t.Fatalf("reset result = %+v", got)
	}
}

func TestStatusFinished(t *testing.T) {
	cases := map[Status]bool{
		StatusNotRun:    false,
		StatusRunning:   false,
		StatusPassed:    true,
		StatusFailed:    true,
		StatusCancelled: true,
	}
	for status, want := range cases {
		if got := status.Finished(); got != want {
			t.Errorf("%q.Finished() = %v, want %v", status, got, want)
		}
	}
}
