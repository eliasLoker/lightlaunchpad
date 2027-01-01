package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/sync"
	"lightlaunchpad/internal/version"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func renderDashboard(m Model, w, h int) string {
	return m.renderDashboard(w, h)
}

func plainStyled(lines []styledText) string {
	parts := make([]string, len(lines))
	for i, line := range lines {
		parts[i] = styleText(line)
	}
	return plain(strings.Join(parts, "\n"))
}

func dashboardModel() Model {
	m := New("/Users/dev/projects/app", "/Users/dev")
	m.phase = phaseDashboard
	m.output = []string{"> :app:assembleDebug", "BUILD SUCCESSFUL in 4s"}
	m.outputMode = outputExpanded
	return m
}

func richModel() Model {
	m := dashboardModel()
	m.applyDiscoveredModel(sampleModel())
	next, _ := m.Update(envMsg{report: readyRunReport()})
	m = next.(Model)
	m.devices = []run.Device{{Serial: "emulator-5554", State: "device"}}
	m.avdNames = map[string]string{"emulator-5554": "Pixel 8"}
	m.rebuildRunItems()
	m.updateLatest = "0.4.0"
	m.output = []string{"$ ./gradlew :app:assembleDebug", "BUILD SUCCESSFUL in 12s"}
	m.outputMode = outputCompact
	return m
}

func styledLinesContent(lines []string) string {
	return plain(strings.Join(lines, "\n"))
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
	sizes := [][2]int{{140, 48}, {120, 40}, {100, 30}, {80, 24}, {60, 24}, {40, 20}, {20, 8}, {20, 5}, {10, 4}, {4, 4}, {3, 3}, {2, 2}}
	for _, size := range sizes {
		w, h := size[0], size[1]
		m := richModel()
		content := renderDashboard(m, w, h)
		assertScreenSize(t, content, w, h)
		text := plain(content)
		if strings.Contains(text, "╭─ Sync") || strings.Contains(text, "╭─ Build") || strings.Contains(text, "╭─ Run") {
			t.Errorf("%dx%d still renders legacy panels", w, h)
		}
		if w >= 4 && h >= 2 {
			lines := strings.Split(text, "\n")
			if !strings.HasPrefix(lines[0], "╭") || !strings.HasSuffix(lines[0], "╮") {
				t.Errorf("%dx%d missing top border: %q", w, h, lines[0])
			}
			if !strings.HasPrefix(lines[h-1], "╰") || !strings.HasSuffix(lines[h-1], "╯") {
				t.Errorf("%dx%d missing bottom border: %q", w, h, lines[h-1])
			}
		}
	}
}

func TestDashboardDefaultSize(t *testing.T) {
	m := richModel()
	content := m.View().Content
	assertScreenSize(t, content, 80, 24)
	if !strings.Contains(plain(content), "LightLaunchpad") {
		t.Fatal("default view should render the brand header")
	}
}

func TestHeaderReservesMetaRowBeforeTarget(t *testing.T) {
	for _, tt := range []struct {
		height int
		meta   int
	}{
		{height: 24, meta: 5},
		{height: 18, meta: 4},
	} {
		m := dashboardModel()
		m.projectModel = sampleModel()
		m.selection = project.Target{}

		before := strings.Split(plain(renderDashboard(m, 100, tt.height)), "\n")
		if row := strings.TrimSpace(strings.Trim(strings.TrimSpace(before[tt.meta]), "│")); row != "" {
			t.Fatalf("height %d: empty meta row = %q", tt.height, before[tt.meta])
		}
		if !strings.Contains(before[tt.meta+1], "╭") && !strings.Contains(before[tt.meta+1], "SYNC") {
			t.Fatalf("height %d: actions should follow the reserved row: %q", tt.height, before[tt.meta+1])
		}

		m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"}
		after := strings.Split(plain(renderDashboard(m, 100, tt.height)), "\n")
		if !strings.Contains(after[tt.meta], ":app · Debug") {
			t.Fatalf("height %d: target chip should use the reserved row: %q", tt.height, after[tt.meta])
		}
		if !strings.Contains(after[tt.meta+1], "╭") && !strings.Contains(after[tt.meta+1], "TARGET") {
			t.Fatalf("height %d: actions shifted after selecting a target: %q", tt.height, after[tt.meta+1])
		}
	}
}

