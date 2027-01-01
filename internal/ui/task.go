package ui

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
	"lightlaunchpad/internal/sync"
)

type envMsg struct {
	report android.Report
	token  int
}

func detectEnvCmd(dir, home string, token int) tea.Cmd {
	return func() tea.Msg {
		return envMsg{report: android.Detect(dir, home, android.OSEnv()), token: token}
	}
}

type actionStatus int

const (
	actionIdle actionStatus = iota
	actionRunning
	actionSuccess
	actionFailure
	actionCanceled
)

type taskStartedMsg struct {
	panel panel
	run   *sync.Run
}

type taskStartFailedMsg struct {
	panel panel
	err   error
}

type syncEventMsg struct {
	panel panel
	event sync.Event
	ok    bool
}

type buildStartedMsg struct {
	panel panel
	run   *build.Run
}

type buildStartFailedMsg struct {
	panel panel
	err   error
}

type buildEventMsg struct {
	panel panel
	event runner.Event
	ok    bool
}

type spinnerTickMsg struct{}

const spinnerInterval = 120 * time.Millisecond

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func spinnerTickCmd() tea.Cmd {
	return tea.Tick(spinnerInterval, func(time.Time) tea.Msg {
		return spinnerTickMsg{}
	})
}

func startSyncCmd(p panel, report android.Report, dir string, target project.Target, refreshDependencies bool) tea.Cmd {
	return func() tea.Msg {
		run, err := sync.Start(sync.Options{
			Dir:                 dir,
			GradlewPath:         report.GradlewPath,
			Env:                 android.GradleEnv(report, os.Environ()),
			Target:              target,
			RefreshDependencies: refreshDependencies,
		})
		if err != nil {
			log.Printf("start %s failed: %v", actionName(p), err)
			return taskStartFailedMsg{panel: p, err: err}
		}
		log.Printf("start %s: target=%s:%s:%s", actionName(p), target.Module, target.Platform, target.Variant)
		return taskStartedMsg{panel: p, run: run}
	}
}

func waitSyncCmd(p panel, run *sync.Run) tea.Cmd {
	return func() tea.Msg {
		event, ok := run.Next()
		return syncEventMsg{panel: p, event: event, ok: ok}
	}
}

func cancelSyncCmd(run *sync.Run) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func startBuildCmd(p panel, report android.Report, dir string, target project.Target) tea.Cmd {
	return func() tea.Msg {
		run, err := build.Start(build.Options{
			Dir:         dir,
			GradlewPath: report.GradlewPath,
			Env:         android.GradleEnv(report, os.Environ()),
			Target:      target,
		})
		if err != nil {
			log.Printf("start %s failed: %v", actionName(p), err)
			return buildStartFailedMsg{panel: p, err: err}
		}
		log.Printf("start %s: target=%s:%s:%s", actionName(p), target.Module, target.Platform, target.Variant)
		return buildStartedMsg{panel: p, run: run}
	}
}

func waitBuildCmd(p panel, run *build.Run) tea.Cmd {
	return func() tea.Msg {
		event, ok := run.Next()
		return buildEventMsg{panel: p, event: event, ok: ok}
	}
}

func cancelBuildCmd(run *build.Run) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func actionName(p panel) string {
	switch p {
	case panelSync:
		return actionSyncName
	case panelBuild:
		return actionBuildName
	case panelRun:
		return actionRunName
	case panelPreviewScan:
		return actionScanPreviewsName
	case panelPreviewRender:
		return actionRenderPreviewName
	case panelCreate:
		return createTitle
	case panelTestsRun:
		return actionTestsName
	case panelDaemon:
		return actionStopDaemonName
	case panelADBCapture:
		return adbCaptureTaskName
	}
	return ""
}

func (m *Model) setTargetFailure(key targetKey, reason string, refresh bool) {
	if m.targetStates == nil {
		m.targetStates = map[targetKey]*targetState{}
	}
	action := actionSync
	if refresh {
		action = actionRefresh
	}
	m.targetStates[key] = &targetState{
		status:  actionFailure,
		summary: reason,
		action:  action,
		phases:  pendingPhaseResults(),
	}
	if refresh {
		m.setRefreshResult(key, actionFailure, reason, 0)
	}
}

