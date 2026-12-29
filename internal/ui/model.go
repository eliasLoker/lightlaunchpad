// Package ui holds the Bubble Tea model and views of LightLaunchpad.
package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/version"
)

// AppName is shown in the splash screen and set as the terminal window title.
const AppName = "LightLaunchpad"

// Model is the root Bubble Tea model.
type Model struct {
	width  int
	height int
}

// New returns the initial model.
func New() Model {
	return Model{}
}

// Init implements tea.Model. Nothing to run yet.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}

	wordmark := lipgloss.JoinHorizontal(
		lipgloss.Center,
		Mark.Render("●"),
		" ",
		Title.Render(AppName),
	)

	versionLine := Hint.Render("v" + version.String())
	splash := lipgloss.JoinVertical(lipgloss.Center, wordmark, "", versionLine)

	// One row is reserved for the footer hint.
	bodyHeight := max(h-1, 1)
	body := lipgloss.Place(
		w, bodyHeight,
		lipgloss.Center, lipgloss.Center,
		splash,
		lipgloss.WithWhitespaceStyle(Fill),
	)
	footer := Hint.Width(w).Align(lipgloss.Center).Render("q quit")

	v := tea.NewView(body + "\n" + footer)
	v.AltScreen = true
	v.WindowTitle = AppName
	v.BackgroundColor = Background
	return v
}