func TestHeaderUpdateBadgeUsesReservedMetaRow(t *testing.T) {
	m := dashboardModel()
	m.updateLatest = "0.4.0"
	lines := strings.Split(plain(renderDashboard(m, 100, 24)), "\n")
	if !strings.Contains(lines[5], "↑ v0.4.0") {
		t.Fatalf("update badge should use the meta row: %q", lines[5])
	}
	if !strings.Contains(lines[6], "╭") {
		t.Fatalf("update badge should not add another header row: %q", lines[6])
	}
}

func TestHeaderBreakpoints(t *testing.T) {
	m := richModel()
	m.projectDir = "/Users/dev/projects/app"
	m.homeDir = "/Users/dev"
	m.updateLatest = "0.4.0"

	wide := strings.Split(plain(renderDashboard(m, 100, 24)), "\n")
	if !strings.Contains(wide[2], "LightLaunchpad") || !strings.Contains(wide[3], version.Label()) || !strings.Contains(wide[4], "~/projects/app") {
		t.Fatalf("full lockup rows incorrect: %q %q %q", wide[2], wide[3], wide[4])
	}
	if strings.Contains(wide[1], "LightLaunchpad") || strings.Contains(wide[1], version.Label()) {
		t.Fatalf("full header should start with a blank row: %q", wide[1])
	}
	if !strings.Contains(wide[5], "↑ v0.4.0") || !strings.Contains(wide[5], ":app · Debug") {
		t.Fatalf("full header meta row = %q", wide[5])
	}

	medium := strings.Split(plain(renderDashboard(m, 100, 18)), "\n")
	if !strings.Contains(medium[1], "LightLaunchpad") || !strings.Contains(medium[4], "↑ v0.4.0") {
		t.Fatalf("medium header should start with the lockup: %q %q", medium[1], medium[4])
	}

	compact := strings.Split(plain(renderDashboard(m, 80, 12)), "\n")
	line := compact[1]
	for _, want := range []string{"LLP", "~/projects/app", version.Label(), "↑ v0.4.0", ":app · Debug"} {
		if !strings.Contains(line, want) {
			t.Errorf("compact header missing %q: %q", want, line)
		}
	}

	short := strings.Split(plain(renderDashboard(m, 80, 6)), "\n")
	if strings.Contains(short[1], "LLP") || strings.Contains(short[1], "LightLaunchpad") {
		t.Fatalf("header should be hidden on very short terminals: %q", short[1])
	}
	if !strings.Contains(plain(renderDashboard(m, 80, 6)), "SYNC") {
		t.Fatal("actions should remain visible when the header is hidden")
	}
}

func TestShortTerminalKeepsBlockerVisible(t *testing.T) {
	m := richModel()
	m.setBlocker(blocker{
		title:  "Build blocked",
		reason: "gradlew: Generate the Gradle wrapper",
		fix:    "Install the Gradle wrapper, then recheck in Environment (e)",
	})
	content := renderDashboard(m, 80, 6)
	assertScreenSize(t, content, 80, 6)
	text := plain(content)
	for _, want := range []string{"Build blocked", "gradlew", "Fix:", "Install the Gradle wrapper"} {
		if !strings.Contains(text, want) {
			t.Errorf("short screen missing blocker text %q:\\n%s", want, text)
		}
	}
}

