package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/tests"
)

type testsListEntry struct {
	text    string
	suite   tests.SuiteKey
	keyable bool
}

func (m Model) testsTabRows(cw int) []screenRow {
	types := m.testsTypes()
	if len(types) < 2 {
		return nil
	}
	var line strings.Builder
	controls := []controlSpan{}
	x := 2
	for _, testType := range types {
		if line.Len() > 0 {
			line.WriteString("  ")
			x += 2
		}
		label := testsTabLabel(testType, m.testsTypeCount(testType))
		style := TestTab
		switch visual := m.visualFor(testsTabControlID(testType)); {
		case visual == controlHovered:
			style = TestTabHover
		case visual == controlPressed:
			style = TestTabPressed
		case testType == m.testState.activeType:
			style = TestTabActive
		}
		line.WriteString(style.Render(label))
		controls = append(controls, controlSpan{
			id:    testsTabControlID(testType),
			x:     x,
			width: ansi.StringWidth(label),
		})
		x += ansi.StringWidth(label)
	}
	return []screenRow{{
		kind:     rowContent,
		text:     "  " + fitLine(line.String(), max(cw-2, 1)),
		controls: controls,
	}}
}

func (m Model) testsSummaryRows(cw int) []screenRow {
	if m.testState.activeType == "" {
		return nil
	}
	summary := m.testSession.Summary(m.testState.activeType)
	title := testsSummaryTitle + " · " + testsTypeLabel(m.testState.activeType)
	lines := []infoLine{{text: title, kind: textAccent}}
	if summary.Status == tests.StatusNotRun {
		lines = append(lines, infoLine{text: testsSummaryNotRun, kind: textMuted})
	} else {
		lines = append(lines,
			infoLine{text: testsSummaryStatusText(summary.Status), kind: testsSummaryTone(summary.Status)},
			infoLine{text: testsSummarySuites(summary.SuitesPassed, summary.SuitesFailed, summary.SuitesCancelled), kind: textNormal},
			infoLine{text: testsSummaryTests(summary.TestsPassed, summary.TestsFailed, summary.TestsSkipped), kind: textNormal},
		)
		if summary.Duration > 0 {
			lines = append(lines, infoLine{text: testsSummaryDuration(summary.Duration), kind: textMuted})
		}
	}
	box := renderInfoBox(cw, testsSummaryTone(summary.Status), lines)
	rows := make([]screenRow, 0, len(box))
	for _, line := range box {
		rows = append(rows, screenRow{kind: rowContent, text: line})
	}
	return rows
}

func (m Model) testsBlockerRows(cw int) []screenRow {
	b := m.testState.blocker
	if b == nil {
		return nil
	}
	box := renderInfoBox(cw, textError, []infoLine{
		{text: "✗ " + b.title + " · " + b.reason, kind: textError},
		{text: fixLabelPrefix + b.fix, kind: textMuted},
	})
	rows := make([]screenRow, 0, len(box))
	for _, line := range box {
		rows = append(rows, screenRow{kind: rowContent, text: line})
	}
	return rows
}

func (m Model) testsDiscoveryRows(cw int) []screenRow {
	status := m.testsDiscoveryStatus()
	var lines []infoLine
	switch status {
	case tests.DiscoveryRunning:
		lines = []infoLine{{text: testsDiscoveryRunning, kind: textAccent}}
	case tests.DiscoveryFailed:
		lines = []infoLine{
			{text: "✗ " + m.testsDiscoveryErrorText(), kind: textError},
			{text: fixLabelPrefix + testsDiscoveryFailedFix, kind: textMuted},
		}
	}
	if len(lines) == 0 {
		return nil
	}
	box := renderInfoBox(cw, map[tests.DiscoveryStatus]textKind{
		tests.DiscoveryRunning: textAccent,
		tests.DiscoveryFailed:  textError,
	}[status], lines)
	rows := make([]screenRow, 0, len(box))
	for _, line := range box {
		rows = append(rows, screenRow{kind: rowContent, text: line})
	}
	return rows
}

func (m Model) testsProgressRows(cw int) []screenRow {
	progress := m.testsProgressText()
	if progress == "" {
		return nil
	}
	frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
	text := "  " + progress + " " + frame
	return []screenRow{{kind: rowContent, text: styleText(styledText{text: fitLine(text, cw), kind: textWarning})}}
}

func (m Model) testsRowStyled(text string, width int, kind textKind) string {
	style := styleForKind(kind)
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	gap := max(width-ansi.StringWidth(text), 0)
	return style.Render(text) + style.Render(strings.Repeat(" ", gap))
}

