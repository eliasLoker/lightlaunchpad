package runner

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func requirePOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("runner test uses /bin/sh and POSIX process groups")
	}
}

func collect(t *testing.T, s *Session) ([]string, Result) {
	t.Helper()
	var lines []string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case ev, ok := <-s.Events():
			if !ok {
				t.Fatal("events closed before exit event")
			}
			switch ev.Kind {
			case KindLine:
				lines = append(lines, ev.Line)
			case KindExited:
				return lines, ev.Result
			}
		case <-timeout:
			t.Fatal("timed out waiting for process")
		}
	}
}

func TestStartStreamsLinesAndExitsZero(t *testing.T) {
	requirePOSIXShell(t)
	s, err := Start(Spec{
		Name: "test",
		Path: "/bin/sh",
		Args: []string{"-c", "printf 'one\\n'; sleep 0.05; printf 'two\\n'; printf 'err\\n' >&2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines, res := collect(t, s)
	if res.ExitCode != 0 || res.Err != nil || res.Canceled {
		t.Errorf("result = %+v", res)
	}
	if res.Duration <= 0 {
		t.Error("duration should be positive")
	}
	got := strings.Join(lines, ",")
	if !strings.Contains(got, "one") || !strings.Contains(got, "two") || !strings.Contains(got, "err") {
		t.Errorf("lines = %q", got)
	}
}

func TestStartReportsExitCode(t *testing.T) {
	requirePOSIXShell(t)
	s, err := Start(Spec{Name: "test", Path: "/bin/sh", Args: []string{"-c", "echo oops >&2; exit 3"}})
	if err != nil {
		t.Fatal(err)
	}
	lines, res := collect(t, s)
	if res.ExitCode != 3 || res.Err != nil || res.Canceled {
		t.Errorf("result = %+v", res)
	}
	if len(lines) != 1 || lines[0] != "oops" {
		t.Errorf("lines = %q", lines)
	}
}

func TestCancelKillsProcessGroup(t *testing.T) {
	requirePOSIXShell(t)
	s, err := Start(Spec{Name: "test", Path: "/bin/sh", Args: []string{"-c", "sleep 30 & echo $!; wait"}})
	if err != nil {
		t.Fatal(err)
	}

	var childPID string
	select {
	case ev := <-s.Events():
		if ev.Kind != KindLine {
			t.Fatalf("unexpected event %+v", ev)
		}
		childPID = strings.TrimSpace(ev.Line)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for child pid")
	}

	start := time.Now()
	s.Cancel()

	var res Result
	timeout := time.After(10 * time.Second)
loop:
	for {
		select {
		case ev, ok := <-s.Events():
			if !ok {
				t.Fatal("events closed without exit")
			}
			if ev.Kind == KindExited {
				res = ev.Result
				break loop
			}
		case <-timeout:
			t.Fatal("timed out waiting for cancellation")
		}
	}
	if !res.Canceled {
		t.Errorf("result should be canceled: %+v", res)
	}
	if elapsed := time.Since(start); elapsed > cancelGrace+3*time.Second {
		t.Errorf("cancellation took %v", elapsed)
	}
	if childPID != "" && processAlive(childPID) {
		t.Errorf("child process %s survived cancellation", childPID)
	}
}

func processAlive(pid string) bool {
	out, err := exec.Command("ps", "-p", pid).Output()
	return err == nil && strings.Contains(string(out), pid)
}

func TestStartMissingBinary(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-binary")
	if _, err := Start(Spec{Name: "test", Path: missing}); err == nil {
		t.Fatal("expected error for missing binary")
	}
}

func TestStartEmptyPath(t *testing.T) {
	if _, err := Start(Spec{Name: "test"}); err == nil {
		t.Fatal("expected error for empty path")
	}
}
