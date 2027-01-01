package daemon

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"lightlaunchpad/internal/runner"
)

func TestStartValidatesOptions(t *testing.T) {
	if _, err := Start(Options{GradlewPath: "/tmp/gradlew"}); err == nil {
		t.Fatal("empty project directory should fail")
	}
	if _, err := Start(Options{Dir: t.TempDir()}); err == nil {
		t.Fatal("empty gradlew path should fail")
	}
}

func TestStartRunsGradlewStop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell wrapper fixture")
	}
	dir := t.TempDir()
	argsPath := filepath.Join(dir, "args")
	gradlew := filepath.Join(dir, "gradlew")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > '" + argsPath + "'\n" +
		"echo \"Stopping Daemon(s)\"\n"
	if err := os.WriteFile(gradlew, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	run, err := Start(Options{Dir: dir, GradlewPath: gradlew, Env: os.Environ()})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	var result runner.Result
	for {
		event, ok := run.Next()
		if !ok {
			break
		}
		switch event.Kind {
		case runner.KindLine:
			lines = append(lines, event.Line)
		case runner.KindExited:
			result = event.Result
		}
	}
	if result.Err != nil || result.ExitCode != 0 || result.Canceled {
		t.Fatalf("result = %+v", result)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "Stopping Daemon(s)") {
		t.Fatalf("output = %q", lines)
	}
	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(args)) != "--stop" {
		t.Fatalf("gradlew args = %q, want --stop", args)
	}
}
