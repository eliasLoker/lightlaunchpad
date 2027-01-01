package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type confirmation struct {
	action       actionKind
	title        string
	message      string
	confirmLabel string
	mouseArmed   bool
	scroll       int
}

func (m Model) confirmTitle(a actionKind) string {
	if a == actionRefresh {
		if display, ok := m.selectedTargetDisplay(); ok {
			return confirmRefreshTitle + display + "?"
		}
		return confirmRefreshTitle + actionRefreshTitle + "?"
	}
	return confirmDaemonTitle
}

func (m *Model) openConfirmation(a actionKind, byMouse bool) {
	title := m.confirmTitle(a)
	message := confirmDaemonMessage
	label := confirmDaemonLabel
	if a == actionRefresh {
		message = confirmRefreshMessage
		label = confirmRefreshLabel
	}
	m.confirm = &confirmation{
		action:       a,
		title:        title,
		message:      message,
		confirmLabel: label,
		mouseArmed:   !byMouse,
	}
	m.clearMouse()
}

func (m *Model) cancelConfirmation() {
	m.confirm = nil
	m.clearMouse()
}

func (m *Model) acceptConfirmation() tea.Cmd {
	c := m.confirm
	if c == nil {
		return nil
	}
	m.confirm = nil
	m.clearMouse()
	if ok, b := m.actionAvailability(c.action); !ok {
		m.setBlocker(b)
		return nil
	}
	m.blocker = nil
	switch c.action {
	case actionRefresh:
		return m.startRefreshDependencies()
	case actionStopDaemon:
		return m.startDaemonTask()
	}
	return nil
}

func (m Model) handleConfirmKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "enter":
		if msg.IsRepeat {
			return m, nil
		}
		return m, m.acceptConfirmation()
	case "esc", "ctrl+c":
		m.cancelConfirmation()
		return m, nil
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollConfirmation(key)
	}
	return m, nil
}

func (m *Model) scrollConfirmation(key string) {
	if m.confirm == nil {
		return
	}
	w, h := m.screenSize()
	p := m.computeScreenPlan(w, h)
	total := len(m.confirmMessageLines(max(w-4, 2)))
	viewport := p.confirmMessageViewport
	if viewport <= 0 {
		return
	}
	maxStart := max(total-viewport, 0)
	cur := clamp(m.confirm.scroll, 0, maxStart)
	switch key {
	case "up":
		cur--
	case "down":
		cur++
	case "pgup":
		cur -= max(viewport-1, 1)
	case "pgdown":
		cur += max(viewport-1, 1)
	case "home":
		cur = 0
	case "end":
		cur = maxStart
	}
	m.confirm.scroll = clamp(cur, 0, maxStart)
}

func (m Model) confirmMessageLines(cw int) []string {
	if m.confirm == nil {
		return nil
	}
	contentW := m.confirmMessageWidth(cw)
	var lines []string
	for _, paragraph := range strings.Split(m.confirm.message, "\n") {
		wrapped := ansi.Wrap(sanitizeText(paragraph), contentW, "")
		lines = append(lines, strings.Split(wrapped, "\n")...)
	}
	return lines
}

func (m Model) confirmCardWidth(cw int) int {
	avail := cw - 4
	if avail < 20 {
		avail = min(max(cw, 1), 20)
	}
	if avail > 76 {
		return 76
	}
	return avail
}

func (m Model) confirmInnerWidth(cw int) int {
	return max(m.confirmCardWidth(cw)-2, 1)
}

func (m Model) confirmMessageWidth(cw int) int {
	return max(m.confirmInnerWidth(cw)-3, 1)
}

func (m Model) confirmButtonRows(cw int) [][]string {
	if m.confirm == nil {
		return nil
	}
	cancel := m.confirmButtonText(confirmCancelLabel)
	accept := m.confirmButtonText(m.confirm.confirmLabel)
	innerW := m.confirmInnerWidth(cw)
	if ansi.StringWidth(cancel)+3+ansi.StringWidth(accept) <= innerW {
		return [][]string{{cancel, accept}}
	}
	return [][]string{{cancel}, {accept}}
}

func (m Model) confirmButtonText(label string) string {
	return " " + label + " "
}
