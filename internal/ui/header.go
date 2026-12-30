package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/version"
)

func styledAndroidHead() [3]string {
	return [3]string{
		Brand.Render(androidHead[0]),
		Brand.Render("▐") + OrangeText.Render("● ●") + Brand.Render("▌"),
		Brand.Render(androidHead[2]),
	}
}

func renderBrandTitle() string {
	var b strings.Builder
	for _, r := range AppName {
		if r == 'A' {
			b.WriteString(WordmarkAccent.Render(string(r)))
			continue
		}
		b.WriteString(Title.Render(string(r)))
	}
	return b.String()
}

func (m Model) brandPath(maxWidth int) string {
	if m.projectDir == "" {
		return ""
	}
	maxWidth = max(maxWidth, 1)
	short := project.ShortPath(sanitizeText(m.projectDir), sanitizeText(m.homeDir), maxWidth)
	prefix, base := splitPath(short)
	if prefix == "" {
		return AccentText.Render(sanitizeText(base))
	}
	return PathMuted.Render(sanitizeText(prefix)) + AccentText.Render(sanitizeText(base))
}

func (m Model) selectedTargetDisplay() (string, bool) {
	if !m.projectModel.TargetValid(m.selection) {
		return "", false
	}
	return sanitizeText(m.selection.Module) + " · " + targetLabel(m.selection), true
}

func (m Model) headerRows(cw, h int) []screenRow {
	if h >= 20 {
		rows := []screenRow{{kind: rowContent}}
		rows = append(rows, m.brandLockupRows(cw)...)
		rows = append(rows, m.headerMetaRow(cw))
		return rows
	}
	if h >= 13 && cw >= 24 {
		rows := m.brandLockupRows(cw)
		rows = append(rows, m.headerMetaRow(cw))
		return rows
	}
	return []screenRow{m.compactBrandLine(cw)}
}

func (m Model) brandLockupRows(cw int) []screenRow {
	mark := styledAndroidHead()
	maxText := max(cw-7, 6)
	title := ansi.Truncate(renderBrandTitle(), maxText, "…")
	ver := ansi.Truncate(AccentText.Render(version.Label()), maxText, "…")
	path := ansi.Truncate(m.brandPath(maxText), maxText, "…")
	textLines := []string{title, ver, path}
	textW := 0
	for _, line := range textLines {
		if w := ansi.StringWidth(line); w > textW {
			textW = w
		}
	}
	rows := make([]screenRow, 3)
	for i := 0; i < 3; i++ {
		pad := textW - ansi.StringWidth(textLines[i])
		line := mark[i] + Fill.Render("  ") + textLines[i] + Fill.Render(strings.Repeat(" ", max(pad, 0)))
		rows[i] = screenRow{kind: rowContent, text: centerContent(line, cw)}
	}
	return rows
}

func (m Model) targetChip(display string) string {
	if m.drawer == drawerTarget {
		return TargetBadgeOpen.Render(" " + display + " ▴ ")
	}
	text := " " + display + " ▾ "
	switch m.visualFor(targetChipControlID()) {
	case controlHovered:
		return TargetBadgeHover.Render(text)
	case controlPressed:
		return TargetBadgePressed.Render(text)
	}
	return TargetBadge.Render(text)
}

func (m Model) targetButton(display string) string {
	return m.targetChip(display) + " " + TargetKey.Render("[T]")
}

func (m Model) headerMetaRow(cw int) screenRow {
	row := screenRow{kind: rowContent}
	parts := []string{}
	lineW := 0
	targetStart := -1
	targetWidth := 0
	appendPart := func(part string, target bool) {
		if part == "" {
			return
		}
		if len(parts) > 0 {
			lineW += 3
		}
		if target {
			targetStart = lineW
			targetWidth = ansi.StringWidth(part)
		}
		parts = append(parts, part)
		lineW += ansi.StringWidth(part)
	}
	if m.updateLatest != "" {
		appendPart(UpdateBadge.Render("↑ v"+sanitizeText(m.updateLatest)), false)
	}
	if m.page == pageDashboard {
		if display, ok := m.selectedTargetDisplay(); ok {
			appendPart(m.targetButton(display), true)
		}
	}
	if len(parts) == 0 {
		return row
	}
	line := strings.Join(parts, "   ")
	if lineW > cw {
		if targetStart >= 0 {
			end := min(targetStart+targetWidth, max(cw-1, 0))
			if end > targetStart {
				row.controls = []controlSpan{{
					id:    targetChipControlID(),
					x:     targetStart,
					width: end - targetStart,
				}}
			}
		}
		row.text = fitLine(ansi.Truncate(line, cw, "…"), cw)
		return row
	}
	left := (cw - lineW) / 2
	right := cw - lineW - left
	row.text = Fill.Render(strings.Repeat(" ", left)) + line + Fill.Render(strings.Repeat(" ", right))
	if targetStart >= 0 {
		row.controls = []controlSpan{{
			id:    targetChipControlID(),
			x:     left + targetStart,
			width: targetWidth,
		}}
	}
	return row
}

func (m Model) compactBrandLine(cw int) screenRow {
	brand := Brand.Render("▰ LLP")
	ver := AccentText.Render(version.Label())
	path := m.brandPath(max(cw-20, 6))
	update := ""
	if m.updateLatest != "" {
		update = UpdateBadge.Render("↑ v" + sanitizeText(m.updateLatest))
	}
	target := ""
	if m.page == pageDashboard {
		if display, ok := m.selectedTargetDisplay(); ok {
			target = m.targetButton(display)
		}
	}
	candidates := [][]string{
		{brand, path, ver, update, target},
		{brand, ver, update, target},
		{brand, update, target},
		{ver, update, target},
		{ver, update},
		{update},
		{ver},
	}
	for _, candidate := range candidates {
		parts := make([]string, 0, len(candidate))
		for _, part := range candidate {
			if part != "" {
				parts = append(parts, part)
			}
		}
		line := strings.Join(parts, "  ")
		lineW := ansi.StringWidth(line)
		if lineW > cw {
			continue
		}
		targetStart := -1
		offset := 0
		for _, part := range parts {
			if offset > 0 {
				offset += 2
			}
			if target != "" && part == target {
				targetStart = offset
			}
			offset += ansi.StringWidth(part)
		}
		left := (cw - lineW) / 2
		right := cw - lineW - left
		row := screenRow{
			kind: rowContent,
			text: Fill.Render(strings.Repeat(" ", left)) + line + Fill.Render(strings.Repeat(" ", right)),
		}
		if targetStart >= 0 {
			row.controls = []controlSpan{{
				id:    targetChipControlID(),
				x:     left + targetStart,
				width: ansi.StringWidth(target),
			}}
		}
		return row
	}
	return screenRow{kind: rowContent, text: centerContent(ansi.Truncate(ver, cw, "…"), cw)}
}
