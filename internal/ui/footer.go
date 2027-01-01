package ui

import (
	"sort"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/project"
)

type hint struct {
	key      string
	label    string
	priority int
	control  controlID
}

func (m Model) footerHints() []hint {
	if m.confirm != nil {
		return []hint{
			{key: "enter", label: hintConfirm, priority: 1},
			{key: "esc", label: hintConfirmationCancel, priority: 2},
		}
	}
	hints := m.baseFooterHints()
	if m.outputMode == outputFullscreen && m.hasOutput() {
		return hints
	}
	return append(hints, hint{
		key:      soundKey,
		label:    m.soundButtonLabel(),
		priority: 5,
		control:  soundControlID(),
	})
}

func (m Model) baseFooterHints() []hint {
	hints := []hint{}
	addUpdate := func() {
		if m.updateLatest != "" {
			hints = append(hints, hint{key: "u", label: hintCopyUpdate, priority: 1})
		}
	}
	addLog := func() {
		if m.hasOutput() {
			hints = append(hints, hint{key: "l", label: hintLog, priority: 1})
		}
	}
	addQuit := func() {
		hints = append(hints, hint{key: "q", label: hintQuit, priority: 2})
	}

	if m.running {
		addLog()
		hints = append(hints,
			hint{key: "esc", label: hintCancel, priority: 1},
			hint{key: "↑↓", label: hintScroll, priority: 3},
			hint{key: "pgup pgdn", label: hintPage, priority: 4},
		)
		return hints
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		addUpdate()
		hints = append(hints,
			hint{key: "esc", label: hintClose, priority: 1},
			hint{key: "l", label: hintToggle, priority: 2},
			hint{key: "↑↓", label: hintScroll, priority: 2},
			hint{key: "pgup pgdn", label: hintPage, priority: 3},
			hint{key: "home end", label: hintTopTail, priority: 4},
		)
		addQuit()
		return hints
	}
	if m.drawer != drawerNone {
		addUpdate()
		addLog()
		hints = append(hints, hint{key: "esc", label: hintClose, priority: 1})
		switch m.drawer {
		case drawerTarget:
			if len(m.targetDrawerEntries()) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: hintSelect, priority: 1},
					hint{key: "enter", label: hintChooseTarget, priority: 2},
				)
			}
		case drawerDevice:
			if len(m.runTargets) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: hintSelect, priority: 1},
					hint{key: "enter", label: hintOpen, priority: 2},
				)
			}
			hints = append(hints, hint{key: "R", label: hintRefresh, priority: 2})
		case drawerEnvironment:
			hints = append(hints,
				hint{key: "↑↓", label: hintScroll, priority: 1},
				hint{key: "R", label: hintRecheck, priority: 2},
				hint{key: "pgup pgdn", label: hintPage, priority: 3},
				hint{key: "home end", label: hintTopTail, priority: 4},
			)
		}
		addQuit()
		return hints
	}

	if !m.projectModel.TargetValid(m.selection) {
		hints = append(hints, hint{key: "s", label: hintSync, priority: 2})
		if len(m.projectModel.Modules) > 0 {
			hints = append(hints, hint{key: "t", label: hintTargets, priority: 3})
		}
		hints = append(hints, hint{key: "e", label: hintEnv, priority: 3})
		if m.showTestsTile() {
			hints = append(hints, hint{key: "T", label: hintTests, priority: 3})
		}
		if m.showADBToolsTile() {
			hints = append(hints, hint{key: "a", label: hintADBTools, priority: 3})
		}
		if m.showCLIToolsTile() {
			hints = append(hints, hint{key: "c", label: hintCLITools, priority: 3})
		}
		hints = append(hints, hint{key: "g", label: hintDaemon, priority: 5})
		addUpdate()
		addLog()
		addQuit()
		return hints
	}

	target := m.selection
	desktopRunning := target.Platform == project.PlatformDesktop && m.desktopRun != nil && !m.running
	hints = append(hints,
		hint{key: "s", label: hintSync, priority: 4},
		hint{key: "b", label: hintBuild, priority: 4},
	)
	if desktopRunning {
		hints = append(hints, hint{key: "esc", label: hintStopApp, priority: 1})
	} else {
		hints = append(hints, hint{key: "r", label: hintRun, priority: 4})
	}
	hints = append(hints, hint{key: "t", label: hintTarget, priority: 3})
	if target.Platform == project.PlatformAndroid {
		hints = append(hints, hint{key: "R", label: hintDevice, priority: 3})
	}
	hints = append(hints, hint{key: "e", label: hintEnv, priority: 3})
	if m.showTestsTile() {
		hints = append(hints, hint{key: "T", label: hintTests, priority: 3})
	}
	if m.showADBToolsTile() {
		hints = append(hints, hint{key: "a", label: hintADBTools, priority: 3})
	}
	if m.showCLIToolsTile() {
		hints = append(hints, hint{key: "c", label: hintCLITools, priority: 3})
	}
	hints = append(hints, hint{key: "g", label: hintDaemon, priority: 5})
	addUpdate()
	addLog()
	addQuit()
	return hints
}

