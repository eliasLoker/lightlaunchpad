package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/update"
	"lightlaunchpad/internal/version"
)

type updateAvailableMsg struct {
	latest string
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
	m.appendOutput("Update to v" + m.updateLatest + ": " + command)
	m.appendOutput("Copied update command to clipboard")
	return tea.SetClipboard(command)
}
