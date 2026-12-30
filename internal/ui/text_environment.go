package ui

import "lightlaunchpad/internal/project"

const (
	environmentTitle          = "Environment"
	environmentDesktopSuffix  = " · Desktop"
	environmentAndroidSuffix  = " · Android"
	environmentNotChecked     = "Not checked yet"
	environmentNotAndroidProj = "✗ " + reasonNotAndroidProject
)

func (m Model) envLabel() string {
	label := environmentTitle
	if m.projectModel.TargetValid(m.selection) {
		if m.selection.Platform == project.PlatformDesktop {
			label += environmentDesktopSuffix
		} else {
			label += environmentAndroidSuffix
		}
	}
	return label
}
