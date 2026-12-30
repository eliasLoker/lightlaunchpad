package ui

import (
	"fmt"
	"log"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type buildState struct {
	status     actionStatus
	summary    string
	duration   time.Duration
	showOutput bool
}

func (m *Model) setBuildFailure(key targetKey, reason string) {
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = &buildState{
		status:  actionFailure,
		summary: reason,
	}
}

func (m *Model) startBuild() tea.Cmd {
	if !m.envChecked {
		return nil
	}
	target := m.selection
	key := keyForSelection(target)
	if !m.report.IsProject {
		m.setBuildFailure(key, reasonNotAndroidProject)
		return nil
	}
	if ok, reason := m.gradleReady(target.Platform); !ok {
		m.setBuildFailure(key, reason)
		return nil
	}
	if len(m.projectModel.Modules) == 0 {
		m.setBuildFailure(key, reasonSyncFirst)
		return nil
	}
	module, ok := m.selectedModule()
	if !ok {
		m.setBuildFailure(key, reasonNoAndroidAppModule)
		return nil
	}
	if !module.TargetCapabilities(target).Build {
		return nil
	}
	if target.Platform == project.PlatformAndroid && target.Variant == "" {
		m.setBuildFailure(key, reasonNoBuildVariant)
		return nil
	}

	m.freezeActions()
	m.running = true
	m.closeDrawer()
	m.blocker = nil
	m.taskPanel = panelBuild
	m.syncRun = nil
	m.buildRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.activeKey = key
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = &buildState{status: actionRunning}
	m.output = []string{"$ " + build.CommandLine(target)}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	return tea.Batch(startBuildCmd(panelBuild, m.report, m.projectDir, target), spinnerTickCmd())
}

func (m Model) handleBuildStarted(msg buildStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelBuild || msg.panel != m.taskPanel {
		return m, cancelBuildCmd(msg.run)
	}
	m.buildRun = msg.run
	cmds := []tea.Cmd{waitBuildCmd(msg.panel, msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelBuildCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleBuildStartFailed(msg buildStartFailedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelBuild || msg.panel != m.taskPanel {
		return m, nil
	}
	m.running = false
	m.frozenActions = nil
	m.buildRun = nil
	m.cancelRequested = false
	m.endTask()
	summary := msg.err.Error()
	key := m.activeKey
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = &buildState{
		status:  actionFailure,
		summary: summary,
	}
	m.activeKey = key
	m.appendOutput(summary)
	m.finishOutput(false)
	return m, m.completionSound(actionFailure)
}

func (m Model) handleBuildEvent(msg buildEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelBuild || msg.panel != m.taskPanel || m.buildRun == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishBuild(runner.Result{Err: fmt.Errorf(errBuildClosedUnexpectedly)})
	}
	switch msg.event.Kind {
	case runner.KindLine:
		m.appendOutput(msg.event.Line)
		return m, waitBuildCmd(msg.panel, m.buildRun)
	case runner.KindExited:
		return m, m.finishBuild(msg.event.Result)
	default:
		return m, waitBuildCmd(msg.panel, m.buildRun)
	}
}

func (m *Model) finishBuild(res runner.Result) tea.Cmd {
	m.running = false
	m.frozenActions = nil
	m.buildRun = nil
	m.cancelRequested = false
	m.endTask()
	key := m.activeKey
	log.Printf("task Build finished: exit=%d canceled=%v duration=%v err=%v", res.ExitCode, res.Canceled, res.Duration, res.Err)

	state := m.buildStates[key]
	if state == nil {
		state = &buildState{}
	}
	delete(m.buildStates, key)
	state.showOutput = false
	state.duration = 0

	switch {
	case res.Canceled:
		state.status = actionCanceled
		state.summary = buildCanceledSummary
		m.appendOutput(buildCanceledSummary)
	case res.Err != nil:
		state.status = actionFailure
		state.summary = res.Err.Error()
		state.showOutput = true
		m.appendOutput(res.Err.Error())
	case res.ExitCode != 0:
		reason := failureReason(m.output)
		if reason == "" {
			reason = exitCodeReason(res.ExitCode)
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
	default:
		state.status = actionSuccess
		state.duration = res.Duration
		state.summary = buildSuccessSummary(res.Duration)
	}
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = state
	m.activeKey = key
	m.finishOutput(state.status == actionSuccess)
	return m.completionSound(state.status)
}
