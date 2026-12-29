package ui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/project"
)

const (
	contextColumnModule = iota
	contextColumnVariant
	pickerMaxRows = 6
)

func (m Model) moduleName(path string) string {
	if path == "" {
		return ""
	}
	if module, ok := m.projectModel.Module(path); ok && module.Name != "" {
		return module.Name
	}
	return strings.TrimPrefix(path, ":")
}

func displayVariant(name string) string {
	if name == "" {
		return "—"
	}
	return project.Variant{Name: name}.Title()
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
	default:
		return "Other"
	}
}

func unsupportedReason(kind project.Kind) string {
	if kind == project.KindDesktopApp {
		return "Desktop modules not supported yet"
	}
	return "This module is not supported yet"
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
		return module.Name + " (" + shortKindLabel(module.Kind) + ")"
	}
	return m.moduleName(m.selection.Module)
}

func (m Model) contextVariantText() string {
	if module, ok := m.selectedModule(); ok && module.Kind != project.KindAndroidApp {
		return "—"
	}
	return displayVariant(m.selection.Variant)
}

func (m Model) setupSummary() string {
	if !m.envChecked {
		return Hint.Render("Setup …")
	}
	failed := 0
	for _, check := range m.report.Checks {
		if !check.OK {
			failed++
		}
	}
	if failed == 0 {
		return CheckOK.Render("Setup ✓")
	}
	return CheckFail.Render("Setup ✗ " + strconv.Itoa(failed))
}

func (m Model) contextLine(width int) string {
	moduleStyle := PanelText
	variantStyle := PanelText
	if m.focus == areaContext {
		if m.contextColumn == contextColumnModule {
			moduleStyle = AccentText
		} else {
			variantStyle = AccentText
		}
	}

	left := moduleStyle.Render(m.contextModuleText()) + Hint.Render(" ▾") +
		Fill.Render("  ·  ") +
		variantStyle.Render(m.contextVariantText()) + Hint.Render(" ▾")
	right := m.setupSummary()
	if width <= 0 {
		return ""
	}
	rightWidth := lipgloss.Width(right)
	if rightWidth >= width {
		return fitLine(right, width)
	}
	leftWidth := width - rightWidth - 1
	var leftPart string
	if leftWidth > 0 {
		leftPart = Fill.MaxWidth(leftWidth).Render(left)
	}
	gap := width - lipgloss.Width(leftPart) - rightWidth
	if gap < 1 {
		gap = 1
	}
	line := leftPart + Fill.Render(strings.Repeat(" ", gap)) + right
	return fitLine(line, width)
}

func (m Model) pickerItems() []string {
	if m.contextColumn == contextColumnModule {
		launchable := m.projectModel.Launchable()
		items := make([]string, 0, len(launchable))
		for _, module := range launchable {
			items = append(items, module.Name+" ("+kindLabel(module.Kind)+")")
		}
		return items
	}
	module, ok := m.selectedModule()
	if !ok || module.Kind != project.KindAndroidApp {
		return nil
	}
	items := make([]string, 0, len(module.Variants))
	for _, variant := range module.Variants {
		items = append(items, variant.Title())
	}
	return items
}

func (m Model) pickerRows(height int) int {
	if !m.pickerOpen {
		return 0
	}
	total := len(m.pickerItems())
	if total == 0 {
		return 0
	}
	rows := min(total, pickerMaxRows)
	limit := height - headerHeight - 3
	if limit < 0 {
		limit = 0
	}
	if rows > limit {
		rows = limit
	}
	return rows
}

func (m Model) contextHeightFor(height int) int {
	return 1 + m.pickerRows(height)
}

func (m Model) renderContext(width, height int) string {
	lines := []string{m.contextLine(width)}
	lines = append(lines, m.pickerLines(width, height)...)
	return strings.Join(lines, "\n")
}

func (m Model) pickerLines(width, height int) []string {
	rows := m.pickerRows(height)
	items := m.pickerItems()
	if rows <= 0 || len(items) == 0 {
		return nil
	}
	offset := selectionOffset(m.pickerIndex, len(items), rows)
	win := windowLines(items, offset, rows)
	lines := make([]string, 0, len(win.lines))
	for i, item := range win.lines {
		index := offset + i
		if index == m.pickerIndex {
			line := Fill.Render("  ") + AccentText.Render("▸") + Fill.Render(" ") + SelectedItem.Render(item)
			lines = append(lines, fitLine(line, width))
		} else {
			line := Fill.Render("    ") + PanelText.Render(item)
			lines = append(lines, fitLine(line, width))
		}
	}
	return lines
}

func (m *Model) openPicker() {
	items := m.pickerItems()
	if len(items) == 0 {
		m.pickerOpen = false
		return
	}
	m.pickerOpen = true
	m.pickerIndex = 0
	if m.contextColumn == contextColumnModule {
		for i, module := range m.projectModel.Launchable() {
			if module.Path == m.selection.Module {
				m.pickerIndex = i
				break
			}
		}
	} else if module, ok := m.selectedModule(); ok && module.Kind == project.KindAndroidApp {
		for i, variant := range module.Variants {
			if strings.EqualFold(variant.Name, m.selection.Variant) {
				m.pickerIndex = i
				break
			}
		}
	}
	m.pickerIndex = clamp(m.pickerIndex, 0, max(len(items)-1, 0))
}

func (m *Model) handlePickerKey(key string) (Model, tea.Cmd) {
	items := m.pickerItems()
	switch key {
	case "up":
		m.pickerIndex = clampMove(m.pickerIndex, -1, len(items))
	case "down":
		m.pickerIndex = clampMove(m.pickerIndex, 1, len(items))
	case "enter":
		m.confirmPicker()
	case "esc":
		m.pickerOpen = false
	}
	return *m, nil
}

func (m *Model) rememberCurrentVariant() {
	if m.selection.Module == "" || m.selection.Variant == "" {
		return
	}
	if module, ok := m.selectedModule(); !ok || module.Kind != project.KindAndroidApp {
		return
	}
	if m.remembered == nil {
		m.remembered = map[string]string{}
	}
	m.remembered[m.selection.Module] = m.selection.Variant
}

func (m *Model) confirmPicker() {
	if m.contextColumn == contextColumnModule {
		launchable := m.projectModel.Launchable()
		if m.pickerIndex >= 0 && m.pickerIndex < len(launchable) {
			m.rememberCurrentVariant()
			if m.remembered == nil {
				m.remembered = map[string]string{}
			}
			target := launchable[m.pickerIndex].Path
			m.selection = project.ReconcileSelection(m.projectModel, project.Selection{Module: target}, m.remembered)
			if m.selection.Variant != "" {
				m.remembered[m.selection.Module] = m.selection.Variant
			}
		}
		m.pickerOpen = false
		return
	}

	module, ok := m.selectedModule()
	if ok && module.Kind == project.KindAndroidApp && m.pickerIndex >= 0 && m.pickerIndex < len(module.Variants) {
		variant := module.Variants[m.pickerIndex].Name
		m.selection.Variant = variant
		if m.remembered == nil {
			m.remembered = map[string]string{}
		}
		m.remembered[m.selection.Module] = variant
	}
	m.pickerOpen = false
}