func TestActionGroupsRenderAndCompress(t *testing.T) {
	m := richModel()
	full := styledLinesContent(m.actionLines(96, 30))
	for _, want := range []string{
		"TARGET", "PROJECT", "MAINTENANCE",
		"[S] SYNC", "resolve deps",
		"[B] BUILD", "assemble app",
		"[R] RUN", "launch app",
		"[D] REFRESH", "re-resolve deps",
		"[G] STOP DAEMON", "stop gradle daemons",
		"○ not refreshed", "○ idle",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("full group layout missing %q:\n%s", want, full)
		}
	}
	if strings.Count(full, "╭") < 3 {
		t.Errorf("full layout should frame each group:\n%s", full)
	}

	compact := styledLinesContent(m.actionLines(56, 14))
	for _, want := range []string{"TARGET", "PROJECT", "MAINTENANCE", "[S] SYNC", "[B] BUILD", "[R] RUN", "[D] REFRESH DEPS", "[G] STOP DAEMON"} {
		if !strings.Contains(compact, want) {
			t.Errorf("compact group layout missing %q:\n%s", want, compact)
		}
	}

	narrow := m.actionLines(26, 24)
	if len(narrow) < 3 {
		t.Fatalf("narrow groups should stack their buttons: %q", styledLinesContent(narrow))
	}
	for _, line := range narrow {
		if lipgloss.Width(line) > 26 {
			t.Errorf("narrow action line exceeds width: %q", plain(line))
		}
		if strings.HasPrefix(plain(line), "  ") {
			t.Errorf("action indent should be removed below 46 columns: %q", plain(line))
		}
	}
	joined := styledLinesContent(narrow)
	for _, want := range []string{"TARGET", "PROJECT", "MAINTENANCE", "[S] SYNC", "[B] BUILD", "[R] RUN", "[D] REFRESH DEPS"} {
		if !strings.Contains(joined, want) {
			t.Errorf("narrow groups missing %q:\n%s", want, joined)
		}
	}
}

func TestTileHoverHighlightsEveryRow(t *testing.T) {
	m := richModel()
	spec := m.actionSpecFor(actionBuild)
	idle := m.renderTile(spec, 20)
	spec.visual = controlHovered
	hovered := m.renderTile(spec, 20)
	if len(idle) != len(hovered) {
		t.Fatalf("hover changed tile height: %d vs %d", len(idle), len(hovered))
	}
	for i := range idle {
		if idle[i] == hovered[i] {
			t.Errorf("hover should restyle tile row %d: %q", i, plain(idle[i]))
		}
	}
}

func TestActionTileSubtitlesFitAtEveryWideSize(t *testing.T) {
	m := richModel()
	for _, cw := range []int{80, 86, 90, 96, 120} {
		lines := styledLinesContent(m.actionLines(cw, 30))
		for _, want := range []string{"resolve deps", "assemble app", "launch app", "re-resolve deps", "stop gradle daemons", "[C] ANDROID CLI"} {
			if !strings.Contains(lines, want) {
				t.Errorf("cw=%d action tiles missing %q:\n%s", cw, want, lines)
			}
		}
		if strings.Contains(lines, "…") {
			t.Errorf("cw=%d action tiles truncated a subtitle:\n%s", cw, lines)
		}
	}
}

func TestFirstRunShowsOnlySync(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	lines := styledLinesContent(m.actionLines(100, 24))
	for _, want := range []string{"SYNC", "discover & resolve"} {
		if !strings.Contains(lines, want) {
			t.Errorf("first run should show Sync with %q:\\n%s", want, lines)
		}
	}
	for _, unwanted := range []string{"BUILD", "RUN", "REFRESH"} {
		if strings.Contains(lines, unwanted) {
			t.Errorf("first run should not show %q:\\n%s", unwanted, lines)
		}
	}
	text := plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, "SYNC") || strings.Contains(text, "REFRESH") {
		t.Errorf("first-run screen actions incorrect:\\n%s", text)
	}
}

