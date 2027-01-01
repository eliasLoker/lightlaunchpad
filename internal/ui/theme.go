package ui

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

var (
	Background = lipgloss.Color("#070b10")
	Surface    = lipgloss.Color("#0e1620")
	SurfaceAlt = lipgloss.Color("#142231")
	Foreground = lipgloss.Color("#e6edf3")
	Muted      = lipgloss.Color("#8494a8")
	Dim        = lipgloss.Color("#46566a")
	Border     = lipgloss.Color("#2f4459")
	Blue       = lipgloss.Color("#5aa9e6")
	Orange     = lipgloss.Color("#e89a4a")
	Green      = lipgloss.Color("#6fcf97")
	Red        = lipgloss.Color("#e56b73")

	HoverViolet     = lipgloss.Color("#b388ff")
	HoverVioletDeep = lipgloss.Color("#6d3fe0")

	Glow = lipgloss.Color("#c9f7d8")

	GroupPanelTargetBg      = lipgloss.Color("#0a1119")
	GroupPanelProjectBg     = lipgloss.Color("#080f16")
	GroupPanelMaintenanceBg = lipgloss.Color("#070c12")

	GroupButtonTargetBg      = lipgloss.Color("#13243a")
	GroupButtonProjectBg     = lipgloss.Color("#0f1b28")
	GroupButtonMaintenanceBg = lipgloss.Color("#0b141d")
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

	TargetKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(Blue).
			Background(Background)

	TestTab = lipgloss.NewStyle().
		Foreground(Muted).
		Background(Background)

	TestTabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	TestTabHover = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(HoverViolet)

	TestTabPressed = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(HoverVioletDeep)

	TargetBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(Orange)

	TargetBadgeHover = lipgloss.NewStyle().
				Bold(true).
				Foreground(Background).
				Background(HoverViolet)

	TargetBadgePressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)

	TargetBadgeOpen = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(Blue)

	SelectedItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Background)

	HoverItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(HoverViolet)

	PressedItem = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(HoverVioletDeep)

	FooterKey = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5f8fbe")).
			Background(Background)

	Hint = lipgloss.NewStyle().
		Foreground(Muted).
		Background(Background)

	FooterSoundKey = lipgloss.NewStyle().
			Bold(true).
			Foreground(Blue).
			Background(SurfaceAlt)

	FooterSoundKeyOff = lipgloss.NewStyle().
				Bold(true).
				Foreground(Muted).
				Background(SurfaceAlt)

	FooterSoundLabel = lipgloss.NewStyle().
				Foreground(Muted).
				Background(SurfaceAlt)

	FooterSoundLabelOff = lipgloss.NewStyle().
				Foreground(Orange).
				Background(SurfaceAlt)

	FooterSoundKeyHover = lipgloss.NewStyle().
				Bold(true).
				Foreground(Background).
				Background(HoverViolet)

	FooterSoundLabelHover = lipgloss.NewStyle().
				Foreground(Background).
				Background(HoverViolet)

	FooterSoundKeyPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)

	FooterSoundLabelPressed = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(HoverVioletDeep)

	PanelText = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	InfoBase = lipgloss.NewStyle().
			Background(Surface)

	InfoBorder = lipgloss.NewStyle().
			Foreground(Border).
			Background(Surface)

	InfoBorderOK = lipgloss.NewStyle().
			Foreground(Green).
			Background(Surface)

	InfoBorderWarning = lipgloss.NewStyle().
				Foreground(Orange).
				Background(Surface)

	InfoBorderError = lipgloss.NewStyle().
			Foreground(Red).
			Background(Surface)

	InfoText = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Surface)

	InfoMuted = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Surface)

	InfoOK = lipgloss.NewStyle().
		Foreground(Green).
		Background(Surface)

	InfoWarning = lipgloss.NewStyle().
			Foreground(Orange).
			Background(Surface)

	InfoError = lipgloss.NewStyle().
			Foreground(Red).
			Background(Surface)

	InfoAccent = lipgloss.NewStyle().
			Foreground(Blue).
			Background(Surface)
)

