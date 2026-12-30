package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
)

type cliMsg struct {
	report androidcli.Report
}

func isAndroidModule(module project.Module) bool {
	switch module.Kind {
	case project.KindAndroidApp, project.KindAndroidLibrary, project.KindAndroidDynamicFeature, project.KindComposeMultiplatform:
		return true
	}
	return false
}

func (m Model) showCLIToolsTile() bool {
	if len(m.projectModel.Modules) == 0 {
		return false
	}
	for _, module := range m.projectModel.Modules {
		if isAndroidModule(module) {
			return true
		}
	}
	return false
}

func (m Model) detectCLICmd() tea.Cmd {
	detect := m.detectCLI
	if detect == nil {
		detect = func() androidcli.Report {
			return androidcli.Detect(androidcli.OSEnv())
		}
	}
	return func() tea.Msg {
		return cliMsg{report: detect()}
	}
}

func (m *Model) openCLITools() tea.Cmd {
	m.page = pageCLITools
	m.blocker = nil
	if !m.cliChecked {
		return m.detectCLICmd()
	}
	return nil
}

func (m *Model) handleCLIKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.page = pageDashboard
	case "R":
		m.cliChecked = false
		return m.detectCLICmd()
	case "enter":
		if m.cliScreenshotsEnabled() {
			return m.startPreviewDiscovery()
		}
	}
	return nil
}

func (m Model) cliScreenshotsEnabled() bool {
	return m.cliChecked && m.cliReport.Status == androidcli.StatusFound
}

func (m Model) cliScreenshotsReason() string {
	if !m.cliChecked {
		return cliReasonChecking
	}
	switch m.cliReport.Status {
	case androidcli.StatusMissing:
		return cliReasonMissing
	case androidcli.StatusUnsupported:
		return cliReasonUnsupported
	}
	return cliReasonFoundUnchecked
}

func (m Model) cliFooterHints() []hint {
	return []hint{
		{key: "enter", label: hintOpen, priority: 1},
		{key: "R", label: hintRecheck, priority: 2},
		{key: "esc", label: hintBack, priority: 1},
	}
}

func (m Model) cliScreenshotsSpec() actionSpec {
	spec := actionSpec{
		key:      "enter",
		label:    cliScreenshotsName,
		subtitle: cliScreenshotsSubtitle,
		visual:   m.visualFor(cliScreenshotsControlID()),
	}
	if m.cliScreenshotsEnabled() {
		spec.statusText = tileStatusReady
		spec.statusTextKind = textAccent
		return spec
	}
	spec.disabled = true
	spec.statusText = cliScreenshotsDisabled
	spec.statusTextKind = textMuted
	return spec
}

func (m Model) cliToolsRows(cw int) []screenRow {
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	var out []screenRow
	add := func(text string, kind textKind) {
		for _, line := range wrapStyledLine(sanitizeText(text), width, indent, kind) {
			out = append(out, screenRow{kind: rowContent, text: styleText(line)})
		}
	}
	statusTone := textMuted
	status := []infoLine{{text: cliStatusTitle, kind: textAccent}}
	switch {
	case !m.cliChecked:
		status = append(status, infoLine{text: cliStatusChecking, kind: textMuted})
	case m.cliReport.Status == androidcli.StatusMissing:
		statusTone = textError
		status = append(status,
			infoLine{text: cliStatusMissing, kind: textError},
			infoLine{text: cliInstallLabel + androidcli.InstallHint(m.cliReport.OS, m.cliReport.Arch), kind: textMuted},
			infoLine{text: cliDocsLabel + androidcli.DocsURL, kind: textAccent},
		)
	case m.cliReport.Status == androidcli.StatusUnsupported:
		statusTone = textError
		status = append(status,
			infoLine{text: previewUnsupportedLine(m.cliReport.Version, m.cliReport.Path), kind: textError},
			infoLine{text: cliUpgradeLabel + androidcli.InstallHint(m.cliReport.OS, m.cliReport.Arch), kind: textMuted},
			infoLine{text: cliDocsLabel + androidcli.DocsURL, kind: textAccent},
		)
	default:
		statusTone = textOK
		status = append(status, infoLine{text: previewFoundLine(m.cliReport.Version, m.cliReport.Path), kind: textOK})
	}
	for _, line := range renderInfoBox(cw, statusTone, status) {
		out = append(out, screenRow{kind: rowContent, text: line})
	}
	add("", textNormal)
	add(cliToolsTitle, textAccent)
	out = append(out, m.singleTileRows(m.cliScreenshotsSpec(), cliScreenshotsControlID(), cw)...)
	if !m.cliScreenshotsEnabled() {
		add(m.cliScreenshotsReason(), textWarning)
		switch m.cliReport.Status {
		case androidcli.StatusMissing:
			add("", textNormal)
			add(cliMissingExplanation, textMuted)
			add(cliRecheckHint, textMuted)
		case androidcli.StatusUnsupported:
			add("", textNormal)
			add(cliUnsupportedExplanation, textMuted)
			add(cliAfterUpgradeRecheckHint, textMuted)
		}
	}
	return out
}

func (m Model) cliLayout(w, h int) (header, body []screenRow, innerH, cw, footerH int) {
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
	body = m.cliToolsRows(cw)
	if len(body) > bodyH {
		body = body[:bodyH]
	}
	return header, body, innerH, cw, footerH
}

func (m Model) renderCLITools(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	header, body, innerH, cw, footerH := m.cliLayout(w, h)
	footerText := ""
	if footerH > 0 {
		footerText = m.renderHints(m.cliFooterHints(), cw)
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