func TestActionSetFrozenWhileTaskRuns(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventModel, Model: sampleModel()}, ok: true})
	m = next.(Model)
	if kinds := m.actionKinds(); len(kinds) != 2 || kinds[0] != actionSync || kinds[1] != actionStopDaemon {
		t.Fatalf("action set changed during task: %v", kinds)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, unwanted := range []string{"BUILD", "RUN", "REFRESH"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("running first Sync should not show %q:\\n%s", unwanted, text)
		}
	}
	done := sync.Result{
		Succeeded: true,
		Duration:  1500 * time.Millisecond,
		Target:    project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "debug"},
	}
	next, _ = m.Update(syncEventMsg{panel: panelSync, event: sync.Event{Kind: sync.EventFinished, Result: &done}, ok: true})
	m = next.(Model)
	text = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"BUILD", "RUN", "REFRESH"} {
		if !strings.Contains(text, want) {
			t.Errorf("discovered actions missing %q after Sync:\\n%s", want, text)
		}
	}
}

func TestNonActiveActionsDisabledWhileRunning(t *testing.T) {
	m := richModel()
	next, _ := m.Update(key("b"))
	m = next.(Model)
	m.buildRun = nil
	specs := m.actionSpecs()
	if len(specs) != 7 {
		t.Fatalf("action specs = %d, want 7", len(specs))
	}
	for _, spec := range specs {
		if spec.action == actionBuild {
			if spec.disabled || spec.status != actionRunning {
				t.Fatalf("active build spec = %+v", spec)
			}
			continue
		}
		if !spec.disabled {
			t.Fatalf("non-active action %v should be disabled: %+v", spec.action, spec)
		}
	}
	text := plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, "running…") || strings.Count(text, "locked") < 2 {
		t.Errorf("running screen should show active task and locked actions:\\n%s", text)
	}
}

