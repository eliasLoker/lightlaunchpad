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
}

func (m Model) footerHints() []hint {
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
		if m.showCLIToolsTile() {
			hints = append(hints, hint{key: "c", label: hintCLITools, priority: 3})
		}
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
	if m.showCLIToolsTile() {
		hints = append(hints, hint{key: "c", label: hintCLITools, priority: 3})
	}
	addUpdate()
	addLog()
	addQuit()
	return hints
}

type footerLayout struct {
	text       string
	soundX     int
	soundWidth int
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

func (m Model) planFooter(cw int) footerLayout {
	button := m.renderSoundButton()
	buttonWidth := ansi.StringWidth(button)
	if cw < buttonWidth {
		return footerLayout{text: renderHints(m.footerHints(), cw)}
	}
	remaining := cw - buttonWidth
	hints := ""
	if remaining >= 4 {
		hints = renderHints(m.footerHints(), remaining-3)
	}
	hintWidth := ansi.StringWidth(hints)
	gap := max(cw-hintWidth-buttonWidth, 0)
	return footerLayout{
		text:       hints + Fill.Render(strings.Repeat(" ", gap)) + button,
		soundX:     cw - buttonWidth,
		soundWidth: buttonWidth,
	}
}

func renderHints(hints []hint, cw int) string {
	if len(hints) == 0 {
		return ""
	}
	indent := "  "
	gap := "   "
	if cw < 50 {
		indent = ""
		gap = "  "
	}
	avail := cw - ansi.StringWidth(indent)
	gapW := ansi.StringWidth(gap)
	order := make([]int, len(hints))
	for i := range hints {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return hints[order[a]].priority < hints[order[b]].priority
	})
	chosen, count := fitHints(hints, order, avail, gapW)
	if count == len(order) {
		return renderChosenHints(indent, gap, hints, chosen, "")
	}
	indicator := hintWidenArrow + " " + hintWiden
	reserved := ansi.StringWidth(indicator) + gapW
	if reserved > avail {
		indicator = hintWidenArrow
		reserved = ansi.StringWidth(indicator) + gapW
	}
	if reserved <= avail {
		chosen, _ = fitHints(hints, order, avail-reserved, gapW)
		return renderChosenHints(indent, gap, hints, chosen, indicator)
	}
	chosen, _ = fitHints(hints, order, avail, gapW)
	return renderChosenHints(indent, gap, hints, chosen, "")
}

func fitHints(hints []hint, order []int, avail, gapW int) ([]bool, int) {
	chosen := make([]bool, len(hints))
	used := 0
	count := 0
	for _, idx := range order {
		h := hints[idx]
		w := ansi.StringWidth(h.key) + 1 + ansi.StringWidth(h.label)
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

func renderChosenHints(indent, gap string, hints []hint, chosen []bool, indicator string) string {
	parts := make([]string, 0, len(hints)+1)
	for i, h := range hints {
		if !chosen[i] {
			continue
		}
		parts = append(parts, FooterKey.Render(h.key)+" "+Hint.Render(h.label))
	}
	if indicator != "" {
		parts = append(parts, renderOverflowIndicator(indicator))
	}
	if len(parts) == 0 {
		return ""
	}
	return indent + strings.Join(parts, Fill.Render(gap))
}

func renderOverflowIndicator(indicator string) string {
	if indicator == hintWidenArrow {
		return Marker.Render(indicator)
	}
	return Marker.Render(hintWidenArrow) + " " + Hint.Render(hintWiden)
}
