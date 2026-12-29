package ui

import "charm.land/lipgloss/v2"

// Palette in the spirit of opencode's dark TUI: near-black background,
// soft white text, muted grays and a single warm accent.
var (
	Background = lipgloss.Color("#0a0a0a")
	Foreground = lipgloss.Color("#eeeeee")
	Muted      = lipgloss.Color("#808080")
	Accent     = lipgloss.Color("#fab283")
)

// Styles are built once and reused by the views.
var (
	// Fill paints empty cells so the whole screen keeps the dark background
	// even in terminals that do not support setting the default background.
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
