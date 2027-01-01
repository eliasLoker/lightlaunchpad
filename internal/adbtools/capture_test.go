package adbtools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func requirePOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("adbtools capture tests use POSIX shell scripts")
	}
}

func writeFakeAdb(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "adb")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func collectCapture(t *testing.T, capture *Capture) ([]string, CaptureResult) {
	t.Helper()
	var lines []string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case event, ok := <-capture.events:
			if !ok {
				t.Fatal("capture events closed without a finished event")
			}
			switch event.Kind {
			case CaptureOutputLine:
				lines = append(lines, event.Line)
			case CaptureFinished:
				return lines, event.Result
			}
		case <-timeout:
			t.Fatal("timed out waiting for capture")
		}
	}
}

func TestScreenshotSpecArgs(t *testing.T) {
	spec := ScreenshotSpec("/sdk/platform-tools/adb", "emulator-5554", []string{"PATH=/bin"})
	if spec.Path != "/sdk/platform-tools/adb" {
		t.Fatalf("path = %q", spec.Path)
	}
	if strings.Join(spec.Args, " ") != "-s emulator-5554 exec-out screencap -p" {
		t.Fatalf("args = %v", spec.Args)
	}
	if len(spec.Env) != 1 || spec.Env[0] != "PATH=/bin" {
		t.Fatalf("env = %v", spec.Env)
	}
}

func TestCaptureSuccessWritesPngAtomically(t *testing.T) {
	requirePOSIX(t)
	payloadPath := filepath.Join(t.TempDir(), "payload.png")
	payload := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("payload")...)
	if err := os.WriteFile(payloadPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	adb := writeFakeAdb(t, "exec cat '"+payloadPath+"'")
	root := filepath.Join(t.TempDir(), "screenshots")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	capture, err := StartCapture(CaptureOptions{
		AdbPath:   adb,
		Serial:    "emulator-5554",
		CacheRoot: root,
		Now:       func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	lines, result := collectCapture(t, capture)
	if len(lines) != 0 {
		t.Fatalf("unexpected output lines: %v", lines)
	}
	if result.Canceled || result.Err != nil || result.ExitCode != 0 {
		t.Fatalf("result = %+v", result)
	}
	want := filepath.Join(root, "emulator-5554", "20260102-030405.png")
	if result.Path != want || result.FileName != "20260102-030405.png" {
		t.Fatalf("path/file = %q/%q, want %q", result.Path, result.FileName, want)
	}
	got, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("saved content = %q", got)
	}
	entries, err := os.ReadDir(filepath.Dir(want))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "20260102-030405.png" {
		t.Fatalf("device dir entries = %+v", entries)
	}
}

func TestCaptureSameSecondUsesNumericSuffix(t *testing.T) {
	requirePOSIX(t)
	payloadPath := filepath.Join(t.TempDir(), "payload.png")
	if err := os.WriteFile(payloadPath, append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0), 0o644); err != nil {
		t.Fatal(err)
	}
	adb := writeFakeAdb(t, "exec cat '"+payloadPath+"'")
	root := filepath.Join(t.TempDir(), "screenshots")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	opts := CaptureOptions{AdbPath: adb, Serial: "emulator-5554", CacheRoot: root, Now: func() time.Time { return now }}

	first, err := StartCapture(opts)
	if err != nil {
		t.Fatal(err)
	}
	_, firstResult := collectCapture(t, first)
	if firstResult.Err != nil {
		t.Fatalf("first result = %+v", firstResult)
	}
	second, err := StartCapture(opts)
	if err != nil {
		t.Fatal(err)
	}
	_, secondResult := collectCapture(t, second)
	if secondResult.Err != nil {
		t.Fatalf("second result = %+v", secondResult)
	}
	if secondResult.FileName != "20260102-030405-1.png" {
		t.Fatalf("second file = %q", secondResult.FileName)
	}
	if firstResult.Path == secondResult.Path {
		t.Fatalf("capture paths collided: %q", firstResult.Path)
	}
}