func (m Model) testsSuiteRowText(suite tests.Suite, cw int) string {
	result := m.testSession.Result(suite.Key)
	status := testsSuiteStatusText(result)
	task := sanitizeText(suite.Key.Task)
	plainText := "  " + task + "  " + status
	selected := m.testState.selected[suite.Key.Type] == suite.Key.String()
	visual := m.visualFor(testsRowControlID(suite.Key))
	switch {
	case visual == controlPressed:
		return m.testsRowStyled(plainText, cw, textPressed)
	case visual == controlHovered:
		return m.testsRowStyled(plainText, cw, textHover)
	case selected:
		return m.testsRowStyled(plainText, cw, textSelected)
	}
	taskPart := PanelText.Render("  " + task + "  ")
	statusPart := styleForKind(testsStatusTone(result.Status)).Render(status)
	return taskPart + statusPart
}

func (m Model) testsListEntries(cw int) []testsListEntry {
	var entries []testsListEntry
	active := m.testState.activeType
	for _, module := range m.testsModules() {
		var moduleSuites []tests.Suite
		for _, suite := range module.Suites {
			if suite.Key.Type == active {
				moduleSuites = append(moduleSuites, suite)
			}
		}
		if len(moduleSuites) == 0 && module.Error == "" {
			continue
		}
		entries = append(entries, testsListEntry{
			text: SectionTitle.Render(sanitizeText(module.Path)),
		})
		if module.Error != "" {
			for _, line := range wrapStyledLine(sanitizeText(module.Error), max(cw-2, 1), "  ", textError) {
				entries = append(entries, testsListEntry{text: styleText(line)})
			}
		}
		for _, suite := range moduleSuites {
			entries = append(entries, testsListEntry{
				text:    m.testsSuiteRowText(suite, cw),
				suite:   suite.Key,
				keyable: true,
			})
		}
	}
	return entries
}

func (m Model) testsEmptyRows(cw int) []screenRow {
	width := max(cw-2, 1)
	var lines []styledText
	switch m.testsDiscoveryStatus() {
	case tests.DiscoveryRunning:
		lines = wrapStyledLine(testsDiscoveryRunning, width, "  ", textAccent)
	case tests.DiscoveryFailed:
		lines = wrapStyledLine(m.testsDiscoveryErrorText(), width, "  ", textError)
		lines = append(lines, wrapStyledLine(testsDiscoveryFailedFix, width, "  ", textMuted)...)
	case tests.DiscoveryNotStarted:
		lines = wrapStyledLine(testsDiscoveryNotStarted, width, "  ", textMuted)
		lines = append(lines, wrapStyledLine(testsDiscoverySyncFix, width, "  ", textMuted)...)
	default:
		lines = wrapStyledLine(testsEmptyTitle, width, "  ", textAccent)
		lines = append(lines, wrapStyledLine(testsEmptyExplanation, width, "  ", textMuted)...)
		lines = append(lines, wrapStyledLine(testsEmptyHint, width, "  ", textMuted)...)
	}
	rows := make([]screenRow, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, screenRow{kind: rowContent, text: styleText(line)})
	}
	return rows
}

func (m Model) testsListRows(cw, height int) []screenRow {
	if height <= 0 {
		return nil
	}
	entries := m.testsListEntries(cw)
	if len(entries) == 0 {
		rows := m.testsEmptyRows(cw)
		if len(rows) > height {
			rows = rows[:height]
		}
		return rows
	}
	selected := m.testState.selected[m.testState.activeType]
	selectedRow := -1
	for i, entry := range entries {
		if entry.keyable && entry.suite.String() == selected {
			selectedRow = i
			break
		}
	}
	start := 0
	if len(entries) > height && selectedRow >= 0 {
		start = clamp(selectedRow-height/2, 0, len(entries)-height)
		if selectedRow < start {
			start = selectedRow
		}
		if selectedRow >= start+height {
			start = selectedRow - height + 1
		}
		start = clamp(start, 0, len(entries)-height)
	}
	visible := entries[start:min(start+height, len(entries))]
	rows := make([]screenRow, 0, height)
	for _, entry := range visible {
		row := screenRow{kind: rowContent, text: entry.text}
		if entry.keyable {
			row.controls = []controlSpan{{
				id:    testsRowControlID(entry.suite),
				x:     0,
				width: cw,
			}}
		}
		rows = append(rows, row)
	}
	return rows
}

