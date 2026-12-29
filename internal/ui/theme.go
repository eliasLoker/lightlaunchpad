package ui

import "charm.land/lipgloss/v2"

var (
	Background = lipgloss.Color("#0a0a0a")
	Foreground = lipgloss.Color("#eeeeee")
	Muted      = lipgloss.Color("#808080")
	Accent     = lipgloss.Color("#7ed09a")
	Border     = lipgloss.Color("#3a3a3a")
	Error      = lipgloss.Color("#e06c75")
	Dim        = lipgloss.Color("#4a4a4a")
	Glow       = lipgloss.Color("#c9f7d8")
)

var (
	Fill = lipgloss.NewStyle().Background(Background)

	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Foreground).
		Background(Background)

	Mark = lipgloss.NewStyle().
		Foreground(Accent).
		Background(Background)

	AccentText = lipgloss.NewStyle().
			Foreground(Accent).
			Background(Background)

	SelectedItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(Background)

	WordmarkStyle = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	Hint = lipgloss.NewStyle().
		Foreground(Muted).
		Background(Background)

	DimText = lipgloss.NewStyle().
		Foreground(Dim).
		Background(Background)

	GlowText = lipgloss.NewStyle().
			Foreground(Glow).
			Background(Background)

	KeyHint = lipgloss.NewStyle().
		Bold(true).
		Foreground(Accent).
		Background(Background)

	PanelText = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	PanelBorder = lipgloss.NewStyle().
			Foreground(Border).
			Background(Background)

	PanelBorderFocused = lipgloss.NewStyle().
				Foreground(Accent).
				Background(Background)

	PanelTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Muted).
			Background(Background)

	PanelTitleFocused = lipgloss.NewStyle().
				Bold(true).
				Foreground(Accent).
				Background(Background)

	CheckOK = lipgloss.NewStyle().
		Foreground(Accent).
		Background(Background)

	CheckFail = lipgloss.NewStyle().
			Foreground(Error).
			Background(Background)

	ErrorText = lipgloss.NewStyle().
			Foreground(Error).
			Background(Background)
)
