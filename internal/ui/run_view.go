package ui

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/run"
)

type runState struct {
	status     actionStatus
	summary    string
	duration   time.Duration
	stage      string
	showOutput bool
}

type runItemKind int

const (
	runItemDevice runItemKind = iota
	runItemAVD
)

type runItem struct {
	kind   runItemKind
	serial string
	avd    string
	state  string
}

func (i runItem) key() string {
	if i.kind == runItemAVD {
		return "avd:" + i.avd
	}
	return "device:" + i.serial
}

type runStartedMsg struct {
	panel panel
	run   *run.Run
}

type runStartFailedMsg struct {
	panel panel
	err   error
}

type runEventMsg struct {
	panel panel
	event run.Event
	ok    bool
}

type trackerStartedMsg struct {
	adb     string
	tracker *run.Tracker
	err     error
}

type trackerSnapshotMsg struct {
	tracker *run.Tracker
	devices []run.Device
	err     error
}

type trackerRestartMsg struct{}

type runRefreshMsg struct {
	gen       int
	devices   []run.Device
	devicesOK bool
	avds      []run.AVD
	avdsOK    bool
	names     map[string]string
}

type avdNamesMsg struct {
	names map[string]string
}

const trackerRestartDelay = time.Second

func (m Model) toolEnv() []string {
	return android.GradleEnv(m.report, os.Environ())
}

func batchOrNil(cmds []tea.Cmd) tea.Cmd {
	filtered := make([]tea.Cmd, 0, len(cmds))
	for _, cmd := range cmds {
		if cmd != nil {
			filtered = append(filtered, cmd)
		}
	}
	switch len(filtered) {
	case 0:
		return nil
	case 1:
		return filtered[0]
	default:
		return tea.Batch(filtered...)
	}
}

func (m Model) handleEnv(msg envMsg) (tea.Model, tea.Cmd) {
	m.report = msg.report
	m.envChecked = true
	if m.blocker != nil && m.blocker.action != actionNone {
		if ok, b := m.actionAvailability(m.blocker.action); ok {
			m.blocker = nil
		} else {
			m.blocker = &b
		}
	}

	var cmds []tea.Cmd
	if msg.report.IsProject && msg.report.AdbPath != "" {
		if m.tracker != nil && m.trackerAdb != msg.report.AdbPath {
			m.tracker.Cancel()
			m.tracker = nil
		}
		if m.tracker == nil {
			m.trackerAdb = msg.report.AdbPath
			cmds = append(cmds, startTrackerCmd(msg.report.AdbPath, m.toolEnv()))
		}
		cmds = append(cmds, m.refreshRunCmd())
	} else {
		if m.tracker != nil {
			m.tracker.Cancel()
			m.tracker = nil
		}
		if msg.report.IsProject && msg.report.EmulatorPath != "" {
			cmds = append(cmds, m.refreshRunCmd())
		}
	}
	return m, batchOrNil(cmds)
}

func startTrackerCmd(adb string, env []string) tea.Cmd {
	return func() tea.Msg {
		tracker, err := run.StartTracker(adb, env)
		if err != nil {
			return trackerStartedMsg{adb: adb, err: err}
		}
		return trackerStartedMsg{adb: adb, tracker: tracker}
	}
}

func waitTrackerCmd(tracker *run.Tracker) tea.Cmd {
	return func() tea.Msg {
		devices, err := tracker.Next()
		return trackerSnapshotMsg{tracker: tracker, devices: devices, err: err}
	}
}

func trackerRestartCmd() tea.Cmd {
	return tea.Tick(trackerRestartDelay, func(time.Time) tea.Msg {
		return trackerRestartMsg{}
	})
}

func (m Model) handleTrackerStarted(msg trackerStartedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil || msg.tracker == nil {
		log.Printf("start device tracker failed: %v", msg.err)
		return m, trackerRestartCmd()
	}
	if msg.adb != m.trackerAdb || (m.tracker != nil && m.tracker != msg.tracker) {
		msg.tracker.Cancel()
		return m, nil
	}
	m.tracker = msg.tracker
	return m, waitTrackerCmd(msg.tracker)
}

