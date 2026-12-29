package ui

import (
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/version"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func dashboardModel() Model {
	m := New("/Users/dev/projects/app", "/Users/dev")
	m.phase = phaseDashboard
	m.output = []string{"> :app:assembleDebug", "BUILD SUCCESSFUL in 4s"}
	return m
}

func assertScreenSize(t *testing.T, content string, w, h int) {
	t.Helper()
	lines := strings.Split(content, "\n")
	if len(lines) != h {
		t.Errorf("height = %d, want %d", len(lines), h)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != w {
			t.Errorf("line %d width = %d, want %d", i, got, w)
		}
	}
}

func TestSplashFillsTerminal(t *testing.T) {
	sizes := [][2]int{{120, 40}, {80, 24}, {70, 10}, {40, 20}, {20, 5}, {20, 2}}
	for _, size := range sizes {
		w, h := size[0], size[1]
		for frame := 0; frame < splashFrameCount; frame++ {
			content := renderSplash(w, h, frame)
			assertScreenSize(t, content, w, h)
			if !strings.Contains(plain(content), version.Label()) {
				t.Errorf("%dx%d frame %d splash missing version", w, h, frame)
			}
		}
	}
}

func TestDashboardFillsTerminal(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 24}, {40, 20}} {
		w, h := size[0], size[1]
		m := dashboardModel()
		content := renderDashboard(m, w, h)
		assertScreenSize(t, content, w, h)
		text := plain(content)
		for _, want := range []string{"Run", "Build", "Sync", "Output", "q quit"} {
			if !strings.Contains(text, want) {
				t.Errorf("%dx%d dashboard missing %q", w, h, want)
			}
		}
	}
}

func TestDashboardFitsTinyHeights(t *testing.T) {
	for _, size := range [][2]int{{40, 6}, {20, 5}, {20, 4}, {20, 3}} {
		content := renderDashboard(dashboardModel(), size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestDashboardDefaultSize(t *testing.T) {
	m := dashboardModel()
	content := m.View().Content
	assertScreenSize(t, content, 80, 24)
}

func TestDashboardPlaceholders(t *testing.T) {
	m := dashboardModel()
	content := renderDashboard(m, 100, 30)
	for _, want := range []string{"No devices yet", "Debug", "Setup", "Sync needed", "BUILD SUCCESSFUL"} {
		if !strings.Contains(content, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
}

func TestDashboardEmptyOutputPlaceholder(t *testing.T) {
	m := dashboardModel()
	m.output = nil
	content := renderDashboard(m, 100, 30)
	if !strings.Contains(content, "No output yet") {
		t.Error("empty output should show placeholder")
	}
}

func TestFooterHintsFit(t *testing.T) {
	m := dashboardModel()
	for _, width := range []int{80, 60, 40, 32} {
		hints := m.footerHints(width)
		if got := hintsWidth(hints); got > width {
			t.Errorf("width %d: hints width = %d", width, got)
		}
		if len(hints) == 0 || hints[len(hints)-1].label != "quit" {
			t.Errorf("width %d: quit hint must always be present", width)
		}
	}
	var hasOutput, hasRefreshDeps bool
	for _, h := range m.footerHints(80) {
		if h.key == "l" && h.label == "output" {
			hasOutput = true
		}
		if h.key == "d" && h.label == "refresh deps" {
			hasRefreshDeps = true
		}
	}
	if !hasOutput {
		t.Error("80-column footer should keep the output hint")
	}
	if !hasRefreshDeps {
		t.Error("80-column footer should keep the refresh deps hint")
	}

	var hasDevices bool
	for _, h := range m.footerHints(120) {
		if h.key == "R" && h.label == "devices" {
			hasDevices = true
		}
		if h.key == "R" && h.label == "refresh" {
			t.Error("dashboard footer should not label R as refresh")
		}
	}
	if !hasDevices {
		t.Error("Run-focused footer should show the devices refresh hint")
	}

	m.focus = areaOutput
	for _, h := range m.footerHints(120) {
		if h.key == "R" {
			t.Error("R hint should not be shown when another panel is focused")
		}
	}

	m.focus = areaOutput
	var hasScroll bool
	for _, h := range m.footerHints(80) {
		if h.key == "pgup/pgdn" && h.label == "scroll" {
			hasScroll = true
		}
	}
	if !hasScroll {
		t.Error("focused output footer should show the scroll hint")
	}
}

func TestOutputFullscreenRendersOnlyOutput(t *testing.T) {
	m := dashboardModel()
	m.outputFullscreen = true
	content := renderDashboard(m, 80, 24)
	assertScreenSize(t, content, 80, 24)
	text := plain(content)
	if !strings.Contains(text, "Output") {
		t.Error("fullscreen output missing title")
	}
	if strings.Contains(text, "Build") {
		t.Error("fullscreen output should not render action panels")
	}
	if !strings.Contains(text, "l back") {
		t.Error("fullscreen footer should include close hint")
	}
}

func TestHeaderInfoMatchesMarkHeight(t *testing.T) {
	m := dashboardModel()
	lines := strings.Split(plain(renderHeader(m, 100)), "\n")
	if len(lines) != headerHeight {
		t.Fatalf("header lines = %d, want %d", len(lines), headerHeight)
	}
	if !strings.Contains(lines[0], "LightLaunchpad") || strings.Contains(lines[0], version.Label()) {
		t.Errorf("title should be alone on the first row, got %q", lines[0])
	}
	if !strings.Contains(lines[1], version.Label()) || strings.Contains(lines[1], "~/projects/app") {
		t.Errorf("version should be alone on the second row, got %q", lines[1])
	}
	if !strings.Contains(lines[2], "~/projects/app") || strings.Contains(lines[2], version.Label()) {
		t.Errorf("path should be alone on the third row, got %q", lines[2])
	}
}

func TestDashboardPanelOrder(t *testing.T) {
	m := dashboardModel()
	text := plain(renderDashboard(m, 100, 30))
	syncAt := strings.Index(text, "╭─ Sync ")
	buildAt := strings.Index(text, "╭─ Build ")
	runAt := strings.Index(text, "╭─ Run ")
	if syncAt < 0 || buildAt < 0 || runAt < 0 {
		t.Fatalf("panels missing: sync=%d build=%d run=%d", syncAt, buildAt, runAt)
	}
	if !(syncAt < buildAt && buildAt < runAt) {
		t.Errorf("panel order sync=%d build=%d run=%d, want sync < build < run", syncAt, buildAt, runAt)
	}
	if strings.Index(plain(renderDashboard(m, 100, 30)), "s sync") > strings.Index(plain(renderDashboard(m, 100, 30)), "r run") {
		t.Error("footer hints should follow panel order")
	}
}

func TestNarrowDashboardStacksPanels(t *testing.T) {
	m := dashboardModel()
	content := plain(renderDashboard(m, 60, 30))
	if strings.Count(content, "╭─ Run ") != 1 {
		t.Error("run panel missing")
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.Contains(line, "Run") && strings.Contains(line, "Build") && strings.Contains(line, "Sync") {
			t.Errorf("panels share a row at narrow width on line %d", i)
		}
	}
}