func (m *Model) setRefreshResult(key targetKey, status actionStatus, summary string, duration time.Duration) {
	if m.refreshStates == nil {
		m.refreshStates = map[targetKey]*refreshState{}
	}
	m.refreshStates[key] = &refreshState{status: status, summary: summary, duration: duration}
}

func (m Model) currentTime() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func (m *Model) beginTask() {
	m.projectCreated = false
	m.taskStarted = m.currentTime()
	m.taskElapsed = 0
}

func (m *Model) endTask() {
	m.taskStarted = time.Time{}
	m.taskElapsed = 0
}

func (m *Model) updateTaskElapsed() {
	if m.taskStarted.IsZero() {
		m.taskElapsed = 0
		return
	}
	if elapsed := m.currentTime().Sub(m.taskStarted); elapsed > 0 {
		m.taskElapsed = elapsed
		return
	}
	m.taskElapsed = 0
}

func (m Model) gradleReady(platform project.Platform) (bool, string) {
	if platform == project.PlatformDesktop {
		return m.report.DesktopReady()
	}
	return m.report.SyncReady()
}

func (m Model) gradleReadyForTarget(target project.Target) (bool, string) {
	if m.projectModel.TargetValid(target) {
		return m.gradleReady(target.Platform)
	}
	return m.report.GradleReady()
}

func (m *Model) startSync() tea.Cmd {
	return m.startSyncTask(false)
}

func (m *Model) startRefreshDependencies() tea.Cmd {
	return m.startSyncTask(true)
}

func (m *Model) startSyncTask(refreshDependencies bool) tea.Cmd {
	if !m.envChecked || m.running {
		return nil
	}
	target := m.selection
	key := keyForSelection(target)
	if !m.report.IsProject {
		m.setTargetFailure(key, reasonNotAndroidProject, refreshDependencies)
		return nil
	}
	if ok, reason := m.gradleReadyForTarget(target); !ok {
		m.setTargetFailure(key, reason, refreshDependencies)
		return nil
	}
	if module, ok := m.selectedModule(); ok && !module.TargetCapabilities(target).Sync {
		return nil
	}

	m.freezeActions()
	m.running = true
	m.closeDrawer()
	m.blocker = nil
	m.taskPanel = panelSync
	m.syncRefresh = refreshDependencies
	m.syncRun = nil
	m.buildRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.activeKey = key
	if m.targetStates == nil {
		m.targetStates = map[targetKey]*targetState{}
	}
	action := actionSync
	if refreshDependencies {
		action = actionRefresh
	}
	m.targetStates[key] = &targetState{
		status: actionRunning,
		action: action,
		phases: initialPhaseResults(),
	}
	if refreshDependencies {
		m.setRefreshResult(key, actionRunning, "", 0)
	}
	command := "$ ./gradlew llpSync --console=plain"
	if refreshDependencies {
		command += " --refresh-dependencies"
	}
	m.output = []string{command}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	return tea.Batch(startSyncCmd(panelSync, m.report, m.projectDir, target, refreshDependencies), spinnerTickCmd())
}

func (m *Model) cancelTask() tea.Cmd {
	if !m.running {
		return nil
	}
	if m.taskPanel == panelDaemon {
		if m.daemonRun == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelDaemonCmd(m.daemonRun)
	}
	if m.taskPanel == panelRun {
		if m.runRun == nil {
			if m.desktopRun != nil {
				return cancelDesktopCmd(m.desktopRun)
			}
			m.cancelRequested = true
			return nil
		}
		return cancelRunCmd(m.runRun)
	}
	if m.taskPanel == panelBuild {
		if m.buildRun == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelBuildCmd(m.buildRun)
	}
	if m.taskPanel == panelTestsRun {
		if m.testRun == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelTestsRunCmd(m.testRun)
	}
	if m.taskPanel == panelPreviewScan {
		if m.previewScan == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelScanCmd(m.previewScan)
	}
	if m.taskPanel == panelPreviewRender {
		if m.previewRender == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelRenderCmd(m.previewRender)
	}
	if m.taskPanel == panelCreate {
		if m.createRun == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelCreateCmd(m.createRun)
	}
	if m.taskPanel == panelADBCapture {
		if m.adbCapture == nil {
			m.cancelRequested = true
			return nil
		}
		return cancelADBCaptureCmd(m.adbCapture)
	}
	if m.syncRun == nil {
		m.cancelRequested = true
		return nil
	}
	return cancelSyncCmd(m.syncRun)
}

