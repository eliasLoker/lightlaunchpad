package ui

import "charm.land/lipgloss/v2"

var (
	Background   = lipgloss.Color("#070b10")
	Surface      = lipgloss.Color("#0e1620")
	SurfaceAlt   = lipgloss.Color("#142231")
	Foreground   = lipgloss.Color("#e6edf3")
	Muted        = lipgloss.Color("#8494a8")
	Dim          = lipgloss.Color("#46566a")
	Border       = lipgloss.Color("#2f4459")
	BorderBright = lipgloss.Color("#46657f")

	Blue   = lipgloss.Color("#5aa9e6")
	Orange = lipgloss.Color("#e89a4a")
	Green  = lipgloss.Color("#6fcf97")
	Red    = lipgloss.Color("#e56b73")

	Accent  = Blue
	Error   = Red
	Warning = Orange
	Glow    = lipgloss.Color("#c9f7d8")
)

var (
	Fill = lipgloss.NewStyle().Background(Background)

	BorderStyle = lipgloss.NewStyle().
			Foreground(Border).
			Background(Background)

	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Foreground).
		Background(Background)

	WordmarkAccent = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	Brand = lipgloss.NewStyle().
		Bold(true).
		Foreground(Blue).
		Background(Background)

	Mark = lipgloss.NewStyle().
		Foreground(Blue).
		Background(Background)

	PathMuted = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Background)

	WordmarkStyle = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	AccentText = lipgloss.NewStyle().
			Foreground(Blue).
			Background(Background)

	OrangeText = lipgloss.NewStyle().
			Foreground(Orange).
			Background(Background)

	SuccessText = lipgloss.NewStyle().
			Foreground(Green).
			Background(Background)

	MutedText = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Background)

	DimText = lipgloss.NewStyle().
		Foreground(Dim).
		Background(Background)

	GlowText = lipgloss.NewStyle().
			Foreground(Glow).
			Background(Background)

	ErrorText = lipgloss.NewStyle().
			Foreground(Red).
			Background(Background)

	WarningText = lipgloss.NewStyle().
			Foreground(Orange).
			Background(Background)

	SectionTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Blue).
			Background(Background)

	Marker = lipgloss.NewStyle().
		Bold(true).
		Foreground(Orange).
		Background(Background)

	UpdateBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	TargetBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(Orange)

	SelectedItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	CurrentItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(Background)

	Button = lipgloss.NewStyle().
		Foreground(Foreground).
		Background(Background)

	ButtonAccent = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	ButtonDisabled = lipgloss.NewStyle().
			Foreground(Dim).
			Background(Background)

	ButtonRunning = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	ButtonSuccess = lipgloss.NewStyle().
			Foreground(Green).
			Background(Background)

	ButtonFail = lipgloss.NewStyle().
			Foreground(Red).
			Background(Background)

	ButtonCancel = lipgloss.NewStyle().
			Foreground(Orange).
			Background(Background)

	KeyHint = lipgloss.NewStyle().
		Bold(true).
		Foreground(Blue).
		Background(Background)

	FooterKey = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5f8fbe")).
			Background(Background)

	Hint = lipgloss.NewStyle().
		Foreground(Muted).
		Background(Background)

	PanelText = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	CheckOK = SuccessText

	CheckFail = ErrorText
)

var (
	TileBase = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Surface)

	TileLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#f3f8fc")).
			Background(Surface)

	TileLabelSecondary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(Surface)

	TileLabelDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Surface)

	TileKeyPrimary = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#061018")).
			Background(Blue)

	TileKeySecondary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(SurfaceAlt)

	TileKeyDisabled = lipgloss.NewStyle().
			Bold(true).
			Foreground(Dim).
			Background(Surface)

	TileKeySuccess = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#06120b")).
			Background(Green)

	TileKeyFail = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#140609")).
			Background(Red)

	TileKeyCancel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#170d04")).
			Background(Orange)

	TileStatusBlue = lipgloss.NewStyle().
			Foreground(Blue).
			Background(Surface)

	TileStatusOrange = lipgloss.NewStyle().
				Foreground(Orange).
				Background(Surface)

	TileStatusGreen = lipgloss.NewStyle().
			Foreground(Green).
			Background(Surface)

	TileStatusRed = lipgloss.NewStyle().
			Foreground(Red).
			Background(Surface)

	TileStatusMuted = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Surface)

	TileStatusDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Surface)

	TileBorderPrimary = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#4f8ac0")).
				Background(Background)

	TileBorderSecondary = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#36536d")).
				Background(Background)

	TileBorderDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Background)

	TileBorderSuccess = lipgloss.NewStyle().
				Foreground(Green).
				Background(Background)

	TileBorderFail = lipgloss.NewStyle().
			Foreground(Red).
			Background(Background)

	TileBorderCancel = lipgloss.NewStyle().
				Foreground(Orange).
				Background(Background)

	TileBorderRunning = lipgloss.NewStyle().
				Foreground(Orange).
				Background(Background)

	TileRunning = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1006")).
			Background(Orange)

	TileRunningKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(lipgloss.Color("#1a1006"))

	TileRunningStatus = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#1a1006")).
				Background(Orange)

	CompactKeyPrimary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(lipgloss.Color("#10243a"))

	CompactBtnPrimary = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#f5fbff")).
				Background(lipgloss.Color("#2b6cb0"))

	CompactKeySecondary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(Surface)

	CompactBtnSecondary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(SurfaceAlt)

	CompactKeyRunning = lipgloss.NewStyle().
				Bold(true).
				Foreground(Orange).
				Background(lipgloss.Color("#20140a"))

	CompactBtnRunning = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#1a1006")).
				Background(Orange)

	CompactKeySuccess = lipgloss.NewStyle().
				Bold(true).
				Foreground(Green).
				Background(lipgloss.Color("#10251a"))

	CompactBtnSuccess = lipgloss.NewStyle().
				Bold(true).
				Foreground(Green).
				Background(lipgloss.Color("#10251a"))

	CompactKeyFail = lipgloss.NewStyle().
			Bold(true).
			Foreground(Red).
			Background(lipgloss.Color("#2a1215"))

	CompactBtnFail = lipgloss.NewStyle().
			Bold(true).
			Foreground(Red).
			Background(lipgloss.Color("#2a1215"))

	CompactKeyCancel = lipgloss.NewStyle().
				Bold(true).
				Foreground(Orange).
				Background(lipgloss.Color("#20140a"))

	CompactBtnCancel = lipgloss.NewStyle().
				Bold(true).
				Foreground(Orange).
				Background(lipgloss.Color("#20140a"))

	CompactKeyDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Surface)

	CompactBtnDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Surface)

	CompactKeyStop = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(lipgloss.Color("#20140a"))

	CompactBtnStop = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1006")).
			Background(Orange)
)
