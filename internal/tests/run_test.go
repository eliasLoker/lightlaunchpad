package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func requireRunPOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake Gradle wrapper requires a POSIX shell")
	}
}

func writeRunGradlew(t *testing.T, body string) string {
	t.Helper()
	requireRunPOSIXShell(t)
	path := filepath.Join(t.TempDir(), "gradlew")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func runEventChannel(run *Run) <-chan Event {
	out := make(chan Event)
	go func() {
		defer close(out)
		for {
			event, ok := run.Next()
			if !ok {
				return
			}
			out <- event
		}
	}()
	return out
}

func collectRunEvents(t *testing.T, run *Run) []Event {
	t.Helper()
	events := runEventChannel(run)
	timeout := time.After(10 * time.Second)
	var collected []Event
	for {
		select {
		case event, ok := <-events:
			if !ok {
				return collected
			}
			collected = append(collected, event)
		case <-timeout:
			t.Fatal("timed out waiting for test run")
		}
	}
}

func TestStartValidatesOptions(t *testing.T) {
	validSuite := suite(t, ":data", "jvmTest", TypeIntegration, "data.DaoIntegrationTest")
	valid := Options{
		Dir:         t.TempDir(),
		GradlewPath: "/bin/true",
		Plan:        PlanSuite(validSuite),
	}
	cases := []struct {
		name   string
		mutate func(*Options)
		want   string
	}{
		{"dir", func(o *Options) { o.Dir = "" }, "project directory is empty"},
		{"gradlew", func(o *Options) { o.GradlewPath = "" }, "gradlew path is empty"},
		{"type", func(o *Options) { o.Plan.Type = "unknown" }, "test type"},
		{"empty plan", func(o *Options) { o.Plan = Plan{Type: TypeIntegration} }, "no suites to run"},
		{"invalid key", func(o *Options) {
			o.Plan = Plan{Type: TypeIntegration, Suites: []Suite{{Key: SuiteKey{}, Classes: []string{"ExampleTest"}}}}
		}, "is invalid"},
		{"type mismatch", func(o *Options) {
			o.Plan = Plan{Type: TypeIntegration, Suites: []Suite{suite(t, ":data", "jvmTest", TypeUnit, "data.MapperTest")}}
		}, "does not match"},
		{"empty classes", func(o *Options) {
			o.Plan = Plan{Type: TypeIntegration, Suites: []Suite{{Key: suiteKey(":data", "jvmTest", TypeIntegration)}}}
		}, "no test classes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			options := valid
			tc.mutate(&options)
			if _, err := Start(options); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Start() error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestStartRunsSingleSuite(t *testing.T) {
	requireRunPOSIXShell(t)
	argFile := filepath.Join(t.TempDir(), "args.txt")
	marker := resultMarkerLine(3, 0, 1)
	script := writeRunGradlew(t, fmt.Sprintf(
		"printf '%%s\\n' \"$@\" > %s\nprintf '%%s\\n' %s\nprintf 'BUILD SUCCESSFUL\\n'\nexit 0\n",
		discoverShellQuote(argFile),
		discoverShellQuote(marker),
	))
	session := NewSession()
	value := suite(t, ":data", "jvmTest", TypeIntegration, "data.DaoIntegrationTest")
	run, err := Start(Options{
		Dir:         t.TempDir(),
		GradlewPath: script,
		Plan:        PlanSuite(value),
		Session:     session,
	})
	if err != nil {
		t.Fatal(err)
	}
	if run.Session() != session {
		t.Fatal("run does not use the provided session")
	}
	events := collectRunEvents(t, run)

	var lines []string
	var started, finished, done int
	for _, event := range events {
		switch event.Kind {
		case EventOutput:
			lines = append(lines, event.Line)
		case EventSuiteStarted:
			started += 1
			if event.Suite != value.Key || event.Index != 1 || event.Total != 1 {
				t.Fatalf("suite started event = %+v", event)
			}
			if finished != 0 {
				t.Fatal("suite started after it finished")
			}
		case EventSuiteFinished:
			finished += 1
			if event.Suite != value.Key || event.Result == nil || event.Result.Status != StatusPassed {
				t.Fatalf("suite finished event = %+v", event)
			}
			if event.Result.Passed != 3 || event.Result.Failed != 0 || event.Result.Skipped != 1 || event.Result.Duration <= 0 {
				t.Fatalf("suite result = %+v", event.Result)
			}
		case EventFinished:
			done += 1
			if event.Err != nil || event.Summary == nil {
				t.Fatalf("finished event = %+v", event)
			}
			summary := event.Summary
			if summary.Type != TypeIntegration || summary.Status != StatusPassed || summary.SuitesPassed != 1 || summary.SuitesFailed != 0 || summary.SuitesCancelled != 0 {
				t.Fatalf("summary = %+v", summary)
			}
			if summary.TestsPassed != 3 || summary.TestsFailed != 0 || summary.TestsSkipped != 1 || summary.Duration <= 0 {
				t.Fatalf("summary counts = %+v", summary)
			}
		}
	}
	if started != 1 || finished != 1 || done != 1 {
		t.Fatalf("events = started %d, finished %d, done %d", started, finished, done)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "$ ./gradlew :data:jvmTest --tests data.DaoIntegrationTest --console=plain") {
		t.Fatalf("output is missing command line: %q", joined)
	}
	if !strings.Contains(joined, "BUILD SUCCESSFUL") {
		t.Fatalf("output is missing gradle line: %q", joined)
	}
	if strings.Contains(joined, runMarkerPrefix) {
		t.Fatalf("output contains result marker: %q", joined)
	}

	stored := session.Result(value.Key)
	if stored.Status != StatusPassed || stored.Passed != 3 || stored.Skipped != 1 || stored.Duration <= 0 {
		t.Fatalf("stored result = %+v", stored)
	}
	summary := session.Summary(TypeIntegration)
	if summary.Status != StatusPassed || summary.SuitesPassed != 1 || summary.TestsPassed != 3 || summary.TestsSkipped != 1 || summary.Duration <= 0 {
		t.Fatalf("stored summary = %+v", summary)
	}

	argsData, err := os.ReadFile(argFile)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(strings.TrimSpace(string(argsData)), "\n")
	want := []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script",
		"",
		"-PllpTestTaskPath=:data:jvmTest",
		":data:jvmTest",
		"--tests",
		"data.DaoIntegrationTest",
	}
	if len(args) != len(want) {
		t.Fatalf("args = %q, want %q", args, want)
	}
	for i := range want {
		if i == 4 {
			if !strings.HasSuffix(args[i], string(os.PathSeparator)+"run.gradle") {
				t.Fatalf("init script arg = %q", args[i])
			}
			continue
		}
		if args[i] != want[i] {
			t.Fatalf("arg %d = %q, want %q", i, args[i], want[i])
		}
	}
	if _, err := os.Stat(run.tempDir); !os.IsNotExist(err) {
		t.Fatalf("temp directory was not removed: %v", err)
	}
}

func TestStartPlansAllTypeAndContinuesAfterFailure(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":third", Suites: []Suite{suite(t, ":third", "jvmTest", TypeUnit, "third.MapperTest")}},
		{Path: ":first", Suites: []Suite{suite(t, ":first", "jvmTest", TypeIntegration, "first.FirstIntegrationTest")}},
		{Path: ":second", Suites: []Suite{suite(t, ":second", "jvmTest", TypeIntegration, "second.SecondIntegrationTest")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanType(discovery, TypeIntegration)
	script := writeRunGradlew(t, fmt.Sprintf(`
case "$*" in
  *":first:jvmTest"*)
    printf '%%s\n' %s
    printf '%%s\n' 'What went wrong:'
    printf '%%s\n' 'first suite failed'
    exit 1
    ;;
  *":second:jvmTest"*)
    printf '%%s\n' %s
    printf '%%s\n' 'BUILD SUCCESSFUL'
    exit 0
    ;;
  *)
    printf '%%s\n' 'unexpected task'
    exit 1
    ;;
esac
`, discoverShellQuote(resultMarkerLine(2, 1, 0)), discoverShellQuote(resultMarkerLine(3, 0, 0))))
	session := NewSession()
	run, err := Start(Options{Dir: t.TempDir(), GradlewPath: script, Plan: plan, Session: session})
	if err != nil {
		t.Fatal(err)
	}
	events := collectRunEvents(t, run)

	var starts []SuiteKey
	var finishes []SuiteKey
	var statuses []Status
	var summary *Summary
	for _, event := range events {
		switch event.Kind {
		case EventSuiteStarted:
			starts = append(starts, event.Suite)
			if event.Index != len(starts) || event.Total != 2 {
				t.Fatalf("start progress = %+v", event)
			}
			if len(finishes) != len(starts)-1 {
				t.Fatalf("suite started before previous finished: starts %v, finishes %v", starts, finishes)
			}
		case EventSuiteFinished:
			finishes = append(finishes, event.Suite)
			statuses = append(statuses, event.Result.Status)
		case EventFinished:
			summary = event.Summary
			if event.Err != nil {
				t.Fatalf("finished with error: %v", event.Err)
			}
		}
	}
	if len(starts) != 2 || starts[0].Module != ":first" || starts[1].Module != ":second" {
		t.Fatalf("starts = %+v", starts)
	}
	if len(finishes) != 2 || finishes[0].Module != ":first" || finishes[1].Module != ":second" {
		t.Fatalf("finishes = %+v", finishes)
	}
	if statuses[0] != StatusFailed || statuses[1] != StatusPassed {
		t.Fatalf("statuses = %v", statuses)
	}
	first := session.Result(suiteKey(":first", "jvmTest", TypeIntegration))
	if first.Status != StatusFailed || first.Passed != 2 || first.Failed != 1 {
		t.Fatalf("first result = %+v", first)
	}
	second := session.Result(suiteKey(":second", "jvmTest", TypeIntegration))
	if second.Status != StatusPassed || second.Passed != 3 || second.Failed != 0 {
		t.Fatalf("second result = %+v", second)
	}
	if got := session.Result(suiteKey(":third", "jvmTest", TypeUnit)); got.Status != StatusNotRun {
		t.Fatalf("suite of another type was run: %+v", got)
	}
	if summary == nil || summary.Status != StatusFailed || summary.SuitesPassed != 1 || summary.SuitesFailed != 1 || summary.SuitesCancelled != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.TestsPassed != 5 || summary.TestsFailed != 1 || summary.TestsSkipped != 0 {
		t.Fatalf("summary counts = %+v", summary)
	}
}

func TestCancelStopsCurrentSuiteAndPreservesOtherStates(t *testing.T) {
	requireRunPOSIXShell(t)
	discovery, err := NewDiscovery([]Module{
		{Path: ":first", Suites: []Suite{suite(t, ":first", "jvmTest", TypeIntegration, "first.FirstIntegrationTest")}},
		{Path: ":second", Suites: []Suite{suite(t, ":second", "jvmTest", TypeIntegration, "second.SecondIntegrationTest")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	script := writeRunGradlew(t, "printf 'started\\n'\nsleep 30 &\nwait\n")
	session := NewSession()
	firstKey := suiteKey(":first", "jvmTest", TypeIntegration)
	secondKey := suiteKey(":second", "jvmTest", TypeIntegration)
	previous := Result{Status: StatusPassed, Passed: 4, Skipped: 1, Duration: 7 * time.Second}
	session.SetResult(firstKey, previous)
	session.SetResult(secondKey, previous)

	run, err := Start(Options{
		Dir:         t.TempDir(),
		GradlewPath: script,
		Plan:        PlanType(discovery, TypeIntegration),
		Session:     session,
	})
	if err != nil {
		t.Fatal(err)
	}
	events := runEventChannel(run)
	var starts []SuiteKey
	var finishes []SuiteKey
	var summary *Summary
	var cancelAt time.Time
	canceled := false
	timeout := time.After(10 * time.Second)
loop:
	for {
		select {
		case event, ok := <-events:
			if !ok {
				break loop
			}
			switch event.Kind {
			case EventOutput:
				if event.Line == "started" && !canceled {
					canceled = true
					cancelAt = time.Now()
					run.Cancel()
				}
			case EventSuiteStarted:
				starts = append(starts, event.Suite)
			case EventSuiteFinished:
				finishes = append(finishes, event.Suite)
				if event.Result.Status != StatusCancelled {
					t.Fatalf("interrupted suite result = %+v", event.Result)
				}
			case EventFinished:
				summary = event.Summary
			}
		case <-timeout:
			t.Fatal("timed out waiting for cancellation")
		}
	}
	if !canceled {
		t.Fatal("fake gradle did not start")
	}
	if elapsed := time.Since(cancelAt); elapsed > 6*time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
	if len(starts) != 1 || starts[0] != firstKey {
		t.Fatalf("starts = %+v", starts)
	}
	if len(finishes) != 1 || finishes[0] != firstKey {
		t.Fatalf("finishes = %+v", finishes)
	}
	if summary == nil || summary.Status != StatusCancelled || summary.SuitesCancelled != 1 || summary.SuitesPassed != 0 || summary.SuitesFailed != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if got := session.Result(firstKey); got.Status != StatusCancelled {
		t.Fatalf("interrupted suite result = %+v", got)
	}
	if got := session.Result(secondKey); got != previous {
		t.Fatalf("unstarted suite result changed: %+v, want %+v", got, previous)
	}
	if got := session.Summary(TypeIntegration); got.Status != StatusCancelled {
		t.Fatalf("stored summary = %+v", got)
	}
	if _, err := os.Stat(run.tempDir); !os.IsNotExist(err) {
		t.Fatalf("temp directory was not removed: %v", err)
	}
}

func TestStartFailureMarksSuiteFailedAndContinues(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":first", Suites: []Suite{suite(t, ":first", "jvmTest", TypeIntegration, "first.FirstIntegrationTest")}},
		{Path: ":second", Suites: []Suite{suite(t, ":second", "jvmTest", TypeIntegration, "second.SecondIntegrationTest")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	session := NewSession()
	run, err := Start(Options{
		Dir:         t.TempDir(),
		GradlewPath: filepath.Join(t.TempDir(), "missing-gradlew"),
		Plan:        PlanType(discovery, TypeIntegration),
		Session:     session,
	})
	if err != nil {
		t.Fatal(err)
	}
	events := collectRunEvents(t, run)
	var finishedSuites int
	var summary *Summary
	var runErr error
	var errorLines int
	for _, event := range events {
		switch event.Kind {
		case EventOutput:
			if strings.HasPrefix(event.Line, "error: ") {
				errorLines += 1
			}
		case EventSuiteFinished:
			finishedSuites += 1
			if event.Result.Status != StatusFailed {
				t.Fatalf("suite result = %+v", event.Result)
			}
		case EventFinished:
			summary = event.Summary
			runErr = event.Err
		}
	}
	if finishedSuites != 2 {
		t.Fatalf("finished suites = %d, want 2", finishedSuites)
	}
	if errorLines != 2 {
		t.Fatalf("error lines = %d, want 2", errorLines)
	}
	if runErr == nil {
		t.Fatal("run error is nil")
	}
	if summary == nil || summary.Status != StatusFailed || summary.SuitesFailed != 2 || summary.SuitesPassed != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if got := session.Summary(TypeIntegration); got.Status != StatusFailed || got.SuitesFailed != 2 {
		t.Fatalf("stored summary = %+v", got)
	}
}

func TestEmbeddedRunScriptMatchesProtocol(t *testing.T) {
	script := string(runScript)
	for _, want := range []string{
		runMarkerPrefix,
		`"llpTestTaskPath"`,
		"org.gradle.api.tasks.testing.Test",
		"outputs.upToDateWhen",
		"afterSuite",
		"successfulTestCount",
		"failedTestCount",
		"skippedTestCount",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("run script is missing %q", want)
		}
	}
}