func TestReadinessAndBlockerRendering(t *testing.T) {
	m := discoveredAndroidModel()
	report := readyRunReport()
	report.Checks[1] = android.Check{ID: android.CheckGradlew, Label: "gradlew", OK: false, Hint: "Generate the Gradle wrapper"}
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	next, _ = m.Update(key("b"))
	m = next.(Model)

	for _, size := range [][2]int{{100, 30}, {80, 24}, {50, 18}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
		text := plain(content)
		for _, want := range []string{"Build blocked", "gradlew", "wrapper", "Fix:"} {
			if !strings.Contains(text, want) {
				t.Errorf("%dx%d readiness missing %q:\\n%s", size[0], size[1], want, text)
			}
		}
		if strings.Contains(text, "Fix: Fix") {
			t.Error("readiness duplicated the Fix label")
		}
	}

	m.setBlocker(blocker{
		title:  "Unavailable",
		reason: strings.Repeat("very-long-blocker-reason ", 12),
		fix:    strings.Repeat("very-long-fix-instruction ", 12),
	})
	for _, size := range [][2]int{{60, 20}, {40, 16}, {20, 10}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestOutputRegions(t *testing.T) {
	m := dashboardModel()
	m.outputMode = outputHidden
	hidden := plain(renderDashboard(m, 80, 24))
	if strings.Contains(hidden, "Output") || strings.Contains(hidden, "BUILD SUCCESSFUL") {
		t.Errorf("hidden output should not render:\\n%s", hidden)
	}

	m.output = []string{"$ ./gradlew :app:assembleDebug", "line 1", "line 2", "line 3", "line 4", "line 5"}
	m.outputMode = outputCompact
	content := renderDashboard(m, 80, 24)
	lines := strings.Split(plain(content), "\n")
	if !strings.Contains(lines[20], "line 5") || !strings.Contains(lines[19], "line 4") {
		t.Errorf("compact tail should sit above the footer: %q %q", lines[19], lines[20])
	}
	compact := strings.Join(lines, "\n")
	if strings.Contains(compact, "line 3") {
		t.Errorf("compact output should show only the last lines:\\n%s", compact)
	}
	if !strings.Contains(compact, "Output [l] full-screen") {
		t.Error("compact output missing its divider label or hint")
	}

	m.outputMode = outputExpanded
	if got := m.outputDividerLabel(24, "▲ 3 ▼ 4"); got != "Output" {
		t.Errorf("narrow output divider should drop hints before markers: %q", got)
	}
	if got := m.outputDividerLabel(80, "▲ 3 ▼ 4"); got != "Output [l] full-screen [↑↓] scroll" {
		t.Errorf("wide output divider label = %q", got)
	}
	m.outputMode = outputCompact

	oneLine := renderDashboard(m, 100, 7)
	oneText := plain(oneLine)
	if !strings.Contains(oneText, "line 5") || strings.Contains(oneText, "line 4") {
		t.Errorf("tight compact output should show one line:\\n%s", oneText)
	}
	assertScreenSize(t, oneLine, 100, 7)

	m.output = nil
	for i := 1; i <= 12; i++ {
		m.output = append(m.output, fmt.Sprintf("line %02d", i))
	}
	m.outputMode = outputExpanded
	expandedPlan := m.computeScreenPlan(80, 24)
	content = renderDashboard(m, 80, 24)
	assertScreenSize(t, content, 80, 24)
	expanded := plain(content)
	if !strings.Contains(expanded, "line 12") || !strings.Contains(expanded, "line 06") || !strings.Contains(expanded, "▲") {
		t.Errorf("expanded output should scroll to the tail with an overflow marker:\\n%s", expanded)
	}
	if !strings.Contains(expanded, "Output [l] full-screen [↑↓] scroll") {
		t.Errorf("expanded output should show reading hints:\\n%s", expanded)
	}
	if expandedPlan.outputViewport < 3 {
		t.Fatalf("expanded output viewport = %d", expandedPlan.outputViewport)
	}

	m.output = nil
	for i := 1; i <= 40; i++ {
		m.output = append(m.output, fmt.Sprintf("log %02d", i))
	}
	m.outputMode = outputExpanded
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	m = next.(Model)
	scrolled := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(scrolled, "▲▼") {
		t.Errorf("scrolled output should show both overflow markers:\\n%s", scrolled)
	}

	m.outputMode = outputFullscreen
	fullPlan := m.computeScreenPlan(80, 24)
	full := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(full, "Output · full-screen") || !strings.Contains(full, "[Esc] close") || !strings.Contains(full, "LightLaunchpad") {
		t.Errorf("fullscreen output missing header, label or hint:\\n%s", full)
	}
	if strings.Contains(full, "REFRESH") || strings.Contains(full, "SYNC") {
		t.Errorf("fullscreen output should replace the action area:\\n%s", full)
	}
	if fullPlan.outputViewport <= expandedPlan.outputViewport {
		t.Errorf("fullscreen viewport = %d, expanded = %d", fullPlan.outputViewport, expandedPlan.outputViewport)
	}
}

func TestSelectionDrawersReplaceActionsAndKeepOutput(t *testing.T) {
	m := richModel()
	m.output = []string{"task finished", "ok"}
	m.outputMode = outputCompact

	next, _ := m.Update(key("t"))
	m = next.(Model)
	target := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Targets", "app (Android app) · Debug", "Output", "task finished", "ok", "enter choose target"} {
		if !strings.Contains(target, want) {
			t.Errorf("target drawer missing %q:\\n%s", want, target)
		}
	}
	for _, unwanted := range []string{"SYNC", "BUILD", "RUN", "REFRESH"} {
		if strings.Contains(target, unwanted) {
			t.Errorf("target drawer should replace actions, found %q:\\n%s", unwanted, target)
		}
	}

	next, _ = m.Update(key("esc"))
	m = next.(Model)
	m.drawer = drawerDevice
	m.deviceCursor = 0
	m.deviceNotice = "Unauthorized — accept the USB debugging prompt"
	device := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Devices", "Pixel", "Unauthorized", "Output", "task finished"} {
		if !strings.Contains(device, want) {
			t.Errorf("device drawer missing %q:\\n%s", want, device)
		}
	}
	if strings.Contains(device, "SYNC") || strings.Contains(device, "REFRESH") {
		t.Errorf("device drawer should replace actions:\\n%s", device)
	}
}

