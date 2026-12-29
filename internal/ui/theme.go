package ui

import "charm.land/lipgloss/v2"

var (
	Background = lipgloss.Color("#0a0a0a")
	Foreground = lipgloss.Color("#eeeeee")
	Muted      = lipgloss.Color("#808080")
	Accent     = lipgloss.Color("#fab283")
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

	Hint = lipgloss.NewStyle().
		Foreground(Muted).
		Background(Background)
)
