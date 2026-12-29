package ui

import (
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