func (m Model) handleTrackerSnapshot(msg trackerSnapshotMsg) (tea.Model, tea.Cmd) {
	if msg.tracker != m.tracker {
		return m, nil
	}
	if msg.err != nil {
		log.Printf("device tracker stopped: %v", msg.err)
		m.tracker = nil
		return m, trackerRestartCmd()
	}
	m.setDevices(msg.devices)
	cmds := []tea.Cmd{waitTrackerCmd(msg.tracker), m.resolveAvdNamesCmd()}
	return m, batchOrNil(cmds)
}

func (m Model) handleTrackerRestart() (tea.Model, tea.Cmd) {
	if m.tracker != nil || !m.envChecked || !m.report.IsProject || m.report.AdbPath == "" {
		return m, nil
	}
	m.trackerAdb = m.report.AdbPath
	return m, startTrackerCmd(m.report.AdbPath, m.toolEnv())
}

func (m *Model) ensureTrackerCmd() tea.Cmd {
	if !m.envChecked || !m.report.IsProject || m.report.AdbPath == "" || m.tracker != nil {
		return nil
	}
	m.trackerAdb = m.report.AdbPath
	return startTrackerCmd(m.report.AdbPath, m.toolEnv())
}

func (m *Model) refreshRunCmd() tea.Cmd {
	if !m.envChecked || !m.report.IsProject {
		return nil
	}
	if m.report.AdbPath == "" && m.report.EmulatorPath == "" {
		return nil
	}
	m.runRefreshGen++
	gen := m.runRefreshGen
	report := m.report
	home := m.homeDir
	env := m.toolEnv()

	return func() tea.Msg {
		msg := runRefreshMsg{gen: gen, names: map[string]string{}}
		if report.AdbPath != "" {
			if devices, err := run.ListDevices(report.AdbPath, env); err == nil {
				msg.devices = devices
				msg.devicesOK = true
				for _, device := range devices {
					if !device.Emulator() || !device.Ready() {
						continue
					}
					if name, err := run.AvdName(report.AdbPath, device.Serial, env); err == nil && name != "" {
						msg.names[device.Serial] = name
					}
				}
			}
		}
		if avds, err := run.ListAVDs(report.EmulatorPath, home, env); err == nil {
			msg.avds = avds
			msg.avdsOK = true
		}
		return msg
	}
}

func (m *Model) refreshRunState() tea.Cmd {
	if !m.envChecked {
		return nil
	}
	cmds := []tea.Cmd{m.refreshRunCmd(), m.ensureTrackerCmd()}
	return batchOrNil(cmds)
}

func (m Model) handleRunRefresh(msg runRefreshMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.runRefreshGen {
		return m, nil
	}
	if msg.devicesOK {
		m.setDevices(msg.devices)
	}
	if msg.avdsOK {
		m.avds = append([]run.AVD(nil), msg.avds...)
	}
	m.mergeAvdNames(msg.names)
	m.rebuildRunItems()
	if m.drawer == drawerDevice {
		if len(m.runTargets) == 0 {
			m.deviceCursor = 0
		} else {
			m.deviceCursor = clamp(m.deviceCursor, 0, len(m.runTargets)-1)
		}
	}
	return m, nil
}

func (m *Model) mergeAvdNames(names map[string]string) {
	if len(names) == 0 {
		return
	}
	if m.avdNames == nil {
		m.avdNames = map[string]string{}
	}
	for serial, name := range names {
		if name != "" {
			m.avdNames[serial] = name
		}
	}
}

func (m *Model) resolveAvdNamesCmd() tea.Cmd {
	if !m.envChecked || m.report.AdbPath == "" {
		return nil
	}
	var serials []string
	for _, device := range m.devices {
		if !device.Emulator() || !device.Ready() || m.avdNames[device.Serial] != "" {
			continue
		}
		serials = append(serials, device.Serial)
	}
	if len(serials) == 0 {
		return nil
	}
	adb := m.report.AdbPath
	env := m.toolEnv()
	return func() tea.Msg {
		names := map[string]string{}
		for _, serial := range serials {
			if name, err := run.AvdName(adb, serial, env); err == nil && name != "" {
				names[serial] = name
			}
		}
		return avdNamesMsg{names: names}
	}
}

func (m Model) handleAvdNames(msg avdNamesMsg) (tea.Model, tea.Cmd) {
	m.mergeAvdNames(msg.names)
	m.rebuildRunItems()
	return m, nil
}