func (m Model) testsOutputBlock(cw, available int, running bool) int {
	if available <= 0 || !m.hasOutput() {
		return 0
	}
	if m.outputMode == outputCompact && !running {
		if available <= 2 {
			return available
		}
		return m.fitOutputBlock(cw, min(3, available-1))
	}
	reserveList := min(5, available/2)
	if running {
		reserveList = min(3, available/2)
	}
	block := available - reserveList
	if block < 2 {
		block = min(available, 2)
	}
	return min(block, available)
}

func (m Model) testsBodyRows(cw, bodyH int) []screenRow {
	if bodyH <= 0 {
		return nil
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		rows, _ := m.planFullscreenBody(cw, bodyH)
		return rows
	}
	rows := make([]screenRow, 0, bodyH)
	appendRows := func(next []screenRow) bool {
		for _, row := range next {
			if len(rows) >= bodyH {
				return false
			}
			rows = append(rows, row)
		}
		return true
	}
	if tabs := m.testsTabRows(cw); len(tabs) > 0 {
		if !appendRows(tabs) {
			return rows
		}
		appendRows([]screenRow{{kind: rowContent}})
	}
	if m.testState.activeType != "" {
		if !appendRows(m.testsSummaryRows(cw)) {
			return rows
		}
		if len(rows) < bodyH {
			appendRows([]screenRow{{kind: rowContent}})
		}
	}
	appendRows(m.testsDiscoveryRows(cw))
	appendRows(m.testsBlockerRows(cw))
	appendRows(m.testsProgressRows(cw))
	remaining := bodyH - len(rows)
	if remaining <= 0 {
		return rows[:bodyH]
	}
	running := m.activeTestsRun()
	outBlock := m.testsOutputBlock(cw, remaining, running)
	listH := remaining - outBlock
	listRows := m.testsListRows(cw, listH)
	appendRows(listRows)
	if outBlock >= 2 {
		if m.outputMode == outputCompact && !running {
			for len(rows) < bodyH-outBlock {
				appendRows([]screenRow{{kind: rowContent}})
			}
		}
		div, content, _ := m.outputBlock(cw, outBlock)
		appendRows([]screenRow{div})
		appendRows(content)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows
}

func (m Model) testsFooterHints() []hint {
	if m.outputMode == outputFullscreen && m.hasOutput() {
		return m.baseFooterHints()
	}
	if m.running {
		return m.baseFooterHints()
	}
	hints := []hint{
		{key: "↑↓", label: hintSelect, priority: 1},
	}
	if _, ok := m.selectedTestsSuite(m.testState.activeType); ok {
		hints = append(hints, hint{key: "enter", label: testsRunSuiteHint, priority: 1, control: testsKeyControlID("enter")})
		hints = append(hints, hint{key: "a", label: testsRunAllHint, priority: 2, control: testsKeyControlID("a")})
	}
	if len(m.testsTypes()) > 1 {
		hints = append(hints, hint{key: "Tab", label: testsTypeHint, priority: 2, control: testsKeyControlID("tab")})
	}
	hints = append(hints, hint{key: "R", label: testsRescanHint, priority: 2, control: testsKeyControlID("R")})
	if m.hasOutput() {
		hints = append(hints, hint{key: "l", label: hintLog, priority: 3, control: testsKeyControlID("l")})
	}
	hints = append(hints, hint{key: "esc", label: hintBack, priority: 1, control: testsKeyControlID("esc")})
	return hints
}

func (m Model) testsLayout(w, h int) (header, body []screenRow, footer hintLayout, innerH, cw, footerH int) {
	innerH = h - 2
	cw = max(w-4, 2)
	if innerH >= 9 {
		footerH = 2
	} else if innerH >= 4 {
		footerH = 1
	}
	header = m.headerRows(cw, h)
	if len(header) == 1 && innerH-1-footerH < 4 {
		header = nil
	}
	if len(header) > 1 && innerH-len(header)-footerH < 2 {
		header = nil
	}
	bodyH := max(innerH-len(header)-footerH, 0)
	body = m.testsBodyRows(cw, bodyH)
	if footerH > 0 {
		footer = m.layoutHints(m.testsFooterHints(), cw)
	}
	return header, body, footer, innerH, cw, footerH
}

func (m Model) renderTests(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	header, body, footer, innerH, _, footerH := m.testsLayout(w, h)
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
		lines = append(lines, renderContentRow(w, footer.text))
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
