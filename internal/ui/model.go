package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/version"
)

const AppName = "LightLaunchpad"

type Model struct {
	width  int
	height int
}

func New() Model {
	return Model{}
}

func (m Model) Init() tea.Cmd {
	return nil
}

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

func (m Model) View() tea.View {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}

	var brand string
	if w >= WordmarkWidth()+2 {
		brand = lipgloss.JoinHorizontal(
			lipgloss.Center,
			Mark.Render("●"),
			" ",
			Wordmark(),
		)
	} else {
		brand = lipgloss.JoinHorizontal(
			lipgloss.Center,
			Mark.Render("●"),
			" ",
			Title.Render(AppName),
		)
	}

	versionLine := Hint.Render("v" + version.String())
	header := lipgloss.JoinVertical(lipgloss.Center, brand, versionLine)

	bodyHeight := max(h-1, 1)
	body := lipgloss.Place(
		w, bodyHeight,
		lipgloss.Center, lipgloss.Top,
		"\n"+header,
		lipgloss.WithWhitespaceStyle(Fill),
	)
	footer := Hint.Width(w).Align(lipgloss.Center).Render("q quit")

	v := tea.NewView(body + "\n" + footer)
	v.AltScreen = true
	v.WindowTitle = AppName
	v.BackgroundColor = Background
	return v
}
