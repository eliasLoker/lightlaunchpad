package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func confirmControlID(accept bool) controlID {
	if accept {
		return controlID{kind: controlConfirmConfirm}
	}
	return controlID{kind: controlConfirmCancel}
}

func (m Model) renderConfirmButton(label string, accept bool) string {
	id := confirmControlID(accept)
	style := ConfirmCancel
	if accept {
		style = ConfirmAction
	}
	switch m.visualFor(id) {
	case controlHovered:
		style = ConfirmActionHover
		if !accept {
			style = ConfirmCancelHover
		}
	case controlPressed:
		style = ConfirmActionPressed
		if !accept {
			style = ConfirmCancelPressed
		}
	}
	return style.Render(" " + label + " ")
}

func confirmPad(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	gap := max(width-ansi.StringWidth(text), 0)
	return text + ConfirmBase.Render(strings.Repeat(" ", gap))
}

func (m Model) confirmButtonLabels() (string, string) {
	if m.confirm == nil {
		return confirmCancelLabel, confirmRefreshLabel
	}
	return confirmCancelLabel, m.confirm.confirmLabel
}

func (m Model) confirmChromeRows(cw int) int {
	return 3 + len(m.confirmButtonRows(cw))
}

func (m Model) planConfirmOverlay(cw, bodyH int) ([]screenRow, int, int) {
	if m.confirm == nil || bodyH <= 0 || m.confirmCardWidth(cw) <= 0 {
		return nil, 0, 0
	}
	cardW := m.confirmCardWidth(cw)
	innerW := max(cardW-2, 1)
	messageW := max(innerW-3, 1)
	chrome := m.confirmChromeRows(cw)
	message := m.confirmMessageLines(cw)
	cardH := min(bodyH, chrome+len(message))
	if cardH < 1 {
		return nil, 0, 0
	}

	viewport := max(cardH-chrome, 0)
	start := clamp(m.confirm.scroll, 0, max(len(message)-viewport, 0))
	visible := message
	if viewport <= 0 {
		visible = nil
	} else if start < len(message) {
		visible = message[start:min(start+viewport, len(message))]
	} else {
		visible = nil
	}
	above := start > 0
	below := start+viewport < len(message)

	rows := make([]screenRow, 0, cardH)
	border := ConfirmBorder
	add := func(inner string, controls []controlSpan) {
		text := border.Render("│") + confirmPad(inner, innerW) + border.Render("│")
		rows = append(rows, screenRow{kind: rowContent, text: text, controls: controls})
	}
	rows = append(rows, screenRow{
		kind: rowContent,
		text: border.Render("╭" + strings.Repeat("─", innerW) + "╮"),
	})
	if cardH >= chrome {
		add(" "+ConfirmTitle.Render(m.confirm.title), nil)
	}
	for i := range visible {
		marker := ""
		if i == len(visible)-1 && below {
			marker = "▼"
		} else if i == 0 && above {
			marker = "▲"
		}
		if len(visible) == 1 && above && below {
			marker = "▲▼"
		}
		markerText := "  "
		if marker != "" {
			markerText = " " + marker
			if ansi.StringWidth(markerText) > 2 {
				markerText = marker
			}
		}
		content := ConfirmText.Render(visible[i])
		add(" "+confirmPad(content, messageW)+ConfirmMarker.Render(markerText), nil)
	}

	cancelLabel, acceptLabel := m.confirmButtonLabels()
	cancel := m.renderConfirmButton(cancelLabel, false)
	accept := m.renderConfirmButton(acceptLabel, true)
	cancelW := ansi.StringWidth(cancel)
	acceptW := ansi.StringWidth(accept)
	if cancelW+3+acceptW <= innerW {
		inner := " " + cancel + ConfirmBase.Render("   ") + accept
		add(inner, []controlSpan{
			{id: controlID{kind: controlConfirmCancel}, x: 2, width: cancelW},
			{id: controlID{kind: controlConfirmConfirm}, x: 2 + cancelW + 3, width: acceptW},
		})
	} else {
		add(" "+cancel, []controlSpan{{id: controlID{kind: controlConfirmCancel}, x: 2, width: cancelW}})
		add(" "+accept, []controlSpan{{id: controlID{kind: controlConfirmConfirm}, x: 2, width: acceptW}})
	}
	rows = append(rows, screenRow{
		kind: rowContent,
		text: border.Render("╰" + strings.Repeat("─", innerW) + "╯"),
	})
	if len(rows) > cardH {
		rows = rows[:cardH]
	}
	return rows, viewport, cardH
}

func applyConfirmOverlay(lines []string, p framePlan) {
	footerLine := -1
	if p.footerH > 0 {
		footerLine = len(lines) - 2
	}
	for i := range lines {
		if i == footerLine {
			continue
		}
		lines[i] = dimLine(lines[i])
	}
	card := p.confirmCard
	for i, row := range p.confirmRows {
		y := card.y + i
		if y < 0 || y >= len(lines) {
			continue
		}
		lines[y] = overlayLine(lines[y], row.text, card.x, card.width)
	}
}

func dimLine(line string) string {
	line = strings.ReplaceAll(line, "\x1b[0m", "\x1b[0m\x1b[2m")
	line = strings.ReplaceAll(line, "\x1b[m", "\x1b[0;2m")
	return "\x1b[2m" + line + "\x1b[0m"
}

func overlayLine(base, card string, x, width int) string {
	total := ansi.StringWidth(base)
	if total <= 0 || width <= 0 {
		return base
	}
	left := clamp(x, 0, total)
	right := clamp(x+width, left, total)
	prefix := ansi.Cut(base, 0, left)
	before := ansi.Cut(base, 0, right)
	suffix := ansi.Cut(base, right, total)
	style := activeSGR(before)
	if style == "" {
		style = "\x1b[2m"
	}
	card = ansi.Truncate(card, right-left, "")
	return "\x1b[0m" + prefix + "\x1b[0m" + card + "\x1b[0m" + style + suffix + "\x1b[0m"
}

func activeSGR(line string) string {
	last := max(strings.LastIndex(line, "\x1b[0m"), strings.LastIndex(line, "\x1b[m"))
	offset := len("\x1b[0m")
	if reset := strings.LastIndex(line, "\x1b[m"); reset > last {
		last = reset
		offset = len("\x1b[m")
	}
	if last < 0 {
		return ""
	}
	rest := line[last+offset:]
	var b strings.Builder
	for i := 0; i < len(rest); i++ {
		if rest[i] != '\x1b' || i+1 >= len(rest) || rest[i+1] != '[' {
			continue
		}
		end := strings.IndexByte(rest[i:], 'm')
		if end < 0 {
			break
		}
		b.WriteString(rest[i : i+end+1])
		i += end
	}
	return b.String()
}
