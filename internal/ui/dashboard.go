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
		outH := min(clamp(h/4, 3, 10), h-3)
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
	outH := min(clamp(h/4, 3, 8), h-9)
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
	l := computeLayout(w, h, m.outputFullscreen, m.focus)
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
		return actions + "\n" + renderOutputPanel(m, l.outputW, l.outputH, false)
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
		parts = append(parts, renderOutputPanel(m, l.outputW, l.outputH, false))
		return strings.Join(parts, "\n")
	}
}

func renderSyncPanel(m Model, width, height int) string {
	lines := syncPanelLines(m)
	innerH := panelInnerH(height)
	win := windowLines(lines, m.syncScroll, innerH)
	return renderPanel(panelView{
		title:   "Sync",
		lines:   win.lines,
		focused: m.focus == panelSync,
		above:   win.above,
		below:   win.below,
	}, width, height)
}

func renderBuildPanel(m Model, width, height int) string {
	lines, selected := buildPanelLines(m)
	return renderListPanel(m, panelBuild, "Build", width, height, lines, selected)
}

func renderRunPanel(m Model, width, height int) string {
	lines, selected := runPanelLines(m)
	return renderListPanel(m, panelRun, "Run", width, height, lines, selected)
}

func renderListPanel(m Model, p panel, title string, width, height int, lines []string, selected int) string {
	innerH := panelInnerH(height)
	offset := selectionOffset(selected, len(lines), innerH)
	win := windowLines(lines, offset, innerH)
	return renderPanel(panelView{
		title:   title,
		lines:   win.lines,
		focused: m.focus == p,
		above:   win.above,
		below:   win.below,
	}, width, height)
}

func renderOutputPanel(m Model, width, height int, focused bool) string {
	lines := outputStyledLines(m.output)
	if len(lines) == 0 {
		lines = []string{Hint.Render("No output yet")}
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

func syncPanelLines(m Model) []string {
	var lines []string
	if s := m.statusLine(panelSync); s != "" {
		lines = append(lines, s)
	}
	if !m.envChecked {
		lines = append(lines, Hint.Render("Not checked yet"))
		return lines
	}
	r := m.report
	if !r.IsProject {
		lines = append(lines,
			CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render("Not an Android project"),
			Hint.Render("Run from a project root"),
			Hint.Render("with settings.gradle"),
		)
		return lines
	}
	for _, c := range r.Checks {
		mark := CheckOK.Render("✓")
		if !c.OK {
			mark = CheckFail.Render("✗")
		}
		text := c.Label
		if c.Detail != "" {
			text += " " + c.Detail
		}
		line := mark + Fill.Render(" ") + PanelText.Render(text)
		if c.Source != "" {
			line += Hint.Render(" · " + c.Source)
		}
		lines = append(lines, line)
		if !c.OK && c.Hint != "" {
			lines = append(lines, Fill.Render("  ")+Hint.Render(c.Hint))
		}
	}
	return lines
}

func buildPanelLines(m Model) ([]string, int) {
	var lines []string
	if s := m.statusLine(panelBuild); s != "" {
		lines = append(lines, s)
	}
	prefix := len(lines)
	lines = append(lines, renderList(m.variants, m.buildSel, m.focus == panelBuild)...)
	return lines, prefix + m.buildSel
}

func runPanelLines(m Model) ([]string, int) {
	var lines []string
	if s := m.statusLine(panelRun); s != "" {
		lines = append(lines, s)
	}
	if len(m.runItems) == 0 {
		lines = append(lines, Hint.Render("No devices yet"))
		return lines, -1
	}
	prefix := len(lines)
	lines = append(lines, renderList(m.runItems, m.runSel, m.focus == panelRun)...)
	return lines, prefix + m.runSel
}

func (m Model) statusLine(p panel) string {
	st := m.states[p]
	switch st.status {
	case actionRunning:
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		return AccentText.Render(frame + " " + actionVerb(p))
	case actionSuccess:
		return CheckOK.Render("✓") + Fill.Render(" ") + PanelText.Render(st.summary)
	case actionFailure:
		return CheckFail.Render("✗") + Fill.Render(" ") + PanelText.Render(st.summary)
	case actionCanceled:
		return Hint.Render("■ " + st.summary)
	}
	return ""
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