func (m *Model) setDevices(devices []run.Device) {
	m.devices = append([]run.Device(nil), devices...)
	present := make(map[string]bool, len(devices))
	for _, device := range devices {
		present[device.Serial] = true
	}
	if m.avdNames == nil {
		m.avdNames = map[string]string{}
	}
	for serial := range m.avdNames {
		if !present[serial] {
			delete(m.avdNames, serial)
		}
	}
	m.rebuildRunItems()
}

func (m *Model) rebuildRunItems() {
	items := make([]runItem, 0, len(m.devices)+len(m.avds))
	runningAVDs := map[string]bool{}
	for _, device := range m.devices {
		item := runItem{
			kind:   runItemDevice,
			serial: device.Serial,
			avd:    m.avdNames[device.Serial],
			state:  device.State,
		}
		if item.avd != "" {
			runningAVDs[strings.ToLower(item.avd)] = true
		}
		items = append(items, item)
	}
	for _, avd := range m.avds {
		if runningAVDs[strings.ToLower(avd.Name)] {
			continue
		}
		items = append(items, runItem{kind: runItemAVD, avd: avd.Name})
	}

	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = m.runItemLabel(item)
	}
	previousKey := m.runSelKey
	m.runItems = labels
	m.runTargets = items

	selected := -1
	for i, item := range items {
		if item.key() == previousKey {
			selected = i
			break
		}
	}
	if selected == -1 {
		m.runSelManual = false
	}
	soleOnline := -1
	onlineCount := 0
	for i, item := range items {
		if item.kind == runItemDevice && item.state == "device" {
			onlineCount++
			soleOnline = i
		}
	}
	switch {
	case onlineCount == 1 && (!m.runSelManual || selected == -1):
		selected = soleOnline
	case selected == -1 && len(items) > 0:
		selected = 0
	}
	if selected == -1 {
		m.runSel = 0
		m.runSelKey = ""
		return
	}
	m.runSel = selected
	m.runSelKey = items[selected].key()
}

func (m Model) runItemLabel(item runItem) string {
	if item.kind == runItemAVD {
		return item.avd + " (AVD)"
	}
	name := item.serial
	if item.avd != "" {
		name = item.avd
	}
	switch item.state {
	case "device":
		if item.avd != "" || strings.HasPrefix(item.serial, "emulator-") {
			return name + " (emulator)"
		}
		return name + " (ready)"
	case "unauthorized":
		return name + " (unauthorized) · accept the debugging prompt"
	case "offline":
		return name + " (offline)"
	default:
		return name + " (" + item.state + ")"
	}
}

func (m *Model) syncRunSelKey() {
	if m.runSel >= 0 && m.runSel < len(m.runTargets) {
		m.runSelKey = m.runTargets[m.runSel].key()
	}
}

func (m *Model) setRunFailure(key targetKey, reason string) {
	m.ensureRunMaps()
	m.runStates[key] = &runState{
		status:  actionFailure,
		summary: reason,
	}
}

func (m *Model) ensureRunMaps() {
	if m.runStates == nil {
		m.runStates = map[targetKey]*runState{}
	}
	if m.desktopStates == nil {
		m.desktopStates = map[targetKey]*desktopState{}
	}
}

func (m *Model) setDesktopState(key targetKey, state *desktopState) {
	m.ensureRunMaps()
	m.desktopStates[key] = state
}

type desktopState struct {
	status     actionStatus
	summary    string
	duration   time.Duration
	stage      string
	showOutput bool
}

type desktopStartMsg struct {
	key targetKey
	run *run.Desktop
	err error
}

type desktopEventMsg struct {
	key   targetKey
	run   *run.Desktop
	event run.Event
	ok    bool
}

func startDesktopCmd(key targetKey, options run.DesktopOptions) tea.Cmd {
	return func() tea.Msg {
		desktop, err := run.StartDesktop(options)
		return desktopStartMsg{key: key, run: desktop, err: err}
	}
}

func waitDesktopCmd(key targetKey, desktop *run.Desktop) tea.Cmd {
	return func() tea.Msg {
		event, ok := desktop.Next()
		return desktopEventMsg{key: key, run: desktop, event: event, ok: ok}
	}
}

