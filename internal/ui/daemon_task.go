package ui

import (
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/daemon"
	"lightlaunchpad/internal/runner"
)

type daemonStartedMsg struct {
	run *daemon.Run
}

type daemonStartFailedMsg struct {
	err error
}

type daemonEventMsg struct {
	event runner.Event
	ok    bool
}

func startDaemonCmd(report android.Report, dir string) tea.Cmd {
	return func() tea.Msg {
		run, err := daemon.Start(daemon.Options{
			Dir:         dir,
			GradlewPath: report.GradlewPath,
			Env:         android.GradleEnv(report, os.Environ()),
		})
		if err != nil {
			return daemonStartFailedMsg{err: err}
		}
		return daemonStartedMsg{run: run}
	}
}

func waitDaemonCmd(run *daemon.Run) tea.Cmd {
	return func() tea.Msg {
		event, ok := run.Next()
		return daemonEventMsg{event: event, ok: ok}
	}
}

func cancelDaemonCmd(run *daemon.Run) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func (m *Model) startDaemonTask() tea.Cmd {
	if !m.envChecked || m.running {
		return nil
	}
	if ok, b := m.actionAvailability(actionStopDaemon); !ok {
		m.setBlocker(b)
		return nil
	}
	m.freezeActions()
	m.running = true
	m.closeDrawer()
	m.blocker = nil
	m.taskPanel = panelDaemon
	m.syncRun = nil
	m.buildRun = nil
	m.runRun = nil
	m.testRun = nil
	m.daemonRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.daemonStatus = actionRunning
	m.output = []string{daemonCommandLine}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	return tea.Batch(startDaemonCmd(m.report, m.projectDir), spinnerTickCmd())
}

func (m Model) handleDaemonStarted(msg daemonStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelDaemon {
		return m, cancelDaemonCmd(msg.run)
	}
	m.daemonRun = msg.run
	cmds := []tea.Cmd{waitDaemonCmd(msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelDaemonCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleDaemonStartFailed(msg daemonStartFailedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelDaemon {
		return m, nil
	}
	m.running = false
	m.frozenActions = nil
	m.daemonRun = nil
	m.cancelRequested = false
	m.endTask()
	m.daemonStatus = actionFailure
	m.appendOutput(msg.err.Error())
	m.finishOutput(false)
	return m, nil
}

func (m Model) handleDaemonEvent(msg daemonEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelDaemon || m.daemonRun == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishDaemon(runner.Result{Err: errors.New(errDaemonClosedUnexpectedly)})
	}
	if msg.event.Kind == runner.KindLine {
		m.appendOutput(msg.event.Line)
		return m, waitDaemonCmd(m.daemonRun)
	}
	return m, m.finishDaemon(msg.event.Result)
}

func (m *Model) finishDaemon(res runner.Result) tea.Cmd {
	m.running = false
	m.frozenActions = nil
	m.daemonRun = nil
	m.cancelRequested = false
	m.endTask()
	switch {
	case res.Canceled:
		m.daemonStatus = actionCanceled
		m.appendOutput(daemonCanceledSummary)
	case res.Err != nil:
		m.daemonStatus = actionFailure
		m.appendOutput(res.Err.Error())
	case res.ExitCode != 0:
		m.daemonStatus = actionFailure
		m.appendOutput(exitCodeReason(res.ExitCode))
	default:
		m.daemonStatus = actionSuccess
	}
	m.finishOutput(m.daemonStatus == actionSuccess)
	return nil
}
