package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/androidcli"
)

type previewDisplayRow struct {
	line       styledText
	raw        string
	selectable int
}

func (m Model) renderPreviews(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	innerH := h - 2
	cw := max(w-4, 2)
	footerH := 0
	if innerH >= 9 {
		footerH = 2
	} else if innerH >= 4 {
		footerH = 1
	}
	header := m.headerRows(cw, h)
	if len(header) == 1 && innerH-1-footerH < 4 {
		header = nil
	}
	if len(header) > 1 && innerH-len(header)-footerH < 2 {
		header = nil
	}
	bodyH := max(innerH-len(header)-footerH, 0)
	body := m.previewBodyRows(cw, bodyH)
	footerText := ""
	if footerH > 0 {
		footerText = m.renderHints(m.previewFooterHints(), cw)
	}
	lines := make([]string, 0, h)
	lines = append(lines, renderBorderTop(w))
	idx := 0
	for _, row := range header {
		if idx >= innerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for _, row := range body {
		if idx >= innerH-footerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for idx < innerH-footerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	if footerH == 2 && idx < innerH {
		lines = append(lines, renderDividerRow(w, "", ""))
		idx++
	}
	if footerH > 0 && idx < innerH {
		lines = append(lines, renderContentRow(w, footerText))
		idx++
	}
	for idx < innerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	lines = append(lines, renderBorderBottom(w))
	for len(lines) < h {
		lines = append(lines, "")
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}

func (m Model) previewBodyRows(cw, bodyH int) []screenRow {
	if bodyH <= 0 {
		return nil
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		rows, _ := m.planFullscreenBody(cw, bodyH)
		return rows
	}
	if m.running {
		return m.previewRunningRows(cw, bodyH)
	}
	display := m.previewDisplayRows(cw)
	rows := make([]screenRow, 0, bodyH)
	available := bodyH
	var overflowRows []previewDisplayRow
	start := 0
	if len(display) > available {
		selectedRow := -1
		for i, row := range display {
			if row.selectable >= 0 && row.selectable == m.preview.cursor {
				selectedRow = i
				break
			}
		}
		if selectedRow >= 0 {
			start = clamp(selectedRow-available/2, 0, len(display)-available)
			if selectedRow < start {
				start = selectedRow
			}
			if selectedRow >= start+available {
				start = selectedRow - available + 1
			}
			start = clamp(start, 0, len(display)-available)
		}
	}
	if start < len(display) {
		overflowRows = display[start:min(start+available, len(display))]
	}
	for _, row := range overflowRows {
		text := row.raw
		if text == "" {
			text = styleText(row.line)
		}
		rows = append(rows, screenRow{kind: rowContent, text: text})
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	return rows
}

func (m Model) previewRunningRows(cw, bodyH int) []screenRow {
	rows := make([]screenRow, 0, bodyH)
	frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
	progress := previewScanningStart
	if m.taskPanel == panelPreviewRender {
		progress = previewRendering(m.preview.renderFQN)
	} else if m.preview.scanIndex > 0 {
		progress = previewScanning(m.preview.scanIndex, m.preview.scanTotal, m.preview.scanModule)
	}
	rows = append(rows, screenRow{kind: rowContent, text: styleText(styledText{text: progress + " " + frame, kind: textAccent})})
	if bodyH < 3 {
		return rows
	}
	rows = append(rows, screenRow{kind: rowContent})
	_, content, _ := m.outputBlock(cw, bodyH-len(rows))
	rows = append(rows, content...)
	return rows
}

func (m Model) previewDisplayRows(cw int) []previewDisplayRow {
	var rows []previewDisplayRow
	addWrapped := func(line styledText, indent string, selectable int) {
		width := max(cw-ansi.StringWidth(indent), 4)
		for _, wrapped := range wrapStyledLine(line.text, width, indent, line.kind) {
			row := previewDisplayRow{line: wrapped, selectable: selectable}
			rows = append(rows, row)
		}
	}
	if m.preview.status != "" {
		box := renderInfoBox(cw, m.preview.statusKind, []infoLine{{
			text: m.preview.status,
			kind: m.preview.statusKind,
		}})
		for _, line := range box {
			rows = append(rows, previewDisplayRow{raw: line, selectable: -1})
		}
		rows = append(rows, previewDisplayRow{line: styledText{text: "", kind: textNormal}, selectable: -1})
	}
	hasPreviews := false
	for _, result := range m.preview.results {
		hasPreviews = hasPreviews || len(result.Previews) > 0
	}
	if len(m.preview.results) == 0 || (!hasPreviews && !m.previewHasFailures()) {
		if m.preview.finished {
			addWrapped(styledText{text: previewEmpty, kind: textAccent}, "  ", -1)
			addWrapped(styledText{text: previewEmptyHint, kind: textMuted}, "  ", -1)
		}
		return rows
	}
	for _, result := range m.preview.results {
		if len(result.Previews) == 0 && result.Err == "" {
			continue
		}
		addWrapped(styledText{text: result.Module, kind: textAccent}, "", -1)
		if result.Err != "" {
			addWrapped(styledText{text: result.Err, kind: textError}, "  ", -1)
			continue
		}
		for _, group := range androidcli.GroupByFile(result.Previews) {
			addWrapped(styledText{text: group.File, kind: textMuted}, "  ", -1)
			for _, preview := range group.Previews {
				key := previewKey{
					Module:  result.Module,
					Variant: result.Variant,
					File:    group.File,
					FQN:     preview.FQN,
				}
				index, ok := m.preview.index[key]
				generatedCount := 0
				if ok && index < len(m.preview.entries) {
					generatedCount = len(m.preview.entries[index].images)
				}
				name := preview.FQN
				if parts := strings.Split(preview.FQN, "."); len(parts) > 0 {
					name = parts[len(parts)-1]
				}
				text := name
				kind := textNormal
				if generatedCount > 0 {
					text += "  " + previewGeneratedLabel(generatedCount)
				}
				if ok && index == m.preview.cursor {
					kind = textSelected
				}
				addWrapped(styledText{text: text, kind: kind}, "    ", okIndex(ok, index))
			}
		}
	}
	return rows
}

func okIndex(ok bool, index int) int {
	if !ok {
		return -1
	}
	return index
}

func (m Model) previewHasFailures() bool {
	for _, result := range m.preview.results {
		if result.Err != "" {
			return true
		}
	}
	return false
}
