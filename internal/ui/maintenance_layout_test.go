package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/run"
)

func actionSpanX(rows []screenRow, action actionKind) (int, int, bool) {
	for _, row := range rows {
		for _, span := range row.controls {
			if span.id.kind == controlAction && span.id.action == action {
				return span.x, span.width, true
			}
		}
	}
	return 0, 0, false
}

func TestActionGroupsOrderAndMembership(t *testing.T) {
	m := discoveredAndroidModel()
	m.testState.discoveryVisible = true
	groups := m.actionGroups()
	if len(groups) != 3 {
		t.Fatalf("groups = %d, want 3", len(groups))
	}
	wantLabels := []string{actionGroupTargetLabel, actionGroupProjectLabel, actionGroupMaintenanceLabel}
	wantActions := [][]actionKind{
		{actionSync, actionBuild, actionRun},
		{actionTests, actionADBTools, actionCLITools},
		{actionRefresh, actionStopDaemon},
	}
	for i, group := range groups {
		if group.label != wantLabels[i] {
			t.Errorf("group %d label = %q, want %q", i, group.label, wantLabels[i])
		}
		if len(group.specs) != len(wantActions[i]) {
			t.Fatalf("group %q actions = %d, want %d", group.label, len(group.specs), len(wantActions[i]))
		}
		for j, spec := range group.specs {
			if spec.action != wantActions[i][j] {
				t.Errorf("group %q action %d = %v, want %v", group.label, j, spec.action, wantActions[i][j])
			}
		}
	}

	first := dashboardModel()
	next, _ := first.Update(envMsg{report: readyReport()})
	first = next.(Model)
	groups = first.actionGroups()
	if len(groups) != 2 || groups[0].label != actionGroupTargetLabel || groups[1].label != actionGroupMaintenanceLabel {
		t.Fatalf("before discovery groups = %+v", groups)
	}
	if len(groups[0].specs) != 1 || groups[0].specs[0].action != actionSync {
		t.Fatalf("before discovery target actions = %+v", groups[0].specs)
	}
	if len(groups[1].specs) != 1 || groups[1].specs[0].action != actionStopDaemon {
		t.Fatalf("before discovery maintenance actions = %+v", groups[1].specs)
	}

	desktop := desktopModelWithEnv()
	desktop.desktopRun = &run.Desktop{}
	groups = desktop.actionGroups()
	if len(groups) == 0 || len(groups[0].specs) != 3 || groups[0].specs[2].action != actionStop {
		t.Fatalf("running desktop target group = %+v", groups)
	}
}

