package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/runner"
)

func creationDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func creationFormModel(t *testing.T, name string) Model {
	t.Helper()
	m := New(creationDir(t, name), "/Users/dev")
	m.phase = phaseDashboard
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusFound,
		Path:   "/bin/android",
		OS:     "darwin",
		Arch:   "arm64",
	}, templateProbe())
	next, _ := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.creation.stage != stageCreateForm {
		t.Fatalf("stage = %v, want form", m.creation.stage)
	}
	return m
}

func typeText(m Model, text string) Model {
	for _, r := range text {
		msg := tea.KeyPressMsg{Code: r, Text: string(r)}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func clearField(t *testing.T, m Model) Model {
	t.Helper()
	next, _ := m.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	return next.(Model)
}

func TestDefaultProjectName(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{dir: "/projects/my-app", want: "My App"},
		{dir: "/projects/lightlaunchpad", want: "Lightlaunchpad"},
		{dir: "/projects/my_app.test v2", want: "My App Test V2"},
		{dir: "/projects/MyApp", want: "MyApp"},
		{dir: "/", want: ""},
	}
	for _, tt := range tests {
		if got := defaultProjectName(tt.dir); got != tt.want {
			t.Errorf("defaultProjectName(%q) = %q, want %q", tt.dir, got, tt.want)
		}
	}
}

func TestDefaultApplicationID(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{dir: "/projects/my-app", want: "com.example.myapp"},
		{dir: "/projects/My_App", want: "com.example.myapp"},
		{dir: "/projects/lightlaunchpad", want: "com.example.lightlaunchpad"},
		{dir: "/projects/app2", want: "com.example.app2"},
		{dir: "/projects/123app", want: "com.example.app"},
		{dir: "/projects/мой-проект", want: "com.example.app"},
		{dir: "/projects/class", want: "com.example.app"},
		{dir: "/projects/", want: "com.example.projects"},
		{dir: "/", want: "com.example.app"},
	}
	for _, tt := range tests {
		if got := defaultApplicationID(tt.dir); got != tt.want {
			t.Errorf("defaultApplicationID(%q) = %q, want %q", tt.dir, got, tt.want)
		}
	}
}

