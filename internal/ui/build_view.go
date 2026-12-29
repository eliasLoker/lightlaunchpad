package ui

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type buildState struct {
	status     actionStatus
	summary    string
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
		m.setBuildFailure(key, "Not an Android project")
		m.buildScroll = 0
		return nil
	}
	if ok, reason := m.report.SyncReady(); !ok {
		m.setBuildFailure(key, reason)
		m.buildScroll = 0
		return nil
	}
	if len(m.projectModel.Modules) == 0 {
		m.setBuildFailure(key, "Sync first to discover the project")
		m.buildScroll = 0
		return nil
	}
	module, ok := m.selectedModule()
	if !ok {
		m.setBuildFailure(key, "No Android application module")
		m.buildScroll = 0
		return nil
	}
	if !module.Capabilities.Build {
		return nil
	}
	if target.Variant == "" {
		m.setBuildFailure(key, "No build variant discovered")
		m.buildScroll = 0
		return nil
	}

	m.running = true
	m.pickerOpen = false
	m.buildScroll = 0
	m.taskPanel = panelBuild
	m.syncRun = nil
	m.buildRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.activeKey = key
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = &buildState{status: actionRunning}
	m.output = []string{"$ " + build.CommandLine(target)}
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
	m.buildRun = nil
	m.cancelRequested = false
	m.buildScroll = 0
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
	return m, nil
}

func (m Model) handleBuildEvent(msg buildEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelBuild || msg.panel != m.taskPanel || m.buildRun == nil {
		return m, nil
	}
	if !msg.ok {
		m.finishBuild(runner.Result{Err: fmt.Errorf("build closed unexpectedly")})
		return m, nil
	}
	switch msg.event.Kind {
	case runner.KindLine:
		m.appendOutput(msg.event.Line)
		return m, waitBuildCmd(msg.panel, m.buildRun)
	case runner.KindExited:
		m.finishBuild(msg.event.Result)
		return m, nil
	default:
		return m, waitBuildCmd(msg.panel, m.buildRun)
	}
}

func (m *Model) finishBuild(res runner.Result) {
	m.running = false
	m.buildRun = nil
	m.cancelRequested = false
	m.buildScroll = 0
	key := m.activeKey
	log.Printf("task Build finished: exit=%d canceled=%v duration=%v err=%v", res.ExitCode, res.Canceled, res.Duration, res.Err)

	state := m.buildStates[key]
	if state == nil {
		state = &buildState{}
	}
	delete(m.buildStates, key)
	state.showOutput = false

	switch {
	case res.Canceled:
		state.status = actionCanceled
		state.summary = "Canceled"
		m.appendOutput("Canceled")
	case res.Err != nil:
		state.status = actionFailure
		state.summary = res.Err.Error()
		state.showOutput = true
		m.appendOutput(res.Err.Error())
	case res.ExitCode != 0:
		reason := failureReason(m.output)
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		state.status = actionFailure
		state.summary = reason
		state.showOutput = true
	default:
		state.status = actionSuccess
		state.summary = "Built · " + shortDuration(res.Duration)
	}
	if m.buildStates == nil {
		m.buildStates = map[targetKey]*buildState{}
	}
	m.buildStates[key] = state
	m.activeKey = key
}

func (m Model) selectedBuildState() *buildState {
	if m.running && m.taskPanel == panelBuild {
		if state := m.buildStates[m.activeKey]; state != nil {
			return state
		}
	}
	return m.buildStates[keyForSelection(m.selection)]
}

func buildPanelLines(m Model) []string {
	if module, ok := m.selectedModule(); ok && module.Kind == project.KindDesktopApp {
		return []string{Hint.Render(unsupportedReason(module.Kind))}
	}
	if m.selection.Module == "" {
		lines := []string{Hint.Render("No target")}
		if state := m.selectedBuildState(); state != nil && state.status == actionFailure {
			return append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render(state.summary))
		}
		if len(m.projectModel.Modules) == 0 {
			return append(lines, Hint.Render("Sync first to discover the project"))
		}
		return append(lines, Hint.Render("No Android application module"))
	}
	variant := displayVariant(m.selection.Variant)
	if module, ok := m.selectedModule(); ok && module.Kind != project.KindAndroidApp {
		variant = "—"
	}
	lines := []string{PanelText.Render(m.moduleName(m.selection.Module) + " · " + variant)}
	discovered := len(m.projectModel.Modules) > 0
	state := m.selectedBuildState()
	if !discovered && (state == nil || state.status == actionIdle) {
		return append(lines, Hint.Render("Sync first to discover the project"))
	}
	if state == nil || state.status == actionIdle {
		return append(lines, Hint.Render("Not built yet"))
	}
	switch state.status {
	case actionRunning:
		frame := spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
		lines = append(lines, AccentText.Render(frame+" Building…"))
	case actionSuccess:
		lines = append(lines, CheckOK.Render("✓")+Fill.Render(" ")+PanelText.Render(state.summary))
	case actionFailure:
		lines = append(lines, CheckFail.Render("✗")+Fill.Render(" ")+PanelText.Render(state.summary))
		if state.showOutput {
			lines = append(lines, Hint.Render("See Output"))
		}
	case actionCanceled:
		lines = append(lines, Hint.Render("■ "+state.summary))
	default:
		lines = append(lines, Hint.Render("Not built yet"))
	}
	return lines
}

func renderBuildPanel(m Model, width, height int) string {
	lines := buildPanelLines(m)
	innerH := panelInnerH(height)
	win := windowLines(lines, m.buildScroll, innerH)
	return renderPanel(panelView{
		title:   "Build",
		lines:   win.lines,
		focused: m.focus == areaBuild,
		above:   win.above,
		below:   win.below,
	}, width, height)
}