func TestCaptureNonZeroExitReportsStderrAndRemovesPartialFile(t *testing.T) {
	requirePOSIX(t)
	adb := writeFakeAdb(t, "printf 'partial' >&1\necho \"error: device 'abc' not found\" >&2\nexit 1")
	root := filepath.Join(t.TempDir(), "screenshots")
	capture, err := StartCapture(CaptureOptions{AdbPath: adb, Serial: "abc", CacheRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	lines, result := collectCapture(t, capture)
	if result.Canceled || result.ExitCode != 1 || result.Err == nil {
		t.Fatalf("result = %+v", result)
	}
	if !strings.Contains(result.Err.Error(), "device 'abc' not found") {
		t.Fatalf("error = %q", result.Err)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "device 'abc' not found") {
		t.Fatalf("stderr lines = %v", lines)
	}
	if result.Path != "" || result.FileName != "" {
		t.Fatalf("failed capture reported path %q", result.Path)
	}
	assertNoScreenshotFiles(t, filepath.Join(root, "abc"))
}

func TestCaptureRejectsEmptyAndNonPngOutput(t *testing.T) {
	requirePOSIX(t)
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"empty", ":", "no screenshot data"},
		{"not png", "printf 'not a png image'", "not a PNG image"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			adb := writeFakeAdb(t, tc.body)
			root := filepath.Join(t.TempDir(), "screenshots")
			capture, err := StartCapture(CaptureOptions{AdbPath: adb, Serial: "abc", CacheRoot: root, Now: func() time.Time {
				return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			}})
			if err != nil {
				t.Fatal(err)
			}
			_, result := collectCapture(t, capture)
			if result.Err == nil || !strings.Contains(result.Err.Error(), tc.want) {
				t.Fatalf("result = %+v, want error containing %q", result, tc.want)
			}
			assertNoScreenshotFiles(t, filepath.Join(root, "abc"))
		})
	}
}

func TestCaptureCancellationRemovesTempAndKeepsEarlierScreenshots(t *testing.T) {
	requirePOSIX(t)
	root := filepath.Join(t.TempDir(), "screenshots")
	dir := filepath.Join(root, "abc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	earlier := filepath.Join(dir, "20260102-030404.png")
	if err := os.WriteFile(earlier, []byte("earlier"), 0o644); err != nil {
		t.Fatal(err)
	}
	adb := writeFakeAdb(t, "printf '\\211PNG\\r\\n\\032\\npartial'\nsleep 30")
	capture, err := StartCapture(CaptureOptions{
		AdbPath:   adb,
		Serial:    "abc",
		CacheRoot: root,
		Now: func() time.Time {
			return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	capture.Cancel()
	start := time.Now()
	_, result := collectCapture(t, capture)
	if !result.Canceled {
		t.Fatalf("result = %+v, want canceled", result)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("cancellation took %v", elapsed)
	}
	if _, err := os.Stat(earlier); err != nil {
		t.Fatalf("earlier screenshot removed: %v", err)
	}
	assertNoScreenshotFilesExcept(t, dir, "20260102-030404.png")
}

func TestCaptureStartFailureRemovesTempFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-adb")
	root := filepath.Join(t.TempDir(), "screenshots")
	if _, err := StartCapture(CaptureOptions{AdbPath: missing, Serial: "abc", CacheRoot: root}); err == nil {
		t.Fatal("expected start error for missing adb")
	}
	assertNoScreenshotFiles(t, filepath.Join(root, "abc"))
}

func TestCaptureCacheRootAndSerialSanitization(t *testing.T) {
	if got := CacheRoot("/home/u/.cache", "/tmp"); got != filepath.Join("/home/u/.cache", "lightlaunchpad", "screenshots") {
		t.Fatalf("CacheRoot = %q", got)
	}
	if got := CacheRoot("", "/tmp"); got != filepath.Join("/tmp", "lightlaunchpad", "screenshots") {
		t.Fatalf("CacheRoot fallback = %q", got)
	}
	if got := SanitizeSerial("emulator 5554/../evil"); got != "emulator_5554_.._evil" {
		t.Fatalf("SanitizeSerial = %q", got)
	}
	if got := SanitizeSerial(" ._ "); got != "device" {
		t.Fatalf("SanitizeSerial empty = %q", got)
	}
	if got := DeviceDir("/root", "emulator-5554"); got != filepath.Join("/root", "emulator-5554") {
		t.Fatalf("DeviceDir = %q", got)
	}
}

func TestUniquePathUsesTimestampAndSuffix(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	first := UniquePath(dir, now)
	if filepath.Base(first) != "20260102-030405.png" {
		t.Fatalf("first = %q", first)
	}
	if err := os.WriteFile(first, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := UniquePath(dir, now)
	if filepath.Base(second) != "20260102-030405-1.png" {
		t.Fatalf("second = %q", second)
	}
	if err := os.WriteFile(second, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	third := UniquePath(dir, now)
	if filepath.Base(third) != "20260102-030405-2.png" {
		t.Fatalf("third = %q", third)
	}
}

func assertNoScreenshotFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("screenshot directory should be empty: %+v", entries)
	}
}

func assertNoScreenshotFilesExcept(t *testing.T, dir, keep string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != keep {
			t.Fatalf("unexpected remaining entry %q", entry.Name())
		}
	}
}
