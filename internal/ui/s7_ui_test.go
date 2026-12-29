package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/sync"
)

func outputLines(count int) []string {
	lines := make([]string, count)
	for i := range lines {
		lines[i] = fmt.Sprintf("log %02d", i+1)
	}
	return lines
}

func TestOutputHiddenBeforeFirstTaskAndExpandsOnTaskStart(t *testing.T) {
	m := New("/Users/dev/projects/app", "/Users/dev")
	m.phase = phaseDashboard
	m.width, m.height = 80, 24
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)

	if before := plain(renderDashboard(m, 80, 24)); strings.Contains(before, "Output") {
		t.Fatalf("first screen should not render Output:\n%s", before)
	}
	if got := m.computeScreenPlan(80, 24).outputViewport; got != 0 {
		t.Fatalf("first screen output viewport = %d, want 0", got)
	}

	next, cmd := m.Update(key("s"))
	m = next.(Model)
	if !m.running || cmd == nil {
		t.Fatal("sync should start")
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("task start output mode = %v, want expanded", m.outputMode)
	}
	if got := m.computeScreenPlan(80, 24).outputViewport; got < 4 {
		t.Fatalf("running output viewport = %d, want expanded height", got)
	}
	text := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(text, "Output") || !strings.Contains(text, "$ ./gradlew llpSync --console=plain") {
		t.Fatalf("running screen missing output:\n%s", text)
	}
}

func TestCompactOutputShowsTailAndExpandsOnUp(t *testing.T) {
	m := dashboardModel()
	m.output = outputLines(40)
	m.outputMode = outputCompact
	m.outputFollow = true
	m.width, m.height = 80, 24
	if got := m.computeScreenPlan(80, 24).outputViewport; got != 2 {
		t.Fatalf("compact viewport = %d, want 2", got)
	}

	text := plain(renderDashboard(m, 80, 24))
	for _, want := range []string{"Output", "▲", "log 39", "log 40"} {
		if !strings.Contains(text, want) {
			t.Errorf("compact output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "log 38") {
		t.Errorf("compact output should show only the last two lines:\n%s", text)
	}

	next, _ := m.Update(specialKey(tea.KeyUp))
	m = next.(Model)
	if m.outputMode != outputExpanded {
		t.Fatalf("up in compact should expand output, mode=%v", m.outputMode)
	}
	if m.outputFollow {
		t.Fatal("up in compact should detach from the tail")
	}
	viewport := m.computeScreenPlan(80, 24).outputViewport
	wantScroll := 40 - viewport - 1
	if m.outputScroll != wantScroll {
		t.Fatalf("scroll after expanding = %d, want %d", m.outputScroll, wantScroll)
	}
	text = plain(renderDashboard(m, 80, 24))
	if !strings.Contains(text, "log 39") || strings.Contains(text, "log 40") {
		t.Errorf("expanded scroll should move one row above the tail:\n%s", text)
	}

	next, _ = m.Update(specialKey(tea.KeyDown))
	m = next.(Model)
	if !m.outputFollow || m.outputMode != outputExpanded {
		t.Fatalf("down back to tail: follow=%v mode=%v", m.outputFollow, m.outputMode)
	}
}

func TestCompactOutputPageUpStaysCompact(t *testing.T) {
	m := dashboardModel()
	m.output = outputLines(40)
	m.outputMode = outputCompact
	m.outputFollow = true
	m.width, m.height = 80, 24

	next, _ := m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.outputMode != outputCompact {
		t.Fatalf("pgup in compact should stay compact, mode=%v", m.outputMode)
	}
	if m.outputFollow || m.outputScroll == 0 {
		t.Fatalf("pgup in compact should detach and move: scroll=%d follow=%v", m.outputScroll, m.outputFollow)
	}
}

func TestCompactOutputFitsShortLog(t *testing.T) {
	m := dashboardModel()
	m.output = []string{"only line"}
	m.outputMode = outputCompact
	m.width, m.height = 80, 24
	if got := m.computeScreenPlan(80, 24).outputViewport; got != 1 {
		t.Fatalf("single-line compact viewport = %d, want 1", got)
	}
	text := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(text, "Output") || !strings.Contains(text, "only line") {
		t.Fatalf("short compact output missing content:\n%s", text)
	}
}

func TestCanceledTaskKeepsOutputExpanded(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	result := sync.Result{Canceled: true, Target: m.selection}
	next, _ = m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &result},
		ok:    true,
	})
	m = next.(Model)
	if m.outputMode != outputExpanded {
		t.Fatalf("canceled task output mode = %v, want expanded", m.outputMode)
	}
}

