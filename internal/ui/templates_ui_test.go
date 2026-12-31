package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/androidcli"
)

func emptyCreationModel(t *testing.T) Model {
	t.Helper()
	m := New(t.TempDir(), "/Users/dev")
	if m.page != pageTemplates {
		t.Fatalf("empty folder page = %v, want templates", m.page)
	}
	m.phase = phaseDashboard
	return m
}

func applyCreateCheck(t *testing.T, m Model, report androidcli.Report, probe androidcli.CreateProbe) Model {
	t.Helper()
	next, _ := m.Update(createCheckMsg{report: report, probe: probe})
	return next.(Model)
}

func templateProbe() androidcli.CreateProbe {
	return androidcli.CreateProbe{
		OK: true,
		Templates: []androidcli.Template{
			{Name: "empty-activity-lightbuild", Description: "Empty Activity (Experimental)", Tags: []string{"compose", "lightbuild"}},
			{Name: "empty-activity", Description: "Empty Activity", Tags: []string{"compose", "activity"}, Default: true},
		},
	}
}

func assertQuitCmd(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected quit command")
	}
}

func TestEmptyFolderOpensCreationAfterSplash(t *testing.T) {
	m := New(t.TempDir(), "/Users/dev")
	if m.phase != phaseSplash {
		t.Fatal("startup should begin on splash")
	}
	if m.page != pageTemplates || m.creation.stage != stageCreateChecking {
		t.Fatalf("empty folder should be routed to creation, page=%v stage=%v", m.page, m.creation.stage)
	}
	if got := m.View().Content; got != renderSplash(80, 24, m.splashFrame) {
		t.Fatal("splash should render before the creation screen")
	}

	next, _ := m.Update(splashDoneMsg{})
	m = next.(Model)
	text := plain(m.View().Content)
	for _, want := range []string{"Create project", "Checking Android CLI"} {
		if !strings.Contains(text, want) {
			t.Errorf("creation screen after splash missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Not an Android project") {
		t.Errorf("creation screen should not show dashboard blocker:\n%s", text)
	}
}

func TestEmptyFolderCreationSkipsSplashAndStartsProbe(t *testing.T) {
	m := New(t.TempDir(), "/Users/dev")
	m.checkCreate = func() createCheck {
		return createCheck{
			report: androidcli.Report{Status: androidcli.StatusFound, Path: "/bin/android", Version: "1.2.0"},
			probe:  templateProbe(),
		}
	}
	next, cmd := m.Update(key("x"))
	m = next.(Model)
	if m.phase != phaseDashboard || m.page != pageTemplates {
		t.Fatalf("key should skip splash into creation, phase=%v page=%v", m.phase, m.page)
	}
	if cmd != nil {
		t.Fatal("skip splash should not start duplicate checks")
	}

	msg := m.createCheckCmd()()
	checkMsg, ok := msg.(createCheckMsg)
	if !ok {
		t.Fatalf("createCheckCmd returned %T", msg)
	}
	next, _ = m.Update(checkMsg)
	m = next.(Model)
	if m.creation.stage != stageCreateList {
		t.Fatalf("stage = %v, want list", m.creation.stage)
	}
}

func TestEmptyFolderRules(t *testing.T) {
	tests := []struct {
		name       string
		dirs       []string
		files      []string
		wantCreate bool
	}{
		{name: "empty", wantCreate: true},
		{name: "git only", dirs: []string{".git"}, wantCreate: true},
		{name: "ds store only", files: []string{".DS_Store"}, wantCreate: true},
		{name: "git and ds store", dirs: []string{".git"}, files: []string{".DS_Store"}, wantCreate: true},
		{name: "readme", files: []string{"README.md"}, wantCreate: false},
		{name: "settings", files: []string{"settings.gradle.kts"}, wantCreate: false},
		{name: "hidden file", files: []string{".gitignore"}, wantCreate: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, d := range tt.dirs {
				if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for _, f := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			m := New(dir, "/Users/dev")
			if tt.wantCreate {
				if m.page != pageTemplates {
					t.Fatalf("page = %v, want templates", m.page)
				}
				return
			}
			if m.page != pageDashboard {
				t.Fatalf("page = %v, want dashboard", m.page)
			}
		})
	}
}

func TestNonEmptyFolderKeepsDashboardBlocker(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(dir, "/Users/dev")
	next, _ := m.Update(splashDoneMsg{})
	m = next.(Model)
	report := android.Report{
		IsProject: false,
		Checks: []android.Check{{
			ID:    android.CheckProject,
			Label: "settings.gradle",
			Hint:  "Run from an Android project root",
		}},
	}
	next, _ = m.Update(envMsg{report: report})
	m = next.(Model)
	if m.page != pageDashboard {
		t.Fatalf("page = %v, want dashboard", m.page)
	}
	text := plain(m.View().Content)
	if !strings.Contains(text, "Not an Android project") {
		t.Fatalf("non-empty folder should keep dashboard blocker:\n%s", text)
	}
}

func TestCreateMissingCLIShowsInstallScreen(t *testing.T) {
	m := emptyCreationModel(t)
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusMissing,
		OS:     "darwin",
		Arch:   "arm64",
	}, androidcli.CreateProbe{})
	if m.creation.stage != stageCreateInstall {
		t.Fatalf("stage = %v, want install", m.creation.stage)
	}
	content := m.renderTemplates(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"Create project",
		"Android CLI not found",
		androidcli.InstallHint("darwin", "arm64"),
		androidcli.DocsURL,
		"Android CLI is required to create a project.",
		"LightLaunchpad has no templates of its own.",
		"[R] to recheck",
		"R recheck",
		"esc quit",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("install screen missing %q:\n%s", want, text)
		}
	}

	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if m.creation.stage != stageCreateChecking {
		t.Fatalf("R should recheck CLI, stage = %v", m.creation.stage)
	}
	if cmd == nil {
		t.Fatal("R should start a new create probe")
	}
	next, cmd = m.Update(key("esc"))
	if next.(Model).page != pageTemplates {
		t.Fatal("esc should stay on creation page before quitting")
	}
	assertQuitCmd(t, cmd)

	next, cmd = m.Update(key("q"))
	assertQuitCmd(t, cmd)
	_ = next
}

