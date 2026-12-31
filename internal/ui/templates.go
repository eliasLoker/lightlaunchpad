package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/androidcli"
)

type createStage int

const (
	stageCreateChecking createStage = iota
	stageCreateInstall
	stageCreateProbeFailed
	stageCreateList
	stageCreateForm
)

type createCheck struct {
	report androidcli.Report
	probe  androidcli.CreateProbe
}

type createState struct {
	stage     createStage
	report    androidcli.Report
	probe     androidcli.CreateProbe
	templates []androidcli.Template
	cursor    int
	selected  androidcli.Template
	scroll    int
}

type createCheckMsg struct {
	report androidcli.Report
	probe  androidcli.CreateProbe
}

func detectCreate() createCheck {
	env := androidcli.OSEnv()
	report := androidcli.Detect(env)
	if report.Status == androidcli.StatusMissing || strings.TrimSpace(report.Path) == "" {
		return createCheck{report: report}
	}
	return createCheck{report: report, probe: androidcli.ProbeCreate(env, report.Path)}
}

func (m Model) createCheckCmd() tea.Cmd {
	check := m.checkCreate
	if check == nil {
		check = detectCreate
	}
	return func() tea.Msg {
		result := check()
		return createCheckMsg{report: result.report, probe: result.probe}
	}
}

func (m *Model) startCreateCheck() tea.Cmd {
	m.creation = createState{stage: stageCreateChecking}
	m.spinnerFrame = 0
	return tea.Batch(m.createCheckCmd(), spinnerTickCmd())
}

func (m Model) handleCreateCheck(msg createCheckMsg) (tea.Model, tea.Cmd) {
	if m.page != pageTemplates {
		return m, nil
	}
	m.creation.report = msg.report
	m.creation.probe = msg.probe
	m.creation.scroll = 0
	switch {
	case msg.report.Status == androidcli.StatusMissing || strings.TrimSpace(msg.report.Path) == "":
		m.creation.stage = stageCreateInstall
	case !msg.probe.OK:
		m.creation.stage = stageCreateProbeFailed
	default:
		m.creation.stage = stageCreateList
		m.creation.templates = msg.probe.Templates
		m.creation.cursor = defaultTemplateIndex(msg.probe.Templates)
	}
	return m, nil
}

func defaultTemplateIndex(templates []androidcli.Template) int {
	for i, template := range templates {
		if template.Default {
			return i
		}
	}
	return 0
}

func (m Model) selectedTemplate() (androidcli.Template, bool) {
	if m.creation.cursor < 0 || m.creation.cursor >= len(m.creation.templates) {
		return androidcli.Template{}, false
	}
	return m.creation.templates[m.creation.cursor], true
}

func (m *Model) moveCreateCursor(delta int) {
	if len(m.creation.templates) == 0 {
		return
	}
	m.creation.cursor = clampMove(m.creation.cursor, delta, len(m.creation.templates))
}

func (m *Model) handleCreateKey(key string) tea.Cmd {
	if key == "ctrl+c" {
		return m.quitCmd()
	}
	switch m.creation.stage {
	case stageCreateChecking:
		if key == "esc" || key == "q" {
			return m.quitCmd()
		}
	case stageCreateInstall:
		switch key {
		case "esc", "q":
			return m.quitCmd()
		case "R":
			return m.startCreateCheck()
		}
	case stageCreateProbeFailed:
		switch key {
		case "esc", "q":
			return m.quitCmd()
		case "R":
			return m.startCreateCheck()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollCreation(key)
		}
	case stageCreateList:
		switch key {
		case "esc", "q":
			return m.quitCmd()
		case "R":
			return m.startCreateCheck()
		case "up":
			m.moveCreateCursor(-1)
		case "down":
			m.moveCreateCursor(1)
		case "pgup":
			m.moveCreateCursor(-10)
		case "pgdown":
			m.moveCreateCursor(10)
		case "home":
			m.creation.cursor = 0
		case "end":
			if len(m.creation.templates) > 0 {
				m.creation.cursor = len(m.creation.templates) - 1
			}
		case "enter":
			if template, ok := m.selectedTemplate(); ok {
				m.creation.selected = template
				m.creation.stage = stageCreateForm
			}
		}
	case stageCreateForm:
		if key == "esc" {
			m.creation.stage = stageCreateList
		}
	}
	return nil
}

func (m *Model) scrollCreation(key string) {
	if m.creation.stage != stageCreateProbeFailed {
		return
	}
	w, h := m.screenSize()
	if w < 4 || h < 2 {
		return
	}
	plan := m.creationFramePlan(w, h)
	rows := len(m.creationProbeRows(plan.cw))
	maxOffset := max(rows-plan.bodyH, 0)
	page := max(plan.bodyH-1, 1)
	switch key {
	case "up":
		m.creation.scroll = clamp(m.creation.scroll-1, 0, maxOffset)
	case "down":
		m.creation.scroll = clamp(m.creation.scroll+1, 0, maxOffset)
	case "pgup":
		m.creation.scroll = clamp(m.creation.scroll-page, 0, maxOffset)
	case "pgdown":
		m.creation.scroll = clamp(m.creation.scroll+page, 0, maxOffset)
	case "home":
		m.creation.scroll = 0
	case "end":
		m.creation.scroll = maxOffset
	}
}

func (m Model) creationFooterHints() []hint {
	switch m.creation.stage {
	case stageCreateChecking:
		return []hint{{key: "esc", label: hintQuit, priority: 1}}
	case stageCreateInstall:
		return []hint{
			{key: "R", label: hintRecheck, priority: 1},
			{key: "esc", label: hintQuit, priority: 2},
		}
	case stageCreateProbeFailed:
		return []hint{
			{key: "R", label: createHintRetry, priority: 1},
			{key: "↑↓", label: hintScroll, priority: 2},
			{key: "esc", label: hintQuit, priority: 3},
		}
	case stageCreateList:
		return []hint{
			{key: "↑↓", label: hintSelect, priority: 1},
			{key: "enter", label: createHintChoose, priority: 1},
			{key: "R", label: createHintReload, priority: 2},
			{key: "esc", label: hintQuit, priority: 3},
		}
	case stageCreateForm:
		return []hint{{key: "esc", label: hintBack, priority: 1}}
	}
	return nil
}