func normalizeOutputLine(line string) string {
	if !strings.ContainsRune(line, '\r') {
		return line
	}
	last := ""
	for _, part := range strings.Split(line, "\r") {
		if part != "" {
			last = part
		}
	}
	return last
}

func (m *Model) appendOutput(line string) {
	m.output = append(m.output, normalizeOutputLine(line))
	if len(m.output) > maxOutputLines {
		drop := len(m.output) - maxOutputLines
		m.output = m.output[drop:]
		m.outputScroll = max(m.outputScroll-drop, 0)
	}
}

func (m *Model) moveActiveState(newKey targetKey) {
	if newKey == m.activeKey {
		return
	}
	if state := m.targetStates[m.activeKey]; state != nil && state.status == actionRunning {
		if m.targetStates == nil {
			m.targetStates = map[targetKey]*targetState{}
		}
		m.targetStates[newKey] = state
		delete(m.targetStates, m.activeKey)
	}
	m.activeKey = newKey
}

func (m *Model) applyDiscoveredModel(model project.Model) {
	m.projectModel = model
	if m.running {
		return
	}
	m.selection = project.ReconcileSelection(model, m.selection, m.remembered)
	if m.selection.Module != "" {
		if m.remembered == nil {
			m.remembered = map[string]project.Target{}
		}
		m.remembered[m.selection.Module] = m.selection
	}
}

func (m *Model) applyEventTarget(target project.Target) {
	if target.Module == "" {
		return
	}
	m.selection = target
	if target.Module != "" {
		if m.remembered == nil {
			m.remembered = map[string]project.Target{}
		}
		m.remembered[target.Module] = target
	}
	if m.running {
		m.moveActiveState(keyForSelection(target))
	}
}

func (m *Model) applyPhaseUpdate(update sync.PhaseUpdate) {
	if !m.running {
		return
	}
	state := m.targetStates[m.activeKey]
	if state == nil {
		state = &targetState{status: actionRunning, phases: pendingPhaseResults()}
		m.targetStates[m.activeKey] = state
	}
	if len(state.phases) == 0 {
		state.phases = pendingPhaseResults()
	}
	for i := range state.phases {
		if state.phases[i].Phase != update.Phase {
			continue
		}
		state.phases[i].Status = update.Status
		state.phases[i].Count = update.Count
		return
	}
	state.phases = append(state.phases, sync.PhaseResult{Phase: update.Phase, Status: update.Status, Count: update.Count})
}

