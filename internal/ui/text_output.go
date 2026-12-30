package ui

const (
	outputTitle            = "Output"
	outputFullscreenSuffix = " · full-screen"
)

func (m Model) outputLabel() string {
	label := outputTitle
	if m.outputMode == outputFullscreen {
		label += outputFullscreenSuffix
	}
	return label
}