func TestFullscreenOutputKeepsScrollAcrossTaskFinish(t *testing.T) {
	m := discoveredAndroidModel()
	m.width, m.height = 80, 24
	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	m.output = append(m.output, outputLines(40)...)
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen {
		t.Fatalf("fullscreen mode = %v", m.outputMode)
	}
	next, _ = m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.outputFollow {
		t.Fatal("pgup should detach full-screen output")
	}
	scroll := m.outputScroll
	lines := len(m.output)
	result := sync.Result{Succeeded: true, Duration: time.Second, Target: m.selection}
	next, _ = m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &result},
		ok:    true,
	})
	m = next.(Model)
	if m.outputMode != outputFullscreen || m.fullscreenReturn != outputExpanded {
		t.Fatalf("scrolled success in full-screen: mode=%v return=%v", m.outputMode, m.fullscreenReturn)
	}
	if m.outputScroll != scroll || m.outputFollow || len(m.output) != lines {
		t.Fatalf("finish changed full-screen output: scroll=%d want=%d follow=%v lines=%d want=%d",
			m.outputScroll, scroll, m.outputFollow, len(m.output), lines)
	}
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputExpanded || m.outputScroll != scroll || m.outputFollow {
		t.Fatalf("closing full-screen lost scroll: mode=%v scroll=%d follow=%v", m.outputMode, m.outputScroll, m.outputFollow)
	}
}

func TestDrawersPreserveOutputAndScroll(t *testing.T) {
	m := androidWithDevices([]run.Device{{Serial: "emulator-5554", State: "device"}}, nil)
	m.output = outputLines(40)
	m.outputMode = outputExpanded
	m.width, m.height = 80, 24
	next, _ := m.Update(specialKey(tea.KeyPgUp))
	m = next.(Model)
	if m.outputFollow || m.outputScroll == 0 {
		t.Fatalf("setup scroll should detach: scroll=%d follow=%v", m.outputScroll, m.outputFollow)
	}
	wantMode, wantScroll, wantFollow, wantLines := m.outputMode, m.outputScroll, m.outputFollow, len(m.output)

	for _, tt := range []struct {
		key    string
		drawer drawerKind
	}{
		{"t", drawerTarget},
		{"e", drawerEnvironment},
		{"R", drawerDevice},
	} {
		opened, _ := m.Update(key(tt.key))
		d := opened.(Model)
		if d.drawer != tt.drawer {
			t.Fatalf("%q drawer = %v, want %v", tt.key, d.drawer, tt.drawer)
		}
		if d.outputMode != wantMode || d.outputScroll != wantScroll || d.outputFollow != wantFollow || len(d.output) != wantLines {
			t.Errorf("%q changed output: mode=%v scroll=%d follow=%v lines=%d",
				tt.key, d.outputMode, d.outputScroll, d.outputFollow, len(d.output))
		}
		if !strings.Contains(plain(renderDashboard(d, 80, 24)), "Output") {
			t.Errorf("%q should keep output visible", tt.key)
		}
		closed, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		d = closed.(Model)
		if d.drawer != drawerNone {
			t.Fatalf("esc should close %v", tt.drawer)
		}
		if d.outputMode != wantMode || d.outputScroll != wantScroll || d.outputFollow != wantFollow || len(d.output) != wantLines {
			t.Errorf("closing %q changed output: mode=%v scroll=%d follow=%v lines=%d",
				tt.key, d.outputMode, d.outputScroll, d.outputFollow, len(d.output))
		}
	}
}

func TestOutputFitsTinyTerminals(t *testing.T) {
	sizes := [][2]int{{80, 24}, {40, 10}, {30, 7}, {20, 5}, {10, 4}, {4, 2}, {3, 3}}
	modes := []outputMode{outputHidden, outputCompact, outputExpanded, outputFullscreen}
	for _, mode := range modes {
		for _, size := range sizes {
			m := discoveredAndroidModel()
			m.output = []string{
				"$ ./gradlew :app:assembleDebug",
				strings.Repeat("long line ", 40),
				"FAILED",
				"* What went wrong:",
				"boom",
				"* Try:",
			}
			m.outputMode = mode
			content := renderDashboard(m, size[0], size[1])
			assertTerminalFrame(t, content, size[0], size[1])
			assertScreenSize(t, content, size[0], size[1])
		}
	}

	m := discoveredAndroidModel()
	m.output = outputLines(40)
	m.outputMode = outputExpanded
	if text := plain(renderDashboard(m, 40, 4)); strings.Contains(text, "Output") {
		t.Fatalf("tiny frame should hide output when no rows remain:\n%s", text)
	}
}
