package main

import (
	"bytes"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"lightlaunchpad/internal/version"
)

func preserveLogger(t *testing.T) {
	t.Helper()
	output := log.Writer()
	prefix := log.Prefix()
	flags := log.Flags()
	t.Cleanup(func() {
		log.SetOutput(output)
		log.SetPrefix(prefix)
		log.SetFlags(flags)
	})
}

func TestSetupLoggingDiscardsByDefault(t *testing.T) {
	preserveLogger(t)
	f, err := setupLogging("")
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	if f != nil {
		t.Fatal("logging without a path should not open a file")
	}
	if log.Writer() != io.Discard {
		t.Fatalf("default log writer = %T, want io.Discard", log.Writer())
	}
	log.Print("must not reach the TUI terminal")
}

func TestSetupLoggingWritesToFileWhenEnabled(t *testing.T) {
	preserveLogger(t)
	path := filepath.Join(t.TempDir(), "llp.log")
	f, err := setupLogging(path)
	if err != nil {
		t.Fatalf("setupLogging: %v", err)
	}
	if f == nil {
		t.Fatal("logging with a path should open a file")
	}
	log.Print("build finished")
	if err := f.Close(); err != nil {
		t.Fatalf("close log: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(data), "build finished") {
		t.Fatalf("log file = %q, want task message", data)
	}
}

func TestRunLogsStartupDiagnostics(t *testing.T) {
	preserveLogger(t)
	path := filepath.Join(t.TempDir(), "llp.log")
	t.Setenv("LLP_DEBUG", path)

	var ranDir string
	code := run(func(dir, home string) error {
		ranDir = dir
		return nil
	})
	if code != 0 {
		t.Fatalf("run() = %d, want 0", code)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	logText := string(data)
	for _, want := range []string{
		"starting in " + ranDir,
		"version: " + version.Label(),
		"os: " + runtime.GOOS + "/" + runtime.GOARCH,
		"tools:",
	} {
		if !strings.Contains(logText, want) {
			t.Errorf("log missing %q:\n%s", want, logText)
		}
	}
}

func TestRunRecoversPanicIntoDebugLog(t *testing.T) {
	preserveLogger(t)
	path := filepath.Join(t.TempDir(), "llp.log")
	t.Setenv("LLP_DEBUG", path)

	code := run(func(dir, home string) error {
		panic("forced panic")
	})
	if code == 0 {
		t.Fatal("run() should return a non-zero exit code after a panic")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	logText := string(data)
	for _, want := range []string{"panic: forced panic", "goroutine ", "runtime/debug.Stack"} {
		if !strings.Contains(logText, want) {
			t.Errorf("log missing %q:\n%s", want, logText)
		}
	}
}

func TestReportPanicWritesToStderrWithoutLog(t *testing.T) {
	var buf bytes.Buffer
	reportPanic("boom", nil, &buf)
	out := buf.String()
	if !strings.Contains(out, "lightlaunchpad: panic: boom") || !strings.Contains(out, "goroutine ") {
		t.Fatalf("stderr = %q", out)
	}
}
