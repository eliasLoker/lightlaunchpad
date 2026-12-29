package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestGlyphRowsHaveEqualWidth(t *testing.T) {
	for ch, g := range glyphs {
		w := len([]rune(g[0]))
		for r, row := range g {
			if got := len([]rune(row)); got != w {
				t.Errorf("glyph %q row %d width = %d, want %d", ch, r, got, w)
			}
		}
	}
}

func TestWordmarkLinesHaveEqualWidth(t *testing.T) {
	lines := strings.Split(Wordmark(), "\n")
	if len(lines) != 3 {
		t.Fatalf("wordmark lines = %d, want 3", len(lines))
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != WordmarkWidth() {
			t.Errorf("line %d width = %d, want %d", i, got, WordmarkWidth())
		}
	}
}
