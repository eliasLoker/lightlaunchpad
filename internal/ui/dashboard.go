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

type layoutMode int

const (
	layoutOutputOnly layoutMode = iota
	layoutWide
	layoutStacked
	layoutFullscreen
)

type bodyLayout struct {
	mode    layoutMode
	widths  [panelCount]int
	heights [panelCount]int
	outputW int
	outputH int
}

func computeLayout(w, h int, fullscreen bool, focus panel) bodyLayout {
	l := bodyLayout{outputW: w, outputH: h}
	if fullscreen {
		l.mode = layoutFullscreen
		return l
	}
	if h < 6 || w <= 0 {
		l.mode = layoutOutputOnly
		return l
	}
	if w >= narrowWidth {
		l.mode = layoutWide
		outH := min(clamp(h/2, 3, 20), h-3)
		actionH := h - outH
		base := w / 3
		for i := 0; i < int(panelCount); i++ {
			l.widths[i] = base
			if i < w%3 {
				l.widths[i]++
			}
			l.heights[i] = actionH
		}
		l.outputH = outH
		return l
	}

	l.mode = layoutStacked
	if h < 12 {
		l.outputH = 3
		l.widths[focus] = w
		l.heights[focus] = h - l.outputH
		return l
	}
	outH := min(clamp(h/3, 3, 10), h-9)
	actionTotal := h - outH
	base := actionTotal / 3
	for i := 0; i < int(panelCount); i++ {
		l.widths[i] = w
		l.heights[i] = base
		if i < actionTotal%3 {
			l.heights[i]++
		}
	}
	l.outputH = outH
	return l
}

func panelInnerH(height int) int {
	if height < 3 {
		return 0
	}
	return height - 2
}

func renderDashboard(m Model, w, h int) string {
	if h <= 0 {
		return ""
	}
	parts := []string{renderHeader(m, w), m.renderContext(w, h)}
	bodyHeight := m.bodyHeightFor(h)
	if bodyHeight > 0 {
		parts = append(parts, renderBody(m, w, bodyHeight))
	}
	parts = append(parts, renderFooter(m, w))
	return finishFrame(strings.Join(parts, "\n"), w, h)
}

func renderHeader(m Model, w int) string {
	markRows := strings.Split(AndroidHead(), "\n")
	info := [headerHeight]string{
		Title.Render(AppName),
		Hint.Render(version.Label()),
	}
	if m.updateLatest != "" {
		info[0] += Fill.Render("  ") + AccentText.Render("↑ v"+m.updateLatest)
	}
	if m.projectDir != "" {
		avail := max(w-1-lipgloss.Width(markRows[0])-2, 1)
		prefix, base := splitPath(project.ShortPath(sanitizeText(m.projectDir), sanitizeText(m.homeDir), avail))
		info[2] = Hint.Render(prefix) + AccentText.Render(base)
	}

	rows := make([]string, headerHeight)
	for r := range rows {
		row := Fill.Render(" ") + Mark.Render(markRows[r]) + Fill.Render("  ") + info[r]
		rows[r] = fitLine(row, w)
	}
	return strings.Join(rows, "\n")
}

func renderFooter(m Model, w int) string {
	line := renderHintLine(m.footerHints(w))
	if lipgloss.Width(line) > w {
		line = Fill.MaxWidth(w).Render(line)
	}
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
	if m.running {
		if m.outputFullscreen {
			hints := []hint{{"esc", "cancel"}, {"l", "back"}}
			withScroll := append(append([]hint{}, hints...), hint{"pgup/pgdn", "scroll"})
			if hintsWidth(withScroll) <= width {
				return withScroll
			}
			return hints
		}
		return fitHints(width, []hint{{"esc", "cancel"}}, []hint{{"l", "output"}})
	}

	if m.outputFullscreen {
		hints := []hint{{"l", "back"}, {"esc", "back"}, {"q", "quit"}}
		withScroll := []hint{{"l", "back"}, {"esc", "back"}, {"pgup/pgdn", "scroll"}, {"q", "quit"}}
		if hintsWidth(withScroll) <= width {
			return withScroll
		}
		return hints
	}

	if m.setupOpen {
		hints := []hint{{"e", "back"}, {"esc", "back"}, {"q", "quit"}}
		withExtras := []hint{{"e", "back"}, {"esc", "back"}, {"R", "refresh"}, {"pgup/pgdn", "scroll"}, {"q", "quit"}}
		if hintsWidth(withExtras) <= width {
			return withExtras
		}
		return hints
	}

	base := []hint{{"s", "sync"}, {"d", "refresh deps"}, {"b", "build"}, {"r", "run"}}
	if m.desktopRunning() {
		base = append(base, hint{"esc", "stop app"})
	}
	extras := []hint{{"tab", "focus"}, {"↑↓", "select"}, {"l", "output"}, {"e", "setup"}}
	if m.focus == areaOutput {
		extras = []hint{{"tab", "focus"}, {"pgup/pgdn", "scroll"}, {"l", "output"}, {"e", "setup"}}
	}
	if m.updateLatest != "" {
		rest := make([]hint, 0, len(extras))
		for _, h := range extras {
			if h.key == "l" {
				continue
			}
			rest = append(rest, h)
		}
		extras = append([]hint{{"u", "copy update"}, {"l", "output"}}, rest...)
	}
	if m.focus == areaRun {
		extras = append(extras, hint{"R", "devices"})
	}
	quit := hint{"q", "quit"}

	for {
		candidate := append(append(append([]hint{}, base...), extras...), quit)
		if hintsWidth(candidate) <= width {
			return candidate
		}
		if len(extras) > 0 {
			extras = extras[:len(extras)-1]
			continue
		}
		compact := make([]hint, 0, len(base))
		for _, h := range base {
			if h.key == "d" {
				continue
			}
			compact = append(compact, h)
		}
		candidate = append(compact, quit)
		if hintsWidth(candidate) <= width {
			return candidate
		}
		return candidate[:len(candidate)-1]
	}
}

