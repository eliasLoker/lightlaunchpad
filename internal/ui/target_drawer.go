package ui

import (
	"strings"

	"lightlaunchpad/internal/project"
)

const targetDrawerMaxRows = 6

type targetDrawerEntry struct {
	module     project.Module
	target     project.Target
	selectable bool
}

func (e targetDrawerEntry) moduleLabel() string {
	path := sanitizeText(e.module.Path)
	name := sanitizeText(e.module.Name)
	lastSegment := path
	if i := strings.LastIndex(path, ":"); i >= 0 && i+1 < len(path) {
		lastSegment = path[i+1:]
	}
	if name == "" || name == path || name == lastSegment {
		if path != "" {
			return path
		}
		return name
	}
	if path == "" {
		return name
	}
	return path + " " + name
}

func (e targetDrawerEntry) label() string {
	base := e.moduleLabel() + " (" + kindLabel(e.module.Kind) + ")"
	if e.selectable {
		return base + " · " + targetLabel(e.target)
	}
	return base
}

func (m Model) targetSyncStatus(target project.Target) string {
	key := keyForSelection(target)
	if state := m.targetStates[key]; state != nil {
		switch state.status {
		case actionRunning:
			return targetSyncRunningSummary
		case actionSuccess:
			return targetSyncSyncedSummary
		case actionFailure:
			return targetSyncFailedSummary
		case actionCanceled:
			return targetSyncCanceledSummary
		}
	}
	if refresh := m.refreshStates[key]; refresh != nil && refresh.status == actionSuccess {
		return targetSyncRefreshedSummary
	}
	return targetSyncNeededSummary
}

func (m Model) targetDrawerEntries() []targetDrawerEntry {
	entries := make([]targetDrawerEntry, 0, len(m.projectModel.Modules))
	for _, module := range m.projectModel.Modules {
		targets := module.Targets()
		if !module.Capabilities.Launchable || len(targets) == 0 {
			entries = append(entries, targetDrawerEntry{module: module})
			continue
		}
		for _, target := range targets {
			entries = append(entries, targetDrawerEntry{module: module, target: target, selectable: true})
		}
	}
	return entries
}

func (m Model) targetDrawerRows(height int) int {
	if m.drawer != drawerTarget {
		return 0
	}
	total := len(m.targetDrawerEntries())
	if total == 0 {
		return 0
	}
	rows := min(total, targetDrawerMaxRows)
	limit := max(height-8, 1)
	if rows > limit {
		rows = limit
	}
	return rows
}

func (m *Model) toggleTargetDrawer() {
	if m.drawer == drawerTarget {
		m.closeDrawer()
		return
	}
	m.openTargetDrawer()
}

func (m *Model) openTargetDrawer() {
	entries := m.targetDrawerEntries()
	if len(entries) == 0 {
		m.setBlocker(blocker{
			title:  targetSelectionUnavailableTitle,
			reason: reasonNoTargets,
			fix:    fixDiscoverTargets,
		})
		return
	}
	m.blocker = nil
	m.deviceNotice = ""
	m.drawer = drawerTarget
	m.targetCursor = 0
	found := false
	for i, entry := range entries {
		if entry.selectable && entry.target == m.selection {
			m.targetCursor = i
			found = true
			break
		}
	}
	if !found {
		for i, entry := range entries {
			if entry.selectable {
				m.targetCursor = i
				break
			}
		}
	}
}

func (m *Model) handleTargetDrawerKey(key string) {
	entries := m.targetDrawerEntries()
	if len(entries) == 0 {
		return
	}
	m.targetCursor = clamp(m.targetCursor, 0, len(entries)-1)
	_, h := m.screenSize()
	page := max(m.targetDrawerRows(h)-1, 1)
	switch key {
	case "up":
		m.targetCursor = clampMove(m.targetCursor, -1, len(entries))
	case "down":
		m.targetCursor = clampMove(m.targetCursor, 1, len(entries))
	case "home":
		m.targetCursor = 0
	case "end":
		m.targetCursor = len(entries) - 1
	case "pgup":
		m.targetCursor = clampMove(m.targetCursor, -page, len(entries))
	case "pgdown":
		m.targetCursor = clampMove(m.targetCursor, page, len(entries))
	case "enter":
		if m.targetCursor < 0 || m.targetCursor >= len(entries) {
			return
		}
		entry := entries[m.targetCursor]
		if !entry.selectable {
			return
		}
		m.rememberCurrentTarget()
		m.selection = entry.target
		if m.remembered == nil {
			m.remembered = map[string]project.Target{}
		}
		m.remembered[entry.target.Module] = entry.target
		m.closeDrawer()
		m.blocker = nil
	}
}

func (m *Model) rememberCurrentTarget() {
	if m.selection.Module == "" {
		return
	}
	if m.remembered == nil {
		m.remembered = map[string]project.Target{}
	}
	m.remembered[m.selection.Module] = m.selection
}