func cancelDesktopCmd(desktop *run.Desktop) tea.Cmd {
	return func() tea.Msg {
		desktop.Cancel()
		return nil
	}
}

func (m *Model) startRun() tea.Cmd {
	if !m.envChecked {
		return nil
	}
	target := m.selection
	if target.Platform == project.PlatformDesktop {
		return m.startDesktopRun(target)
	}
	key := keyForSelection(target)
	if !m.report.IsProject {
		m.setRunFailure(key, "Not an Android project")
		return nil
	}
	if ok, reason := m.report.RunReady(); !ok {
		m.setRunFailure(key, reason)
		return nil
	}
	if len(m.projectModel.Modules) == 0 {
		m.setRunFailure(key, "Sync first to discover the project")
		return nil
	}
	module, ok := m.selectedModule()
	if !ok {
		m.setRunFailure(key, "No Android application module")
		return nil
	}
	if !module.TargetCapabilities(target).Run {
		return nil
	}
	if target.Variant == "" {
		m.setRunFailure(key, "No build variant discovered")
		return nil
	}
	if m.runSel < 0 || m.runSel >= len(m.runTargets) {
		if len(m.runItems) == 0 {
			m.setRunFailure(key, "No device or AVD available")
		} else {
			m.setRunFailure(key, "No device or AVD selected")
		}
		return nil
	}
	item := m.runTargets[m.runSel]
	if item.kind == runItemDevice {
		switch item.state {
		case "device":
		case "unauthorized":
			m.setRunFailure(key, "Device unauthorized · accept the debugging prompt")
			return nil
		case "offline":
			m.setRunFailure(key, "Device offline")
			return nil
		default:
			m.setRunFailure(key, "Device "+item.state)
			return nil
		}
	} else if m.report.EmulatorPath == "" {
		m.setRunFailure(key, "emulator: Install emulator")
		return nil
	}

	m.freezeActions()
	m.running = true
	m.closeDrawer()
	m.blocker = nil
	m.taskPanel = panelRun
	m.syncRun = nil
	m.buildRun = nil
	m.runRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.activeKey = key
	m.output = nil
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	m.ensureRunMaps()
	m.runStates[key] = &runState{status: actionRunning, stage: "Preparing"}

	options := run.Options{
		Dir:          m.projectDir,
		GradlewPath:  m.report.GradlewPath,
		AdbPath:      m.report.AdbPath,
		EmulatorPath: m.report.EmulatorPath,
		Env:          m.toolEnv(),
		Target:       target,
	}
	if item.kind == runItemAVD {
		options.StartAVD = item.avd
	} else {
		options.Device = run.Device{Serial: item.serial, State: item.state}
	}
	log.Printf("start Run: target=%s:%s:%s device=%s avd=%s", target.Module, target.Platform, target.Variant, item.serial, item.avd)
	return tea.Batch(startRunCmd(panelRun, options), spinnerTickCmd())
}

func (m *Model) startDesktopRun(target project.Target) tea.Cmd {
	key := keyForSelection(target)
	if !m.report.IsProject {
		m.setDesktopState(key, &desktopState{status: actionFailure, summary: "Not an Android project"})
		return nil
	}
	if ok, reason := m.report.DesktopReady(); !ok {
		m.setDesktopState(key, &desktopState{status: actionFailure, summary: reason})
		return nil
	}
	if len(m.projectModel.Modules) == 0 {
		m.setDesktopState(key, &desktopState{status: actionFailure, summary: "Sync first to discover the project"})
		return nil
	}
	module, ok := m.selectedModule()
	if !ok || !module.TargetCapabilities(target).Run || !module.HasDesktop() {
		m.setDesktopState(key, &desktopState{status: actionFailure, summary: "No desktop target"})
		return nil
	}
	if m.desktopRun != nil {
		m.appendOutput("Desktop app is already running · esc to stop")
		return nil
	}
	javaPath := "java"
	if m.report.JDKHome != "" {
		javaPath = filepath.Join(m.report.JDKHome, "bin", "java")
	}

	m.freezeActions()
	m.running = true
	m.closeDrawer()
	m.blocker = nil
	m.taskPanel = panelRun
	m.syncRun = nil
	m.buildRun = nil
	m.runRun = nil
	m.desktopRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.activeKey = key
	m.desktopKey = key
	m.output = []string{"$ ./gradlew " + target.Module + ":llpDesktopInfo --console=plain"}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	m.setDesktopState(key, &desktopState{status: actionRunning, stage: "Preparing"})
	options := run.DesktopOptions{
		Dir:         m.projectDir,
		GradlewPath: m.report.GradlewPath,
		JavaPath:    javaPath,
		Env:         m.toolEnv(),
		Target:      target,
	}
	log.Printf("start Run: target=%s:%s desktop", target.Module, target.Platform)
	return tea.Batch(startDesktopCmd(key, options), spinnerTickCmd())
}

