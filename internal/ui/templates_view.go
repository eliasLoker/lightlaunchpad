package ui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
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
	if m.outputMode == outputFullscreen && m.hasOutput() && m.creationStageShowsOutput() {
		rows, _ := m.planFullscreenBody(cw, bodyH)
		return rows
	}
	switch m.creation.stage {
	case stageCreateList:
		return m.creationListRows(cw, bodyH)
	case stageCreateProbeFailed, stageCreateFailed:
		var rows []screenRow
		if m.creation.stage == stageCreateProbeFailed {
			rows = m.creationProbeRows(cw)
		} else {
			rows = m.creationFailedRows(cw)
		}
		start := clamp(m.creation.scroll, 0, max(len(rows)-bodyH, 0))
		if start < len(rows) {
			rows = rows[start:min(start+bodyH, len(rows))]
		}
		return rows
	case stageCreateCreating:
		rows := m.creationCreatingRows(cw, bodyH)
		if len(rows) > bodyH {
			rows = rows[:bodyH]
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

func (m Model) creationStageShowsOutput() bool {
	return m.creation.stage == stageCreateCreating || m.creation.stage == stageCreateFailed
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
		m.creationFormRows(b)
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

func (m Model) creationFormRows(b *creationRowBuilder) {
	f := m.creation.form
	b.field(createFormNameLabel, f.name, f.focus == createFieldName, f.nameErr)
	b.blank()
	b.field(createFormAppIDLabel, f.appID, f.focus == createFieldAppID, f.appIDErr)
	b.add(createFormNamespaceNote, textMuted)
}

func (b *creationRowBuilder) field(label string, input textinput.Model, focused bool, errText string) {
	kind := textMuted
	if focused {
		kind = textAccent
	}
	b.add(label, kind)
	input.SetWidth(max(b.width-1, 4))
	input.SetCursor(input.Position())
	b.raw(b.indent + input.View())
	if errText != "" {
		b.add("✗ "+errText, textError)
	}
}

func (m Model) creationCreatingRows(cw, bodyH int) []screenRow {
	b := newCreationRowBuilder(cw)
	b.add(createTitle, textAccent)
	b.blank()
	frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
	for _, line := range renderInfoBox(cw, textAccent, []infoLine{{
		text: frame + " " + createCreating,
		kind: textAccent,
	}}) {
		b.raw(line)
	}
	if len(b.out) >= bodyH || len(m.output) == 0 {
		return b.out
	}
	b.blank()
	remaining := bodyH - len(b.out)
	if remaining <= 0 {
		return b.out
	}
	lines := m.creationLogRows(cw)
	start := max(len(lines)-remaining, 0)
	for _, row := range lines[start:] {
		b.out = append(b.out, row)
	}
	return b.out
}

func (m Model) creationFailedRows(cw int) []screenRow {
	b := newCreationRowBuilder(cw)
	b.add(createTitle, textAccent)
	b.blank()
	tone := textError
	title := createFailedTitle
	if m.creation.canceled {
		tone = textWarning
		title = createCanceledTitle
	}
	status := []infoLine{{text: title, kind: tone}}
	if reason := strings.TrimSpace(m.creation.failure); reason != "" {
		status = append(status, infoLine{text: createReasonLabel + reason, kind: textMuted})
	}
	for _, line := range renderInfoBox(cw, tone, status) {
		b.raw(line)
	}
	b.blank()
	b.add(createOutputLabel, textAccent)
	b.out = append(b.out, m.creationLogRows(cw)...)
	b.blank()
	b.add(createFailedHint, textWarning)
	return b.out
}

func (m Model) creationLogRows(cw int) []screenRow {
	b := newCreationRowBuilder(cw)
	for _, raw := range m.output {
		line := sanitizeText(raw)
		if strings.TrimSpace(line) == "" {
			b.blank()
			continue
		}
		kind := textMuted
		if strings.HasPrefix(line, "$ ") {
			kind = textAccent
		}
		b.add(line, kind)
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
