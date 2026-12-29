package ui

import "strings"

type panelView struct {
	title   string
	lines   []string
	focused bool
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

	titleText := []rune(p.title)
	if maxTitle := width - 5; len(titleText) > maxTitle {
		titleText = titleText[:max(0, maxTitle)]
	}
	dashes := max(width-5-len(titleText), 0)

	rows := make([]string, 0, height)
	rows = append(rows,
		border.Render("╭─")+
			Fill.Render(" ")+
			title.Render(string(titleText))+
			Fill.Render(" ")+
			border.Render(strings.Repeat("─", dashes)+"╮"),
	)

	for r := 0; r < innerH; r++ {
		content := ""
		if r < len(p.lines) {
			content = p.lines[r]
		}
		padded := Fill.Width(innerW).MaxWidth(innerW).Render(content)
		rows = append(rows,
			border.Render("│")+
				Fill.Render(" ")+
				padded+
				Fill.Render(" ")+
				border.Render("│"),
		)
	}

	rows = append(rows, border.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return strings.Join(rows, "\n")
}
