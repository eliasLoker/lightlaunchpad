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

func (m Model) setupSummary() string {
	if !m.envChecked {
		return Hint.Render("Setup …")
	}
	failed := m.report.FailedChecks(m.selection.Platform)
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
			items = append(items, sanitizeText(module.Name)+" ("+kindLabel(module.Kind)+")")
		}
		return items
	}
	module, ok := m.selectedModule()
	if !ok {
		return nil
	}
	targets := module.Targets()
	items := make([]string, 0, len(targets))
	for _, target := range targets {
		items = append(items, targetLabel(target))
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
	} else if module, ok := m.selectedModule(); ok {
		for i, target := range module.Targets() {
			if target == m.selection {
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

func (m *Model) rememberCurrentTarget() {
	if m.selection.Module == "" {
		return
	}
	if m.remembered == nil {
		m.remembered = map[string]project.Target{}
	}
	m.remembered[m.selection.Module] = m.selection
}

func (m *Model) confirmPicker() {
	if m.contextColumn == contextColumnModule {
		launchable := m.projectModel.Launchable()
		if m.pickerIndex >= 0 && m.pickerIndex < len(launchable) {
			m.rememberCurrentTarget()
			if m.remembered == nil {
				m.remembered = map[string]project.Target{}
			}
			target := launchable[m.pickerIndex].Path
			m.selection = project.ReconcileSelection(m.projectModel, project.Target{Module: target}, m.remembered)
			if m.selection.Module != "" {
				m.remembered[m.selection.Module] = m.selection
			}
		}
		m.pickerOpen = false
		return
	}

	module, ok := m.selectedModule()
	if ok && m.pickerIndex >= 0 && m.pickerIndex < len(module.Targets()) {
		target := module.Targets()[m.pickerIndex]
		m.selection = target
		if m.remembered == nil {
			m.remembered = map[string]project.Target{}
		}
		m.remembered[m.selection.Module] = target
	}
	m.pickerOpen = false
}
