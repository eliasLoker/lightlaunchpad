package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/project"
)

func (m Model) handleSetupKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "e", "esc":
		m.setupOpen = false
	case "R":
		return m, detectEnvCmd(m.projectDir, m.homeDir)
	case "l":
		m.setupOpen = false
		m.outputFullscreen = true
	case "pgup", "pgdown", "home", "end":
		m.handleSetupScrollKey(key)
	}
	return m, nil
}

func (m *Model) handleSetupScrollKey(key string) {
	w, h := m.screenSize()
	innerH := panelInnerH(m.bodyHeightFor(h))
	if innerH <= 0 {
		return
	}
	total := len(setupLines(*m, w))
	maxOffset := max(total-innerH, 0)
	page := max(innerH-1, 1)
	switch key {
	case "pgup":
		m.setupScroll = clamp(m.setupScroll-page, 0, maxOffset)
	case "pgdown":
		m.setupScroll = clamp(m.setupScroll+page, 0, maxOffset)
	case "home":
		m.setupScroll = 0
	case "end":
		m.setupScroll = maxOffset
	}
}

func setupLines(m Model, width int) []string {
	var lines []string
	lines = append(lines, AccentText.Render("Environment"))
	if !m.envChecked {
		lines = append(lines, Hint.Render("Not checked yet"))
	} else {
		r := m.report
		if !r.IsProject {
			lines = append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render("Not an Android project"))
		}
		for _, check := range r.ChecksFor(m.selection.Platform) {
			mark := CheckOK.Render("✓")
			if !check.OK {
				mark = CheckFail.Render("✗")
			}
			text := sanitizeText(check.Label)
			if check.Detail != "" {
				text += " " + sanitizeText(check.Detail)
			}
			line := mark + Fill.Render(" ") + PanelText.Render(text)
			if check.Source != "" {
				line += Hint.Render(" · " + sanitizeText(check.Source))
			}
			lines = append(lines, line)
			if !check.OK && check.Hint != "" {
				lines = append(lines, Fill.Render("  ")+Hint.Render(sanitizeText(check.Hint)))
			}
		}
	}

	lines = append(lines, "")
	lines = append(lines, AccentText.Render("Modules"))
	if len(m.projectModel.Modules) == 0 {
		lines = append(lines, Hint.Render("No modules discovered yet"))
		lines = append(lines, Hint.Render("Run Sync to discover modules"))
		return lines
	}
	return append(lines, moduleTableLines(m, max(width-4, 1))...)
}

type moduleRow struct {
	path     string
	kind     string
	variants []string
	status   string
}

func moduleTableLines(m Model, width int) []string {
	rows := make([]moduleRow, 0, len(m.projectModel.Modules))
	for _, module := range m.projectModel.Modules {
		row := moduleRow{path: sanitizeText(module.Path), kind: kindLabel(module.Kind)}
		for _, target := range module.Targets() {
			row.variants = append(row.variants, targetLabel(target))
		}
		if module.Path == m.selection.Module {
			row.status = m.moduleSyncStatus(module)
		}
		rows = append(rows, row)
	}

	pathW := lipgloss.Width("MODULE")
	kindW := lipgloss.Width("KIND")
	varW := lipgloss.Width("VARIANTS")
	statusW := lipgloss.Width("SYNC")
	for _, row := range rows {
		pathW = max(pathW, lipgloss.Width(row.path))
		kindW = max(kindW, lipgloss.Width(row.kind))
		varW = max(varW, lipgloss.Width(strings.Join(row.variants, ", ")))
		statusW = max(statusW, lipgloss.Width(row.status))
	}
	tableW := pathW + kindW + varW + statusW + 3
	if tableW <= width {
		lines := []string{Hint.Render(fmt.Sprintf("%-*s %-*s %-*s %s", pathW, "MODULE", kindW, "KIND", varW, "VARIANTS", "SYNC"))}
		for _, row := range rows {
			variants := "—"
			if len(row.variants) > 0 {
				variants = strings.Join(row.variants, ", ")
			}
			lines = append(lines, fmt.Sprintf("%-*s %-*s %-*s %s", pathW, row.path, kindW, row.kind, varW, variants, row.status))
		}
		return lines
	}

	return compactModuleLines(rows, width)
}

func compactModuleLines(rows []moduleRow, width int) []string {
	var lines []string
	for _, row := range rows {
		meta := row.kind
		if row.status != "" {
			meta += " · " + row.status
		}
		if lipgloss.Width(row.path)+3+lipgloss.Width(meta) <= width {
			lines = append(lines, PanelText.Render(row.path)+Hint.Render(" · ")+Hint.Render(meta))
		} else {
			lines = append(lines, PanelText.Render(row.path))
			lines = append(lines, Hint.Render("  "+meta))
		}
		if len(row.variants) > 0 {
			label := "Variants: "
			available := max(width-2-lipgloss.Width(label), 1)
			wrapped := wrapItems(row.variants, ", ", available)
			for i, part := range wrapped {
				prefix := "  " + label
				if i > 0 {
					prefix = "  " + strings.Repeat(" ", lipgloss.Width(label))
				}
				lines = append(lines, Hint.Render(prefix+part))
			}
		}
	}
	return lines
}

func wrapItems(items []string, separator string, width int) []string {
	var lines []string
	current := ""
	for _, item := range items {
		candidate := item
		if current != "" {
			candidate = current + separator + item
		}
		if current != "" && lipgloss.Width(candidate) > width {
			lines = append(lines, current)
			current = item
			continue
		}
		current = candidate
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func (m Model) moduleSyncStatus(module project.Module) string {
	if module.Path != m.selection.Module || m.selection.Module == "" {
		return ""
	}
	state := m.targetStates[keyForSelection(m.selection)]
	if state == nil {
		return "Sync needed"
	}
	switch state.status {
	case actionRunning:
		return "Running…"
	case actionSuccess:
		return "Synced"
	case actionFailure:
		return "Failed"
	case actionCanceled:
		return "Canceled"
	default:
		return "Sync needed"
	}
}

func renderSetupPanel(m Model, width, height int) string {
	lines := setupLines(m, width)
	innerH := panelInnerH(height)
	win := windowLines(lines, m.setupScroll, innerH)
	return renderPanel(panelView{
		title:   "Setup",
		lines:   win.lines,
		focused: true,
		above:   win.above,
		below:   win.below,
	}, width, height)
}
