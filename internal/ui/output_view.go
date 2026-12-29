package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m Model) wrappedOutputRows(cw int) []styledText {
	capacity := max(cw-2, 1)
	rows := make([]styledText, 0, len(m.output))
	inWrong := false
	for _, raw := range m.output {
		line := sanitizeText(raw)
		trimmed := strings.TrimSpace(line)
		if strings.Contains(line, "What went wrong") {
			inWrong = true
		} else if inWrong && strings.HasPrefix(trimmed, "* ") {
			inWrong = false
		}
		kind := textNormal
		if strings.HasPrefix(line, "$ ") {
			kind = textAccent
		}
		if strings.Contains(line, "FAILED") {
			kind = textError
		}
		if inWrong {
			kind = textError
		}
		wrapped := ansi.Wrap(line, capacity, "")
		for _, row := range strings.Split(wrapped, "\n") {
			rows = append(rows, styledText{text: "  " + row, kind: kind})
		}
	}
	return rows
}

func (m Model) fitOutputBlock(cw, block int) int {
	if block < 2 || m.outputMode != outputCompact {
		return block
	}
	rows := len(m.wrappedOutputRows(cw))
	content := max(block-1, 0)
	if rows < content {
		return 1 + rows
	}
	return block
}

func (m Model) outputBlock(cw, blockH int) (screenRow, []screenRow, int) {
	if blockH < 1 {
		return screenRow{}, nil, 0
	}
	contentH := max(blockH-1, 0)
	rows := m.wrappedOutputRows(cw)
	viewport := contentH
	start := 0
	if len(rows) > 0 && contentH > 0 {
		maxStart := max(len(rows)-contentH, 0)
		if m.outputFollow {
			start = maxStart
		} else {
			start = clamp(m.outputScroll, 0, maxStart)
		}
	}
	var visible []styledText
	if contentH > 0 && start < len(rows) {
		visible = rows[start:min(start+contentH, len(rows))]
	}
	above := start > 0
	below := contentH > 0 && start+contentH < len(rows)
	div := screenRow{kind: rowDivider, label: m.outputLabel(), marker: overflowMarker(above, below)}
	content := make([]screenRow, 0, len(visible))
	for _, line := range visible {
		content = append(content, screenRow{kind: rowContent, text: styleText(line)})
	}
	return div, content, viewport
}

func (m Model) outputLabel() string {
	label := "Output"
	if m.outputMode == outputFullscreen {
		label += " · full-screen"
	}
	return label
}
