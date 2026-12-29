package ui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/version"
)

const AppName = "LightLaunchpad"

type Model struct {
	width      int
	height     int
	projectDir string
	homeDir    string
}

func New(projectDir, homeDir string) Model {
	return Model{
		projectDir: projectDir,
		homeDir:    homeDir,
	}
}

func splitPath(path string) (prefix, base string) {
	i := strings.LastIndex(path, string(filepath.Separator))
	if i < 0 {
		return "", path
	}
	return path[:i+1], path[i+1:]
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
	if w >= WordmarkWidth() {
		brand = Wordmark()
	} else {
		brand = lipgloss.JoinHorizontal(
			lipgloss.Center,
			Mark.Render(AndroidHead()),
			" ",
			Title.Render(AppName),
		)
	}

	brandWidth := lipgloss.Width(brand)
	versionLine := lipgloss.PlaceHorizontal(
		brandWidth,
		lipgloss.Center,
		Hint.Render("v"+version.String()),
	)

	headerLines := []string{brand, versionLine}
	if m.projectDir != "" {
		pathMax := min(brandWidth, max(w-2, 1))
		prefix, base := splitPath(project.ShortPath(m.projectDir, m.homeDir, pathMax))
		pathLine := lipgloss.PlaceHorizontal(
			brandWidth,
			lipgloss.Left,
			Hint.Render(prefix)+AccentText.Render(base),
		)
		headerLines = append(headerLines, "", pathLine)
	}

	header := lipgloss.JoinVertical(lipgloss.Left, headerLines...)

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