func (m Model) soundButtonLabel() string {
	if m.soundMuted {
		return soundOffLabel
	}
	return soundOnLabel
}

func (m Model) renderSoundButton() string {
	keyStyle := FooterSoundKey
	labelStyle := FooterSoundLabel
	if m.soundMuted {
		keyStyle = FooterSoundKeyOff
		labelStyle = FooterSoundLabelOff
	}
	switch m.visualFor(soundControlID()) {
	case controlHovered:
		keyStyle = FooterSoundKeyHover
		labelStyle = FooterSoundLabelHover
	case controlPressed:
		keyStyle = FooterSoundKeyPressed
		labelStyle = FooterSoundLabelPressed
	}
	trailing := "  "
	if m.soundMuted {
		trailing = " "
	}
	return labelStyle.Render(" ") +
		keyStyle.Render(soundKey) +
		labelStyle.Render(" "+m.soundButtonLabel()+trailing)
}

type hintLayout struct {
	text     string
	controls []controlSpan
}

func (m Model) renderHint(h hint) string {
	if h.control.kind == controlSound {
		return m.renderSoundButton()
	}
	keyStyle := FooterKey
	labelStyle := Hint
	if h.control.kind == controlTestKey {
		switch m.visualFor(h.control) {
		case controlHovered:
			keyStyle = TestTabHover
			labelStyle = TestTabHover
		case controlPressed:
			keyStyle = TestTabPressed
			labelStyle = TestTabPressed
		}
	}
	return keyStyle.Render(h.key) + " " + labelStyle.Render(h.label)
}

func (m Model) renderHints(hints []hint, cw int) string {
	return m.layoutHints(hints, cw).text
}

func (m Model) layoutHints(hints []hint, cw int) hintLayout {
	if len(hints) == 0 {
		return hintLayout{}
	}
	indent := "  "
	gap := "   "
	if cw < 50 {
		indent = ""
		gap = "  "
	}
	avail := cw - ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	widths := make([]int, len(hints))
	order := make([]int, len(hints))
	for i, h := range hints {
		widths[i] = ansi.StringWidth(m.renderHint(h))
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return hints[order[a]].priority < hints[order[b]].priority
	})
	chosen, count := fitHints(hints, widths, order, avail, gapW)
	if count == len(order) {
		return m.renderChosenHints(indent, gap, hints, widths, chosen, "")
	}
	indicator := hintWidenArrow + " " + hintWiden
	reserved := ansi.StringWidth(indicator) + gapW
	if reserved > avail {
		indicator = hintWidenArrow
		reserved = ansi.StringWidth(indicator) + gapW
	}
	if reserved <= avail {
		chosen, _ = fitHints(hints, widths, order, avail-reserved, gapW)
		return m.renderChosenHints(indent, gap, hints, widths, chosen, indicator)
	}
	chosen, _ = fitHints(hints, widths, order, avail, gapW)
	return m.renderChosenHints(indent, gap, hints, widths, chosen, "")
}

func fitHints(hints []hint, widths []int, order []int, avail, gapW int) ([]bool, int) {
	chosen := make([]bool, len(widths))
	used := 0
	count := 0
	for _, idx := range order {
		if hints[idx].control.kind == controlSound && count != len(order)-1 {
			continue
		}
		w := widths[idx]
		add := w
		if used > 0 {
			add += gapW
		}
		if used+add <= avail {
			chosen[idx] = true
			used += add
			count++
		}
	}
	return chosen, count
}

func (m Model) renderChosenHints(
	indent, gap string,
	hints []hint,
	widths []int,
	chosen []bool,
	indicator string,
) hintLayout {
	parts := make([]string, 0, len(hints)+1)
	controls := []controlSpan{}
	x := ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	for i, h := range hints {
		if !chosen[i] {
			continue
		}
		if len(parts) > 0 {
			x += gapW
		}
		part := m.renderHint(h)
		if h.control.kind != controlNone {
			controls = append(controls, controlSpan{id: h.control, x: x, width: widths[i]})
		}
		parts = append(parts, part)
		x += widths[i]
	}
	if indicator != "" {
		if len(parts) > 0 {
			x += gapW
		}
		parts = append(parts, renderOverflowIndicator(indicator))
	}
	if len(parts) == 0 {
		return hintLayout{}
	}
	return hintLayout{text: indent + strings.Join(parts, Fill.Render(gap)), controls: controls}
}

func renderOverflowIndicator(indicator string) string {
	if indicator == hintWidenArrow {
		return Marker.Render(indicator)
	}
	return Marker.Render(hintWidenArrow) + " " + Hint.Render(hintWiden)
}
