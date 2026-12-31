package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type createStage int

const (
	stageCreateChecking createStage = iota
	stageCreateInstall
	stageCreateProbeFailed
	stageCreateList
	stageCreateForm
	stageCreateCreating
	stageCreateFailed
)

type createFormField int

const (
	createFieldName createFormField = iota
	createFieldAppID
)

type createForm struct {
	name     textinput.Model
	appID    textinput.Model
	focus    createFormField
	nameErr  string
	appIDErr string
}

type createState struct {
	stage     createStage
	report    androidcli.Report
	probe     androidcli.CreateProbe
	templates []androidcli.Template
	cursor    int
	selected  androidcli.Template
	scroll    int
	form      createForm
	failure   string
	canceled  bool
}

type createCheck struct {
	report androidcli.Report
	probe  androidcli.CreateProbe
}

type createCheckMsg struct {
	report androidcli.Report
	probe  androidcli.CreateProbe
}

type createStartedMsg struct {
	run *runner.Session
	err error
}

type createEventMsg struct {
	event runner.Event
	ok    bool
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

func (m *Model) openCreateForm() tea.Cmd {
	m.creation.form, _ = newCreateForm(m.projectDir)
	m.creation.scroll = 0
	m.creation.stage = stageCreateForm
	return m.creation.form.focusField(createFieldName)
}

func (m *Model) handleCreateKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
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
				return m.openCreateForm()
			}
		}
	case stageCreateForm:
		return m.handleCreateFormKey(msg)
	case stageCreateFailed:
		return m.handleCreateFailedKey(key)
	}
	return nil
}

func (m *Model) handleCreateFormKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	f := &m.creation.form
	switch key {
	case "esc":
		f.blur()
		m.creation.stage = stageCreateList
		return nil
	case "enter":
		return m.startCreation()
	case "tab", "shift+tab":
		if f.focus == createFieldName {
			return f.focusField(createFieldAppID)
		}
		return f.focusField(createFieldName)
	case "down":
		return f.focusField(createFieldAppID)
	case "up":
		return f.focusField(createFieldName)
	}
	if f.focus == createFieldName {
		return f.updateName(msg)
	}
	return f.updateAppID(msg)
}

func (m *Model) updateCreateFormMsg(msg tea.Msg) tea.Cmd {
	f := &m.creation.form
	if f.focus == createFieldName {
		return f.updateName(msg)
	}
	return f.updateAppID(msg)
}

func (m *Model) handleCreateFailedKey(key string) tea.Cmd {
	if m.outputMode == outputFullscreen && m.hasOutput() {
		switch key {
		case "esc", "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		case "enter", "R":
			return m.retryCreate()
		}
		return nil
	}
	switch key {
	case "enter", "R":
		return m.retryCreate()
	case "esc":
		m.creation.failure = ""
		m.creation.canceled = false
		m.creation.scroll = 0
		m.creation.stage = stageCreateForm
		return m.creation.form.focusField(m.creation.form.focus)
	case "l":
		m.toggleFullscreen()
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollCreation(key)
	}
	return nil
}

func (m *Model) retryCreate() tea.Cmd {
	m.creation.failure = ""
	m.creation.canceled = false
	return m.startCreation()
}

func (m *Model) startCreation() tea.Cmd {
	f := &m.creation.form
	name := strings.TrimSpace(f.name.Value())
	if name != f.name.Value() {
		f.name.SetValue(name)
		f.name.CursorEnd()
	}
	f.refresh()
	if !f.valid() {
		return f.focusFirstInvalid()
	}
	f.blur()
	opts := androidcli.CreateOptions{
		Path:          m.creation.report.Path,
		Dir:           m.projectDir,
		Env:           os.Environ(),
		Template:      m.creation.selected.Name,
		Name:          name,
		ApplicationID: f.appID.Value(),
		Namespace:     f.appID.Value(),
		SDKPath:       m.report.SDKDir,
	}
	m.running = true
	m.taskPanel = panelCreate
	m.createRun = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.creation.stage = stageCreateCreating
	m.creation.scroll = 0
	m.creation.failure = ""
	m.creation.canceled = false
	m.output = []string{"$ android " + strings.Join(androidcli.CreateArgs(opts), " ")}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	return tea.Batch(startCreateCmd(opts), spinnerTickCmd())
}

func startCreateCmd(opts androidcli.CreateOptions) tea.Cmd {
	return func() tea.Msg {
		run, err := androidcli.StartCreate(opts)
		return createStartedMsg{run: run, err: err}
	}
}

func waitCreateCmd(run *runner.Session) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-run.Events()
		return createEventMsg{event: event, ok: ok}
	}
}

