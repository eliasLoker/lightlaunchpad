package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/project"
)

func (m Model) envLabel() string {
	label := "Environment"
	if m.projectModel.TargetValid(m.selection) {
		if m.selection.Platform == project.PlatformDesktop {
			label += " · Desktop"
		} else {
			label += " · Android"
		}
	}
	return label
}

func (m Model) environmentRows(cw int) []styledText {
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	var out []styledText
	add := func(text string, kind textKind) {
		out = append(out, wrapStyledLine(sanitizeText(text), width, indent, kind)...)
	}
	if !m.envChecked {
		add("Not checked yet", textMuted)
		return out
	}
	r := m.report
	if !r.IsProject {
		add("✗ Not an Android project", textError)
	}
	checks := r.GradleChecks()
	if platform, ok := m.selectedPlatform(); ok {
		checks = r.ChecksFor(platform)
	}
	for _, check := range checks {
		mark := "✓"
		kind := textOK
		if !check.OK {
			mark = "✗"
			kind = textError
		}
		text := check.Label
		if check.Detail != "" {
			text += " " + check.Detail
		}
		if check.Source != "" {
			text += " · " + check.Source
		}
		add(mark+" "+text, kind)
		if !check.OK && check.Hint != "" {
			add("Fix: "+check.Hint, textMuted)
		}
	}
	return out
}

func (m *Model) handleEnvironmentDrawerKey(key string) tea.Cmd {
	switch key {
	case "R":
		return detectEnvCmd(m.projectDir, m.homeDir)
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollEnvironmentKey(key)
	}
	return nil
}

func (m *Model) scrollEnvironmentKey(key string) {
	innerH := m.environmentViewportHeight()
	if innerH <= 0 {
		return
	}
	total := len(m.environmentRows(m.contentWidth()))
	maxOffset := max(total-innerH, 0)
	page := max(innerH-1, 1)
	switch key {
	case "up":
		m.envScroll = clamp(m.envScroll-1, 0, maxOffset)
	case "down":
		m.envScroll = clamp(m.envScroll+1, 0, maxOffset)
	case "pgup":
		m.envScroll = clamp(m.envScroll-page, 0, maxOffset)
	case "pgdown":
		m.envScroll = clamp(m.envScroll+page, 0, maxOffset)
	case "home":
		m.envScroll = 0
	case "end":
		m.envScroll = maxOffset
	}
}
