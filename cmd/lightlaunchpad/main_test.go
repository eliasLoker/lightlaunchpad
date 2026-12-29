package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
