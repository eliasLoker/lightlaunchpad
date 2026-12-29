package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type textKind int

const (
	textNormal textKind = iota
	textMuted
	textOK
	textError
	textWarning
	textAccent
	textSelected
	textCurrent
)

type styledText struct {
	text string
	kind textKind
}

type readinessInfo struct {
	primary     string
	primaryKind textKind
	details     []styledText
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tickMsg:
		return m, m.onTick(time.Time(msg))
	case tea.KeyPressMsg:
		return m, m.handleKey(msg.String())
	}
	return m, nil
}

func (m *Model) handleKey(key string) tea.Cmd {
	if next, ok := scenarioKey(key, m.scenario); ok {
		w, h := m.width, m.height
		*m = *newModel(next)
		m.width, m.height = w, h
		if m.running {
			return tickCmd()
		}
		return nil
	}

	if key == "esc" {
		switch {
		case m.running:
			m.cancelTask()
		case m.fullscreen:
			m.fullscreen = false
		case m.drawer != drawerNone:
			m.drawer = drawerNone
			m.deviceNotice = ""
		case m.desktopTarget != "":
			m.stopDesktop()
		}
		return nil
	}

	if m.running {
		switch key {
		case "ctrl+c":
			m.cancelTask()
		case "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return nil
	}

	if key == "q" || key == "ctrl+c" {
		return tea.Quit
	}

	if key == "u" {
		m.copyUpdate()
		return nil
	}

	if m.fullscreen {
		switch key {
		case "l":
			m.fullscreen = false
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return nil
	}

	if m.drawer != drawerNone {
		return m.handleDrawerKey(key)
	}

	switch key {
	case "s":
		return m.pressAction(actionSync)
	case "b":
		return m.pressAction(actionBuild)
	case "r":
		return m.pressAction(actionRun)
	case "d":
		return m.pressAction(actionRefresh)
	case "t":
		m.openTargetDrawer()
	case "R":
		m.openDeviceDrawer()
	case "e":
		m.openEnvDrawer()
	case "l":
		m.toggleFullscreen()
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollOutputKey(key)
	}
	return nil
}

func scenarioKey(key string, current int) (int, bool) {
	if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
		idx := int(key[0] - '1')
		if idx < len(scenarioNames) {
			return idx, true
		}
	}
	switch key {
	case "n":
		return (current + 1) % len(scenarioNames), true
	case "p":
		return (current + len(scenarioNames) - 1) % len(scenarioNames), true
	}
	return 0, false
}

func (m *Model) handleDrawerKey(key string) tea.Cmd {
	if key == "l" {
		m.toggleFullscreen()
		return nil
	}
	if key == "e" {
		if m.drawer == drawerEnv {
			m.drawer = drawerNone
		} else {
			m.openEnvDrawer()
		}
		return nil
	}
	if key == "t" {
		if m.drawer == drawerTargets {
			m.drawer = drawerNone
		} else {
			m.openTargetDrawer()
		}
		return nil
	}
	switch m.drawer {
	case drawerTargets:
		return m.handleTargetKey(key)
	case drawerDevices:
		return m.handleDeviceKey(key)
	case drawerEnv:
		m.handleEnvKey(key)
	}
	return nil
}

func (m *Model) handleTargetKey(key string) tea.Cmd {
	if len(m.targets) == 0 {
		return nil
	}
	switch key {
	case "up":
		m.targetCur = clamp(m.targetCur-1, 0, len(m.targets)-1)
	case "down":
		m.targetCur = clamp(m.targetCur+1, 0, len(m.targets)-1)
	case "home":
		m.targetCur = 0
	case "end":
		m.targetCur = len(m.targets) - 1
	case "pgup":
		m.targetCur = clamp(m.targetCur-4, 0, len(m.targets)-1)
	case "pgdown":
		m.targetCur = clamp(m.targetCur+4, 0, len(m.targets)-1)
	case "enter":
		t := m.targets[m.targetCur]
		m.selected = t.id
		m.drawer = drawerNone
		m.expanded = nil
		m.deviceNotice = ""
		m.envScroll = 0
	}
	return nil
}

func (m *Model) handleDeviceKey(key string) tea.Cmd {
	switch key {
	case "up":
		if len(m.devices) > 0 {
			m.deviceCursor = clamp(m.deviceCursor-1, 0, len(m.devices)-1)
		}
	case "down":
		if len(m.devices) > 0 {
			m.deviceCursor = clamp(m.deviceCursor+1, 0, len(m.devices)-1)
		}
	case "home":
		m.deviceCursor = 0
	case "end":
		if len(m.devices) > 0 {
			m.deviceCursor = len(m.devices) - 1
		}
	case "pgup":
		if len(m.devices) > 0 {
			m.deviceCursor = clamp(m.deviceCursor-4, 0, len(m.devices)-1)
		}
	case "pgdown":
		if len(m.devices) > 0 {
			m.deviceCursor = clamp(m.deviceCursor+4, 0, len(m.devices)-1)
		}
	case "R":
		m.refreshDevices()
	case "enter":
		if len(m.devices) == 0 {
			return nil
		}
		d := m.devices[m.deviceCursor]
		switch d.state {
		case deviceReady:
			m.selectedDevice = m.deviceCursor
			m.drawer = drawerNone
			m.deviceNotice = ""
			s := m.currentSession()
			s.resultLine = ""
		case deviceStopped:
			idx := m.deviceCursor
			m.drawer = drawerNone
			m.deviceNotice = ""
			m.startTaskAt(actionAVD, idx, time.Now())
			return tickCmd()
		case deviceUnauthorized:
			m.deviceNotice = "Unauthorized — accept the USB debugging prompt on the device"
		case deviceOffline:
			m.deviceNotice = "Offline — restart the emulator, then press R to refresh"
		}
	}
	return nil
}

func (m *Model) handleEnvKey(key string) {
	lines := m.envLines()
	maxScroll := max(len(lines)-m.envViewport(), 0)
	switch key {
	case "up":
		m.envScroll = clamp(m.envScroll-1, 0, maxScroll)
	case "down":
		m.envScroll = clamp(m.envScroll+1, 0, maxScroll)
	case "pgup":
		m.envScroll = clamp(m.envScroll-max(m.envViewport()-1, 1), 0, maxScroll)
	case "pgdown":
		m.envScroll = clamp(m.envScroll+max(m.envViewport()-1, 1), 0, maxScroll)
	case "home":
		m.envScroll = 0
	case "end":
		m.envScroll = maxScroll
	case "R":
		m.envRechecked++
	}
}

func (m *Model) copyUpdate() {
	if m.updateLatest == "" {
		return
	}
	cmd := "Update to v" + m.updateLatest + " · curl -fsSL https://lightlaunchpad.dev/install.sh | sh"
	m.output = append(m.output, "$ "+cmd, "Copied update command to clipboard")
	m.outputTitle = "update command"
	m.outputFollow = true
	if m.outputMode == outputHidden {
		m.outputMode = outputCompact
	}
	m.outputScroll = m.maxOutputScroll()
}

func (m *Model) toggleFullscreen() {
	if !m.fullscreen {
		if len(m.output) == 0 || m.outputMode == outputHidden {
			return
		}
		m.fullscreen = true
		return
	}
	m.fullscreen = false
}

func (m *Model) openTargetDrawer() {
	if !m.discovered {
		m.setBlocker(blocker{
			title:  "Target selection unavailable",
			reason: "No targets discovered yet",
			fix:    "Run Sync (s) to discover modules and targets",
		})
		return
	}
	m.expanded = nil
	m.drawer = drawerTargets
	m.targetCur = 0
	for i, t := range m.targets {
		if t.id == m.selected {
			m.targetCur = i
			break
		}
	}
	if len(m.targets) == 0 {
		m.targetCur = 0
	}
}

func (m *Model) openDeviceDrawer() {
	if !m.discovered {
		m.setBlocker(blocker{
			title:  "Device selection unavailable",
			reason: "No targets discovered yet",
			fix:    "Run Sync (s) to discover the project first",
		})
		return
	}
	t, ok := m.selectedTarget()
	if !ok {
		m.setBlocker(blocker{
			title:  "Device selection unavailable",
			reason: "No launchable target is selected",
			fix:    "Choose a target with t, or add a launchable module and Sync again",
		})
		return
	}
	if t.platform == platformDesktop {
		return
	}
	m.expanded = nil
	m.deviceNotice = ""
	m.drawer = drawerDevices
	m.refreshDevices()
	if m.selectedDevice >= 0 && m.selectedDevice < len(m.devices) {
		m.deviceCursor = m.selectedDevice
	} else {
		m.deviceCursor = 0
	}
	if len(m.devices) == 0 {
		m.deviceCursor = 0
	}
}

func (m *Model) refreshDevices() {
	m.deviceRefreshes++
	m.deviceNotice = ""
	if m.selectedDevice >= len(m.devices) {
		m.selectedDevice = -1
	}
	if m.deviceCursor >= len(m.devices) && len(m.devices) > 0 {
		m.deviceCursor = len(m.devices) - 1
	}
}

func (m *Model) openEnvDrawer() {
	m.expanded = nil
	m.drawer = drawerEnv
}

func (m *Model) setBlocker(b blocker) {
	m.expanded = &b
}

func (m *Model) availability(a actionKey) (bool, blocker) {
	if m.missingJDK && (a == actionSync || a == actionRefresh || a == actionBuild) {
		return false, blocker{
			title:  actionTitle(a) + " blocked",
			reason: "JDK 17+ not found",
			fix:    "Install a JDK and set JAVA_HOME, then recheck in Environment (e)",
		}
	}
	if a == actionSync {
		return true, blocker{}
	}
	if !m.discovered || m.selected == "" {
		if a == actionRefresh && !m.discovered {
			return false, blocker{
				title:  "Refresh dependencies unavailable",
				reason: "Sync must discover the project first",
				fix:    "Run Sync (s) to discover modules and targets",
			}
		}
		return false, blocker{
			title:  actionTitle(a) + " unavailable",
			reason: "No launchable target selected",
			fix:    "Run Sync (s) to discover targets, or add a launchable module",
		}
	}
	t, _ := m.selectedTarget()
	switch a {
	case actionRefresh:
		return true, blocker{}
	case actionBuild:
		return true, blocker{}
	case actionRun:
		if t.platform == platformDesktop {
			return true, blocker{}
		}
		if len(m.devices) == 0 {
			return false, blocker{
				title:  "Run blocked",
				reason: "No Android device or AVD found",
				fix:    "Connect a device, start an emulator, or open Environment (e) to check adb",
			}
		}
		return true, blocker{}
	}
	return true, blocker{}
}

func (m *Model) pressAction(a actionKey) tea.Cmd {
	if m.running {
		return nil
	}
	ok, b := m.availability(a)
	if !ok {
		m.setBlocker(b)
		return nil
	}
	t, hasTarget := m.selectedTarget()
	if a == actionRun && hasTarget && t.platform == platformDesktop && m.desktopTarget == t.id {
		m.setBlocker(blocker{
			title:  "Run unavailable",
			reason: "Desktop app is already running",
			fix:    "Press esc to stop the running app before starting another session",
		})
		return nil
	}
	if a == actionRun && hasTarget && t.platform == platformDesktop {
		m.expanded = nil
		m.startDesktopRun(t)
		return nil
	}
	if a == actionRun && hasTarget && t.platform == platformAndroid {
		ready := m.readyDeviceIndexes()
		if len(ready) != 1 {
			m.expanded = nil
			m.openDeviceDrawer()
			if len(ready) == 0 {
				m.deviceNotice = "No ready device — start an AVD or connect a device"
			}
			return nil
		}
		m.expanded = nil
		m.selectedDevice = ready[0]
		m.startTaskAt(actionRun, ready[0], time.Now())
		return tickCmd()
	}
	m.expanded = nil
	if a == actionRun {
		return nil
	}
	m.startTaskAt(a, -1, time.Now())
	return tickCmd()
}

func (m *Model) readyDeviceIndexes() []int {
	var ready []int
	for i, d := range m.devices {
		if d.state == deviceReady {
			ready = append(ready, i)
		}
	}
	return ready
}

func (m *Model) selectedReadyDevice() (int, bool) {
	if m.selectedDevice < 0 || m.selectedDevice >= len(m.devices) {
		return 0, false
	}
	if m.devices[m.selectedDevice].state != deviceReady {
		return 0, false
	}
	return m.selectedDevice, true
}

func (m *Model) startDesktopRun(t fakeTarget) {
	nowTitle := "desktop app running"
	m.desktopTarget = t.id
	s := m.session(t.id)
	s.runState = "running"
	s.resultLine = ""
	moduleTask := t.module + ":run"
	m.output = []string{
		"$ ./gradlew " + moduleTask,
		"Desktop app running · PID 4821",
	}
	m.outputTitle = nowTitle
	m.outputMode = outputExpanded
	m.outputFollow = true
	m.outputScroll = m.maxOutputScroll()
}

func (m *Model) stopDesktop() {
	id := m.desktopTarget
	if id == "" {
		return
	}
	m.desktopTarget = ""
	s := m.session(id)
	s.runState = "stopped"
	s.resultLine = "■ Desktop app stopped · exit code 0"
	m.output = append(m.output, "Desktop app exited · code 0")
	m.outputTitle = "desktop app stopped"
	m.outputFollow = true
	m.outputMode = outputCompact
	m.outputScroll = m.maxOutputScroll()
}

func (m *Model) startTaskAt(kind actionKey, deviceIdx int, now time.Time) {
	t, _ := m.selectedTarget()
	plan := makeTaskPlan(kind, t, m.devices, deviceIdx)
	m.running = true
	m.taskKind = kind
	m.taskTarget = t.id
	m.taskDevice = deviceIdx
	m.taskStarted = now
	m.taskDuration = plan.duration
	m.taskSteps = plan.steps
	m.taskLines = plan.lines
	m.taskLinePos = 0
	m.spinner = 0
	m.drawer = drawerNone
	m.fullscreen = false
	m.expanded = nil
	m.output = []string{plan.command}
	m.outputTitle = plan.title
	m.outputMode = outputExpanded
	m.outputFollow = true
	m.outputScroll = m.maxOutputScroll()
	if kind != actionAVD {
		if s := m.session(t.id); s != nil {
			s.resultLine = ""
		}
	}
}

type taskPlan struct {
	duration time.Duration
	steps    []taskStep
	lines    []taskLine
	command  string
	title    string
}

func makeTaskPlan(kind actionKey, t fakeTarget, devices []fakeDevice, deviceIdx int) taskPlan {
	moduleTask := t.module
	switch kind {
	case actionSync:
		return taskPlan{
			duration: 4200 * time.Millisecond,
			command:  "$ ./gradlew " + moduleTask + ":syncProject --init-script /tmp/llp.init.gradle",
			title:    "Syncing",
			steps: []taskStep{
				{at: 0, label: "Discovering modules"},
				{at: 900 * time.Millisecond, label: "Resolving dependencies"},
				{at: 1900 * time.Millisecond, label: "Compiling build scripts"},
				{at: 3000 * time.Millisecond, label: "Finishing"},
			},
			lines: []taskLine{
				{at: 150 * time.Millisecond, text: "> Discovering modules and targets"},
				{at: 900 * time.Millisecond, text: "> Resolving dependencies"},
				{at: 1900 * time.Millisecond, text: "> Compiling build scripts"},
				{at: 3000 * time.Millisecond, text: "> Writing target model"},
			},
		}
	case actionRefresh:
		return taskPlan{
			duration: 4200 * time.Millisecond,
			command:  "$ ./gradlew " + moduleTask + ":syncProject --refresh-dependencies",
			title:    "Refreshing dependencies",
			steps: []taskStep{
				{at: 0, label: "Discovering modules"},
				{at: 900 * time.Millisecond, label: "Resolving dependencies"},
				{at: 1900 * time.Millisecond, label: "Compiling build scripts"},
				{at: 3000 * time.Millisecond, label: "Finishing"},
			},
			lines: []taskLine{
				{at: 150 * time.Millisecond, text: "> Discovering modules and targets"},
				{at: 900 * time.Millisecond, text: "> Resolving dependencies (--refresh-dependencies)"},
				{at: 1900 * time.Millisecond, text: "> Compiling build scripts"},
				{at: 3000 * time.Millisecond, text: "> Writing target model"},
			},
		}
	case actionBuild:
		buildTask := moduleTask + ":assembleDebug"
		if t.platform == platformDesktop {
			buildTask = moduleTask + ":jar"
		}
		return taskPlan{
			duration: 3600 * time.Millisecond,
			command:  "$ ./gradlew " + buildTask,
			title:    "Building",
			steps: []taskStep{
				{at: 0, label: "Configuring"},
				{at: 700 * time.Millisecond, label: "Compiling Kotlin"},
				{at: 1800 * time.Millisecond, label: "Packaging"},
				{at: 2800 * time.Millisecond, label: "Finishing"},
			},
			lines: []taskLine{
				{at: 150 * time.Millisecond, text: "> Task " + moduleTask + ":preBuild"},
				{at: 700 * time.Millisecond, text: "> Task " + moduleTask + ":compileDebugKotlin"},
				{at: 1800 * time.Millisecond, text: "> Task " + moduleTask + ":packageDebug"},
				{at: 2800 * time.Millisecond, text: "> Task " + moduleTask + ":assembleDebug"},
			},
		}
	case actionRun:
		deviceName := "device"
		if deviceIdx >= 0 && deviceIdx < len(devices) {
			deviceName = devices[deviceIdx].name
		}
		return taskPlan{
			duration: 2400 * time.Millisecond,
			command:  "$ adb install -r " + moduleTask + "/build/outputs/apk/debug/app-debug.apk",
			title:    "Running on " + deviceName,
			steps: []taskStep{
				{at: 0, label: "Waiting for device"},
				{at: 400 * time.Millisecond, label: "Installing"},
				{at: 1500 * time.Millisecond, label: "Launching"},
			},
			lines: []taskLine{
				{at: 200 * time.Millisecond, text: "Installing on " + deviceName},
				{at: 700 * time.Millisecond, text: "Success"},
				{at: 1500 * time.Millisecond, text: "Launching MainActivity"},
			},
		}
	default:
		name := "AVD"
		if deviceIdx >= 0 && deviceIdx < len(devices) {
			name = devices[deviceIdx].name
		}
		return taskPlan{
			duration: 3200 * time.Millisecond,
			command:  "$ emulator -avd " + name,
			title:    "Starting " + name,
			steps: []taskStep{
				{at: 0, label: "Starting emulator"},
				{at: 600 * time.Millisecond, label: "Waiting for boot"},
			},
			lines: []taskLine{
				{at: 200 * time.Millisecond, text: "Starting " + name},
				{at: 900 * time.Millisecond, text: "Waiting for boot..."},
			},
		}
	}
}

func (m *Model) onTick(now time.Time) tea.Cmd {
	if !m.running {
		return nil
	}
	m.spinner++
	elapsed := now.Sub(m.taskStarted)
	for m.taskLinePos < len(m.taskLines) && elapsed >= m.taskLines[m.taskLinePos].at {
		m.output = append(m.output, m.taskLines[m.taskLinePos].text)
		m.taskLinePos++
	}
	if elapsed >= m.taskDuration {
		m.finishTask(m.taskDuration)
		return nil
	}
	m.keepOutputFollow()
	return tickCmd()
}

func (m *Model) keepOutputFollow() {
	if m.outputFollow {
		m.outputScroll = m.maxOutputScroll()
	}
}

func (m *Model) finishTask(d time.Duration) {
	kind := m.taskKind
	targetID := m.taskTarget
	deviceIdx := m.taskDevice
	m.running = false
	s := m.session(targetID)
	dur := shortDuration(d)

	switch kind {
	case actionSync:
		m.output = append(m.output, "BUILD SUCCESSFUL in "+dur)
		m.outputTitle = "last sync just now"
		s.syncState = ""
		s.resultLine = ""
		if m.noLaunch || len(m.targets) == 0 {
			m.discovered = true
			m.noLaunch = true
			m.output = append(m.output, "Sync finished · no launchable targets")
			m.outputTitle = "last sync just now"
			s.resultLine = "! Sync finished · no launchable targets"
			s.synced = false
			s.syncState = ""
			m.collapseOnSuccess()
			return
		}
		if !m.discovered {
			m.discovered = true
			if m.selected == "" && len(m.targets) > 0 {
				m.selected = m.targets[0].id
			}
		}
		s = m.session(m.selected)
		s.synced = true
		s.syncState = "success"
		s.syncDuration = "just now"
		s.resultLine = "✓ Sync finished · " + dur + " · " + fmt.Sprintf("%d modules discovered", len(m.modules))
		m.collapseOnSuccess()
	case actionRefresh:
		s.refreshState = "success"
		s.resultLine = "✓ Dependencies refreshed · " + dur
		m.output = append(m.output, "Dependencies refreshed in "+dur)
		m.outputTitle = "Dependencies refreshed · just now"
		m.collapseOnSuccess()
	case actionBuild:
		s.built = true
		s.buildState = "success"
		s.buildReason = ""
		s.buildTime = dur
		s.resultLine = "✓ Build succeeded · " + dur
		m.output = append(m.output, "BUILD SUCCESSFUL in "+dur)
		m.outputTitle = "last build just now"
		m.collapseOnSuccess()
	case actionRun:
		s.runState = "success"
		deviceName := "device"
		if deviceIdx >= 0 && deviceIdx < len(m.devices) {
			deviceName = m.devices[deviceIdx].name
		}
		s.resultLine = "✓ Running on " + deviceName
		m.output = append(m.output, "Launch complete")
		m.outputTitle = "last run just now"
		m.collapseOnSuccess()
	case actionAVD:
		if deviceIdx >= 0 && deviceIdx < len(m.devices) {
			m.devices[deviceIdx].state = deviceReady
			m.devices[deviceIdx].detail = ""
			m.selectedDevice = deviceIdx
			s.resultLine = "✓ AVD booted · " + m.devices[deviceIdx].name
			m.output = append(m.output, "Boot completed")
			m.outputTitle = "AVD started"
		}
		m.collapseOnSuccess()
	}
}

func (m *Model) collapseOnSuccess() {
	if m.outputFollow {
		m.outputMode = outputCompact
		m.outputScroll = m.maxOutputScroll()
	} else {
		m.outputMode = outputExpanded
	}
}

func (m *Model) cancelTask() {
	if !m.running {
		return
	}
	kind := m.taskKind
	targetID := m.taskTarget
	m.running = false
	m.output = append(m.output, "Cancelled by user")
	m.outputTitle = actionTitle(kind) + " cancelled"
	m.outputMode = outputExpanded
	if m.outputFollow {
		m.outputScroll = m.maxOutputScroll()
	}
	s := m.session(targetID)
	switch kind {
	case actionSync:
		s.syncState = "cancelled"
		s.synced = false
		s.resultLine = "■ Sync cancelled"
	case actionRefresh:
		s.refreshState = "cancelled"
		s.resultLine = "■ Refresh cancelled"
	case actionBuild:
		s.buildState = "cancelled"
		s.resultLine = "■ Build cancelled"
	case actionRun:
		s.runState = "cancelled"
		s.resultLine = "■ Run cancelled"
	case actionAVD:
		s.resultLine = "■ AVD start cancelled"
	}
}

func (m *Model) scrollOutputKey(key string) {
	rows := m.wrappedOutput()
	if len(rows) == 0 {
		return
	}
	viewport := m.outputViewport()
	if viewport <= 0 {
		return
	}
	maxOffset := max(len(rows)-viewport, 0)
	cur := m.outputScroll
	if m.outputFollow {
		cur = maxOffset
	}
	if m.outputMode == outputCompact && key == "up" {
		m.outputMode = outputExpanded
		m.outputFollow = false
		m.outputScroll = cur
	}
	page := max(viewport-1, 1)
	switch key {
	case "up":
		m.setOutputScroll(cur-1, maxOffset)
	case "down":
		m.setOutputScroll(cur+1, maxOffset)
	case "pgup":
		m.setOutputScroll(cur-page, maxOffset)
	case "pgdown":
		m.setOutputScroll(cur+page, maxOffset)
	case "home":
		m.outputFollow = false
		m.outputScroll = 0
	case "end":
		m.outputFollow = true
		m.outputScroll = maxOffset
	}
}

func (m *Model) setOutputScroll(next, maxOffset int) {
	next = clamp(next, 0, maxOffset)
	m.outputScroll = next
	m.outputFollow = next >= maxOffset
}

func (m *Model) readiness() readinessInfo {
	if m.running {
		stage := ""
		elapsed := time.Since(m.taskStarted)
		for _, s := range m.taskSteps {
			if elapsed >= s.at {
				stage = s.label
			}
		}
		label := taskTag(m.taskKind)
		if m.taskKind == actionAVD {
			name := "AVD"
			if m.taskDevice >= 0 && m.taskDevice < len(m.devices) {
				name = m.devices[m.taskDevice].name
			}
			label = "AVD · Starting " + name
		}
		primary := fmt.Sprintf("%s %s · %s · %s", progressGlyph(m.spinner), label, stage, shortDuration(elapsed))
		return readinessInfo{primary: primary, primaryKind: textWarning}
	}

	if m.desktopTarget != "" && m.desktopTarget == m.selected {
		return readinessInfo{primary: "●RUN running   esc stops it", primaryKind: textWarning}
	}

	if m.noLaunch {
		info := readinessInfo{
			primary:     "! No launchable targets · Sync finished",
			primaryKind: textWarning,
			details: []styledText{
				{text: "Add an Android application or desktop module, then Sync again (s).", kind: textMuted},
			},
		}
		if m.expanded != nil {
			info.details = append(info.details, blockerDetails(*m.expanded)...)
		}
		return info
	}

	if !m.discovered {
		if m.missingJDK {
			info := readinessInfo{
				primary:     "✗ Sync blocked · JDK 17+ not found",
				primaryKind: textError,
				details: []styledText{
					{text: "Fix: Install a JDK and set JAVA_HOME, then recheck in Environment (e).", kind: textMuted},
				},
			}
			if m.expanded != nil {
				info.details = blockerDetails(*m.expanded)
			}
			return info
		}
		if m.session("").syncState == "cancelled" {
			info := readinessInfo{primary: "■ Sync cancelled · press s to retry", primaryKind: textWarning}
			if m.expanded != nil {
				info.details = blockerDetails(*m.expanded)
			}
			return info
		}
		info := readinessInfo{
			primary:     "●SYNC ready   discovers modules and targets",
			primaryKind: textAccent,
		}
		if m.expanded != nil {
			info.details = blockerDetails(*m.expanded)
		}
		return info
	}

	s := m.currentSession()
	t, hasTarget := m.selectedTarget()
	if !hasTarget {
		info := readinessInfo{primary: "! No target selected · press t to choose", primaryKind: textWarning}
		if m.expanded != nil {
			info.details = blockerDetails(*m.expanded)
		}
		return info
	}

	primary := s.resultLine
	kind := kindForResult(primary)
	if primary == "" {
		primary, kind = m.summaryLine(t, s)
	}
	info := readinessInfo{primary: primary, primaryKind: kind}
	if s.buildState == "fail" && !s.built {
		info.details = append(info.details, styledText{text: "Reason: " + s.buildReason, kind: textError})
		info.details = append(info.details, styledText{text: "Fix: fix the error shown in Output (l), then press b to build again.", kind: textMuted})
	}
	if m.expanded != nil {
		info.details = append(info.details, blockerDetails(*m.expanded)...)
	}
	return info
}

func (m *Model) selectedTargetForTask() fakeTarget {
	if t, ok := m.targetByID(m.taskTarget); ok {
		return t
	}
	t, _ := m.selectedTarget()
	return t
}

func (m *Model) summaryLine(t fakeTarget, s *targetSession) (string, textKind) {
	var parts []string
	kind := textAccent
	if s.synced {
		parts = append(parts, "●SYNC synced")
	} else if s.syncState == "cancelled" {
		parts = append(parts, "■SYNC cancelled")
		kind = textWarning
	} else {
		parts = append(parts, "!SYNC needed")
		if kind == textAccent {
			kind = textWarning
		}
	}
	if s.built {
		parts = append(parts, "●BUILD "+s.buildTime)
	} else if s.buildState == "fail" {
		parts = append(parts, "✗BUILD failed")
		kind = textError
	} else if s.buildState == "cancelled" {
		parts = append(parts, "■BUILD cancelled")
		if kind == textAccent {
			kind = textWarning
		}
	} else {
		parts = append(parts, "!BUILD not built")
		if kind == textAccent {
			kind = textWarning
		}
	}
	if t.platform == platformDesktop {
		if m.desktopTarget == t.id {
			parts = append(parts, "●RUN running")
		} else {
			parts = append(parts, "●RUN ready")
		}
	} else {
		if idx, ok := m.selectedReadyDevice(); ok {
			parts = append(parts, "●RUN "+m.devices[idx].name)
		} else if len(m.readyDeviceIndexes()) > 0 {
			parts = append(parts, "!RUN choose device")
			if kind == textAccent {
				kind = textWarning
			}
		} else if len(m.devices) > 0 {
			parts = append(parts, "!RUN no ready device")
			if kind == textAccent {
				kind = textWarning
			}
		} else {
			parts = append(parts, "✗RUN no device")
			kind = textError
		}
	}
	return strings.Join(parts, "   "), kind
}

func blockerDetails(b blocker) []styledText {
	return []styledText{
		{text: b.title + " · " + b.reason, kind: textError},
		{text: "Fix: " + b.fix, kind: textMuted},
	}
}

func kindForResult(result string) textKind {
	switch {
	case strings.HasPrefix(result, "✓"):
		return textOK
	case strings.HasPrefix(result, "✗"):
		return textError
	case strings.HasPrefix(result, "■"), strings.HasPrefix(result, "!"):
		return textWarning
	case strings.HasPrefix(result, "●"):
		return textOK
	default:
		return textNormal
	}
}

func actionTitle(a actionKey) string {
	switch a {
	case actionSync:
		return "Sync"
	case actionRefresh:
		return "Refresh"
	case actionBuild:
		return "Build"
	case actionRun:
		return "Run"
	case actionAVD:
		return "AVD start"
	}
	return "Task"
}

func taskTag(a actionKey) string {
	switch a {
	case actionSync:
		return "SYNC"
	case actionRefresh:
		return "REFRESH"
	case actionBuild:
		return "BUILD"
	case actionRun:
		return "RUN"
	case actionAVD:
		return "AVD"
	}
	return "TASK"
}

func progressGlyph(frame int) string {
	glyphs := []string{"◐", "◓", "◑", "◒"}
	return glyphs[frame%len(glyphs)]
}

func shortDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(10 * time.Millisecond).String()
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
