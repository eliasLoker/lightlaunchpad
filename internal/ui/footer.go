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
			hints = append(hints, hint{key: "u", label: "copy update", priority: 1})
		}
	}
	addLog := func() {
		if m.hasOutput() {
			hints = append(hints, hint{key: "l", label: "log", priority: 1})
		}
	}
	addQuit := func() {
		hints = append(hints, hint{key: "q", label: "quit", priority: 2})
	}

	if m.running {
		addLog()
		hints = append(hints,
			hint{key: "esc", label: "cancel", priority: 1},
			hint{key: "↑↓", label: "scroll", priority: 3},
			hint{key: "pgup pgdn", label: "page", priority: 4},
		)
		return hints
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		addUpdate()
		hints = append(hints,
			hint{key: "esc", label: "close", priority: 1},
			hint{key: "l", label: "toggle", priority: 2},
			hint{key: "↑↓", label: "scroll", priority: 2},
			hint{key: "pgup pgdn", label: "page", priority: 3},
			hint{key: "home end", label: "top / tail", priority: 4},
		)
		addQuit()
		return hints
	}
	if m.drawer != drawerNone {
		addUpdate()
		addLog()
		hints = append(hints, hint{key: "esc", label: "close", priority: 1})
		switch m.drawer {
		case drawerTarget:
			if len(m.targetDrawerEntries()) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: "select", priority: 1},
					hint{key: "enter", label: "choose target", priority: 2},
				)
			}
		case drawerDevice:
			if len(m.runTargets) > 0 {
				hints = append(hints,
					hint{key: "↑↓", label: "select", priority: 1},
					hint{key: "enter", label: "open", priority: 2},
				)
			}
			hints = append(hints, hint{key: "R", label: "refresh", priority: 2})
		case drawerEnvironment:
			hints = append(hints,
				hint{key: "↑↓", label: "scroll", priority: 1},
				hint{key: "R", label: "recheck", priority: 2},
				hint{key: "pgup pgdn", label: "page", priority: 3},
				hint{key: "home end", label: "top / tail", priority: 4},
			)
		}
		addQuit()
		return hints
	}

	if !m.projectModel.TargetValid(m.selection) {
		hints = append(hints, hint{key: "s", label: "sync", priority: 2})
		if len(m.projectModel.Modules) > 0 {
			hints = append(hints, hint{key: "t", label: "targets", priority: 3})
		}
		hints = append(hints, hint{key: "e", label: "env", priority: 3})
		addUpdate()
		addLog()
		addQuit()
		return hints
	}

	target := m.selection
	desktopRunning := target.Platform == project.PlatformDesktop && m.desktopRun != nil && !m.running
	hints = append(hints,
		hint{key: "s", label: "sync", priority: 4},
		hint{key: "b", label: "build", priority: 4},
	)
	if desktopRunning {
		hints = append(hints, hint{key: "esc", label: "stop app", priority: 1})
	} else {
		hints = append(hints, hint{key: "r", label: "run", priority: 4})
	}
	hints = append(hints, hint{key: "t", label: "target", priority: 3})
	if target.Platform == project.PlatformAndroid {
		hints = append(hints, hint{key: "R", label: "device", priority: 3})
	}
	hints = append(hints, hint{key: "e", label: "env", priority: 3})
	addUpdate()
	addLog()
	addQuit()
	return hints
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
	chosen := make([]bool, len(hints))
	used := 0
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
		}
	}
	parts := make([]string, 0, len(hints))
	for i, h := range hints {
		if !chosen[i] {
			continue
		}
		parts = append(parts, FooterKey.Render(h.key)+" "+Hint.Render(h.label))
	}
	if len(parts) == 0 {
		return ""
	}
	return indent + strings.Join(parts, Fill.Render(gap))
}
