package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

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
	_, h := m.screenSize()
	innerH := panelInnerH(m.bodyHeightFor(h))
	if innerH <= 0 {
		return
	}
	total := len(setupLines(*m))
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

func setupLines(m Model) []string {
	var lines []string
	lines = append(lines, AccentText.Render("Environment"))
	if !m.envChecked {
		lines = append(lines, Hint.Render("Not checked yet"))
	} else {
		r := m.report
		if !r.IsProject {
			lines = append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render("Not an Android project"))
		}
		for _, check := range r.Checks {
			mark := CheckOK.Render("✓")
			if !check.OK {
				mark = CheckFail.Render("✗")
			}
			text := check.Label
			if check.Detail != "" {
				text += " " + check.Detail
			}
			line := mark + Fill.Render(" ") + PanelText.Render(text)
			if check.Source != "" {
				line += Hint.Render(" · " + check.Source)
			}
			lines = append(lines, line)
			if !check.OK && check.Hint != "" {
				lines = append(lines, Fill.Render("  ")+Hint.Render(check.Hint))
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
	lines = append(lines, Hint.Render(fmt.Sprintf("%-18s %-23s %-24s %s", "MODULE", "KIND", "VARIANTS", "SYNC")))
	for _, module := range m.projectModel.Modules {
		variants := "—"
		if len(module.Variants) > 0 {
			names := make([]string, len(module.Variants))
			for i, variant := range module.Variants {
				names[i] = variant.Title()
			}
			variants = strings.Join(names, ", ")
		}
		status := ""
		if module.Path == m.selection.Module {
			status = m.moduleSyncStatus(module)
		}
		lines = append(lines, fmt.Sprintf("%-18s %-23s %-24s %s", module.Path, kindLabel(module.Kind), variants, status))
	}
	return lines
}

func (m Model) moduleSyncStatus(module project.Module) string {
	if module.Kind == project.KindDesktopApp {
		return "Not supported"
	}
	if module.Kind != project.KindAndroidApp {
		return ""
	}
	state := m.targetStates[targetKey{Module: module.Path, Variant: m.selection.Variant}]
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
	lines := setupLines(m)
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