func TestFullGroupLayoutUsesAlignedThreeColumnGrid(t *testing.T) {
	m := discoveredAndroidModel()
	m.testState.discoveryVisible = true
	rows := m.actionRowsFor(80, 30, 30)
	text := styledLinesContentFromRows(rows)
	for _, want := range []string{
		"TARGET", "PROJECT", "MAINTENANCE",
		"resolve deps", "assemble app", "launch app",
		"device screenshots", "re-resolve deps", "stop gradle daemons",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("full layout missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "…") {
		t.Errorf("full layout truncated text at its minimum size:\n%s", text)
	}
	syncX, syncW, ok := actionSpanX(rows, actionSync)
	if !ok {
		t.Fatal("sync control missing")
	}
	buildX, buildW, ok := actionSpanX(rows, actionBuild)
	if !ok {
		t.Fatal("build control missing")
	}
	runX, runW, ok := actionSpanX(rows, actionRun)
	if !ok || runX <= buildX || buildX <= syncX {
		t.Fatalf("target columns not ordered: sync=%d build=%d run=%d", syncX, buildX, runX)
	}
	if syncW != buildW || buildW != runW {
		t.Fatalf("target columns not equal: %d %d %d", syncW, buildW, runW)
	}
	testsX, _, _ := actionSpanX(rows, actionTests)
	adbX, _, _ := actionSpanX(rows, actionADBTools)
	cliX, _, _ := actionSpanX(rows, actionCLITools)
	refreshX, _, _ := actionSpanX(rows, actionRefresh)
	daemonX, _, _ := actionSpanX(rows, actionStopDaemon)
	if testsX != syncX || adbX != buildX || cliX != runX {
		t.Errorf("project columns are not aligned: tests=%d adb=%d cli=%d want=%d,%d,%d", testsX, adbX, cliX, syncX, buildX, runX)
	}
	if refreshX != syncX || daemonX != buildX {
		t.Errorf("maintenance columns are not aligned: refresh=%d daemon=%d want=%d,%d", refreshX, daemonX, syncX, buildX)
	}
}

func TestMixedAndCompactGroupFallbacks(t *testing.T) {
	m := richModel()
	mixed := m.actionRowsFor(72, 22, 22)
	mixedText := styledLinesContentFromRows(mixed)
	if strings.Count(mixedText, "╭") != 1 {
		t.Errorf("mixed layout should frame only target tiles:\n%s", mixedText)
	}
	for _, want := range []string{"TARGET", "resolve deps", "PROJECT", "MAINTENANCE", "[D] REFRESH DEPS", "STOP DAEMON"} {
		if !strings.Contains(mixedText, want) {
			t.Errorf("mixed layout missing %q:\n%s", want, mixedText)
		}
	}
	if strings.Contains(mixedText, "re-resolve deps") || strings.Contains(mixedText, "stop gradle daemons") {
		t.Errorf("mixed layout should use compact secondary groups:\n%s", mixedText)
	}

	for _, size := range [][2]int{{71, 30}, {80, 21}} {
		compact := m.actionRowsFor(size[0], size[1], 30)
		compactText := styledLinesContentFromRows(compact)
		if strings.Contains(compactText, "╭") {
			t.Errorf("%dx%d compact layout should not use full frames:\n%s", size[0], size[1], compactText)
		}
		for _, want := range []string{"TARGET", "PROJECT", "MAINTENANCE", "[S] SYNC", "[D] REFRESH DEPS", "STOP DAEMON"} {
			if !strings.Contains(compactText, want) {
				t.Errorf("%dx%d compact layout missing %q:\n%s", size[0], size[1], want, compactText)
			}
		}
	}
}

func TestCompactGroupsStackAndTruncateButtons(t *testing.T) {
	m := richModel()
	narrow := m.actionRowsFor(26, 24, 24)
	plainLines := strings.Split(styledLinesContentFromRows(narrow), "\n")
	if len(plainLines) < 4 {
		t.Fatalf("narrow groups should stack buttons:\n%s", strings.Join(plainLines, "\n"))
	}
	for _, line := range plainLines {
		if ansi.StringWidth(line) > 26 {
			t.Errorf("compact line exceeds width: %q", line)
		}
		if strings.HasPrefix(line, "  ") {
			t.Errorf("compact narrow line should drop indent: %q", line)
		}
	}
	if !strings.Contains(strings.Join(plainLines, "\n"), "MAINTENANCE") {
		t.Fatalf("narrow layout lost group label:\n%s", strings.Join(plainLines, "\n"))
	}

	m.daemonStatus = actionSuccess
	lines := m.actionLines(12, 24)
	joined := styledLinesContent(lines)
	daemonLine := ""
	for _, line := range strings.Split(joined, "\n") {
		if strings.Contains(line, "[G]") {
			daemonLine = line
			break
		}
	}
	if daemonLine == "" {
		t.Fatalf("daemon compact button missing:\n%s", joined)
	}
	if !strings.HasPrefix(daemonLine, "[G]") || !strings.Contains(daemonLine, "…") || !strings.Contains(daemonLine, "✓") {
		t.Errorf("truncated daemon button should keep keycap, ellipsis and status: %q", daemonLine)
	}
	if ansi.StringWidth(daemonLine) > 12 {
		t.Errorf("truncated daemon button width = %d, want <= 12: %q", ansi.StringWidth(daemonLine), daemonLine)
	}
}

func TestGroupRowsHideByPriorityAndKeysStillWork(t *testing.T) {
	m := richModel()
	twoBlocks := m.actionRowsFor(46, 14, 2)
	twoText := styledLinesContentFromRows(twoBlocks)
	if !strings.Contains(twoText, "TARGET") || !strings.Contains(twoText, "PROJECT") {
		t.Fatalf("height for two groups should keep target and project:\n%s", twoText)
	}
	if strings.Contains(twoText, "MAINTENANCE") {
		t.Fatalf("maintenance should hide first:\n%s", twoText)
	}
	oneBlock := m.actionRowsFor(46, 14, 1)
	oneText := styledLinesContentFromRows(oneBlock)
	if !strings.Contains(oneText, "TARGET") || strings.Contains(oneText, "PROJECT") || strings.Contains(oneText, "MAINTENANCE") {
		t.Fatalf("height for one group should keep only target:\n%s", oneText)
	}

	small := sizedModel(discoveredAndroidModel(), 80, 6)
	before := plain(renderDashboard(small, 80, 6))
	if strings.Contains(before, "STOP DAEMON") {
		t.Fatalf("maintenance action should be hidden at this height:\n%s", before)
	}
	next, _ := small.Update(key("g"))
	opened := next.(Model)
	if opened.confirm == nil || opened.confirm.action != actionStopDaemon {
		t.Fatal("hidden action key should still open its confirmation or blocker")
	}
}

func TestHiddenMaintenanceKeysStillReportBlockers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		title string
	}{
		{"refresh", "d", "Refresh dependencies blocked"},
		{"daemon", "g", "Stop Gradle daemon blocked"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := sizedModel(discoveredAndroidModel(), 80, 6)
			before := plain(renderDashboard(m, 80, 6))
			if strings.Contains(before, "REFRESH DEPS") || strings.Contains(before, "STOP DAEMON") {
				t.Fatalf("maintenance actions should be hidden at this height:\n%s", before)
			}
			m.report.Checks[1].OK = false
			m.report.Checks[1].Hint = "Generate the Gradle wrapper"
			next, _ := m.Update(key(tc.key))
			m = next.(Model)
			if m.confirm != nil || m.running {
				t.Fatal("hidden key must not start a task or open a confirmation")
			}
			if m.blocker == nil || m.blocker.title != tc.title || !strings.Contains(m.blocker.reason, "Generate the Gradle wrapper") {
				t.Fatalf("blocker = %+v, want %q", m.blocker, tc.title)
			}
			text := plain(renderDashboard(m, 80, 6))
			if !strings.Contains(text, tc.title) || !strings.Contains(text, "Generate the Gradle wrapper") {
				t.Fatalf("hidden action blocker not rendered:\n%s", text)
			}
		})
	}
}