func (m *Model) finishSync(res sync.Result) tea.Cmd {
	p := m.taskPanel
	m.running = false
	m.frozenActions = nil
	m.syncRun = nil
	m.cancelRequested = false
	m.endTask()
	refreshed := p == panelSync && m.syncRefresh
	m.syncRefresh = false
	log.Printf("task %s finished: exit=%d canceled=%v noTarget=%v duration=%v err=%v", actionName(p), res.ExitCode, res.Canceled, res.NoTarget, res.Duration, res.Err)

	if len(res.Model.Modules) > 0 {
		m.projectModel = res.Model
	}
	if res.Target.Module != "" {
		m.selection = res.Target
		if m.remembered == nil {
			m.remembered = map[string]project.Target{}
		}
		m.remembered[res.Target.Module] = res.Target
	} else if len(res.Model.Modules) > 0 {
		m.selection = project.ReconcileSelection(m.projectModel, m.selection, m.remembered)
	}

	finalKey := keyForSelection(m.selection)
	if res.Target.Module == "" && m.selection.Module == "" {
		finalKey = m.activeKey
	}
	state := m.targetStates[m.activeKey]
	if state == nil {
		state = &targetState{}
	}
	delete(m.targetStates, m.activeKey)
	if len(res.Phases) > 0 {
		state.phases = res.Phases
	} else if len(state.phases) == 0 {
		state.phases = pendingPhaseResults()
	}
	state.failedPhase = res.FailedPhase
	state.action = actionSync
	if refreshed {
		state.action = actionRefresh
	}
	state.duration = 0

	switch {
	case res.Canceled:
		state.status = actionCanceled
		state.summary = syncCanceledSummary
		m.appendOutput(syncCanceledSummary)
	case res.Err != nil:
		reason := res.Reason
		if reason == "" {
			reason = res.Err.Error()
		}
		state.status = actionFailure
		state.summary = reason
		m.appendOutput(res.Err.Error())
	case res.NoTarget || !res.Succeeded || res.ExitCode != 0:
		reason := res.Reason
		if reason == "" {
			if res.ExitCode != 0 {
				reason = exitCodeReason(res.ExitCode)
			} else {
				reason = syncFailedReason
			}
		}
		state.status = actionFailure
		state.summary = reason
	default:
		state.status = actionSuccess
		state.duration = res.Duration
		state.summary = syncSuccessSummary(res.Duration)
		if refreshed {
			state.summary = syncRefreshedSummary(res.Duration)
		}
	}
	if m.targetStates == nil {
		m.targetStates = map[targetKey]*targetState{}
	}
	m.targetStates[finalKey] = state
	m.activeKey = finalKey
	if refreshed {
		m.setRefreshResult(finalKey, state.status, state.summary, state.duration)
	}
	m.finishOutput(state.status == actionSuccess)
	sound := m.completionSound(state.status)
	if state.status == actionSuccess {
		m.testState.discoveryVisible = true
		discovery := m.startTestsDiscovery()
		if sound == nil {
			return discovery
		}
		return tea.Batch(sound, discovery)
	}
	return sound
}

func (m Model) handleTaskStarted(msg taskStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel {
		return m, cancelSyncCmd(msg.run)
	}
	m.syncRun = msg.run
	cmds := []tea.Cmd{waitSyncCmd(msg.panel, msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelSyncCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleTaskStartFailed(msg taskStartFailedMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel {
		return m, nil
	}
	m.running = false
	m.frozenActions = nil
	m.syncRun = nil
	refreshed := msg.panel == panelSync && m.syncRefresh
	m.syncRefresh = false
	m.cancelRequested = false
	m.endTask()
	summary := msg.err.Error()
	key := m.activeKey
	action := actionSync
	if refreshed {
		action = actionRefresh
	}
	state := &targetState{
		status:  actionFailure,
		summary: summary,
		action:  action,
		phases:  pendingPhaseResults(),
	}
	if m.targetStates == nil {
		m.targetStates = map[targetKey]*targetState{}
	}
	delete(m.targetStates, m.activeKey)
	m.targetStates[key] = state
	m.activeKey = key
	if refreshed {
		m.setRefreshResult(key, actionFailure, summary, 0)
	}
	m.appendOutput(summary)
	m.finishOutput(false)
	return m, m.completionSound(actionFailure)
}

func (m Model) handleSyncEvent(msg syncEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel || m.syncRun == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishSync(sync.Result{Err: errors.New(errSyncClosedUnexpectedly)})
	}
	switch msg.event.Kind {
	case sync.EventOutput:
		m.appendOutput(msg.event.Line)
		return m, waitSyncCmd(msg.panel, m.syncRun)
	case sync.EventPhase:
		m.applyPhaseUpdate(msg.event.Phase)
		return m, waitSyncCmd(msg.panel, m.syncRun)
	case sync.EventModel:
		m.applyDiscoveredModel(msg.event.Model)
		return m, waitSyncCmd(msg.panel, m.syncRun)
	case sync.EventTarget:
		m.applyEventTarget(msg.event.Target)
		return m, waitSyncCmd(msg.panel, m.syncRun)
	case sync.EventFinished:
		if msg.event.Result != nil {
			return m, m.finishSync(*msg.event.Result)
		}
		return m, m.finishSync(sync.Result{Err: errors.New(errSyncFinishedNoResult)})
	default:
		return m, waitSyncCmd(msg.panel, m.syncRun)
	}
}
