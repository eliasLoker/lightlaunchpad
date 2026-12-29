package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
)

func assertTerminalFrame(t *testing.T, content string, width, height int) {
	t.Helper()
	lines := strings.Split(content, "\n")
	if len(lines) != height {
		t.Fatalf("frame height = %d, want %d", len(lines), height)
	}
	for row, line := range lines {
		if got := ansi.StringWidth(line); got != width {
			t.Errorf("row %d width = %d, want %d", row, got, width)
		}
		state := byte(0)
		parser := ansi.NewParser()
		rest := line
		for len(rest) > 0 {
			seq, w, n, nextState := ansi.DecodeSequence(rest, state, parser)
			if n <= 0 {
				t.Fatalf("row %d cannot be parsed near %q", row, rest)
			}
			rest = rest[n:]
			state = nextState
			if isSGR(seq) {
				continue
			}
			if w <= 0 && isTerminalControl(seq) {
				t.Errorf("row %d contains unsafe sequence or control character %q", row, seq)
			}
		}
	}
}

func TestOutputSanitizesTerminalControlData(t *testing.T) {
	m := dashboardModel()
	m.output = []string{
		"task\toutput",
		"\x1b[31mred\x1b[0m",
		"\x1b]8;;https://example.com\x07link\x1b]8;;\x07",
		"\x1b[2J\x1b[Hclear",
		"back\bspace",
		"line\rrewritten",
		"nul\x00byte",
		"wide 👍🏽 e\u0301",
		"decomposed cafe\u0301",
		strings.Repeat("long\tword ", 100),
	}
	m.outputMode = outputFullscreen

	for _, size := range [][2]int{{100, 30}, {80, 24}, {40, 20}, {20, 10}} {
		content := renderDashboard(m, size[0], size[1])
		assertTerminalFrame(t, content, size[0], size[1])
	}

	content := renderDashboard(m, 100, 40)
	text := ansi.Strip(content)
	for _, want := range []string{"task    output", "red", "link", "clear", "backspace", "line rewritten", "nulbyte", "decomposed cafe\u0301"} {
		if !strings.Contains(text, want) {
			t.Errorf("frame missing sanitized text %q", want)
		}
	}
	for _, unwanted := range []string{"\t", "\r", "\b", "\x00", "\x1b[2J", "\x1b]8"} {
		if strings.Contains(content, unwanted) {
			t.Errorf("frame still contains unsafe data %q", unwanted)
		}
	}
}

func TestDynamicLabelsCannotBreakFrame(t *testing.T) {
	m := dashboardModel()
	module := project.NewModule(":app", "bad\t\x1b[2Jname\nline", project.KindAndroidApp, project.Variant{Name: "Debug"})
	m.projectModel = project.NewModel([]project.Module{module})
	m.selection = project.Target{Module: ":app", Platform: project.PlatformAndroid, Variant: "Debug"}
	m.devices = []run.Device{{Serial: "Dev\tice\x1b[2J\nnext", State: "device"}}
	m.rebuildRunItems()
	m.targetStates = map[targetKey]*targetState{
		keyForSelection(m.selection): {
			status:  actionFailure,
			summary: "err\tnext\x1b[2J\nline",
		},
	}

	for _, size := range [][2]int{{120, 40}, {80, 24}, {40, 20}} {
		content := renderDashboard(m, size[0], size[1])
		assertTerminalFrame(t, content, size[0], size[1])
	}

	main := ansi.Strip(renderDashboard(m, 120, 40))
	if !strings.Contains(main, "err    next line") {
		t.Errorf("frame missing sanitized readiness label:\n%s", main)
	}
	targetDrawer := m
	targetDrawer.drawer = drawerTarget
	targetText := ansi.Strip(renderDashboard(targetDrawer, 120, 40))
	if !strings.Contains(targetText, "bad    name line") {
		t.Errorf("frame missing sanitized target label:\n%s", targetText)
	}
	deviceDrawer := m
	deviceDrawer.drawer = drawerDevice
	deviceText := ansi.Strip(renderDashboard(deviceDrawer, 120, 40))
	if !strings.Contains(deviceText, "Dev    ice") {
		t.Errorf("frame missing sanitized device label:\n%s", deviceText)
	}
	for _, content := range []string{main, targetText, deviceText} {
		for _, unwanted := range []string{"\t", "\x1b[2J"} {
			if strings.Contains(content, unwanted) {
				t.Errorf("frame still contains unsafe data %q", unwanted)
			}
		}
	}
}

func TestDividerTitleUsesTerminalCellWidth(t *testing.T) {
	title := "Output · " + strings.Repeat("😀", 20)
	content := renderDividerRow(24, title, "▲▼")
	assertTerminalFrame(t, content, 24, 1)

	row := ansi.Strip(content)
	if !strings.HasSuffix(row, "┤") {
		t.Errorf("wide title pushed the right border out of the divider: %q", row)
	}
}

func TestFinishFrameEnforcesExactTerminalGrid(t *testing.T) {
	content := "short\tline\x1b[2Jred\n" + strings.Repeat("x", 30) + "\nextra\ncut"
	got := finishFrame(content, 10, 5)
	assertTerminalFrame(t, got, 10, 5)

	text := ansi.Strip(got)
	if !strings.HasPrefix(text, "short    l") {
		t.Errorf("tab was not expanded before truncation: %q", strings.Split(text, "\n")[0])
	}
	if strings.Contains(got, "\x1b[2J") {
		t.Error("non-SGR control sequence survived frame normalization")
	}

	short := finishFrame("one", 8, 3)
	assertTerminalFrame(t, short, 8, 3)
	if strings.Count(short, "\n") != 2 {
		t.Errorf("frame was not padded to height: %q", short)
	}

	combined := finishFrame("12345678e\u0301x", 10, 1)
	assertTerminalFrame(t, combined, 10, 1)
	if got := ansi.Strip(combined); !strings.HasPrefix(got, "12345678e\u0301") {
		t.Errorf("combining mark was dropped: %q", got)
	}
}