var (
	TileBase = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Surface)

	TileLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#f3f8fc")).
			Background(Surface)

	TileLabelHover = lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			Foreground(HoverViolet).
			Background(Surface)

	TileLabelPressed = lipgloss.NewStyle().
				Bold(true).
				Underline(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)

	TileLabelSecondary = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(Surface)

	TileLabelDisabled = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Surface)

	TileSubtitle = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Surface)

	TileSubtitleHover = lipgloss.NewStyle().
				Foreground(HoverViolet).
				Background(Surface)

	TileSubtitlePressed = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(HoverVioletDeep)

	TileSubtitleRunning = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#1a1006")).
				Background(Orange)

	TileSubtitleDisabled = lipgloss.NewStyle().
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

	TileKeyHover = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(HoverViolet)

	TileKeyPressed = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(HoverVioletDeep)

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

	TileStatusHover = lipgloss.NewStyle().
			Foreground(HoverViolet).
			Background(Surface)

	TileStatusPressed = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(HoverVioletDeep)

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

	TileBorderHover = lipgloss.NewStyle().
			Bold(true).
			Foreground(HoverViolet).
			Background(Background)

	TileBorderPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(HoverVioletDeep).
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

	CompactKeyHover = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(HoverVioletDeep)

	CompactBtnHover = lipgloss.NewStyle().
			Bold(true).
			Foreground(Background).
			Background(HoverViolet)

	CompactKeyPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Background).
				Background(HoverViolet)

	CompactBtnPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)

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

	InputText = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Background)

	InputPlaceholder = lipgloss.NewStyle().
				Foreground(Dim).
				Background(Background)
)

func textInputStyles() textinput.Styles {
	state := textinput.StyleState{
		Text:        InputText,
		Placeholder: InputPlaceholder,
		Suggestion:  InputPlaceholder,
		Prompt:      InputText,
	}
	return textinput.Styles{
		Focused: state,
		Blurred: state,
		Cursor: textinput.CursorStyle{
			Color: Foreground,
			Blink: true,
		},
	}
}

var (
	ConfirmBase = lipgloss.NewStyle().
			Foreground(Foreground).
			Background(Surface)

	ConfirmBorder = lipgloss.NewStyle().
			Foreground(Border).
			Background(Background)

	ConfirmTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Foreground).
			Background(Surface)

	ConfirmText = lipgloss.NewStyle().
			Foreground(Muted).
			Background(Surface)

	ConfirmMarker = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(Surface)

	ConfirmCancel = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#061018")).
			Background(Blue)

	ConfirmCancelHover = lipgloss.NewStyle().
				Bold(true).
				Foreground(Background).
				Background(HoverViolet)

	ConfirmCancelPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)

	ConfirmAction = lipgloss.NewStyle().
			Bold(true).
			Foreground(Orange).
			Background(SurfaceAlt)

	ConfirmActionHover = lipgloss.NewStyle().
				Bold(true).
				Foreground(Background).
				Background(HoverViolet)

	ConfirmActionPressed = lipgloss.NewStyle().
				Bold(true).
				Foreground(Foreground).
				Background(HoverVioletDeep)
)

var (
	GroupPanelTarget = lipgloss.NewStyle().
				Background(GroupPanelTargetBg)

	GroupPanelProject = lipgloss.NewStyle().
				Background(GroupPanelProjectBg)

	GroupPanelMaintenance = lipgloss.NewStyle().
				Background(GroupPanelMaintenanceBg)

	GroupButtonTarget = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(GroupButtonTargetBg)

	GroupButtonProject = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(GroupButtonProjectBg)

	GroupButtonMaintenance = lipgloss.NewStyle().
				Foreground(Foreground).
				Background(GroupButtonMaintenanceBg)

	GroupLabelTarget = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#f3f8fc")).
				Background(GroupButtonTargetBg)

	GroupSubtitleTarget = lipgloss.NewStyle().
				Foreground(Muted).
				Background(GroupButtonTargetBg)

	GroupStatusTarget = lipgloss.NewStyle().
				Foreground(Blue).
				Background(GroupButtonTargetBg)

	GroupFrameTarget = lipgloss.NewStyle().
				Foreground(Blue).
				Background(Background)

	GroupFrameProject = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#36546e")).
				Background(Background)

	GroupFrameMaintenance = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#2b3d4f")).
				Background(Background)

	GroupTitleTarget = lipgloss.NewStyle().
				Bold(true).
				Foreground(Blue).
				Background(Background)

	GroupTitleProject = lipgloss.NewStyle().
				Bold(true).
				Foreground(Muted).
				Background(Background)

	GroupTitleMaintenance = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#607286")).
				Background(Background)

	TileKeyProject = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#8fa8c0")).
			Background(SurfaceAlt)

	TileLabelProject = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#b3c7db")).
				Background(GroupButtonProjectBg)

	TileSubtitleProject = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7f92a8")).
				Background(GroupButtonProjectBg)

	TileStatusProject = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7f92a8")).
				Background(GroupButtonProjectBg)

	TileKeyMaintenance = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#6d8197")).
				Background(SurfaceAlt)

	TileLabelMaintenance = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#71859b")).
				Background(Surface)

	TileSubtitleMaintenance = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#5f7185")).
				Background(Surface)

	TileStatusMaintenance = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#5f7185")).
				Background(Surface)

	CompactKeyProject = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#8fa8c0")).
				Background(Surface)

	CompactBtnProject = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#b3c7db")).
				Background(SurfaceAlt)

	CompactKeyMaintenance = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#6d8197")).
				Background(Surface)

	CompactBtnMaintenance = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#6d8197")).
				Background(Surface)
)