func startRunCmd(p panel, options run.Options) tea.Cmd {
	return func() tea.Msg {
		runner, err := run.Start(options)
		if err != nil {
			log.Printf("start %s failed: %v", actionName(p), err)
			return runStartFailedMsg{panel: p, err: err}
		}
		return runStartedMsg{panel: p, run: runner}
	}
}

func waitRunCmd(p panel, runner *run.Run) tea.Cmd {
	return func() tea.Msg {
		event, ok := runner.Next()
		return runEventMsg{panel: p, event: event, ok: ok}
	}
}

func cancelRunCmd(runner *run.Run) tea.Cmd {
	return func() tea.Msg {
		runner.Cancel()
		return nil
	}
}

func (m Model) handleDesktopStart(msg desktopStartMsg) (tea.Model, tea.Cmd) {
	if msg.key != m.activeKey || !m.running || m.taskPanel != panelRun {
		if msg.run != nil {
			return m, cancelDesktopCmd(msg.run)
		}
		return m, nil
	}
	if msg.err != nil {
		m.running = false
		m.frozenActions = nil
		m.cancelRequested = false
		m.endTask()
		m.setDesktopState(msg.key, &desktopState{status: actionFailure, summary: msg.err.Error()})
		m.appendOutput(msg.err.Error())
		m.finishOutput(false)
		return m, nil
	}
	m.desktopRun = msg.run
	cmds := []tea.Cmd{waitDesktopCmd(msg.key, msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelDesktopCmd(msg.run))
	}
	return m, batchOrNil(cmds)
}

func (m Model) handleDesktopEvent(msg desktopEventMsg) (tea.Model, tea.Cmd) {
	if msg.run == nil || m.desktopRun != msg.run {
		return m, nil
	}
	if !msg.ok {
		m.finishDesktop(msg.key, run.Result{Err: errors.New("desktop app closed unexpectedly")})
		return m, nil
	}
	switch msg.event.Kind {
	case run.EventOutput:
		m.appendOutput(msg.event.Line)
		return m, waitDesktopCmd(msg.key, msg.run)
	case run.EventStage:
		if m.running && m.taskPanel == panelRun && m.activeKey == msg.key {
			if state := m.desktopStates[msg.key]; state != nil {
				state.stage = msg.event.Stage.Label()
			}
		}
		return m, waitDesktopCmd(msg.key, msg.run)
	case run.EventStarted:
		if m.running && m.taskPanel == panelRun && m.activeKey == msg.key {
			m.running = false
			m.frozenActions = nil
			m.cancelRequested = false
			m.endTask()
		}
		m.setDesktopState(msg.key, &desktopState{status: actionRunning, stage: "Running"})
		return m, waitDesktopCmd(msg.key, msg.run)
	case run.EventFinished:
		if msg.event.Result != nil {
			m.finishDesktop(msg.key, *msg.event.Result)
		} else {
			m.finishDesktop(msg.key, run.Result{Err: errors.New("desktop app finished without result")})
		}
		return m, nil
	default:
		return m, waitDesktopCmd(msg.key, msg.run)
	}
}

