package ui

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/clipboard"
	"lightlaunchpad/internal/update"
	"lightlaunchpad/internal/version"
)

func updateCommandMarker() string {
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "curl -fsSL"
}

func TestHeaderShowsUpdateBadge(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	text := plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, "↑ v0.0.2") {
		t.Errorf("header should show update badge:\n%s", text)
	}
}

func TestFooterShowsCopyUpdateHint(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	for _, width := range []int{80, 100, 120} {
		cw := width - 4
		line := m.renderHints(m.footerHints(), cw)
		if got := lipgloss.Width(line); got > cw {
			t.Errorf("width %d: hint line width = %d", width, got)
		}
		text := plain(line)
		if !strings.Contains(text, "u copy update") {
			t.Errorf("width %d: missing copy update hint: %q", width, text)
		}
		if !strings.Contains(text, "l log") {
			t.Errorf("width %d: missing log hint: %q", width, text)
		}
	}
}

func TestCopyUpdateCommandShowsCommandAndCopies(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	next, cmd := m.Update(key("u"))
	if cmd == nil {
		t.Fatal("u should return a clipboard command")
	}
	got := next.(Model)
	joined := strings.Join(got.output, "\n")
	if !strings.Contains(joined, "\n  "+update.InstallCommand(runtime.GOOS)) {
		t.Errorf("output should show the command on its own line, got %q", joined)
	}
	if !strings.Contains(joined, "v0.0.2") {
		t.Errorf("output should show the new version, got %q", joined)
	}
}

func TestUpdateRevealsHiddenOutputWithCommandAndResult(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	m.outputMode = outputHidden
	m.updateLatest = "0.0.2"
	m.width, m.height = 80, 24

	next, _ := m.Update(key("u"))
	m = next.(Model)
	if m.outputMode != outputExpanded || !m.outputFollow {
		t.Fatalf("u should expand hidden output at the tail, mode=%v follow=%v", m.outputMode, m.outputFollow)
	}
	next, _ = m.Update(updateCopiedMsg{backend: "pbcopy"})
	m = next.(Model)
	text := plain(renderDashboard(m, 80, 24))
	for _, want := range []string{"Output", "Update to v0.0.2:", updateCommandMarker(), "Copied update command to clipboard"} {
		if !strings.Contains(text, want) {
			t.Errorf("revealed hidden output missing %q:\n%s", want, text)
		}
	}
}

func TestUpdateRevealsCompactOutputWithCommandAndResult(t *testing.T) {
	m := dashboardModel()
	m.output = outputLines(20)
	m.outputMode = outputCompact
	m.outputFollow = true
	m.updateLatest = "0.0.2"
	m.width, m.height = 80, 24

	next, _ := m.Update(key("u"))
	m = next.(Model)
	if m.outputMode != outputExpanded || !m.outputFollow {
		t.Fatalf("u should expand compact output at the tail, mode=%v follow=%v", m.outputMode, m.outputFollow)
	}
	next, _ = m.Update(updateCopiedMsg{backend: "pbcopy"})
	m = next.(Model)
	text := plain(renderDashboard(m, 80, 24))
	for _, want := range []string{"Update to v0.0.2:", updateCommandMarker(), "Copied update command to clipboard"} {
		if !strings.Contains(text, want) {
			t.Errorf("revealed compact output missing %q:\n%s", want, text)
		}
	}
}

func TestUpdateCopiedSuccessMessage(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	next, cmd := m.Update(updateCopiedMsg{backend: "wl-copy"})
	if cmd != nil {
		t.Fatal("successful copy should not schedule another command")
	}
	joined := strings.Join(next.(Model).output, "\n")
	if !strings.Contains(joined, "Copied update command to clipboard") {
		t.Errorf("output should confirm copy, got %q", joined)
	}
}

func TestUpdateCopiedTmuxMessage(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	next, _ := m.Update(updateCopiedMsg{backend: clipboard.BackendTmux})
	joined := strings.Join(next.(Model).output, "\n")
	if !strings.Contains(joined, "tmux buffer") {
		t.Errorf("output should mention the tmux buffer, got %q", joined)
	}
}

func TestUpdateCopiedFailureFallsBackToTerminal(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	next, cmd := m.Update(updateCopiedMsg{err: errors.New("copy failed")})
	if cmd == nil {
		t.Fatal("failed copy should still send the OSC 52 fallback")
	}
	joined := strings.Join(next.(Model).output, "\n")
	if strings.Contains(joined, "Copied update command to clipboard") {
		t.Errorf("failed copy should not claim success, got %q", joined)
	}
	if !strings.Contains(joined, "Clipboard tools unavailable") {
		t.Errorf("output should explain the fallback, got %q", joined)
	}
	if !strings.Contains(joined, "copy the command from Output with [L]") {
		t.Errorf("output should explain manual copying, got %q", joined)
	}
}

func TestUpdateKeyIgnoredWithoutUpdate(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	m.outputMode = outputHidden
	next, cmd := m.Update(key("u"))
	if cmd != nil {
		t.Fatal("u without an available update should do nothing")
	}
	got := next.(Model)
	if len(got.output) != 0 {
		t.Error("u without an available update should not change output")
	}
	if got.outputMode != outputHidden {
		t.Errorf("u without an available update should keep output hidden, mode=%v", got.outputMode)
	}
}

func TestDevBuildSkipsUpdateCheck(t *testing.T) {
	restore := version.VersionName
	restoreCode := version.VersionCode
	t.Cleanup(func() {
		version.VersionName = restore
		version.VersionCode = restoreCode
	})
	version.VersionName = ""
	version.VersionCode = ""
	m := New("/tmp/app", "/tmp")
	if cmd := m.updateCheckCmd(); cmd != nil {
		t.Fatal("dev build should not check for updates")
	}
}

func TestReleaseBuildChecksUpdates(t *testing.T) {
	restore := version.VersionName
	restoreCode := version.VersionCode
	t.Cleanup(func() {
		version.VersionName = restore
		version.VersionCode = restoreCode
	})
	version.VersionName = "0.0.1"
	version.VersionCode = "1"
	m := New("/tmp/app", "/tmp")
	if cmd := m.updateCheckCmd(); cmd == nil {
		t.Fatal("release build should check for updates")
	}
}