func TestCreateProbeFailureShowsReasonAndOutput(t *testing.T) {
	m := emptyCreationModel(t)
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusFound,
		Path:   "/bin/android",
		OS:     "linux",
		Arch:   "amd64",
	}, androidcli.CreateProbe{
		Reason: "unknown command create",
		Output: "usage: android\nline two\nline three",
	})
	if m.creation.stage != stageCreateProbeFailed {
		t.Fatalf("stage = %v, want probe failed", m.creation.stage)
	}
	content := m.renderTemplates(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"Create project",
		"Android CLI could not create a project",
		"Reason: unknown command create",
		"Output:",
		"usage: android",
		"line two",
		"line three",
		"R retry",
		"esc quit",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("probe failure screen missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, createInstallLabel) {
		t.Errorf("probe failure should not be an install screen:\n%s", text)
	}

	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if m.creation.stage != stageCreateChecking || cmd == nil {
		t.Fatalf("R should retry probe, stage=%v cmd=%v", m.creation.stage, cmd)
	}

	next, cmd = m.Update(key("q"))
	assertQuitCmd(t, cmd)
	_ = next
}

func TestCreateProbeFailureScrollsOutput(t *testing.T) {
	m := emptyCreationModel(t)
	var lines []string
	for i := 0; i < 40; i++ {
		lines = append(lines, "output line")
	}
	lines[39] = "tail marker"
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusFound,
		Path:   "/bin/android",
	}, androidcli.CreateProbe{Reason: "failed", Output: strings.Join(lines, "\n")})

	before := plain(m.renderTemplates(80, 24))
	if strings.Contains(before, "tail marker") {
		t.Fatal("long output should be clipped before scrolling")
	}
	next, _ := m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	after := plain(m.renderTemplates(80, 24))
	if !strings.Contains(after, "tail marker") {
		t.Fatalf("end should scroll to tail:\n%s", after)
	}
	assertScreenSize(t, m.renderTemplates(80, 24), 80, 24)
}