func (m *Model) finishDesktop(key targetKey, res run.Result) {
	if m.running && m.taskPanel == panelRun && m.activeKey == key {
		m.running = false
		m.frozenActions = nil
		m.cancelRequested = false
		m.endTask()
	}
	if m.desktopRun != nil && m.desktopKey == key {
		m.desktopRun = nil
	}
	state := m.desktopStates[key]
	if state == nil {
		state = &desktopState{}
	}
	state.stage = ""
	state.showOutput = false
	state.duration = 0
	switch {
	case res.Canceled:
		state.status = actionCanceled
		state.summary = "Stopped"
		m.appendOutput("Stopped")
	case res.Err != nil:
		reason := res.Reason
		if reason == "" {
			reason = res.Err.Error()
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
		if !outputContains(m.output, res.Err.Error()) {
			m.appendOutput(res.Err.Error())
		}
	case res.ExitCode != 0 || res.Reason != "":
		reason := res.Reason
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
	default:
		state.status = actionSuccess
		state.duration = res.Duration
		state.summary = "Exited · " + shortDuration(res.Duration)
	}
	m.setDesktopState(key, state)
	m.finishOutput(state.status == actionSuccess)
}

func (m *Model) stopDesktop() {
	if m.desktopRun == nil {
		return
	}
	if state := m.desktopStates[m.desktopKey]; state != nil && state.status == actionRunning && !m.running {
		state.stage = "Stopping"
	}
	m.desktopRun.Cancel()
}

func (m Model) desktopRunning() bool {
	return m.desktopRun != nil && !m.running
}

func (m Model) handleRunStarted(msg runStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelRun || msg.panel != m.taskPanel {
		return m, cancelRunCmd(msg.run)
	}
	m.runRun = msg.run
	cmds := []tea.Cmd{waitRunCmd(msg.panel, msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelRunCmd(msg.run))
	}
	return m, batchOrNil(cmds)
}

func (m Model) handleRunStartFailed(msg runStartFailedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelRun || msg.panel != m.taskPanel {
		return m, nil
	}
	m.running = false
	m.frozenActions = nil
	m.runRun = nil
	m.cancelRequested = false
	m.endTask()
	m.setRunFailure(m.activeKey, msg.err.Error())
	m.appendOutput(msg.err.Error())
	m.finishOutput(false)
	cmd := m.refreshAfterRun()
	return m, cmd
}

func (m Model) handleRunEvent(msg runEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelRun || msg.panel != m.taskPanel || m.runRun == nil {
		return m, nil
	}
	if !msg.ok {
		m.finishRun(run.Result{Err: errors.New("run closed unexpectedly")})
		cmd := m.refreshAfterRun()
		return m, cmd
	}
	switch msg.event.Kind {
	case run.EventOutput:
		m.appendOutput(msg.event.Line)
		return m, waitRunCmd(msg.panel, m.runRun)
	case run.EventStage:
		m.ensureRunMaps()
		if m.runStates[m.activeKey] == nil {
			m.runStates[m.activeKey] = &runState{status: actionRunning}
		}
		m.runStates[m.activeKey].stage = msg.event.Stage.Label()
		return m, waitRunCmd(msg.panel, m.runRun)
	case run.EventFinished:
		if msg.event.Result != nil {
			m.finishRun(*msg.event.Result)
		} else {
			m.finishRun(run.Result{Err: errors.New("run finished without result")})
		}
		cmd := m.refreshAfterRun()
		return m, cmd
	default:
		return m, waitRunCmd(msg.panel, m.runRun)
	}
}

func (m *Model) finishRun(res run.Result) {
	m.running = false
	m.frozenActions = nil
	m.runRun = nil
	m.cancelRequested = false
	m.endTask()
	key := m.activeKey
	log.Printf("task Run finished: exit=%d canceled=%v duration=%v err=%v", res.ExitCode, res.Canceled, res.Duration, res.Err)
	m.ensureRunMaps()
	state := m.runStates[key]
	if state == nil {
		state = &runState{}
	}
	state.stage = ""
	state.showOutput = false
	state.duration = 0

	switch {
	case res.Canceled:
		state.status = actionCanceled
		state.summary = "Canceled"
		m.appendOutput("Canceled")
	case res.Err != nil:
		reason := res.Reason
		if reason == "" {
			reason = res.Err.Error()
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
		if !outputContains(m.output, res.Err.Error()) {
			m.appendOutput(res.Err.Error())
		}
	case res.ExitCode != 0 || res.Reason != "":
		reason := failureReason(m.output)
		if reason == "" {
			reason = res.Reason
		}
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
	default:
		state.status = actionSuccess
		state.duration = res.Duration
		state.summary = "Launched · " + shortDuration(res.Duration)
	}
	m.runStates[key] = state
	m.finishOutput(state.status == actionSuccess)
}

func outputContains(lines []string, text string) bool {
	for _, line := range lines {
		if strings.TrimSpace(line) == strings.TrimSpace(text) {
			return true
		}
	}
	return false
}

func (m *Model) refreshAfterRun() tea.Cmd {
	return m.refreshRunState()
}

func (m Model) runStatusLines(state *runState) []string {
	if state == nil {
		return nil
	}
	switch state.status {
	case actionRunning:
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		label := state.stage
		if label == "" {
			label = "Running"
		}
		return []string{AccentText.Render(frame + " " + sanitizeText(label) + "…")}
	case actionSuccess:
		return []string{CheckOK.Render("✓") + Fill.Render(" ") + PanelText.Render(sanitizeText(state.summary))}
	case actionFailure:
		lines := []string{CheckFail.Render("✗") + Fill.Render(" ") + PanelText.Render(sanitizeText(state.summary))}
		if state.showOutput {
			lines = append(lines, Hint.Render("See Output"))
		}
		return lines
	case actionCanceled:
		return []string{Hint.Render("■ " + sanitizeText(state.summary))}
	}
	return nil
}

func (m Model) desktopStatusLines(state *desktopState) []string {
	if state == nil {
		return nil
	}
	lines := []string{PanelText.Render(m.moduleName(m.selection.Module) + " · Desktop")}
	switch state.status {
	case actionRunning:
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		label := state.stage
		if label == "" {
			label = "Running"
		}
		lines = append(lines, AccentText.Render(frame+" "+sanitizeText(label)+"…"))
		if !m.running {
			lines = append(lines, Hint.Render("esc stop app"))
		}
	case actionSuccess:
		lines = append(lines, CheckOK.Render("✓")+Fill.Render(" ")+PanelText.Render(sanitizeText(state.summary)))
	case actionFailure:
		lines = append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render(sanitizeText(state.summary)))
		if state.showOutput {
			lines = append(lines, Hint.Render("See Output"))
		}
	case actionCanceled:
		lines = append(lines, Hint.Render("■ "+sanitizeText(state.summary)))
	}
	return lines
}

func (m Model) runPreconditionHint() string {
	if !m.envChecked {
		return ""
	}
	if !m.report.IsProject {
		return "Not an Android project"
	}
	if ok, reason := m.report.RunReady(); !ok {
		return reason
	}
	return ""
}

func (m Model) desktopPreconditionHint() string {
	if !m.envChecked {
		return ""
	}
	if !m.report.IsProject {
		return "Not an Android project"
	}
	if ok, reason := m.report.DesktopReady(); !ok {
		return reason
	}
	return ""
}

func (m Model) runPanelDisplayLines() []string {
	if m.selection.Platform == project.PlatformDesktop {
		if state := m.desktopStates[keyForSelection(m.selection)]; state != nil {
			return m.desktopStatusLines(state)
		}
		lines := []string{PanelText.Render(m.moduleName(m.selection.Module) + " · Desktop"), Hint.Render("Not running")}
		if hint := m.desktopPreconditionHint(); hint != "" {
			lines = append(lines, Hint.Render(hint))
		}
		return lines
	}
	var lines []string
	if len(m.runItems) == 0 {
		lines = append(lines, Hint.Render("No devices yet"))
		if hint := m.runPreconditionHint(); hint != "" {
			lines = append(lines, Hint.Render(hint))
		}
	} else {
		lines = renderList(m.runItems, m.runSel, m.drawer == drawerDevice)
	}
	lines = append(lines, m.runStatusLines(m.runStates[keyForSelection(m.selection)])...)
	return lines
}

func renderList(items []string, selected int, focused bool) []string {
	marker := Hint
	if focused {
		marker = AccentText
	}
	lines := make([]string, len(items))
	for i, item := range items {
		item = sanitizeText(item)
		if i == selected {
			lines[i] = marker.Render("▸") + Fill.Render(" ") + SelectedItem.Render(item)
		} else {
			lines[i] = Fill.Render("  ") + PanelText.Render(item)
		}
	}
	return lines
}

func runPanelLines(m Model) ([]string, int) {
	lines := m.runPanelDisplayLines()
	if len(m.runItems) == 0 {
		return lines, -1
	}
	return lines, m.runSel
}
