package ui

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
)

type envMsg struct {
	report android.Report
}

func detectEnvCmd(dir, home string) tea.Cmd {
	return func() tea.Msg {
		return envMsg{report: android.Detect(dir, home, android.OSEnv())}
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

type actionState struct {
	status  actionStatus
	summary string
}

type taskStartedMsg struct {
	panel   panel
	session *runner.Session
}

type taskStartFailedMsg struct {
	panel panel
	err   error
}

type taskEventMsg struct {
	panel panel
	event runner.Event
}

type taskClosedMsg struct {
	panel panel
}

type spinnerTickMsg struct{}

const spinnerInterval = 120 * time.Millisecond

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func spinnerTickCmd() tea.Cmd {
	return tea.Tick(spinnerInterval, func(time.Time) tea.Msg {
		return spinnerTickMsg{}
	})
}

func startTaskCmd(p panel, report android.Report, dir string) tea.Cmd {
	return func() tea.Msg {
		spec := runner.Spec{
			Name: actionName(p),
			Path: report.GradlewPath,
			Args: []string{"help", "--console=plain"},
			Dir:  dir,
			Env:  android.GradleEnv(report, os.Environ()),
		}
		log.Printf("start %s: %s %s", spec.Name, spec.Path, strings.Join(spec.Args, " "))
		session, err := runner.Start(spec)
		if err != nil {
			log.Printf("start %s failed: %v", spec.Name, err)
			return taskStartFailedMsg{panel: p, err: err}
		}
		return taskStartedMsg{panel: p, session: session}
	}
}

func waitTaskCmd(p panel, s *runner.Session) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-s.Events()
		if !ok {
			return taskClosedMsg{panel: p}
		}
		return taskEventMsg{panel: p, event: ev}
	}
}

func cancelSessionCmd(s *runner.Session) tea.Cmd {
	return func() tea.Msg {
		s.Cancel()
		return nil
	}
}

func drainSessionCmd(s *runner.Session) tea.Cmd {
	return func() tea.Msg {
		for range s.Events() {
		}
		return nil
	}
}

func actionName(p panel) string {
	switch p {
	case panelSync:
		return "Sync"
	case panelBuild:
		return "Build"
	case panelRun:
		return "Run"
	}
	return ""
}

func actionVerb(p panel) string {
	switch p {
	case panelSync:
		return "Syncing…"
	case panelBuild:
		return "Building…"
	case panelRun:
		return "Running…"
	}
	return ""
}

func successSummary(p panel, d time.Duration) string {
	switch p {
	case panelSync:
		return "Synced · " + shortDuration(d)
	case panelBuild:
		return "Built · " + shortDuration(d)
	case panelRun:
		return "Launched · " + shortDuration(d)
	}
	return shortDuration(d)
}

func (m *Model) startAction(p panel) tea.Cmd {
	if m.running || p != panelSync {
		return nil
	}
	if !m.envChecked {
		return nil
	}
	if !m.report.IsProject {
		return nil
	}
	if ok, reason := m.report.SyncReady(); !ok {
		m.states[p] = actionState{status: actionFailure, summary: reason}
		m.syncScroll = 0
		return nil
	}

	m.running = true
	m.syncScroll = 0
	m.taskPanel = p
	m.session = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.states[p] = actionState{status: actionRunning}
	m.output = []string{"$ ./gradlew help --console=plain"}
	m.outputScroll = 0
	m.outputFollow = true
	return tea.Batch(startTaskCmd(p, m.report, m.projectDir), spinnerTickCmd())
}

func (m *Model) cancelTask() tea.Cmd {
	if !m.running {
		return nil
	}
	if m.session == nil {
		m.cancelRequested = true
		return nil
	}
	return cancelSessionCmd(m.session)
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

func (m *Model) finishTask(res runner.Result) {
	p := m.taskPanel
	m.running = false
	m.session = nil
	m.cancelRequested = false
	m.syncScroll = 0
	log.Printf("task %s finished: exit=%d canceled=%v duration=%v err=%v", actionName(p), res.ExitCode, res.Canceled, res.Duration, res.Err)

	switch {
	case res.Canceled:
		m.states[p] = actionState{status: actionCanceled, summary: "Canceled"}
		m.appendOutput("Canceled")
	case res.Err != nil:
		m.states[p] = actionState{status: actionFailure, summary: res.Err.Error()}
		m.appendOutput(res.Err.Error())
	case res.ExitCode != 0:
		reason := failureReason(m.output)
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		m.states[p] = actionState{status: actionFailure, summary: reason}
	default:
		m.states[p] = actionState{status: actionSuccess, summary: successSummary(p, res.Duration)}
	}
}

func (m Model) handleTaskStarted(msg taskStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel {
		return m, drainSessionCmd(msg.session)
	}
	m.session = msg.session
	cmds := []tea.Cmd{waitTaskCmd(msg.panel, msg.session)}
	if m.cancelRequested {
		cmds = append(cmds, cancelSessionCmd(msg.session))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleTaskStartFailed(msg taskStartFailedMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel {
		return m, nil
	}
	m.running = false
	m.session = nil
	m.cancelRequested = false
	m.syncScroll = 0
	summary := msg.err.Error()
	m.states[msg.panel] = actionState{status: actionFailure, summary: summary}
	m.appendOutput(summary)
	return m, nil
}

func (m Model) handleTaskEvent(msg taskEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel || m.session == nil {
		return m, nil
	}
	switch msg.event.Kind {
	case runner.KindLine:
		m.appendOutput(msg.event.Line)
		return m, waitTaskCmd(msg.panel, m.session)
	case runner.KindExited:
		m.finishTask(msg.event.Result)
		return m, nil
	}
	return m, waitTaskCmd(msg.panel, m.session)
}

func (m Model) handleTaskClosed(msg taskClosedMsg) (tea.Model, tea.Cmd) {
	if !m.running || msg.panel != m.taskPanel {
		return m, nil
	}
	m.finishTask(runner.Result{Err: errors.New("process closed unexpectedly")})
	return m, nil
}