func TestSelectionDrawerKeepsOutputStable(t *testing.T) {
	for _, count := range []int{1, 5, 20} {
		modules := make([]project.Module, 0, count)
		for i := 0; i < count; i++ {
			name := fmt.Sprintf("mod%02d", i)
			modules = append(modules, project.NewModule(":"+name, name, project.KindAndroidApp, project.Variant{Name: "debug"}))
		}
		m := dashboardModel()
		m.applyDiscoveredModel(project.NewModel(modules))
		next, _ := m.Update(envMsg{report: readyReport()})
		m = next.(Model)
		m.output = make([]string, 30)
		for i := range m.output {
			m.output[i] = fmt.Sprintf("log %02d", i)
		}
		m.outputMode = outputExpanded

		closed := plain(renderDashboard(m, 100, 30))
		chipClosed := strings.Contains(closed, "[T]") && strings.Contains(closed, "▾")
		next, _ = m.Update(key("t"))
		m = next.(Model)
		opened := plain(renderDashboard(m, 100, 30))
		if outputDividerRow(closed) != outputDividerRow(opened) {
			t.Fatalf("%d targets: Output divider moved from row %d to %d", count, outputDividerRow(closed), outputDividerRow(opened))
		}
		if !chipClosed || !strings.Contains(opened, "▴") || strings.Contains(opened, "▾") {
			t.Fatalf("%d targets: target chip should switch to open state:\n%s", count, opened)
		}
		if !strings.Contains(opened, "Targets [↑↓ wheel] [Enter] [Esc]") {
			t.Fatalf("%d targets: target drawer divider should show key hints:\n%s", count, opened)
		}
	}
}

func outputDividerRow(content string) int {
	for i, line := range strings.Split(content, "\n") {
		if strings.Contains(line, "Output") {
			return i
		}
	}
	return -1
}

func TestSelectionDrawersScroll(t *testing.T) {
	var modules []project.Module
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("mod%02d", i)
		modules = append(modules, project.NewModule(":"+name, name, project.KindAndroidApp, project.Variant{Name: "debug"}))
	}
	m := dashboardModel()
	m.applyDiscoveredModel(project.NewModel(modules))
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	m.output = []string{"task finished"}
	m.outputMode = outputCompact
	next, _ = m.Update(key("t"))
	m = next.(Model)

	content := renderDashboard(m, 50, 16)
	assertScreenSize(t, content, 50, 16)
	start := plain(content)
	if !strings.Contains(start, "mod00") || !strings.Contains(start, "▼") {
		t.Fatalf("target drawer should show overflow marker at top:\\n%s", start)
	}
	if strings.Contains(start, "mod09") {
		t.Fatalf("last target should be hidden before scrolling:\\n%s", start)
	}
	tall := plain(renderDashboard(m, 100, 33))
	if !strings.Contains(tall, "mod14") || strings.Contains(tall, "mod15") || !strings.Contains(tall, "▼ 5") {
		t.Fatalf("tall target drawer should match the action block with overflow marker:\\n%s", tall)
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	content = renderDashboard(m, 50, 16)
	assertScreenSize(t, content, 50, 16)
	end := plain(content)
	if !strings.Contains(end, "mod19") || !strings.Contains(end, "▲") {
		t.Fatalf("end should reveal the last target and top marker:\\n%s", end)
	}

	m = richModel()
	devices := make([]run.Device, 0, 8)
	for i := 0; i < 8; i++ {
		devices = append(devices, run.Device{Serial: fmt.Sprintf("device-%02d", i), State: "device"})
	}
	m.devices = devices
	m.rebuildRunItems()
	m.output = []string{"task finished"}
	m.outputMode = outputCompact
	m.drawer = drawerDevice
	m.deviceCursor = len(m.runTargets) - 1
	content = renderDashboard(m, 50, 16)
	assertScreenSize(t, content, 50, 16)
	deviceText := plain(content)
	if !strings.Contains(deviceText, "device-07") || !strings.Contains(deviceText, "▲") {
		t.Fatalf("device drawer should window around the cursor:\\n%s", deviceText)
	}
}

