package ui

import "lightlaunchpad/internal/project"

func displayVariant(name string) string {
	if name == "" {
		return "—"
	}
	return project.Variant{Name: name}.Title()
}

func (m Model) selectedModule() (project.Module, bool) {
	if m.selection.Module == "" {
		return project.Module{}, false
	}
	return m.projectModel.Module(m.selection.Module)
}