func fitHints(width int, required, optional []hint) []hint {
	for {
		candidate := append(append([]hint{}, required...), optional...)
		if hintsWidth(candidate) <= width || len(optional) == 0 {
			return candidate
		}
		optional = optional[:len(optional)-1]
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
	if m.setupOpen {
		return renderSetupPanel(m, w, h)
	}
	focus := panelSync
	if p, ok := m.focus.actionPanel(); ok {
		focus = p
	}
	l := computeLayout(w, h, m.outputFullscreen, focus)
	switch l.mode {
	case layoutFullscreen:
		return renderOutputPanel(m, l.outputW, l.outputH, true)
	case layoutOutputOnly:
		return renderOutputPanel(m, w, h, false)
	case layoutWide:
		actions := lipgloss.JoinHorizontal(
			lipgloss.Top,
			renderSyncPanel(m, l.widths[panelSync], l.heights[panelSync]),
			renderBuildPanel(m, l.widths[panelBuild], l.heights[panelBuild]),
			renderRunPanel(m, l.widths[panelRun], l.heights[panelRun]),
		)
		return actions + "\n" + renderOutputPanel(m, l.outputW, l.outputH, m.focus == areaOutput)
	default:
		parts := make([]string, 0, panelCount+1)
		for p := panel(0); p < panelCount; p++ {
			if l.heights[p] <= 0 {
				continue
			}
			switch p {
			case panelSync:
				parts = append(parts, renderSyncPanel(m, l.widths[p], l.heights[p]))
			case panelBuild:
				parts = append(parts, renderBuildPanel(m, l.widths[p], l.heights[p]))
			case panelRun:
				parts = append(parts, renderRunPanel(m, l.widths[p], l.heights[p]))
			}
		}
		parts = append(parts, renderOutputPanel(m, l.outputW, l.outputH, m.focus == areaOutput))
		return strings.Join(parts, "\n")
	}
}

func renderRunPanel(m Model, width, height int) string {
	lines, selected := runPanelLines(m)
	if selected < 0 {
		return renderListPanel(m, panelRun, "Run", width, height, lines, -1)
	}
	return renderListPanel(m, panelRun, "Run", width, height, lines, selected)
}

func renderListPanel(m Model, p panel, title string, width, height int, lines []string, selected int) string {
	innerH := panelInnerH(height)
	offset := selectionOffset(selected, len(lines), innerH)
	win := windowLines(lines, offset, innerH)
	return renderPanel(panelView{
		title:   title,
		lines:   win.lines,
		focused: m.focus == panelFocus(p),
		above:   win.above,
		below:   win.below,
	}, width, height)
}

func renderOutputPanel(m Model, width, height int, focused bool) string {
	innerW := max(width-4, 1)
	var lines []string
	if len(m.output) == 0 {
		lines = []string{Hint.Render("No output yet")}
	} else {
		lines = outputStyledLinesWidth(m.output, innerW)
	}
	innerH := panelInnerH(height)
	offset := outputOffset(m, len(lines), innerH)
	win := windowLines(lines, offset, innerH)
	return renderPanel(panelView{
		title:   "Output",
		lines:   win.lines,
		focused: focused,
		above:   win.above,
		below:   win.below,
	}, width, height)
}

func outputOffset(m Model, total, innerH int) int {
	if innerH <= 0 {
		return 0
	}
	maxOffset := max(total-innerH, 0)
	if m.outputFollow {
		return maxOffset
	}
	return clamp(m.outputScroll, 0, maxOffset)
}

func runPanelLines(m Model) ([]string, int) {
	lines := m.runPanelDisplayLines()
	if len(m.runItems) == 0 {
		return lines, -1
	}
	return lines, m.runSel
}

func renderList(items []string, selected int, focused bool) []string {
	marker := Hint
	if focused {
		marker = AccentText
	}

	lines := make([]string, len(items))
	for i, item := range items {
		item = sanitizeText(item)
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