func TestValidateProjectName(t *testing.T) {
	tests := []struct {
		value string
		want  string
	}{
		{value: "My App"},
		{value: "  Проект  "},
		{value: "", want: createNameRequired},
		{value: "   ", want: createNameRequired},
		{value: "My\nApp", want: createNameControl},
		{value: "My\tApp", want: createNameControl},
	}
	for _, tt := range tests {
		if got := validateProjectName(tt.value); got != tt.want {
			t.Errorf("validateProjectName(%q) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestValidateApplicationID(t *testing.T) {
	tests := []struct {
		value string
		want  string
	}{
		{value: "com.example.app"},
		{value: "com.example.my_app2"},
		{value: "a.b"},
		{value: "com._app"},
		{value: "", want: createAppIDRequired},
		{value: "com", want: createAppIDSegments},
		{value: "com.", want: createAppIDEmptySegment},
		{value: ".com", want: createAppIDEmptySegment},
		{value: "com..app", want: createAppIDEmptySegment},
		{value: "com.1app", want: createAppIDSegmentStart},
		{value: "com.example.App", want: createAppIDChars},
		{value: "com.exa-mple", want: createAppIDChars},
		{value: "com.exa mple", want: createAppIDChars},
		{value: "com.class.app", want: createAppIDKeyword("class")},
		{value: "com.true.app", want: createAppIDKeyword("true")},
	}
	for _, tt := range tests {
		if got := validateApplicationID(tt.value); got != tt.want {
			t.Errorf("validateApplicationID(%q) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestNormalizeApplicationIDInput(t *testing.T) {
	tests := []struct {
		value string
		want  string
	}{
		{value: "Com.Example.App", want: "com.example.app"},
		{value: "com.Example!", want: "com.example"},
		{value: "com.привет.app", want: "com..app"},
		{value: "com.example_2", want: "com.example_2"},
	}
	for _, tt := range tests {
		if got := normalizeApplicationIDInput(tt.value); got != tt.want {
			t.Errorf("normalizeApplicationIDInput(%q) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestCreationFormPrefillsDefaults(t *testing.T) {
	m := creationFormModel(t, "my-app")
	if got := m.creation.form.name.Value(); got != "My App" {
		t.Errorf("name = %q, want My App", got)
	}
	if got := m.creation.form.appID.Value(); got != "com.example.myapp" {
		t.Errorf("app id = %q, want com.example.myapp", got)
	}
	content := m.renderTemplates(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"New project",
		"Template: empty-activity (default)",
		"Name",
		"My App",
		"Application ID",
		"com.example.myapp",
		"Namespace mirrors Application ID",
		"enter create",
		"esc back",
		"tab switch field",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("form missing %q:\n%s", want, text)
		}
	}
}

func TestCreationFormNormalizesAppIDInput(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyTab))
	m = next.(Model)
	if m.creation.form.focus != createFieldAppID {
		t.Fatalf("tab focus = %v, want application id", m.creation.form.focus)
	}
	m = clearField(t, m)
	m = typeText(m, "Com.Example!.App")
	if got := m.creation.form.appID.Value(); got != "com.example.app" {
		t.Fatalf("app id after typing = %q, want com.example.app", got)
	}
	if m.creation.form.appIDErr != "" {
		t.Fatalf("unexpected app id error: %q", m.creation.form.appIDErr)
	}
	next, _ = m.Update(specialKey(tea.KeyTab))
	m = next.(Model)
	if m.creation.form.focus != createFieldName {
		t.Fatalf("tab from app id focus = %v, want name", m.creation.form.focus)
	}
}

func TestCreationFormInvalidBlocksCreationAndHighlightsErrors(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyTab))
	m = next.(Model)
	m = clearField(t, m)
	m = typeText(m, "com.1app")
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateForm {
		t.Fatalf("invalid application id must not start creation, running=%v stage=%v", m.running, m.creation.stage)
	}
	if m.creation.form.appIDErr != createAppIDSegmentStart {
		t.Fatalf("app id error = %q, want segment start message", m.creation.form.appIDErr)
	}
	text := plain(m.renderTemplates(120, 40))
	if !strings.Contains(text, createAppIDSegmentStart) {
		t.Fatalf("form should show inline application id error:\n%s", text)
	}
	if m.creation.form.focus != createFieldAppID {
		t.Fatalf("invalid submit focus = %v, want application id", m.creation.form.focus)
	}

	next, _ = m.Update(specialKey(tea.KeyTab))
	m = next.(Model)
	m = clearField(t, m)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateForm {
		t.Fatalf("empty name must not start creation, running=%v stage=%v", m.running, m.creation.stage)
	}
	if m.creation.form.nameErr != createNameRequired {
		t.Fatalf("name error = %q, want required message", m.creation.form.nameErr)
	}
	if m.creation.form.focus != createFieldName {
		t.Fatalf("invalid submit focus = %v, want name", m.creation.form.focus)
	}
	text = plain(m.renderTemplates(120, 40))
	if !strings.Contains(text, createNameRequired) {
		t.Fatalf("form should show inline name error:\n%s", text)
	}
}

func TestCreationFormKeywordError(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyTab))
	m = next.(Model)
	m = clearField(t, m)
	m = typeText(m, "com.class.app")
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateForm {
		t.Fatalf("keyword segment must not start creation, running=%v stage=%v", m.running, m.creation.stage)
	}
	want := createAppIDKeyword("class")
	if m.creation.form.appIDErr != want {
		t.Fatalf("app id error = %q, want %q", m.creation.form.appIDErr, want)
	}
}

func TestCreationFormTrimsNameAndStartsCreate(t *testing.T) {
	m := creationFormModel(t, "my-app")
	m = clearField(t, m)
	m = typeText(m, "  My App  ")
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.running || m.creation.stage != stageCreateCreating || m.taskPanel != panelCreate {
		t.Fatalf("valid submit should start creation, running=%v stage=%v panel=%v", m.running, m.creation.stage, m.taskPanel)
	}
	if cmd == nil {
		t.Fatal("creation start should return a command")
	}
	if got := m.creation.form.name.Value(); got != "My App" {
		t.Fatalf("trimmed form name = %q, want My App", got)
	}
	if len(m.output) == 0 {
		t.Fatal("creation command should be shown in Output")
	}
	for _, want := range []string{
		"$ android --no-metrics",
		"create empty-activity",
		"--name=My App",
		"--application-id=com.example.myapp",
		"--namespace=com.example.myapp",
		"--output=" + m.projectDir,
	} {
		if !strings.Contains(m.output[0], want) {
			t.Errorf("creation command missing %q: %s", want, m.output[0])
		}
	}
}

func TestCreationStreamsOutputAndOpensDashboardOnSuccess(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, cmd := m.Update(createStartedMsg{run: &runner.Session{}})
	m = next.(Model)
	if cmd == nil || m.createRun == nil {
		t.Fatal("create start should attach session and wait for events")
	}
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindLine, Line: "Created project files"}, ok: true})
	m = next.(Model)
	text := plain(m.renderTemplates(120, 40))
	for _, want := range []string{"Create project", "Creating project", "Created project files", "esc cancel", "l toggle", "↑↓ scroll"} {
		if !strings.Contains(text, want) {
			t.Errorf("creating screen missing %q:\n%s", want, text)
		}
	}
	next, cmd = m.Update(spinnerTickMsg{})
	m = next.(Model)
	if m.spinnerFrame != 1 || cmd == nil {
		t.Fatalf("creating spinner should advance, frame=%d cmd=%v", m.spinnerFrame, cmd)
	}

	next, cmd = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{}}, ok: true})
	m = next.(Model)
	if m.page != pageDashboard || m.running || !m.projectCreated {
		t.Fatalf("success should open dashboard, page=%v running=%v created=%v", m.page, m.running, m.projectCreated)
	}
	if cmd == nil {
		t.Fatal("success should re-run environment detection")
	}
	if m.envChecked {
		t.Fatal("environment should be checked again after creation")
	}
	if m.outputMode != outputCompact {
		t.Fatalf("output mode after success = %v, want compact", m.outputMode)
	}
	dashboard := plain(m.renderDashboard(120, 40))
	for _, want := range []string{"Project created", "Checking environment…", "Created project files"} {
		if !strings.Contains(dashboard, want) {
			t.Errorf("dashboard after creation missing %q:\n%s", want, dashboard)
		}
	}
	if strings.Contains(dashboard, "SYNC synced") {
		t.Fatalf("dashboard should not auto-sync:\n%s", dashboard)
	}

	stale := envMsg{report: android.Report{IsProject: false}, token: m.envToken - 1}
	next, _ = m.Update(stale)
	m = next.(Model)
	if m.envChecked {
		t.Fatal("stale environment result should be ignored after creation")
	}
	next, _ = m.Update(envMsg{report: readyReport(), token: m.envToken})
	m = next.(Model)
	if !m.envChecked {
		t.Fatal("fresh environment result should be accepted")
	}
	dashboard = plain(m.renderDashboard(120, 40))
	for _, want := range []string{"Project created", "Initial sync needed"} {
		if !strings.Contains(dashboard, want) {
			t.Errorf("dashboard after environment missing %q:\n%s", want, dashboard)
		}
	}
	if m.running {
		t.Fatal("creation must not start Sync automatically")
	}
}

