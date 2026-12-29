package ui

import (
	"strings"
	"testing"

	"lightlaunchpad/internal/update"
	"lightlaunchpad/internal/version"
)

func TestHeaderShowsUpdateBadge(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	lines := strings.Split(plain(renderHeader(m, 100)), "\n")
	if !strings.Contains(lines[0], "↑ v0.0.2") {
		t.Errorf("header should show update badge, got %q", lines[0])
	}
}

func TestFooterShowsCopyUpdateHint(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.0.2"
	for _, width := range []int{80, 100, 120} {
		hints := m.footerHints(width)
		if got := hintsWidth(hints); got > width {
			t.Errorf("width %d: hints width = %d", width, got)
		}
		var hasUpdate, hasOutput bool
		for _, h := range hints {
			if h.key == "u" && h.label == "copy update" {
				hasUpdate = true
			}
			if h.key == "l" && h.label == "output" {
				hasOutput = true
			}
		}
		if !hasUpdate {
			t.Errorf("width %d: missing copy update hint: %+v", width, hints)
		}
		if !hasOutput {
			t.Errorf("width %d: missing output hint: %+v", width, hints)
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
	if !strings.Contains(joined, update.InstallCommand) {
		t.Errorf("output should show update command, got %q", joined)
	}
	if !strings.Contains(joined, "v0.0.2") {
		t.Errorf("output should show the new version, got %q", joined)
	}
}

func TestUpdateKeyIgnoredWithoutUpdate(t *testing.T) {
	m := dashboardModel()
	next, cmd := m.Update(key("u"))
	if cmd != nil {
		t.Fatal("u without an available update should do nothing")
	}
	if len(next.(Model).output) != len(m.output) {
		t.Error("u without an available update should not change output")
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
