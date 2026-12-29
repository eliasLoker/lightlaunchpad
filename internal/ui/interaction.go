package ui

import (
	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
)

type drawerKind int

const (
	drawerNone drawerKind = iota
	drawerTarget
	drawerDevice
	drawerEnvironment
)

type outputMode int

const (
	outputHidden outputMode = iota
	outputCompact
	outputExpanded
	outputFullscreen
)

type actionKind int

const (
	actionNone actionKind = iota
	actionSync
	actionRefresh
	actionBuild
	actionRun
	actionStop
)

func (a actionKind) title() string {
	switch a {
	case actionSync:
		return "Sync"
	case actionRefresh:
		return "Refresh dependencies"
	case actionBuild:
		return "Build"
	case actionRun:
		return "Run"
	case actionStop:
		return "Stop app"
	default:
		return "Action"
	}
}

type blocker struct {
	action actionKind
	title  string
	reason string
	fix    string
}

func (m Model) activeAction() actionKind {
	if !m.running {
		return actionNone
	}
	switch m.taskPanel {
	case panelSync:
		if m.syncRefresh {
			return actionRefresh
		}
		return actionSync
	case panelBuild:
		return actionBuild
	case panelRun:
		return actionRun
	default:
		return actionNone
	}
}

func (m *Model) setBlocker(b blocker) {
	m.blocker = &b
}

func (m *Model) toggleFullscreen() {
	if m.outputMode == outputFullscreen {
		next := m.fullscreenReturn
		if next == outputHidden || next == outputFullscreen {
			next = outputExpanded
		}
		m.outputMode = next
		return
	}
	if m.outputMode == outputHidden || len(m.output) == 0 {
		return
	}
	m.fullscreenReturn = m.outputMode
	m.outputMode = outputFullscreen
}

func (m *Model) revealOutput() {
	if m.outputMode == outputHidden || m.outputMode == outputCompact {
		m.outputMode = outputExpanded
		m.outputFollow = true
	}
}

func (m *Model) finishOutput(ok bool) {
	target := outputExpanded
	if ok && m.outputFollow {
		target = outputCompact
	}
	if m.outputMode == outputFullscreen {
		m.fullscreenReturn = target
		return
	}
	m.outputMode = target
}

func (m *Model) handleEscape() {
	switch {
	case m.outputMode == outputFullscreen:
		m.toggleFullscreen()
	case m.drawer != drawerNone:
		m.closeDrawer()
	case m.desktopRun != nil:
		m.stopDesktop()
	}
}

func (m *Model) closeDrawer() {
	m.drawer = drawerNone
	m.deviceNotice = ""
}

func (m *Model) toggleEnvironmentDrawer() {
	if m.drawer == drawerEnvironment {
		m.closeDrawer()
		return
	}
	m.openEnvironmentDrawer()
}

func (m *Model) openEnvironmentDrawer() {
	m.blocker = nil
	m.deviceNotice = ""
	m.drawer = drawerEnvironment
	m.envScroll = 0
}

func (m *Model) handleDrawerKey(key string) tea.Cmd {
	switch key {
	case "l":
		m.toggleFullscreen()
	case "e":
		if m.drawer == drawerEnvironment {
			m.closeDrawer()
		} else {
			m.openEnvironmentDrawer()
		}
	case "t":
		if m.drawer == drawerTarget {
			m.closeDrawer()
		} else {
			m.openTargetDrawer()
		}
	default:
		switch m.drawer {
		case drawerTarget:
			m.handleTargetDrawerKey(key)
		case drawerDevice:
			return m.handleDeviceDrawerKey(key)
		case drawerEnvironment:
			return m.handleEnvironmentDrawerKey(key)
		}
	}
	return nil
}