func TestCreationFailureShowsReasonAndOutputAndAllowsRetryAndBack(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(createStartedMsg{run: &runner.Session{}})
	m = next.(Model)
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindLine, Line: "Error: template failed"}, ok: true})
	m = next.(Model)
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}}, ok: true})
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateFailed || m.creation.canceled {
		t.Fatalf("failure state running=%v stage=%v canceled=%v", m.running, m.creation.stage, m.creation.canceled)
	}
	if m.creation.failure != "Error: template failed" {
		t.Fatalf("failure reason = %q", m.creation.failure)
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("failed creation output mode = %v, want expanded", m.outputMode)
	}
	content := m.renderTemplates(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"Project creation failed",
		"Reason: Error: template failed",
		"Output:",
		"Error: template failed",
		"enter retry",
		"R retry",
		"esc back",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("failed creation screen missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(specialKey(tea.KeyEsc))
	m = next.(Model)
	if m.creation.stage != stageCreateForm {
		t.Fatalf("esc should return to form, stage=%v", m.creation.stage)
	}
	if m.creation.form.name.Value() != "My App" || m.creation.form.appID.Value() != "com.example.myapp" {
		t.Fatal("form values should be preserved after failure")
	}

	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(createStartedMsg{run: &runner.Session{}})
	m = next.(Model)
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 2}}, ok: true})
	m = next.(Model)
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if !m.running || m.creation.stage != stageCreateCreating || cmd == nil {
		t.Fatalf("R should retry creation, running=%v stage=%v cmd=%v", m.running, m.creation.stage, cmd)
	}
}

