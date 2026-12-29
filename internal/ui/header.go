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
		if meta, ok := m.headerMetaRow(cw); ok {
			rows = append(rows, screenRow{kind: rowContent, text: meta})
		}
		return rows
	}
	if h >= 13 && cw >= 24 {
		rows := m.brandLockupRows(cw)
		if meta, ok := m.headerMetaRow(cw); ok {
			rows = append(rows, screenRow{kind: rowContent, text: meta})
		}
		return rows
	}
	return []screenRow{{kind: rowContent, text: m.compactBrandLine(cw)}}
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

func (m Model) headerMetaRow(cw int) (string, bool) {
	var parts []string
	if m.updateLatest != "" {
		parts = append(parts, UpdateBadge.Render("↑ v"+sanitizeText(m.updateLatest)))
	}
	if display, ok := m.selectedTargetDisplay(); ok {
		parts = append(parts, TargetBadge.Render(" "+display+" ▾ "))
	}
	if len(parts) == 0 {
		return "", false
	}
	line := strings.Join(parts, "   ")
	if ansi.StringWidth(line) > cw {
		line = ansi.Truncate(line, cw, "…")
	}
	return centerContent(line, cw), true
}

func (m Model) compactBrandLine(cw int) string {
	brand := Brand.Render("▰ LLP")
	ver := AccentText.Render(version.Label())
	path := m.brandPath(max(cw-20, 6))
	update := ""
	if m.updateLatest != "" {
		update = UpdateBadge.Render("↑ v" + sanitizeText(m.updateLatest))
	}
	target := ""
	if display, ok := m.selectedTargetDisplay(); ok {
		target = TargetBadge.Render(" " + display + " ▾ ")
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
		if ansi.StringWidth(line) <= cw {
			return centerContent(line, cw)
		}
	}
	return centerContent(ansi.Truncate(ver, cw, "…"), cw)
}
