package ui

import "lightlaunchpad/internal/project"

func displayVariant(name string) string {
	if name == "" {
		return "—"
	}
	return project.Variant{Name: name}.Title()
}

func targetLabel(target project.Target) string {
	if target.Platform == project.PlatformDesktop {
		return "Desktop"
	}
	return sanitizeText(displayVariant(target.Variant))
}

func kindLabel(kind project.Kind) string {
	switch kind {
	case project.KindAndroidApp:
		return "Android app"
	case project.KindAndroidLibrary:
		return "Android library"
	case project.KindAndroidDynamicFeature:
		return "Android dynamic feature"
	case project.KindDesktopApp:
		return "Desktop app"
	case project.KindComposeMultiplatform:
		return "Compose Multiplatform"
	default:
		return "Other"
	}
}

func (m Model) selectedModule() (project.Module, bool) {
	if m.selection.Module == "" {
		return project.Module{}, false
	}
	return m.projectModel.Module(m.selection.Module)
}