func TestEnvironmentDrawerKeepsActionsAndReplacesReadiness(t *testing.T) {
	m := richModel()
	report := readyRunReport()
	for i := 0; i < 8; i++ {
		report.Checks = append(report.Checks, android.Check{ID: "extra", Label: "extra", OK: false, Hint: "extra hint"})
	}
	m.width, m.height = 60, 20
	next, _ := m.Update(envMsg{report: report})
	m = next.(Model)
	m.output = []string{"task finished", "ok"}
	m.outputMode = outputCompact
	next, _ = m.Update(key("e"))
	m = next.(Model)

	content := renderDashboard(m, 60, 20)
	assertScreenSize(t, content, 60, 20)
	text := plain(content)
	for _, want := range []string{"SYNC", "BUILD", "RUN", "REFRESH DEPS", "Environment · Android", "gradlew", "Output", "task finished"} {
		if !strings.Contains(text, want) {
			t.Errorf("environment drawer missing %q:\\n%s", want, text)
		}
	}
	if strings.Contains(text, "! SYNC needed") || strings.Contains(text, "● SYNC synced") {
		t.Errorf("environment drawer should replace readiness:\\n%s", text)
	}
	if !strings.Contains(text, "▼") {
		t.Fatalf("environment drawer should show overflow marker:\\n%s", text)
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	after := plain(renderDashboard(m, 60, 20))
	if !strings.Contains(after, "▲") || !strings.Contains(after, "environment") && !strings.Contains(after, "Fix:") {
		t.Errorf("environment scroll should reveal later checks:\\n%s", after)
	}
	if !strings.Contains(after, "SYNC") || !strings.Contains(after, "REFRESH DEPS") {
		t.Error("environment scrolling should keep the action bar visible")
	}
}

func TestFooterHeightsAndPriority(t *testing.T) {
	m := richModel()
	if plan := m.computeScreenPlan(80, 24); plan.footerH != 2 {
		t.Errorf("footer height at 80x24 = %d, want 2", plan.footerH)
	}
	if plan := m.computeScreenPlan(80, 10); plan.footerH != 1 {
		t.Errorf("footer height at 80x10 = %d, want 1", plan.footerH)
	}
	if plan := m.computeScreenPlan(80, 5); plan.footerH != 0 {
		t.Errorf("footer height at 80x5 = %d, want 0", plan.footerH)
	}
	short := plain(renderDashboard(m, 80, 5))
	if strings.Contains(short, "q quit") {
		t.Errorf("footer should be hidden below inner height 4:\\n%s", short)
	}
	lines := strings.Split(plain(renderDashboard(m, 80, 24)), "\n")
	if !strings.Contains(lines[22], "q quit") || !strings.Contains(lines[21], "├") {
		t.Errorf("footer should render a divider and hint row: %q %q", lines[21], lines[22])
	}

	narrow := plain(m.renderHints(m.footerHints(), 30))
	for _, want := range []string{"u copy update", "l log", "◂▸ widen"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("narrow footer missing high-priority hint %q: %q", want, narrow)
		}
	}
	for _, unwanted := range []string{"q quit", "t target", "b build", "r run"} {
		if strings.Contains(narrow, unwanted) {
			t.Errorf("narrow footer should drop %q: %q", unwanted, narrow)
		}
	}
	mid := plain(m.renderHints(m.footerHints(), 60))
	for _, want := range []string{"u copy update", "l log", "q quit", "t target", "◂▸ widen"} {
		if !strings.Contains(mid, want) {
			t.Errorf("medium footer missing %q: %q", want, mid)
		}
	}
	if strings.Contains(mid, "R device") {
		t.Errorf("medium footer should drop R device: %q", mid)
	}
	wide := plain(m.renderHints(m.footerHints(), 160))
	for _, want := range []string{"s sync", "b build", "r run", "t target", "R device", "e env", "a ADB tools", "g daemon", "q quit", "M sound on"} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide footer missing %q: %q", want, wide)
		}
	}
	if strings.Contains(wide, "widen") {
		t.Errorf("wide footer should not show the widen indicator: %q", wide)
	}
	tiny := plain(m.renderHints(m.footerHints(), 5))
	if tiny != "◂▸" {
		t.Errorf("tiny footer = %q, want resize arrows only", tiny)
	}
	cramped := plain(m.renderHints(m.footerHints(), 1))
	if cramped != "" {
		t.Errorf("cramped footer = %q, want empty", cramped)
	}

	running, _ := m.Update(key("s"))
	rm := running.(Model)
	runningFooter := plain(rm.renderHints(rm.footerHints(), 100))
	if !strings.Contains(runningFooter, "esc cancel") || !strings.Contains(runningFooter, "l log") {
		t.Errorf("running footer missing cancel/log: %q", runningFooter)
	}
	if strings.Contains(runningFooter, "u copy update") {
		t.Errorf("running footer should not advertise update copy: %q", runningFooter)
	}

	full := richModel()
	full.outputMode = outputFullscreen
	fullFooter := plain(full.renderHints(full.footerHints(), 100))
	for _, want := range []string{"esc close", "l toggle", "q quit"} {
		if !strings.Contains(fullFooter, want) {
			t.Errorf("fullscreen footer missing %q: %q", want, fullFooter)
		}
	}
}