func TestConfirmDialogDoesNotMoveOutputDivider(t *testing.T) {
	m := sizedModel(richModel(), 100, 40)
	before := outputDividerRow(plain(renderDashboard(m, 100, 40)))
	next, _ := m.Update(key("d"))
	opened := next.(Model)
	after := outputDividerRow(plain(renderDashboard(opened, 100, 40)))
	if before < 0 || before != after {
		t.Fatalf("confirmation overlay moved Output divider: %d -> %d", before, after)
	}
}

func styledLinesContentFromRows(rows []screenRow) string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}
	return styledLinesContent(lines)
}

func TestMaintenanceGroupKeepsEmptySlotOutsideButtonBackground(t *testing.T) {
	m := discoveredAndroidModel()
	m.testState.discoveryVisible = true
	if groupPanelStyle(groupProject).Render("    ") == groupButtonStyle(groupProject).Render("    ") {
		t.Fatal("panel and button backgrounds must differ")
	}
	var maintenance actionGroupSpec
	for _, group := range m.actionGroups() {
		if group.kind == groupMaintenance {
			maintenance = group
		}
	}
	if len(maintenance.specs) != 2 {
		t.Fatalf("maintenance group specs = %d, want 2", len(maintenance.specs))
	}
	rows := m.framedGroupBlock(maintenance, 80)
	refreshX, _, ok := actionSpanX(rows, actionRefresh)
	if !ok {
		t.Fatal("refresh control missing")
	}
	daemonX, _, ok := actionSpanX(rows, actionStopDaemon)
	if !ok || daemonX <= refreshX {
		t.Fatal("daemon control missing")
	}
	panelSlot := groupPanelStyle(groupMaintenance).Render(strings.Repeat(" ", 23))
	found := false
	controlsPerRow := 0
	for _, row := range rows {
		if len(row.controls) > 0 {
			controlsPerRow = len(row.controls)
		}
		if strings.Contains(row.text, panelSlot) {
			found = true
		}
	}
	if !found {
		t.Fatal("empty third column should use the group panel background")
	}
	if controlsPerRow != 2 {
		t.Fatalf("two-button group exposed %d controls per row, want 2", controlsPerRow)
	}
}

func TestProjectGroupFillsAllThreeColumns(t *testing.T) {
	m := discoveredAndroidModel()
	m.testState.discoveryVisible = true
	var project actionGroupSpec
	for _, group := range m.actionGroups() {
		if group.kind == groupProject {
			project = group
		}
	}
	if len(project.specs) != 3 {
		t.Fatalf("project group specs = %d, want 3", len(project.specs))
	}
	rows := m.framedGroupBlock(project, 80)
	spans := make([]controlSpan, 3)
	for i, action := range []actionKind{actionTests, actionADBTools, actionCLITools} {
		x, w, ok := actionSpanX(rows, action)
		if !ok {
			t.Fatalf("%v control missing", action)
		}
		spans[i] = controlSpan{id: actionControlID(action), x: x, width: w}
	}
	for i := 1; i < len(spans); i++ {
		if spans[i].x <= spans[i-1].x || spans[i].width != spans[0].width {
			t.Fatalf("project columns not equal and ordered: %+v", spans)
		}
	}
	for _, row := range rows {
		if len(row.controls) != 0 && len(row.controls) != 3 {
			t.Fatalf("project row exposed %d controls, want 3", len(row.controls))
		}
	}
}

func TestProjectGroupDropsTrailingActionsWhenCompactSpaceRunsOut(t *testing.T) {
	m := discoveredAndroidModel()
	m.testState.discoveryVisible = true
	rows := m.actionRowsFor(50, 24, 24)
	text := styledLinesContentFromRows(rows)
	if !strings.Contains(text, "[T] TESTS") || !strings.Contains(text, "[A] ADB TOOLS") {
		t.Fatalf("compact project row missing leading actions:\n%s", text)
	}
	if strings.Contains(text, "[C] ANDROID CLI") {
		t.Fatalf("compact project row should drop trailing Android CLI:\n%s", text)
	}
	if _, _, ok := actionSpanX(rows, actionCLITools); ok {
		t.Fatal("dropped Android CLI control should not be exposed")
	}
	next, _ := m.Update(key("c"))
	if next.(Model).page != pageCLITools {
		t.Fatal("hidden Android CLI shortcut should still work")
	}
}