func TestCreationStartFailureAndCancel(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(createStartedMsg{err: errors.New("create project: boom")})
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateFailed {
		t.Fatalf("start failure should land on failed screen, running=%v stage=%v", m.running, m.creation.stage)
	}
	if !strings.Contains(m.creation.failure, "boom") {
		t.Fatalf("start failure reason = %q", m.creation.failure)
	}

	next, _ = m.Update(specialKey(tea.KeyEsc))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(createStartedMsg{run: &runner.Session{}})
	m = next.(Model)
	next, cmd := m.Update(specialKey(tea.KeyEsc))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("esc while creating should cancel the process")
	}
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}}, ok: true})
	m = next.(Model)
	if m.running || m.creation.stage != stageCreateFailed || !m.creation.canceled {
		t.Fatalf("cancel should land on canceled screen, running=%v stage=%v canceled=%v", m.running, m.creation.stage, m.creation.canceled)
	}
	text := plain(m.renderTemplates(120, 40))
	if !strings.Contains(text, "Project creation canceled") {
		t.Fatalf("canceled screen missing title:\n%s", text)
	}
	next, _ = m.Update(specialKey(tea.KeyEsc))
	m = next.(Model)
	if m.creation.stage != stageCreateForm {
		t.Fatalf("esc from canceled should return to form, stage=%v", m.creation.stage)
	}
}

func TestCreationFullLogToggleWhileRunning(t *testing.T) {
	m := creationFormModel(t, "my-app")
	next, _ := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.Update(createStartedMsg{run: &runner.Session{}})
	m = next.(Model)
	next, _ = m.Update(createEventMsg{event: runner.Event{Kind: runner.KindLine, Line: "full log marker"}, ok: true})
	m = next.(Model)
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen {
		t.Fatalf("l should open full-screen output, mode=%v", m.outputMode)
	}
	text := plain(m.renderTemplates(120, 40))
	for _, want := range []string{"Output · full-screen", "full log marker", "esc cancel", "l toggle"} {
		if !strings.Contains(text, want) {
			t.Errorf("full-screen creation log missing %q:\n%s", want, text)
		}
	}
	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputExpanded {
		t.Fatalf("l should close full-screen output, mode=%v", m.outputMode)
	}
}

func TestCreationFormScreensFillTerminal(t *testing.T) {
	m := creationFormModel(t, "my-app")
	sizes := [][2]int{{120, 40}, {80, 24}, {40, 20}, {20, 8}, {20, 5}, {10, 4}, {3, 3}, {2, 2}}
	for _, size := range sizes {
		assertScreenSize(t, m.renderTemplates(size[0], size[1]), size[0], size[1])
	}
	creating := m
	next, _ := creating.Update(specialKey(tea.KeyEnter))
	creating = next.(Model)
	creating.output = append(creating.output, "line one", "line two")
	for _, size := range sizes {
		assertScreenSize(t, creating.renderTemplates(size[0], size[1]), size[0], size[1])
	}
	failed := creating
	next, _ = failed.Update(createStartedMsg{run: &runner.Session{}})
	failed = next.(Model)
	next, _ = failed.Update(createEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}}, ok: true})
	failed = next.(Model)
	for _, size := range sizes {
		assertScreenSize(t, failed.renderTemplates(size[0], size[1]), size[0], size[1])
	}
}