func cancelCreateCmd(run *runner.Session) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func (m Model) handleCreateStarted(msg createStartedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if m.running && m.taskPanel == panelCreate {
			return m, m.finishCreate(runner.Result{Err: msg.err})
		}
		return m, nil
	}
	if !m.running || m.taskPanel != panelCreate {
		if msg.run != nil {
			return m, cancelCreateCmd(msg.run)
		}
		return m, nil
	}
	m.createRun = msg.run
	cmds := []tea.Cmd{waitCreateCmd(msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelCreateCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleCreateEvent(msg createEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelCreate || m.createRun == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishCreate(runner.Result{Err: errors.New(createClosedUnexpectedly)})
	}
	switch msg.event.Kind {
	case runner.KindLine:
		m.appendOutput(msg.event.Line)
		return m, waitCreateCmd(m.createRun)
	case runner.KindExited:
		return m, m.finishCreate(msg.event.Result)
	}
	return m, waitCreateCmd(m.createRun)
}

func (m *Model) finishCreate(res runner.Result) tea.Cmd {
	m.running = false
	m.frozenActions = nil
	m.createRun = nil
	m.cancelRequested = false
	m.endTask()
	switch {
	case res.Canceled:
		m.creation.stage = stageCreateFailed
		m.creation.canceled = true
		m.creation.failure = ""
		m.creation.scroll = 0
		m.finishOutput(false)
		return nil
	case res.Err != nil:
		m.creation.stage = stageCreateFailed
		m.creation.canceled = false
		m.creation.failure = res.Err.Error()
		m.creation.scroll = 0
		m.finishOutput(false)
		return nil
	case res.ExitCode != 0:
		reason := createFailureReason(m.output, res.ExitCode)
		m.creation.stage = stageCreateFailed
		m.creation.canceled = false
		m.creation.failure = reason
		m.creation.scroll = 0
		m.finishOutput(false)
		return nil
	}
	return m.finishCreateSuccess()
}

func createFailureReason(lines []string, exitCode int) string {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(sanitizeText(lines[i]))
		if line == "" || strings.HasPrefix(line, "$ ") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "failed") || strings.Contains(lower, "could not") {
			return line
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(sanitizeText(lines[i]))
		if line == "" || strings.HasPrefix(line, "$ ") {
			continue
		}
		return line
	}
	if exitCode != 0 {
		return exitCodeReason(exitCode)
	}
	return ""
}

func (m *Model) finishCreateSuccess() tea.Cmd {
	m.finishOutput(true)
	if m.outputMode == outputFullscreen && m.hasOutput() {
		if m.outputFollow {
			m.outputMode = outputCompact
		} else {
			m.outputMode = outputExpanded
		}
	}
	m.creation = createState{}
	m.page = pageDashboard
	m.phase = phaseDashboard
	m.blocker = nil
	m.drawer = drawerNone
	m.envChecked = false
	m.envScroll = 0
	m.envToken++
	m.report = android.Report{}
	m.projectModel = project.Model{}
	m.selection = project.DefaultSelection()
	m.remembered = map[string]project.Target{}
	m.targetStates = map[targetKey]*targetState{}
	m.refreshStates = map[targetKey]*refreshState{}
	m.buildStates = map[targetKey]*buildState{}
	m.runStates = map[targetKey]*runState{}
	m.desktopStates = map[targetKey]*desktopState{}
	m.activeKey = targetKey{}
	m.runItems = nil
	m.runTargets = nil
	m.runSel = 0
	m.runSelKey = ""
	m.runSelManual = false
	m.devices = nil
	m.avds = nil
	m.avdNames = map[string]string{}
	m.cliChecked = false
	m.cliReport = androidcli.Report{}
	m.outputScroll = 0
	m.outputFollow = true
	m.projectCreated = true
	return detectEnvCmd(m.projectDir, m.homeDir, m.envToken)
}

func newCreateForm(dir string) (createForm, tea.Cmd) {
	styles := textInputStyles()
	form := createForm{}
	form.name = textinput.New()
	form.name.SetStyles(styles)
	form.name.SetValue(defaultProjectName(dir))
	form.appID = textinput.New()
	form.appID.SetStyles(styles)
	form.appID.SetValue(defaultApplicationID(dir))
	form.appID.Blur()
	form.refresh()
	cmd := form.name.Focus()
	return form, cmd
}

func (f *createForm) refresh() {
	f.nameErr = validateProjectName(f.name.Value())
	f.appIDErr = validateApplicationID(f.appID.Value())
}

func (f createForm) valid() bool {
	return f.nameErr == "" && f.appIDErr == ""
}

func (f *createForm) blur() {
	f.name.Blur()
	f.appID.Blur()
}

func (f *createForm) focusField(field createFormField) tea.Cmd {
	f.focus = field
	if field == createFieldName {
		f.appID.Blur()
		return f.name.Focus()
	}
	f.name.Blur()
	return f.appID.Focus()
}

func (f *createForm) focusFirstInvalid() tea.Cmd {
	if f.nameErr != "" {
		return f.focusField(createFieldName)
	}
	if f.appIDErr != "" {
		return f.focusField(createFieldAppID)
	}
	return nil
}

