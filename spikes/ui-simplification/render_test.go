package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFramesFillTerminal(t *testing.T) {
	sizes := [][2]int{{120, 36}, {80, 24}, {60, 18}, {40, 12}, {30, 9}, {20, 6}, {12, 4}}
	for sc := range scenarioNames {
		for _, size := range sizes {
			m := newModel(sc)
			m.width, m.height = size[0], size[1]
			frame := m.renderScreen(size[0], size[1])
			lines := strings.Split(frame, "\n")
			if len(lines) != size[1] {
				t.Fatalf("scenario %d size %dx%d: got %d lines", sc, size[0], size[1], len(lines))
			}
			for i, line := range lines {
				if w := ansi.StringWidth(line); w != size[0] {
					t.Fatalf("scenario %d size %dx%d line %d: width %d: %q", sc, size[0], size[1], i, w, line)
				}
			}
		}
	}
}

func TestDrawersAndModesFillTerminal(t *testing.T) {
	states := []func(*Model){
		func(m *Model) { m.openTargetDrawer() },
		func(m *Model) { m.openDeviceDrawer() },
		func(m *Model) { m.openEnvDrawer() },
		func(m *Model) { m.fullscreen = true },
		func(m *Model) { m.copyUpdate() },
		func(m *Model) { m.pressAction(actionRun) },
	}
	for sc := range scenarioNames {
		for _, mutate := range states {
			for _, size := range [][2]int{{100, 30}, {80, 24}, {50, 14}, {28, 8}} {
				m := newModel(sc)
				m.width, m.height = size[0], size[1]
				mutate(m)
				frame := m.renderScreen(size[0], size[1])
				lines := strings.Split(frame, "\n")
				if len(lines) != size[1] {
					t.Fatalf("scenario %d size %dx%d: got %d lines", sc, size[0], size[1], len(lines))
				}
				for i, line := range lines {
					if w := ansi.StringWidth(line); w != size[0] {
						t.Fatalf("scenario %d size %dx%d line %d: width %d: %q", sc, size[0], size[1], i, w, line)
					}
				}
			}
		}
	}
}

func TestDumpScreen(t *testing.T) {
	if os.Getenv("SPIKE_DUMP") == "" {
		t.Skip("set SPIKE_DUMP to print a screen")
	}
	sc := 1
	if v := os.Getenv("SPIKE_SCENARIO"); v != "" {
		if n, ok := findScenario(v); ok {
			sc = n
		}
	}
	w, h := 80, 24
	if v := os.Getenv("SPIKE_SIZE"); v != "" {
		fmt.Sscanf(v, "%dx%d", &w, &h)
	}
	m := newModel(sc)
	m.width, m.height = w, h
	if keys := os.Getenv("SPIKE_KEYS"); keys != "" {
		for _, key := range strings.Split(keys, ",") {
			m.handleKey(key)
		}
	}
	fmt.Println(m.renderScreen(w, h))
}
