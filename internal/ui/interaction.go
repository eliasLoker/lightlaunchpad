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
	actionCLITools
	actionADBTools
	actionTests
	actionStopDaemon
)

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
	case panelTestsRun:
		return actionTests
	case panelDaemon:
		return actionStopDaemon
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
	if a == actionNone || a == actionStop || a == actionCLITools || a == actionADBTools || a == actionTests {
		return true, blocker{}
	}
	block := func(title, reason, fix string) (bool, blocker) {
		return false, blocker{action: a, title: title, reason: reason, fix: fix}
	}
	if a == actionStopDaemon {
		if !m.envChecked {
			return block(actionBlockedTitle(a), reasonEnvCheckRunning, fixEnvCheckRunning)
		}
		if !m.report.IsProject {
			return block(actionBlockedTitle(a), reasonNotAndroidProject, fixAndroidProject)
		}
		if ok, reason := m.report.GradleReady(); !ok {
			return block(actionBlockedTitle(a), reason, fixOpenEnvironment)
		}
		return true, blocker{}
	}
	if !m.envChecked {
		return block(actionUnavailableTitle(a), reasonEnvCheckRunning, fixEnvCheckRunning)
	}
	if !m.report.IsProject {
		return block(actionBlockedTitle(a), reasonNotAndroidProject, fixAndroidProject)
	}
	if a == actionSync {
		if ok, reason := m.gradleReadyForTarget(m.selection); !ok {
			return block(actionBlockedTitle(actionSync), reason, fixOpenEnvironment)
		}
		return true, blocker{}
	}
	if len(m.projectModel.Modules) == 0 {
		return block(actionUnavailableTitle(a), reasonSyncMustDiscover, fixDiscoverTargets)
	}
	if !m.projectModel.TargetValid(m.selection) {
		return block(actionUnavailableTitle(a), reasonNoLaunchableTarget, fixChooseTarget)
	}
	switch a {
	case actionRefresh, actionBuild:
		if ok, reason := m.gradleReady(m.selection.Platform); !ok {
			return block(actionBlockedTitle(a), reason, fixOpenEnvironment)
		}
	case actionRun:
		if m.selection.Platform == project.PlatformDesktop {
			if ok, reason := m.report.DesktopReady(); !ok {
				return block(actionBlockedTitle(actionRun), reason, fixOpenEnvironment)
			}
		} else if ok, reason := m.report.RunReady(); !ok {
			return block(actionBlockedTitle(actionRun), reason, fixOpenEnvironment)
		}
	}
	if a == actionRun {
		if m.selection.Platform == project.PlatformDesktop && m.desktopRun != nil {
			return block(actionUnavailableTitle(actionRun), reasonDesktopAlreadyRunning, fixStopDesktopRun)
		}
	}
	return true, blocker{}
}

func (m *Model) pressAction(a actionKind) tea.Cmd {
	return m.pressActionFrom(a, false)
}

func (m *Model) pressActionFrom(a actionKind, byMouse bool) tea.Cmd {
	if m.running {
		return nil
	}
	if ok, b := m.actionAvailability(a); !ok {
		m.setBlocker(b)
		return nil
	}
	if a == actionCLITools {
		return m.openCLITools()
	}
	if a == actionADBTools {
		return m.openADBTools()
	}
	if a == actionTests {
		return m.openTestsPage()
	}
	if a == actionRun {
		return m.pressRun()
	}
	if a == actionRefresh || a == actionStopDaemon {
		m.openConfirmation(a, byMouse)
		return nil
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
		m.deviceNotice = deviceNoticeNoReady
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
