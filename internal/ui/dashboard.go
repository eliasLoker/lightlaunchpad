package ui

import (
	"strings"

	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/version"
)

const (
	headerHeight = 3
	narrowWidth  = 76
)

type hint struct {
	key   string
	label string
}

func renderDashboard(m Model, w, h int) string {
	header := renderHeader(m, w)
	footer := renderFooter(m, w)
	bodyHeight := max(h-headerHeight-1, 1)
	body := renderBody(m, w, bodyHeight)
	return header + "\n" + body + "\n" + footer
}

func renderHeader(m Model, w int) string {
	markRows := strings.Split(AndroidHead(), "\n")
	info := [headerHeight]string{
		Title.Render(AppName),
		Hint.Render("v" + version.String()),
	}
	if m.projectDir != "" {
		avail := max(w-1-lipgloss.Width(markRows[0])-2, 1)
		prefix, base := splitPath(project.ShortPath(m.projectDir, m.homeDir, avail))
		info[2] = Hint.Render(prefix) + AccentText.Render(base)
	}

	rows := make([]string, headerHeight)
	for r := range rows {
		row := Fill.Render(" ") + Mark.Render(markRows[r]) + Fill.Render("  ") + info[r]
		rows[r] = Fill.Width(w).MaxWidth(w).Render(row)
	}
	return strings.Join(rows, "\n")
}

func renderFooter(m Model, w int) string {
	line := renderHintLine(m.footerHints(w))
	return Fill.Width(w).Align(lipgloss.Center).Render(line)
}

func renderHintLine(hints []hint) string {
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = KeyHint.Render(h.key) + Fill.Render(" ") + Hint.Render(h.label)
	}
	return strings.Join(parts, Fill.Render("  "))
}

func (m Model) footerHints(width int) []hint {
	if m.outputFullscreen {
		return []hint{{"l", "back"}, {"esc", "back"}, {"q", "quit"}}
	}

	base := []hint{{"s", "sync"}, {"b", "build"}, {"r", "run"}}
	extras := []hint{{"tab", "focus"}, {"↑↓", "select"}, {"R", "refresh"}, {"l", "output"}}
	quit := hint{"q", "quit"}

	for {
		candidate := append(append(append([]hint{}, base...), extras...), quit)
		if hintsWidth(candidate) <= width || len(extras) == 0 {
			if hintsWidth(candidate) <= width {
				return candidate
			}
			return candidate[:len(candidate)-1]
		}
		extras = extras[:len(extras)-1]
	}
}

func hintsWidth(hints []hint) int {
	total := 0
	for i, h := range hints {
		if i > 0 {
			total += 2
		}
		total += lipgloss.Width(h.key) + 1 + lipgloss.Width(h.label)
	}
	return total
}

func renderBody(m Model, w, h int) string {
	if h <= 0 {
		return ""
	}
	if m.outputFullscreen {
		return renderOutputPanel(m, w, h, true)
	}
	if h < 9 {
		return renderOutputPanel(m, w, h, false)
	}

	if w >= narrowWidth {
		return renderWideBody(m, w, h)
	}
	return renderStackedBody(m, w, h)
}

func renderWideBody(m Model, w, h int) string {
	outH := min(clamp(h/4, 5, 10), h-3)
	actionH := h - outH

	base := w / 3
	widths := [3]int{base, base, base}
	for i := 0; i < w%3; i++ {
		widths[i]++
	}

	actions := lipgloss.JoinHorizontal(
		lipgloss.Top,
		renderSyncPanel(m, widths[0], actionH, m.focus == panelSync),
		renderBuildPanel(m, widths[1], actionH, m.focus == panelBuild),
		renderRunPanel(m, widths[2], actionH, m.focus == panelRun),
	)
	return actions + "\n" + renderOutputPanel(m, w, outH, false)
}

func renderStackedBody(m Model, w, h int) string {
	if h < 12 {
		return renderOutputPanel(m, w, h, false)
	}

	outH := min(clamp(h/4, 3, 8), h-9)
	actionTotal := h - outH
	base := actionTotal / 3
	heights := [3]int{base, base, base}
	for i := 0; i < actionTotal%3; i++ {
		heights[i]++
	}

	return strings.Join([]string{
		renderSyncPanel(m, w, heights[0], m.focus == panelSync),
		renderBuildPanel(m, w, heights[1], m.focus == panelBuild),
		renderRunPanel(m, w, heights[2], m.focus == panelRun),
		renderOutputPanel(m, w, outH, false),
	}, "\n")
}

func renderRunPanel(m Model, width, height int, focused bool) string {
	lines := []string{Hint.Render("No devices yet")}
	if len(m.runItems) > 0 {
		lines = renderList(m.runItems, m.runSel, focused)
	}
	return renderPanel(panelView{title: "Run", lines: lines, focused: focused}, width, height)
}

func renderBuildPanel(m Model, width, height int, focused bool) string {
	lines := renderList(m.variants, m.buildSel, focused)
	return renderPanel(panelView{title: "Build", lines: lines, focused: focused}, width, height)
}

func renderSyncPanel(m Model, width, height int, focused bool) string {
	lines := []string{Hint.Render("Not checked yet")}
	if len(m.syncItems) > 0 {
		lines = renderChecks(m.syncItems)
	}
	return renderPanel(panelView{title: "Sync", lines: lines, focused: focused}, width, height)
}

func renderOutputPanel(m Model, width, height int, focused bool) string {
	lines := []string{Hint.Render("No output yet")}
	if len(m.output) > 0 {
		lines = m.output
	}
	return renderPanel(panelView{title: "Output", lines: lines, focused: focused}, width, height)
}

func renderChecks(items []checkItem) []string {
	lines := make([]string, len(items))
	for i, item := range items {
		mark := CheckFail.Render("✗")
		if item.ok {
			mark = CheckOK.Render("✓")
		}
		lines[i] = mark + Fill.Render(" ") + PanelText.Render(item.text)
	}
	return lines
}

func renderList(items []string, selected int, focused bool) []string {
	marker := Hint
	if focused {
		marker = AccentText
	}

	lines := make([]string, len(items))
	for i, item := range items {
		if i == selected {
			lines[i] = marker.Render("▸") + Fill.Render(" ") + SelectedItem.Render(item)
		} else {
			lines[i] = Fill.Render("  ") + PanelText.Render(item)
		}
	}
	return lines
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