func TestCreateListsTemplatesAndSelectsDefault(t *testing.T) {
	m := emptyCreationModel(t)
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusUnsupported,
		Path:   "/bin/android",
		OS:     "darwin",
		Arch:   "arm64",
	}, templateProbe())
	if m.creation.stage != stageCreateList {
		t.Fatalf("stage = %v, want list", m.creation.stage)
	}
	if m.creation.cursor != 1 {
		t.Fatalf("cursor = %d, want default template selected", m.creation.cursor)
	}
	content := m.renderTemplates(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, want := range []string{
		"Create project",
		"Choose a template",
		"empty-activity (default)",
		"Empty Activity",
		"compose, activity",
		"empty-activity-lightbuild",
		"Empty Activity (Experimental)",
		"compose, lightbuild",
		"↑↓ select",
		"enter choose",
		"R reload",
		"esc quit",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("template list missing %q:\n%s", want, text)
		}
	}

	next, _ := m.Update(key("up"))
	m = next.(Model)
	if m.creation.cursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", m.creation.cursor)
	}
	next, _ = m.Update(key("down"))
	m = next.(Model)
	if m.creation.cursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", m.creation.cursor)
	}
	next, _ = m.Update(key("R"))
	m = next.(Model)
	if m.creation.stage != stageCreateChecking {
		t.Fatalf("R should reload templates, stage = %v", m.creation.stage)
	}
	m = applyCreateCheck(t, m, androidcli.Report{Status: androidcli.StatusFound, Path: "/bin/android"}, templateProbe())

	next, _ = m.Update(key("up"))
	m = next.(Model)
	next, _ = m.Update(key("enter"))
	m = next.(Model)
	if m.creation.stage != stageCreateForm {
		t.Fatalf("enter should open form placeholder, stage = %v", m.creation.stage)
	}
	if m.creation.selected.Name != "empty-activity-lightbuild" {
		t.Fatalf("selected template = %+v", m.creation.selected)
	}
	formText := plain(m.renderTemplates(120, 40))
	for _, want := range []string{"New project", "Template: empty-activity-lightbuild", "esc back"} {
		if !strings.Contains(formText, want) {
			t.Errorf("form placeholder missing %q:\n%s", want, formText)
		}
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.creation.stage != stageCreateList {
		t.Fatalf("esc should return to list, stage = %v", m.creation.stage)
	}

	next, cmd := m.Update(key("esc"))
	assertQuitCmd(t, cmd)
	_ = next
}

func TestCreateRandomProbeFallbackStillListsDefault(t *testing.T) {
	m := emptyCreationModel(t)
	m = applyCreateCheck(t, m, androidcli.Report{
		Status: androidcli.StatusFound,
		Path:   "/bin/android",
	}, androidcli.CreateProbe{OK: true, Templates: androidcli.DefaultTemplates()})
	if m.creation.stage != stageCreateList {
		t.Fatalf("stage = %v, want list", m.creation.stage)
	}
	text := plain(m.renderTemplates(120, 40))
	for _, want := range []string{"default (default)", "Choose a template"} {
		if !strings.Contains(text, want) {
			t.Errorf("fallback list missing %q:\n%s", want, text)
		}
	}
}

func TestCreateSpinnerTicksOnlyWhileChecking(t *testing.T) {
	m := emptyCreationModel(t)
	next, cmd := m.Update(spinnerTickMsg{})
	m = next.(Model)
	if m.spinnerFrame != 1 || cmd == nil {
		t.Fatalf("checking spinner should advance, frame=%d cmd=%v", m.spinnerFrame, cmd)
	}
	m = applyCreateCheck(t, m, androidcli.Report{Status: androidcli.StatusMissing, OS: "darwin", Arch: "arm64"}, androidcli.CreateProbe{})
	next, cmd = m.Update(spinnerTickMsg{})
	m = next.(Model)
	if cmd != nil {
		t.Fatal("spinner should stop after check completes")
	}
}

func TestCreateScreenFillsTerminal(t *testing.T) {
	sizes := [][2]int{{120, 40}, {80, 24}, {40, 20}, {20, 8}, {20, 5}, {10, 4}, {3, 3}, {2, 2}}
	states := []struct {
		name   string
		report androidcli.Report
		probe  androidcli.CreateProbe
	}{
		{name: "checking"},
		{name: "install", report: androidcli.Report{Status: androidcli.StatusMissing, OS: "windows", Arch: "amd64"}},
		{name: "probe failed", report: androidcli.Report{Status: androidcli.StatusFound, Path: "/bin/android"}, probe: androidcli.CreateProbe{Reason: "boom", Output: "first\nsecond"}},
		{name: "list", report: androidcli.Report{Status: androidcli.StatusFound, Path: "/bin/android"}, probe: templateProbe()},
		{name: "form", report: androidcli.Report{Status: androidcli.StatusFound, Path: "/bin/android"}, probe: templateProbe()},
	}
	for _, state := range states {
		base := emptyCreationModel(t)
		if state.name != "checking" {
			base = applyCreateCheck(t, base, state.report, state.probe)
		}
		if state.name == "form" {
			next, _ := base.Update(key("enter"))
			base = next.(Model)
		}
		for _, size := range sizes {
			content := base.renderTemplates(size[0], size[1])
			assertScreenSize(t, content, size[0], size[1])
		}
	}
}