func (m Model) actionAvailability(a actionKind) (bool, blocker) {
	if a == actionNone || a == actionStop {
		return true, blocker{}
	}
	block := func(title, reason, fix string) (bool, blocker) {
		return false, blocker{action: a, title: title, reason: reason, fix: fix}
	}
	if !m.envChecked {
		return block(a.title()+" unavailable", "Environment check is still running", "Wait a moment or open Environment (e) to check")
	}
	if !m.report.IsProject {
		return block(a.title()+" blocked", "Not an Android project", "Run from the project root containing settings.gradle or settings.gradle.kts")
	}
	if a == actionSync {
		if ok, reason := m.gradleReadyForTarget(m.selection); !ok {
			return block("Sync blocked", reason, "Open Environment (e), resolve the requirement, then recheck with R")
		}
		return true, blocker{}
	}
	if len(m.projectModel.Modules) == 0 {
		return block(a.title()+" unavailable", "Sync must discover the project first", "Run Sync (s) to discover modules and targets")
	}
	if !m.projectModel.TargetValid(m.selection) {
		return block(a.title()+" unavailable", "No launchable target is selected", "Choose a target with t, or add a launchable module and Sync again")
	}
	switch a {
	case actionRefresh, actionBuild:
		if ok, reason := m.gradleReady(m.selection.Platform); !ok {
			return block(a.title()+" blocked", reason, "Open Environment (e), resolve the requirement, then recheck with R")
		}
	case actionRun:
		if m.selection.Platform == project.PlatformDesktop {
			if ok, reason := m.report.DesktopReady(); !ok {
				return block("Run blocked", reason, "Open Environment (e), resolve the requirement, then recheck with R")
			}
		} else if ok, reason := m.report.RunReady(); !ok {
			return block("Run blocked", reason, "Open Environment (e), resolve the requirement, then recheck with R")
		}
	}
	if a == actionRun {
		if m.selection.Platform == project.PlatformDesktop && m.desktopRun != nil {
			return block("Run unavailable", "Desktop app is already running", "Press esc to stop the running app before starting another session")
		}
	}
	return true, blocker{}
}

func (m *Model) pressAction(a actionKind) tea.Cmd {
	if m.running {
		return nil
	}
	if ok, b := m.actionAvailability(a); !ok {
		m.setBlocker(b)
		return nil
	}
	if a == actionRun {
		return m.pressRun()
	}
	m.blocker = nil
	switch a {
	case actionSync:
		return m.startSync()
	case actionRefresh:
		return m.startRefreshDependencies()
	case actionBuild:
		return m.startBuild()
	default:
		return nil
	}
}

func (m *Model) pressRun() tea.Cmd {
	if m.selection.Platform == project.PlatformDesktop {
		m.blocker = nil
		return m.startDesktopRun(m.selection)
	}
	ready := m.readyDeviceIndexes()
	if len(ready) == 1 {
		m.runSel = ready[0]
		m.runSelManual = false
		m.syncRunSelKey()
		m.blocker = nil
		return m.startRun()
	}
	if m.validManualReadyDevice() {
		m.blocker = nil
		return m.startRun()
	}
	m.blocker = nil
	cmd := m.openDeviceDrawer()
	if m.drawer == drawerDevice && len(ready) == 0 {
		m.deviceNotice = "No ready device — start an AVD or connect a device"
	}
	return cmd
}

func (m Model) readyDeviceIndexes() []int {
	var ready []int
	for i, item := range m.runTargets {
		if item.kind == runItemDevice && item.state == "device" {
			ready = append(ready, i)
		}
	}
	return ready
}

func (m Model) validManualReadyDevice() bool {
	if !m.runSelManual || m.runSel < 0 || m.runSel >= len(m.runTargets) {
		return false
	}
	item := m.runTargets[m.runSel]
	return item.kind == runItemDevice && item.state == "device"
}

func (m Model) readyRunItem() (runItem, bool) {
	ready := m.readyDeviceIndexes()
	if len(ready) == 1 {
		return m.runTargets[ready[0]], true
	}
	if m.validManualReadyDevice() {
		return m.runTargets[m.runSel], true
	}
	return runItem{}, false
}
