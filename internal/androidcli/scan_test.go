package androidcli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func fakeAndroidScript(t *testing.T, body string) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell script fake is not available on Windows")
	}
	dir := t.TempDir()
	logPath := filepath.Join(dir, "calls.log")
	scriptPath := filepath.Join(dir, "android")
	script := "#!/bin/sh\necho \"$@\" >> \"$LOG\"\n" + body
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return scriptPath, logPath
}

func TestScanModulesSequentiallyWithPartialFailure(t *testing.T) {
	script, logPath := fakeAndroidScript(t, `case "$*" in
  *:app*) echo '{"success": true, "previews": [{"methodFqn": "com.app.HomeKt.HomePreview"}, {"methodFqn": "com.app.HomeKt.HomePreview"}]}'; echo "pack downloaded" >&2 ;;
  *:bad*) echo "error: bad module" >&2; exit 1 ;;
  *:empty*) echo '{"success": true, "previews": []}' ;;
esac
`)
	scan := StartScan(ScanOptions{
		Path: script,
		Dir:  t.TempDir(),
		Env:  append(os.Environ(), "LOG="+logPath),
		Modules: []Module{
			{Path: ":app", Variant: "debug", All: true},
			{Path: ":bad", Variant: "debug"},
			{Path: ":empty", Variant: "debug"},
		},
	})
	var started []string
	var results []ModuleResult
	var lines []string
	for {
		event, ok := scan.Next()
		if !ok {
			t.Fatal("scan ended without ScanDone")
		}
		switch event.Kind {
		case ScanModuleStarted:
			started = append(started, event.Module)
			if event.Index != len(started) || event.Total != 3 {
				t.Errorf("progress = %d/%d, want %d/3", event.Index, event.Total, len(started))
			}
		case ScanOutput:
			lines = append(lines, event.Line)
		case ScanModuleFinished:
			results = append(results, event.Result)
		case ScanDone:
			results = event.Results
			if event.Canceled {
				t.Fatal("scan should not be canceled")
			}
			goto done
		}
	}
done:
	if strings.Join(started, ",") != ":app,:bad,:empty" {
		t.Fatalf("started modules = %v", started)
	}
	if len(results) != 3 {
		t.Fatalf("results = %+v", results)
	}
	if len(results[0].Previews) != 1 || results[0].Previews[0].File != "Home.kt" || !results[0].All {
		t.Fatalf("app result = %+v", results[0])
	}
	if !strings.Contains(results[1].Err, "error: bad module") {
		t.Fatalf("bad module error = %q", results[1].Err)
	}
	if len(results[2].Previews) != 0 || results[2].Err != "" {
		t.Fatalf("empty module result = %+v", results[2])
	}
	if len(lines) == 0 || !strings.Contains(strings.Join(lines, "\n"), "pack downloaded") {
		t.Fatalf("streamed lines = %v", lines)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	order := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(order) != 3 {
		t.Fatalf("calls = %v", order)
	}
	if !strings.Contains(order[0], ":app@debug") || !strings.Contains(order[0], "--all") {
		t.Errorf("first call = %q", order[0])
	}
	if strings.Contains(order[1], "--all") || !strings.Contains(order[1], ":bad@debug") {
		t.Errorf("library call should use variant without --all: %q", order[1])
	}
}

func TestScanCancelStopsCurrentModule(t *testing.T) {
	script, _ := fakeAndroidScript(t, `sleep 5`)
	scan := StartScan(ScanOptions{
		Path: script,
		Dir:  t.TempDir(),
		Env:  append(os.Environ(), "LOG="+filepath.Join(t.TempDir(), "calls.log")),
		Modules: []Module{
			{Path: ":app", Variant: "debug"},
			{Path: ":lib", Variant: "debug"},
		},
	})
	event, ok := scan.Next()
	if !ok || event.Kind != ScanModuleStarted {
		t.Fatalf("first event = %+v ok=%v", event, ok)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		scan.Cancel()
	}()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("scan did not stop after cancel")
		default:
		}
		event, ok := scan.Next()
		if !ok {
			t.Fatal("expected ScanDone event")
		}
		if event.Kind == ScanDone {
			if !event.Canceled {
				t.Fatal("ScanDone should be canceled")
			}
			return
		}
	}
}
