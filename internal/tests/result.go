package tests

import (
	"encoding/json"
	"fmt"
	"strings"

	"lightlaunchpad/internal/runner"
)

const (
	runMarkerPrefix   = "@@LIGHLLAUNCHPAD_TESTS_RESULT@@"
	maxCapturedOutput = 1000
)

type runMarker struct {
	Type    string `json:"type"`
	Passed  int    `json:"passed"`
	Failed  int    `json:"failed"`
	Skipped int    `json:"skipped"`
}

type runParser struct {
	lines     []string
	hasResult bool
	passed    int
	failed    int
	skipped   int
}

func newRunParser() *runParser {
	return &runParser{}
}

func (p *runParser) addLine(line string) bool {
	if raw, ok := runMarkerPayload(line); ok {
		var marker runMarker
		if json.Unmarshal(raw, &marker) == nil && marker.Type == "result" {
			p.hasResult = true
			p.passed += marker.Passed
			p.failed += marker.Failed
			p.skipped += marker.Skipped
		}
		return true
	}
	if len(p.lines) >= maxCapturedOutput {
		p.lines = p.lines[len(p.lines)-maxCapturedOutput+1:]
	}
	p.lines = append(p.lines, line)
	return false
}

func (p *runParser) result(exited runner.Result) (Result, string) {
	result := Result{
		Passed:   p.passed,
		Failed:   p.failed,
		Skipped:  p.skipped,
		Duration: exited.Duration,
	}
	if exited.Canceled {
		result.Status = StatusCancelled
		return result, ""
	}
	switch {
	case exited.Err != nil:
		result.Status = StatusFailed
		return result, exited.Err.Error()
	case exited.ExitCode != 0:
		result.Status = StatusFailed
		return result, failureReasonFromLines(p.lines, exited.ExitCode, "Test run failed")
	case !p.hasResult:
		result.Status = StatusFailed
		return result, "ended without a test result"
	case p.failed > 0:
		result.Status = StatusFailed
		return result, ""
	default:
		result.Status = StatusPassed
		return result, ""
	}
}

func runMarkerPayload(line string) ([]byte, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, runMarkerPrefix) {
		return nil, false
	}
	return []byte(strings.TrimSpace(strings.TrimPrefix(trimmed, runMarkerPrefix))), true
}

func failureReasonFromLines(lines []string, exitCode int, fallback string) string {
	for i, line := range lines {
		if !strings.Contains(line, "What went wrong") {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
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
	return fallback
}