func TestLongContentNeverEscapesRegion(t *testing.T) {
	longPath := "/Users/dev/" + strings.Repeat("very-long-project-segment/", 12) + "app"
	longName := "very-long-module-name-" + strings.Repeat("x", 40)
	longVariant := "variantWithAReallyLongName" + strings.Repeat("y", 30)
	module := project.NewModule(":feature:long", longName, project.KindAndroidApp, project.Variant{Name: longVariant})
	m := dashboardModel()
	m.projectDir = longPath
	m.homeDir = "/Users/dev"
	m.applyDiscoveredModel(project.NewModel([]project.Module{
		module,
		project.NewModule(":desktop", "desktop-"+strings.Repeat("z", 30), project.KindDesktopApp),
	}))
	next, _ := m.Update(envMsg{report: readyRunReport()})
	m = next.(Model)
	m.updateLatest = "10.20.30-" + strings.Repeat("beta", 20)
	m.devices = []run.Device{
		{Serial: "emulator-" + strings.Repeat("9", 40), State: "device"},
		{Serial: "R58M" + strings.Repeat("1", 40), State: "unauthorized"},
	}
	m.rebuildRunItems()
	m.output = []string{
		"$ ./gradlew :feature:long:assemble" + longVariant,
		strings.Repeat("word ", 200),
		"What went wrong:",
		strings.Repeat("error ", 120),
		"FAILED",
	}
	m.outputMode = outputExpanded
	m.setBlocker(blocker{
		title:  "Unavailable " + longName,
		reason: strings.Repeat("long reason ", 30),
		fix:    strings.Repeat("long fix ", 30),
	})

	sizes := [][2]int{{140, 48}, {100, 30}, {80, 24}, {60, 24}, {40, 20}, {30, 12}, {20, 8}, {20, 5}, {10, 4}, {4, 3}}
	for _, size := range sizes {
		w, h := size[0], size[1]
		for _, setup := range []func(Model) Model{
			func(m Model) Model { return m },
			func(m Model) Model { m.drawer = drawerTarget; return m },
			func(m Model) Model { m.drawer = drawerDevice; m.deviceCursor = 0; return m },
			func(m Model) Model { m.drawer = drawerEnvironment; return m },
			func(m Model) Model { m.outputMode = outputFullscreen; return m },
		} {
			content := setup(m).renderDashboard(w, h)
			assertScreenSize(t, content, w, h)
			assertTerminalFrame(t, content, w, h)
		}
	}

	resized := richModel()
	resized.projectDir = longPath
	for _, size := range sizes {
		next, _ := resized.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		resized = next.(Model)
		content := resized.View().Content
		assertScreenSize(t, content, size[0], size[1])
	}
}
