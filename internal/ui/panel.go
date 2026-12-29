package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type panelView struct {
	title   string
	lines   []string
	focused bool
	above   bool
	below   bool
}

func fitLine(content string, width int) string {
	if width <= 0 {
		return ""
	}
	if i := strings.IndexByte(content, '\n'); i >= 0 {
		content = content[:i]
	}
	trimmed := Fill.MaxWidth(width).Render(content)
	return Fill.Width(width).Render(trimmed)
}

func renderPanel(p panelView, width, height int) string {
	if width < 6 || height < 3 {
		return Fill.Width(max(width, 0)).Height(max(height, 0)).Render("")
	}

	border := PanelBorder
	title := PanelTitle
	if p.focused {
		border = PanelBorderFocused
		title = PanelTitleFocused
	}

	innerW := width - 4
	innerH := height - 2

	titleText := ansi.Truncate(sanitizeText(p.title), max(width-5, 0), "")
	dashes := max(width-5-lipgloss.Width(titleText), 0)

	topRight := strings.Repeat("─", dashes) + "╮"
	if p.above && dashes > 0 {
		topRight = strings.Repeat("─", dashes-1) + "▲╮"
	}

	rows := make([]string, 0, height)
	rows = append(rows,
		border.Render("╭─")+
			Fill.Render(" ")+
			title.Render(titleText)+
			Fill.Render(" ")+
			border.Render(topRight),
	)

	for r := 0; r < innerH; r++ {
		content := ""
		if r < len(p.lines) {
			content = p.lines[r]
		}
		padded := fitLine(content, innerW)
		rows = append(rows,
			border.Render("│")+
				Fill.Render(" ")+
				padded+
				Fill.Render(" ")+
				border.Render("│"),
		)
	}

	bottom := strings.Repeat("─", width-2) + "╯"
	if p.below {
		bottom = strings.Repeat("─", width-3) + "▼╯"
	}
	rows = append(rows, border.Render("╰"+bottom))
	return strings.Join(rows, "\n")
}
