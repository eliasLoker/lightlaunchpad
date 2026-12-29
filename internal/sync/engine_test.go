package sync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/project"
)

type nextResult struct {
	event Event
	ok    bool
}

func startReader(run *Run) <-chan nextResult {
	out := make(chan nextResult)
	go func() {
		defer close(out)
		for {
			event, ok := run.Next()
			out <- nextResult{event: event, ok: ok}
			if !ok || event.Kind == EventFinished {
				return
			}
		}
	}()
	return out
}

func readNext(t *testing.T, events <-chan nextResult) nextResult {
	t.Helper()
	select {
	case next, ok := <-events:
		if !ok {
			t.Fatal("event stream closed")
		}
		return next
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for sync event")
		return nextResult{}
	}
}

func collectRun(t *testing.T, run *Run) ([]Event, Result) {
	t.Helper()
	events := startReader(run)
	var collected []Event
	for {
		next := readNext(t, events)
		if !next.ok {
			t.Fatal("stream closed before finished event")
		}
		if next.event.Kind == EventFinished {
			if next.event.Result == nil {
				t.Fatal("finished event has no result")
			}
			return collected, *next.event.Result
		}
		collected = append(collected, next.event)
	}
}

func payload(t *testing.T, value map[string]any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return markerPrefix + string(data)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func writeGradlew(t *testing.T, lines []string, exitCode int) string {
	t.Helper()
	var body strings.Builder
	body.WriteString("#!/bin/sh\n")
	for _, line := range lines {
		fmt.Fprintf(&body, "printf '%%s\\n' %s\n", shellQuote(line))
	}
	fmt.Fprintf(&body, "exit %d\n", exitCode)
	path := filepath.Join(t.TempDir(), "gradlew")
	if err := os.WriteFile(path, []byte(body.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func startRun(t *testing.T, path string, target project.Selection) *Run {
	t.Helper()
	run, err := Start(Options{
		Dir:         t.TempDir(),
		GradlewPath: path,
		Target:      target,
	})
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func markerBundle(t *testing.T, includeResolve bool) []string {
	t.Helper()
	lines := []string{
		payload(t, map[string]any{"type": "phase", "phase": "configure", "status": "done"}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_modules", "status": "started"}),
		payload(t, map[string]any{
			"type": "modules",
			"modules": []map[string]any{
				{"path": ":app", "name": "app", "kind": "android_app"},
				{"path": ":lib", "name": "lib", "kind": "android_library"},
			},
		}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_modules", "status": "done", "count": 2}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_variants", "status": "started"}),
		payload(t, map[string]any{
			"type": "variants",
			"variants": []map[string]any{
				{"module": ":app", "variants": []string{"debug", "release"}},
			},
		}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_variants", "status": "done", "count": 2}),
		payload(t, map[string]any{"type": "target", "module": ":app", "variant": "debug"}),
	}
	if includeResolve {
		lines = append(lines,
			payload(t, map[string]any{"type": "phase", "phase": "resolve_dependencies", "status": "started"}),
			payload(t, map[string]any{"type": "phase", "phase": "resolve_dependencies", "status": "done"}),
		)
	}
	return lines
}

func TestEmbeddedInitScriptMatchesProtocol(t *testing.T) {
	script := string(initScript)
	for _, want := range []string{
		markerPrefix,
		`"llpSync"`,
		`"llpModule"`,
		`"llpVariant"`,
		"compileClasspath",
		"runtimeConfiguration",
		`"com.android.application"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("init script is missing %q", want)
		}
	}
}

func TestInvocationArgs(t *testing.T) {
	args := invocationArgs("/tmp/init.gradle", project.Selection{Module: ":app", Variant: "debug"})
	want := []string{
		"--console=plain",
		"--init-script", "/tmp/init.gradle",
		"-PllpModule=:app",
		"-PllpVariant=debug",
		"llpSync",
	}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Errorf("args = %q, want %q", args, want)
	}
}

func TestStartRejectsEmptyOptions(t *testing.T) {
	if _, err := Start(Options{GradlewPath: "/bin/true"}); err == nil {
		t.Error("expected error for empty project directory")
	}
	if _, err := Start(Options{Dir: t.TempDir()}); err == nil {
		t.Error("expected error for empty gradlew path")
	}
}

func TestRunSuccessParsesMarkersAndModel(t *testing.T) {
	lines := markerBundle(t, true)
	lines = append(lines,
		"> Task :llpSync",
		markerPrefix+"not-json",
		payload(t, map[string]any{"type": "unknown"}),
		"BUILD SUCCESSFUL",
	)
	path := writeGradlew(t, lines, 0)
	run := startRun(t, path, project.Selection{Module: ":app", Variant: "debug"})

	events, result := collectRun(t, run)
	if !result.Succeeded || result.Canceled || result.NoTarget || result.FailedPhase != "" {
		t.Fatalf("result = %+v", result)
	}
	if result.Target != (project.Selection{Module: ":app", Variant: "debug"}) {
		t.Errorf("target = %+v", result.Target)
	}
	if len(result.Model.Modules) != 2 {
		t.Fatalf("modules = %+v", result.Model.Modules)
	}
	app, ok := result.Model.Module(":app")
	if !ok || len(app.Variants) != 2 || app.Variants[0].Name != "debug" {
		t.Errorf("app module = %+v", app)
	}
	if !app.Capabilities.Sync {
		t.Error("app should be syncable")
	}
	lib, _ := result.Model.Module(":lib")
	if lib.Capabilities.Launchable || len(lib.Variants) != 0 {
		t.Errorf("library module = %+v", lib)
	}

	var outputs []string
	phaseEvents := 0
	modelEvents := 0
	targetEvents := 0
	for _, event := range events {
		switch event.Kind {
		case EventOutput:
			outputs = append(outputs, event.Line)
		case EventPhase:
			phaseEvents++
		case EventModel:
			modelEvents++
		case EventTarget:
			targetEvents++
		}
	}
	if len(outputs) != 2 || outputs[0] != "> Task :llpSync" || outputs[1] != "BUILD SUCCESSFUL" {
		t.Errorf("outputs = %q", outputs)
	}
	if phaseEvents != 8 || modelEvents != 2 || targetEvents != 1 {
		t.Errorf("events: phase=%d model=%d target=%d", phaseEvents, modelEvents, targetEvents)
	}
	if len(result.Phases) != 4 {
		t.Fatalf("phases = %+v", result.Phases)
	}
	for _, phase := range result.Phases {
		if phase.Status != PhaseDone {
			t.Errorf("phase %s = %s", phase.Phase, phase.Status)
		}
	}
	if result.Phases[1].Count != 2 || result.Phases[2].Count != 2 {
		t.Errorf("phase counts = %+v", result.Phases)
	}
	if _, err := os.Stat(run.tempDir); !os.IsNotExist(err) {
		t.Errorf("temp directory still exists: %v", err)
	}
}

func TestRunReportsFailedPhaseAndKeepsLog(t *testing.T) {
	lines := markerBundle(t, false)
	lines = append(lines,
		payload(t, map[string]any{"type": "phase", "phase": "resolve_dependencies", "status": "started"}),
		payload(t, map[string]any{
			"type":   "phase",
			"phase":  "resolve_dependencies",
			"status": "failed",
			"reason": "Could not resolve all files\nmore detail",
		}),
		"FAILURE: Build failed with an exception.",
		"* What went wrong:",
		"Execution failed for task ':app:dependencies'.",
		"* Try:",
		"Run with --stacktrace",
	)
	path := writeGradlew(t, lines, 1)
	run := startRun(t, path, project.Selection{Module: ":app", Variant: "debug"})

	events, result := collectRun(t, run)
	if result.Succeeded || result.NoTarget || result.Canceled {
		t.Fatalf("result = %+v", result)
	}
	if result.FailedPhase != PhaseResolveDependencies {
		t.Errorf("failed phase = %q", result.FailedPhase)
	}
	if result.Reason != "Could not resolve all files" {
		t.Errorf("reason = %q", result.Reason)
	}
	if result.ExitCode != 1 {
		t.Errorf("exit code = %d", result.ExitCode)
	}
	if result.Phases[3].Status != PhaseFailed {
		t.Errorf("resolve phase = %+v", result.Phases[3])
	}
	var foundLog bool
	for _, event := range events {
		if event.Kind == EventOutput && event.Line == "* What went wrong:" {
			foundLog = true
		}
	}
	if !foundLog {
		t.Error("Gradle failure log missing from output events")
	}
}

func TestRunAttributesConfigurationFailure(t *testing.T) {
	lines := []string{
		"FAILURE: Build failed with an exception.",
		"* What went wrong:",
		"broken settings",
		"* Try:",
	}
	path := writeGradlew(t, lines, 1)
	run := startRun(t, path, project.Selection{Module: ":app", Variant: "Debug"})

	_, result := collectRun(t, run)
	if result.Succeeded || result.FailedPhase != PhaseConfigure {
		t.Fatalf("result = %+v", result)
	}
	if result.Reason != "broken settings" {
		t.Errorf("reason = %q", result.Reason)
	}
	if result.Phases[0].Status != PhaseFailed {
		t.Errorf("configure phase = %+v", result.Phases[0])
	}
	for _, phase := range result.Phases[1:] {
		if phase.Status != PhasePending {
			t.Errorf("later phase %s = %s", phase.Phase, phase.Status)
		}
	}
}

func TestRunReportsNoSyncableTarget(t *testing.T) {
	lines := []string{
		payload(t, map[string]any{"type": "phase", "phase": "configure", "status": "done"}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_modules", "status": "started"}),
		payload(t, map[string]any{
			"type": "modules",
			"modules": []map[string]any{
				{"path": ":lib", "name": "lib", "kind": "android_library"},
			},
		}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_modules", "status": "done", "count": 1}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_variants", "status": "started"}),
		payload(t, map[string]any{"type": "variants", "variants": []any{}}),
		payload(t, map[string]any{"type": "phase", "phase": "discover_variants", "status": "done", "count": 0}),
		payload(t, map[string]any{"type": "no_target", "reason": "No syncable target"}),
	}
	path := writeGradlew(t, lines, 0)
	run := startRun(t, path, project.Selection{Module: ":app", Variant: "Debug"})

	_, result := collectRun(t, run)
	if result.Succeeded || !result.NoTarget || result.Canceled {
		t.Fatalf("result = %+v", result)
	}
	if result.Reason != "No syncable target" {
		t.Errorf("reason = %q", result.Reason)
	}
	if result.FailedPhase != "" || result.Phases[3].Status != PhasePending {
		t.Errorf("phases = %+v", result.Phases)
	}
	if len(result.Model.Modules) != 1 {
		t.Errorf("model = %+v", result.Model)
	}
}

func TestRunCancelDuringResolve(t *testing.T) {
	lines := markerBundle(t, false)
	lines = append(lines,
		payload(t, map[string]any{"type": "phase", "phase": "resolve_dependencies", "status": "started"}),
	)
	var body strings.Builder
	body.WriteString("#!/bin/sh\n")
	for _, line := range lines {
		fmt.Fprintf(&body, "printf '%%s\\n' %s\n", shellQuote(line))
	}
	body.WriteString("printf 'waiting\\n'\n")
	body.WriteString("sleep 30\n")
	path := filepath.Join(t.TempDir(), "gradlew")
	if err := os.WriteFile(path, []byte(body.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	run := startRun(t, path, project.Selection{Module: ":app", Variant: "debug"})
	events := startReader(run)

	for {
		next := readNext(t, events)
		if !next.ok {
			t.Fatal("stream closed before waiting line")
		}
		if next.event.Kind == EventOutput && next.event.Line == "waiting" {
			break
		}
	}
	run.Cancel()

	var result *Result
	for {
		next := readNext(t, events)
		if !next.ok {
			t.Fatal("stream closed before finished event")
		}
		if next.event.Kind == EventFinished {
			result = next.event.Result
			break
		}
	}
	if result == nil {
		t.Fatal("missing result")
	}
	if !result.Canceled || result.Succeeded || result.Reason != "Canceled" {
		t.Errorf("result = %+v", result)
	}
	if result.FailedPhase != PhaseResolveDependencies {
		t.Errorf("failed phase = %q", result.FailedPhase)
	}
	if _, err := os.Stat(run.tempDir); !os.IsNotExist(err) {
		t.Errorf("temp directory still exists: %v", err)
	}
}
