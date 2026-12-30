package ui

import (
	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/project"
)

const deviceDrawerPage = 4

func (m *Model) openDeviceDrawer() tea.Cmd {
	if !m.envChecked {
		m.setBlocker(blocker{
			title:  deviceSelectionUnavailableTitle,
			reason: reasonEnvCheckRunning,
			fix:    fixEnvCheckRunning,
		})
		return nil
	}
	if len(m.projectModel.Modules) == 0 {
		m.setBlocker(blocker{
			title:  deviceSelectionUnavailableTitle,
			reason: reasonNoTargets,
			fix:    fixDiscoverProject,
		})
		return nil
	}
	if !m.projectModel.TargetValid(m.selection) {
		m.setBlocker(blocker{
			title:  deviceSelectionUnavailableTitle,
			reason: reasonNoLaunchableTarget,
			fix:    fixChooseTarget,
		})
		return nil
	}
	if m.selection.Platform == project.PlatformDesktop {
		return nil
	}
	m.blocker = nil
	m.deviceNotice = ""
	m.drawer = drawerDevice
	if m.runSel >= 0 && m.runSel < len(m.runTargets) {
		m.deviceCursor = m.runSel
	} else {
		m.deviceCursor = 0
	}
	return m.refreshRunState()
}

func (m *Model) handleDeviceDrawerKey(key string) tea.Cmd {
	length := len(m.runTargets)
	switch key {
	case "up":
		m.deviceCursor = clampMove(m.deviceCursor, -1, length)
	case "down":
		m.deviceCursor = clampMove(m.deviceCursor, 1, length)
	case "home":
		m.deviceCursor = 0
	case "end":
		m.deviceCursor = max(length-1, 0)
	case "pgup":
		m.deviceCursor = clampMove(m.deviceCursor, -deviceDrawerPage, length)
	case "pgdown":
		m.deviceCursor = clampMove(m.deviceCursor, deviceDrawerPage, length)
	case "R":
		m.deviceNotice = ""
		return m.refreshRunState()
	case "enter":
		return m.confirmDeviceDrawer()
	}
	return nil
}

func (m *Model) confirmDeviceDrawer() tea.Cmd {
	if m.deviceCursor < 0 || m.deviceCursor >= len(m.runTargets) {
		return nil
	}
	item := m.runTargets[m.deviceCursor]
	if item.kind == runItemAVD {
		m.runSelManual = true
		m.runSel = m.deviceCursor
		m.syncRunSelKey()
		m.closeDrawer()
		m.blocker = nil
		return m.startRun()
	}
	switch item.state {
	case "device":
		m.runSelManual = true
		m.runSel = m.deviceCursor
		m.syncRunSelKey()
		m.closeDrawer()
		m.blocker = nil
	case "unauthorized":
		m.deviceNotice = deviceNoticeUnauthorized
	case "offline":
		m.deviceNotice = deviceNoticeOffline
	default:
		m.deviceNotice = deviceCannotLaunchNotice(item.state)
	}
	return nil
}
