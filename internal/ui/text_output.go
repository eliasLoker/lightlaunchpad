package ui

import "github.com/charmbracelet/x/ansi"

const (
	outputTitle            = "Output"
	outputFullscreenSuffix = " · full-screen"
	outputHintFullscreen   = " [l] full-screen"
	outputHintScroll       = " [↑↓] scroll"
	outputHintClose        = " [Esc] close"
)

func (m Model) outputLabel() string {
	label := outputTitle
	if m.outputMode == outputFullscreen {
		label += outputFullscreenSuffix
	}
	return label
}

func (m Model) outputHints() string {
	switch m.outputMode {
	case outputFullscreen:
		return outputHintClose
	case outputExpanded:
		return outputHintFullscreen + outputHintScroll
	case outputCompact:
		return outputHintFullscreen
	}
	return ""
}

func (m Model) outputDividerLabel(w int, marker string) string {
	label := m.outputLabel()
	hint := m.outputHints()
	if hint == "" {
		return label
	}
	innerW := w - 2
	markerSection := 0
	if marker != "" {
		markerSection = ansi.StringWidth(marker) + 2
	}
	maxLabel := innerW - 4 - markerSection
	if maxLabel >= ansi.StringWidth(label+hint) {
		return label + hint
	}
	return label
}
