package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func key(text string) tea.KeyPressMsg {
	runes := []rune(text)
	return tea.KeyPressMsg{Code: runes[0], Text: text}
}

func TestSplashSkippedByAnyKey(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	next, _ := m.Update(key("x"))
	if got := next.(Model).phase; got != phaseDashboard {
		t.Fatalf("phase after key = %v, want dashboard", got)
	}
}

func TestSplashEndsOnTimer(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	next, _ := m.Update(splashDoneMsg{})
	if got := next.(Model).phase; got != phaseDashboard {
		t.Fatalf("phase after timer = %v, want dashboard", got)
	}
}

func TestSplashCtrlCQuits(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if next.(Model).phase != phaseSplash {
		t.Fatal("ctrl+c should not dismiss splash")
	}
	if cmd == nil {
		t.Fatal("ctrl+c should return quit command")
	}
}

func TestSplashTicksAdvanceAnimation(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	for want := 1; want < splashFrameCount; want++ {
		next, cmd := m.Update(splashTickMsg{})
		m = next.(Model)
		if m.splashFrame != want {
			t.Fatalf("frame after tick = %d, want %d", m.splashFrame, want)
		}
		if m.phase != phaseSplash {
			t.Fatal("splash ended before hold frame")
		}
		if cmd == nil {
			t.Fatal("splash tick should schedule the next frame")
		}
	}
	next, cmd := m.Update(splashTickMsg{})
	m = next.(Model)
	if m.splashFrame != splashFrameCount-1 {
		t.Fatalf("frame after final tick = %d, want %d", m.splashFrame, splashFrameCount-1)
	}
	if m.phase != phaseSplash {
		t.Fatal("splash should wait for hold before ending")
	}
	if cmd == nil {
		t.Fatal("final frame should schedule the hold tick")
	}
}

func TestSplashIgnoresTicksAfterSkip(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	next, _ := m.Update(key("x"))
	skipped := next.(Model)
	next, cmd := skipped.Update(splashTickMsg{})
	if next.(Model).splashFrame != 0 {
		t.Fatal("skipped splash should not advance frames")
	}
	if cmd != nil {
		t.Fatal("skipped splash should not schedule ticks")
	}
}

func TestTabAndEnterDoNotMoveFocus(t *testing.T) {
	m := dashboardModel()

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyLeft))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyRight))
	m = next.(Model)
	if m.running || m.drawer != drawerNone || m.blocker != nil {
		t.Fatalf("navigation keys should not change interaction state: %+v", m)
	}
}

func TestOutputFullscreenToggle(t *testing.T) {
	m := New("/tmp/app", "/tmp")
	m.phase = phaseDashboard
	next, _ := m.Update(key("l"))
	if next.(Model).outputMode != outputHidden {
		t.Fatal("l without output should not open fullscreen")
	}

	m = dashboardModel()
	next, _ = m.Update(key("l"))
	if next.(Model).outputMode != outputFullscreen {
		t.Fatal("l should open output fullscreen")
	}

	next, _ = next.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if next.(Model).outputMode == outputFullscreen {
		t.Fatal("esc should close output fullscreen")
	}
}

func TestClampMove(t *testing.T) {
	tests := []struct {
		current, delta, length, want int
	}{
		{0, 1, 3, 1},
		{1, -1, 3, 0},
		{0, -1, 3, 0},
		{2, 1, 3, 2},
		{0, 1, 0, 0},
	}
	for _, tt := range tests {
		if got := clampMove(tt.current, tt.delta, tt.length); got != tt.want {
			t.Errorf("clampMove(%d, %d, %d) = %d, want %d", tt.current, tt.delta, tt.length, got, tt.want)
		}
	}
}
