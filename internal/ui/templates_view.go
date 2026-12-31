package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/androidcli"
)

type creationFrame struct {
	header  []screenRow
	innerH  int
	cw      int
	bodyH   int
	footerH int
}

func (m Model) creationFramePlan(w, h int) creationFrame {
	plan := creationFrame{innerH: h - 2, cw: max(w-4, 2)}
	if plan.innerH >= 9 {
		plan.footerH = 2
	} else if plan.innerH >= 4 {
		plan.footerH = 1
	}
	plan.header = m.headerRows(plan.cw, h)
	if len(plan.header) == 1 && plan.innerH-1-plan.footerH < 4 {
		plan.header = nil
	}
	if len(plan.header) > 1 && plan.innerH-len(plan.header)-plan.footerH < 2 {
		plan.header = nil
	}
	plan.bodyH = max(plan.innerH-len(plan.header)-plan.footerH, 0)
	return plan
}

func (m Model) renderTemplates(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	plan := m.creationFramePlan(w, h)
	body := m.creationBodyRows(plan.cw, plan.bodyH)
	footerText := ""
	if plan.footerH > 0 {
		footerText = m.renderHints(m.creationFooterHints(), plan.cw)
	}
	lines := make([]string, 0, h)
	lines = append(lines, renderBorderTop(w))
	idx := 0
	for _, row := range plan.header {
		if idx >= plan.innerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for _, row := range body {
		if idx >= plan.innerH-plan.footerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for idx < plan.innerH-plan.footerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	if plan.footerH == 2 && idx < plan.innerH {
		lines = append(lines, renderDividerRow(w, "", ""))
		idx++
	}
	if plan.footerH > 0 && idx < plan.innerH {
		lines = append(lines, renderContentRow(w, footerText))
		idx++
	}
	for idx < plan.innerH {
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

func (m Model) creationBodyRows(cw, bodyH int) []screenRow {
	if bodyH <= 0 {
		return nil
	}
	switch m.creation.stage {
	case stageCreateList:
		return m.creationListRows(cw, bodyH)
	case stageCreateProbeFailed:
		rows := m.creationProbeRows(cw)
		start := clamp(m.creation.scroll, 0, max(len(rows)-bodyH, 0))
		if start < len(rows) {
			rows = rows[start:min(start+bodyH, len(rows))]
		}
		return rows
	default:
		rows := m.creationMessageRows(cw)
		if len(rows) > bodyH {
			rows = rows[:bodyH]
		}
		return rows
	}
}

type creationRowBuilder struct {
	out    []screenRow
	width  int
	indent string
}

func newCreationRowBuilder(cw int) *creationRowBuilder {
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	return &creationRowBuilder{
		width:  max(cw-ansi.StringWidth(indent), 4),
		indent: indent,
	}
}

func (b *creationRowBuilder) add(text string, kind textKind) {
	for _, line := range wrapStyledLine(sanitizeText(text), b.width, b.indent, kind) {
		b.out = append(b.out, screenRow{kind: rowContent, text: styleText(line)})
	}
}

func (b *creationRowBuilder) raw(line string) {
	b.out = append(b.out, screenRow{kind: rowContent, text: line})
}

func (b *creationRowBuilder) blank() {
	b.out = append(b.out, screenRow{kind: rowContent})
}

func (m Model) creationMessageRows(cw int) []screenRow {
	b := newCreationRowBuilder(cw)
	switch m.creation.stage {
	case stageCreateInstall:
		b.add(createTitle, textAccent)
		b.blank()
		box := renderInfoBox(cw, textError, []infoLine{
			{text: createMissingTitle, kind: textError},
			{text: createInstallLabel + androidcli.InstallHint(m.creation.report.OS, m.creation.report.Arch), kind: textMuted},
			{text: createDocsLabel + androidcli.DocsURL, kind: textAccent},
		})
		for _, line := range box {
			b.raw(line)
		}
		b.blank()
		b.add(createRequired, textNormal)
		b.add(createNoTemplates, textNormal)
		b.blank()
		b.add(createInstallHint, textWarning)
	case stageCreateForm:
		b.add(createFormTitle, textAccent)
		b.blank()
		b.add(createFormTemplateLabel+selectedTemplateTitle(m.creation.selected), textAccent)
		if details := templateDetails(m.creation.selected); details != "" {
			b.add(details, textMuted)
		}
		b.blank()
		b.add(createFormPending, textMuted)
	default:
		b.add(createTitle, textAccent)
		b.blank()
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		box := renderInfoBox(cw, textAccent, []infoLine{{
			text: frame + " " + createChecking,
			kind: textAccent,
		}})
		for _, line := range box {
			b.raw(line)
		}
	}
	return b.out
}

func (m Model) creationProbeRows(cw int) []screenRow {
	b := newCreationRowBuilder(cw)
	b.add(createTitle, textAccent)
	b.blank()
	status := []infoLine{{text: createProbeFailedTitle, kind: textError}}
	if reason := strings.TrimSpace(m.creation.probe.Reason); reason != "" {
		status = append(status, infoLine{text: createReasonLabel + reason, kind: textMuted})
	}
	for _, line := range renderInfoBox(cw, textError, status) {
		b.raw(line)
	}
	b.blank()
	b.add(createOutputLabel, textAccent)
	output := strings.TrimRight(strings.ReplaceAll(m.creation.probe.Output, "\r\n", "\n"), "\n")
	if strings.TrimSpace(output) == "" {
		b.add(createNoOutput, textMuted)
	} else {
		for _, line := range strings.Split(output, "\n") {
			if strings.TrimSpace(line) == "" {
				b.blank()
				continue
			}
			b.add(line, textMuted)
		}
	}
	b.blank()
	b.add(createProbeFailedHint, textWarning)
	return b.out
}

type creationListRow struct {
	text       string
	selectable int
}

func (m Model) creationListRows(cw, bodyH int) []screenRow {
	b := newCreationRowBuilder(cw)
	b.add(createTitle, textAccent)
	b.add(createListTitle, textMuted)
	b.blank()
	header := b.out
	if len(header) >= bodyH {
		return header[:bodyH]
	}
	display := m.creationListDisplayRows(cw)
	available := bodyH - len(header)
	start := 0
	if len(display) > available {
		first, last := -1, -1
		for i, row := range display {
			if row.selectable != m.creation.cursor {
				continue
			}
			if first < 0 {
				first = i
			}
			last = i
		}
		if first >= 0 {
			if first < start {
				start = first
			}
			if last >= start+available {
				start = max(first, last-available+1)
			}
		}
		start = clamp(start, 0, max(len(display)-available, 0))
	}
	end := min(start+available, len(display))
	for _, row := range display[start:end] {
		header = append(header, screenRow{kind: rowContent, text: row.text})
	}
	return header
}

func (m Model) creationListDisplayRows(cw int) []creationListRow {
	var rows []creationListRow
	for i, template := range m.creation.templates {
		prefix := createListUnselectedPrefix
		kind := textNormal
		if i == m.creation.cursor {
			prefix = createListSelectedPrefix
			kind = textSelected
		}
		label := prefix + selectedTemplateTitle(template)
		for _, line := range wrapStyledLine(sanitizeText(label), max(cw, 4), "", kind) {
			rows = append(rows, creationListRow{text: styleText(line), selectable: i})
		}
		if details := templateDetails(template); details != "" {
			indent := createListDetailIndent
			width := max(cw-ansi.StringWidth(indent), 4)
			for _, line := range wrapStyledLine(sanitizeText(details), width, indent, textMuted) {
				rows = append(rows, creationListRow{text: styleText(line), selectable: i})
			}
		}
		rows = append(rows, creationListRow{text: "", selectable: -1})
	}
	return rows
}

func selectedTemplateTitle(template androidcli.Template) string {
	title := template.Title()
	if template.Default {
		title += createDefaultSuffix
	}
	return title
}

func templateDetails(template androidcli.Template) string {
	parts := make([]string, 0, 2)
	if description := strings.TrimSpace(template.Description); description != "" {
		parts = append(parts, description)
	}
	if len(template.Tags) > 0 {
		parts = append(parts, strings.Join(template.Tags, ", "))
	}
	return strings.Join(parts, " · ")
}
