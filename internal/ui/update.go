package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/clipboard"
	"lightlaunchpad/internal/update"
	"lightlaunchpad/internal/version"
)

type updateAvailableMsg struct {
	latest string
}

type updateCopiedMsg struct {
	backend string
	err     error
}

func (m Model) updateCheckCmd() tea.Cmd {
	if !version.IsRelease() {
		return nil
	}
	ctx := m.updateCtx
	if ctx == nil {
		ctx = context.Background()
	}
	current := version.Name()
	return func() tea.Msg {
		result, err := update.Check(ctx, current)
		if err != nil || !result.Available {
			return updateAvailableMsg{}
		}
		return updateAvailableMsg{latest: result.Latest}
	}
}

func (m *Model) cancelUpdate() {
	if m.updateCancel != nil {
		m.updateCancel()
	}
}

func (m *Model) copyUpdateCommand() tea.Cmd {
	command := update.InstallCommand
	m.revealOutput()
	m.appendOutput("Update to v" + m.updateLatest + ":")
	m.appendOutput("  " + command)
	return func() tea.Msg {
		result, err := clipboard.Copy(command)
		return updateCopiedMsg{backend: result.Name, err: err}
	}
}

func (m Model) handleUpdateCopied(msg updateCopiedMsg) (tea.Model, tea.Cmd) {
	m.revealOutput()
	if msg.err == nil {
		if msg.backend == clipboard.BackendTmux {
			m.appendOutput("Copied update command to the tmux buffer (paste with prefix + ])")
		} else {
			m.appendOutput("Copied update command to clipboard")
		}
		return m, nil
	}
	m.appendOutput("Clipboard tools unavailable; sent copy request to the terminal")
	m.appendOutput("If pasting fails, copy the command from Output with l")
	return m, tea.SetClipboard(update.InstallCommand)
}
