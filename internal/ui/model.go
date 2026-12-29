package ui

import (
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/version"
)

const AppName = "LightLaunchpad"

const splashDuration = 1200 * time.Millisecond

type phase int

const (
	phaseSplash phase = iota
	phaseDashboard
)

type panel int

const (
	panelSync panel = iota
	panelBuild
	panelRun
	panelCount
)

type splashDoneMsg struct{}

type checkItem struct {
	text string
	ok   bool
}

type Model struct {
	width      int
	height     int
	projectDir string
	homeDir    string

	phase            phase
	focus            panel
	outputFullscreen bool

	runItems  []string
	runSel    int
	variants  []string
	buildSel  int
	syncItems []checkItem
	output    []string
}

func New(projectDir, homeDir string) Model {
	return Model{
		projectDir: projectDir,
		homeDir:    homeDir,
		phase:      phaseSplash,
		focus:      panelRun,
		variants:   []string{"Debug"},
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
	if m.phase == phaseSplash {
		return tea.Tick(splashDuration, func(time.Time) tea.Msg {
			return splashDoneMsg{}
		})
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case splashDoneMsg:
		m.phase = phaseDashboard
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.phase == phaseSplash {
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		m.phase = phaseDashboard
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab":
		m.focus = (m.focus + 1) % panelCount
	case "shift+tab":
		m.focus = (m.focus + panelCount - 1) % panelCount
	case "r":
		m.focus = panelRun
	case "b":
		m.focus = panelBuild
	case "s":
		m.focus = panelSync
	case "up":
		m.moveSelection(-1)
	case "down":
		m.moveSelection(1)
	case "l":
		m.outputFullscreen = !m.outputFullscreen
	case "esc":
		m.outputFullscreen = false
	}
	return m, nil
}

func (m *Model) moveSelection(delta int) {
	switch m.focus {
	case panelRun:
		m.runSel = clampMove(m.runSel, delta, len(m.runItems))
	case panelBuild:
		m.buildSel = clampMove(m.buildSel, delta, len(m.variants))
	}
}

func clampMove(current, delta, length int) int {
	if length <= 0 {
		return 0
	}
	next := current + delta
	if next < 0 {
		return 0
	}
	if next >= length {
		return length - 1
	}
	return next
}

func (m Model) View() tea.View {
	w, h := m.width, m.height
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}

	var content string
	if m.phase == phaseSplash {
		content = renderSplash(w, h)
	} else {
		content = renderDashboard(m, w, h)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = AppName
	v.BackgroundColor = Background
	return v
}

func renderSplash(w, h int) string {
	var brand string
	switch {
	case w >= WordmarkWidth():
		brand = Wordmark()
	default:
		inline := lipgloss.JoinHorizontal(
			lipgloss.Center,
			Mark.Render(AndroidHead()),
			Fill.Render(" "),
			Title.Render(AppName),
		)
		if lipgloss.Width(inline) <= w {
			brand = inline
		} else {
			brand = Fill.Width(w).Align(lipgloss.Center).MaxWidth(w).Render(Title.Render(AppName))
		}
	}

	brandWidth := lipgloss.Width(brand)
	versionLine := lipgloss.PlaceHorizontal(
		brandWidth,
		lipgloss.Center,
		Hint.Render("v"+version.String()),
	)

	content := lipgloss.JoinVertical(lipgloss.Left, brand, "", versionLine)
	return lipgloss.Place(
		w, h,
		lipgloss.Center, lipgloss.Center,
		content,
		lipgloss.WithWhitespaceStyle(Fill),
	)
}
