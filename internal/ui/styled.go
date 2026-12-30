package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type textKind int

const (
	textNormal textKind = iota
	textMuted
	textOK
	textError
	textWarning
	textAccent
	textSelected
	textHover
	textPressed
)

type styledText struct {
	text string
	kind textKind
}

func styleForKind(k textKind) lipgloss.Style {
	switch k {
	case textMuted:
		return MutedText
	case textOK:
		return SuccessText
	case textError:
		return ErrorText
	case textWarning:
		return WarningText
	case textAccent:
		return AccentText
	case textSelected:
		return SelectedItem
	case textHover:
		return HoverItem
	case textPressed:
		return PressedItem
	}
	return PanelText
}

func styleText(t styledText) string {
	return styleForKind(t.kind).Render(t.text)
}

func wrapStyledLine(text string, width int, indent string, kind textKind) []styledText {
	if width <= 0 {
		width = 1
	}
	wrapped := ansi.Wrap(text, width, "")
	parts := strings.Split(wrapped, "\n")
	out := make([]styledText, 0, len(parts))
	for _, part := range parts {
		out = append(out, styledText{text: indent + part, kind: kind})
	}
	return out
}
