package tests

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/runner"
)

func resultMarkerLine(passed, failed, skipped int) string {
	return fmt.Sprintf(`%s{"type":"result","passed":%d,"failed":%d,"skipped":%d}`, runMarkerPrefix, passed, failed, skipped)
}

func TestRunParserPassedResult(t *testing.T) {
	parser := newRunParser()
	if parser.addLine("> Task :data:jvmTest") {
		t.Fatal("regular line was treated as marker")
	}
	if !parser.addLine(resultMarkerLine(3, 0, 1)) {
		t.Fatal("result marker was not consumed")
	}
	if parser.addLine("BUILD SUCCESSFUL") {
		t.Fatal("regular line was treated as marker")
	}
	duration := 3 * time.Second
	result, reason := parser.result(runner.Result{Duration: duration})
	want := Result{Status: StatusPassed, Passed: 3, Failed: 0, Skipped: 1, Duration: duration}
	if result != want || reason != "" {
		t.Fatalf("result = %+v, reason = %q; want %+v", result, reason, want)
	}
	if len(parser.lines) != 2 {
		t.Fatalf("captured lines = %q", parser.lines)
	}
}

func TestRunParserFailedResultKeepsCountsAndReason(t *testing.T) {
	parser := newRunParser()
	parser.addLine("* What went wrong:")
	parser.addLine("> Test data.DaoIntegrationTest.fails() FAILED")
	parser.addLine(resultMarkerLine(2, 1, 0))
	result, reason := parser.result(runner.Result{ExitCode: 1, Duration: 5 * time.Second})
	if result.Status != StatusFailed || result.Passed != 2 || result.Failed != 1 || result.Duration != 5*time.Second {
		t.Fatalf("result = %+v", result)
	}
	if reason != "> Test data.DaoIntegrationTest.fails() FAILED" {
		t.Fatalf("reason = %q", reason)
	}
}

func TestRunParserFailedResultWithoutMarker(t *testing.T) {
	parser := newRunParser()
	parser.addLine("FAILURE: Build failed with an exception.")
	result, reason := parser.result(runner.Result{ExitCode: 1, Duration: time.Second})
	if result.Status != StatusFailed || result.Passed != 0 || result.Failed != 0 {
		t.Fatalf("result = %+v", result)
	}
	if reason != "Exit code 1" {
		t.Fatalf("reason = %q", reason)
	}
}

func TestRunParserSuccessWithoutMarkerIsEmptyPass(t *testing.T) {
	parser := newRunParser()
	parser.addLine("BUILD SUCCESSFUL")
	result, reason := parser.result(runner.Result{Duration: time.Second})
	if result.Status != StatusPassed || result.Passed != 0 || result.Failed != 0 || result.Skipped != 0 {
		t.Fatalf("result = %+v", result)
	}
	if reason != "" {
		t.Fatalf("reason = %q", reason)
	}
}

func TestRunParserMarkerFailuresFailEvenWithZeroExit(t *testing.T) {
	parser := newRunParser()
	parser.addLine(resultMarkerLine(1, 2, 0))
	result, reason := parser.result(runner.Result{Duration: time.Second})
	if result.Status != StatusFailed || result.Passed != 1 || result.Failed != 2 || reason != "" {
		t.Fatalf("result = %+v, reason = %q", result, reason)
	}
}

func TestRunParserCanceledResult(t *testing.T) {
	parser := newRunParser()
	parser.addLine(resultMarkerLine(1, 0, 0))
	result, reason := parser.result(runner.Result{Canceled: true, Duration: 2 * time.Second})
	if result.Status != StatusCancelled || result.Passed != 1 || result.Duration != 2*time.Second || reason != "" {
		t.Fatalf("result = %+v, reason = %q", result, reason)
	}
}

func TestRunParserExitError(t *testing.T) {
	parser := newRunParser()
	failure := errors.New("wait failed")
	result, reason := parser.result(runner.Result{Err: failure, Duration: time.Second})
	if result.Status != StatusFailed || reason != failure.Error() {
		t.Fatalf("result = %+v, reason = %q", result, reason)
	}
}

func TestRunParserConsumesInvalidAndSumsMarkers(t *testing.T) {
	parser := newRunParser()
	if !parser.addLine(runMarkerPrefix + "not-json") {
		t.Fatal("invalid marker prefix was not consumed")
	}
	if !parser.addLine(runMarkerPrefix + `{"type":"other","passed":9}`) {
		t.Fatal("unknown marker was not consumed")
	}
	parser.addLine(resultMarkerLine(2, 0, 1))
	parser.addLine(resultMarkerLine(1, 0, 0))
	result, _ := parser.result(runner.Result{Duration: time.Second})
	if result.Status != StatusPassed || result.Passed != 3 || result.Failed != 0 || result.Skipped != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(parser.lines) != 0 {
		t.Fatalf("captured lines = %q", parser.lines)
	}
}

func TestFailureReasonFromLines(t *testing.T) {
	lines := []string{
		"* What went wrong:",
		"",
		"Execution failed for task ':data:jvmTest'.",
		"* Try:",
	}
	if got := failureReasonFromLines(lines, 1, "fallback"); got != "Execution failed for task ':data:jvmTest'." {
		t.Fatalf("reason = %q", got)
	}
	if got := failureReasonFromLines(nil, 2, "fallback"); !strings.Contains(got, "2") {
		t.Fatalf("reason = %q", got)
	}
	if got := failureReasonFromLines(nil, 0, "fallback"); got != "fallback" {
		t.Fatalf("reason = %q", got)
	}
}