func (f *createForm) updateName(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.name, cmd = f.name.Update(msg)
	f.refresh()
	return cmd
}

func (f *createForm) updateAppID(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	f.appID, cmd = f.appID.Update(msg)
	value := f.appID.Value()
	if normalized := normalizeApplicationIDInput(value); normalized != value {
		pos := f.appID.Position()
		f.appID.SetValue(normalized)
		f.appID.SetCursor(clamp(pos, 0, len(normalized)))
	}
	f.refresh()
	return cmd
}

func defaultProjectName(dir string) string {
	base := projectFolderName(dir)
	words := strings.FieldsFunc(base, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || unicode.IsSpace(r)
	})
	for i, word := range words {
		runes := []rune(word)
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

func defaultApplicationID(dir string) string {
	base := strings.ToLower(projectFolderName(dir))
	var segment strings.Builder
	for _, r := range base {
		if isAppIDSegmentRune(r) {
			segment.WriteRune(r)
		}
	}
	id := "com.example." + segment.String()
	if segment.Len() == 0 || validateApplicationID(id) != "" {
		return "com.example.app"
	}
	return id
}

func projectFolderName(dir string) string {
	cleaned := filepath.Clean(strings.TrimSpace(dir))
	if cleaned == "." || cleaned == string(filepath.Separator) || cleaned == "" {
		return ""
	}
	base := filepath.Base(cleaned)
	if base == "." || base == string(filepath.Separator) {
		return ""
	}
	return base
}

func isAppIDSegmentRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}

func normalizeApplicationIDInput(value string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '.' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

var javaKeywords = map[string]struct{}{
	"abstract": {}, "assert": {}, "boolean": {}, "break": {}, "byte": {},
	"case": {}, "catch": {}, "char": {}, "class": {}, "const": {},
	"continue": {}, "default": {}, "do": {}, "double": {}, "else": {},
	"enum": {}, "extends": {}, "final": {}, "finally": {}, "float": {},
	"for": {}, "goto": {}, "if": {}, "implements": {}, "import": {},
	"instanceof": {}, "int": {}, "interface": {}, "long": {}, "native": {},
	"new": {}, "package": {}, "private": {}, "protected": {}, "public": {},
	"return": {}, "short": {}, "static": {}, "strictfp": {}, "super": {},
	"switch": {}, "synchronized": {}, "this": {}, "throw": {}, "throws": {},
	"transient": {}, "try": {}, "void": {}, "volatile": {}, "while": {},
	"true": {}, "false": {}, "null": {},
}

func validateProjectName(value string) string {
	if strings.TrimSpace(value) == "" {
		return createNameRequired
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return createNameControl
		}
	}
	return ""
}

func validateApplicationID(value string) string {
	if value == "" {
		return createAppIDRequired
	}
	for _, r := range value {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '.') {
			return createAppIDChars
		}
	}
	segments := strings.Split(value, ".")
	if len(segments) < 2 {
		return createAppIDSegments
	}
	for _, segment := range segments {
		if segment == "" {
			return createAppIDEmptySegment
		}
		first := segment[0]
		if !((first >= 'a' && first <= 'z') || first == '_') {
			return createAppIDSegmentStart
		}
		if _, ok := javaKeywords[segment]; ok {
			return createAppIDKeyword(segment)
		}
	}
	return ""
}

func (m *Model) scrollCreation(key string) {
	w, h := m.screenSize()
	if w < 4 || h < 2 {
		return
	}
	plan := m.creationFramePlan(w, h)
	var rows int
	switch m.creation.stage {
	case stageCreateProbeFailed:
		rows = len(m.creationProbeRows(plan.cw))
	case stageCreateFailed:
		rows = len(m.creationFailedRows(plan.cw))
	default:
		return
	}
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
		return []hint{
			{key: "enter", label: createHintCreate, priority: 1},
			{key: "esc", label: hintBack, priority: 1},
			{key: "tab", label: createHintField, priority: 2},
		}
	case stageCreateCreating:
		return []hint{
			{key: "esc", label: hintCancel, priority: 1},
			{key: "l", label: hintToggle, priority: 2},
			{key: "↑↓", label: hintScroll, priority: 2},
		}
	case stageCreateFailed:
		if m.outputMode == outputFullscreen && m.hasOutput() {
			return []hint{
				{key: "esc", label: hintClose, priority: 1},
				{key: "l", label: hintToggle, priority: 2},
				{key: "↑↓", label: hintScroll, priority: 2},
			}
		}
		return []hint{
			{key: "enter", label: createHintRetry, priority: 1},
			{key: "R", label: createHintRetry, priority: 1},
			{key: "l", label: hintLog, priority: 2},
			{key: "↑↓", label: hintScroll, priority: 3},
			{key: "esc", label: hintBack, priority: 4},
		}
	}
	return nil
}
