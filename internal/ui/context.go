package ui

import (
	"strings"

	"lightlaunchpad/internal/project"
)

func (m Model) moduleName(path string) string {
	if path == "" {
		return ""
	}
	if module, ok := m.projectModel.Module(path); ok && module.Name != "" {
		return sanitizeText(module.Name)
	}
	return sanitizeText(strings.TrimPrefix(path, ":"))
}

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

func shortKindLabel(kind project.Kind) string {
	switch kind {
	case project.KindAndroidApp:
		return "Android"
	case project.KindAndroidLibrary:
		return "Library"
	case project.KindAndroidDynamicFeature:
		return "Feature"
	case project.KindDesktopApp:
		return "Desktop"
	case project.KindComposeMultiplatform:
		return "Compose"
	default:
		return "Other"
	}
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

func (m Model) contextModuleText() string {
	if m.selection.Module == "" {
		return "No target"
	}
	if module, ok := m.selectedModule(); ok {
		return sanitizeText(module.Name) + " (" + shortKindLabel(module.Kind) + ")"
	}
	return m.moduleName(m.selection.Module)
}

func (m Model) contextVariantText() string {
	if m.selection.Module == "" {
		return "—"
	}
	return targetLabel(m.selection)
}
