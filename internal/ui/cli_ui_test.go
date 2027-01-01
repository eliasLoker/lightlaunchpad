package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
)

func modelWithCLI(report androidcli.Report) Model {
	m := richModel()
	m.detectCLI = func() androidcli.Report { return report }
	next, _ := m.Update(cliMsg{report: report})
	return next.(Model)
}

func applyCLIMsg(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	msg := cmd()
	if _, ok := msg.(cliMsg); !ok {
		t.Fatalf("expected cliMsg, got %T", msg)
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestCLIToolsTileVisibility(t *testing.T) {
	before := dashboardModel()
	if before.showCLIToolsTile() {
		t.Fatal("Android CLI tile should be hidden before discovery")
	}
	if text := plain(renderDashboard(before, 120, 40)); strings.Contains(text, "ANDROID CLI") || strings.Contains(text, "c Android CLI") {
		t.Errorf("pre-discovery dashboard should not show Android CLI:\n%s", text)
	}

	desktop := dashboardModel()
	desktop.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":desktop", "desktop", project.KindDesktopApp),
	}))
	if desktop.showCLIToolsTile() {
		t.Fatal("desktop-only project should hide the Android CLI tile")
	}
	if text := plain(renderDashboard(desktop, 120, 40)); strings.Contains(text, "ANDROID CLI") {
		t.Errorf("desktop-only dashboard should not show Android CLI:\n%s", text)
	}

	lib := dashboardModel()
	lib.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":lib", "lib", project.KindAndroidLibrary),
	}))
	if !lib.showCLIToolsTile() {
		t.Fatal("Android library module should show the Android CLI tile")
	}

	m := richModel()
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"[C] ANDROID CLI", "c Android CLI"} {
		if !strings.Contains(text, want) {
			t.Errorf("Android dashboard missing %q:\n%s", want, text)
		}
	}
}

func TestCLIToolsMissingStateScreen(t *testing.T) {
	report := androidcli.Report{Status: androidcli.StatusMissing, OS: "darwin", Arch: "arm64"}
	m := modelWithCLI(report)
	next, cmd := m.Update(key("c"))
	m = next.(Model)
	if m.page != pageCLITools {
		t.Fatal("c should open the Android CLI page")
	}
	if cmd != nil {
		t.Fatal("already checked CLI should not run another check on entry")
	}

	content := m.renderCLITools(120, 40)
	assertScreenSize(t, content, 120, 40)
	text := plain(content)
	for _, unwanted := range []string{":app · Debug", "[T]"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("Android CLI screen should not show the target drawer control %q:\n%s", unwanted, text)
		}
	}
	for _, want := range []string{
		"Android CLI",
		"✗ Android CLI not found",
		"Install:",
		"darwin_arm64",
		"Docs:",
		androidcli.DocsURL,
		"SCREENSHOTS",
		"disabled",
		"Android CLI is not installed",
		"Compose @Preview",
		"press [R] to recheck",
		"enter open",
		"R recheck",
		"esc back",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Android CLI screen missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageDashboard {
		t.Fatal("esc should return to the dashboard")
	}
	if len(m.output) != 2 || m.outputMode != outputCompact {
		t.Fatalf("dashboard state was not preserved: output=%v mode=%v", m.output, m.outputMode)
	}
}

func TestCLIToolsCheckOnEntryAndRecheck(t *testing.T) {
	calls := 0
	report := androidcli.Report{Status: androidcli.StatusMissing, OS: "linux", Arch: "amd64"}
	m := richModel()
	m.detectCLI = func() androidcli.Report {
		calls++
		return report
	}

	next, cmd := m.Update(key("c"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("entering the screen should check CLI when not checked yet")
	}
	m = applyCLIMsg(t, m, cmd)
	if calls != 1 || !m.cliChecked || m.cliReport.Status != androidcli.StatusMissing {
		t.Fatalf("entry check calls=%d checked=%v report=%+v", calls, m.cliChecked, m.cliReport)
	}

	next, _ = m.Update(key("esc"))
	m = next.(Model)
	next, cmd = m.Update(key("c"))
	m = next.(Model)
	if cmd != nil || calls != 1 {
		t.Fatalf("re-entering the screen should reuse the session check: calls=%d cmd=%v", calls, cmd != nil)
	}

	next, cmd = m.Update(key("R"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("R should force a fresh CLI check")
	}
	m = applyCLIMsg(t, m, cmd)
	if calls != 2 {
		t.Fatalf("R check calls = %d, want 2", calls)
	}
}

func TestCLIToolsScreenSizes(t *testing.T) {
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusMissing, OS: "windows", Arch: "amd64"})
	m.page = pageCLITools
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {20, 6}, {4, 2}, {3, 1}} {
		content := m.renderCLITools(size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestCLIToolsFoundStateShowsPathAndVersion(t *testing.T) {
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusFound, Version: "1.1.17205650", Path: "/usr/local/bin/android", OS: "darwin", Arch: "arm64"})
	m.page = pageCLITools
	text := plain(m.renderCLITools(120, 40))
	for _, want := range []string{"✓ Android CLI found", "1.1.17205650", "/usr/local/bin/android", "SCREENSHOTS"} {
		if !strings.Contains(text, want) {
			t.Errorf("found CLI screen missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "disabled") || strings.Contains(text, "has not been checked yet") {
		t.Errorf("found CLI screen should enable Screenshots:\n%s", text)
	}
	if !m.cliScreenshotsEnabled() {
		t.Fatal("Screenshots should be enabled when CLI is found")
	}
}

func TestCLIToolsUnsupportedState(t *testing.T) {
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusUnsupported, Version: "0.9.1", Path: "/usr/local/bin/android", OS: "linux", Arch: "amd64"})
	m.page = pageCLITools
	text := plain(m.renderCLITools(120, 40))
	for _, want := range []string{
		"✗ Android CLI unsupported",
		"0.9.1",
		"/usr/local/bin/android",
		"Upgrade:",
		"linux_x86_64",
		"Docs:",
		androidcli.DocsURL,
		"SCREENSHOTS",
		"disabled",
		"too old",
		"Upgrade Android CLI",
		"press [R] to recheck",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("unsupported CLI screen missing %q:\n%s", want, text)
		}
	}
	if m.cliScreenshotsEnabled() {
		t.Fatal("Screenshots should stay disabled for unsupported CLI")
	}
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd != nil || m.page != pageCLITools || m.running {
		t.Fatal("enter must not start previews when CLI is unsupported")
	}
}

func TestCLIToolsEnterOpensPreviewsWhenFound(t *testing.T) {
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusFound, Version: "1.1.17205650", Path: "/usr/local/bin/android", OS: "darwin", Arch: "arm64"})
	next, _ := m.Update(key("c"))
	m = next.(Model)
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd == nil || m.page != pagePreviews || !m.running || m.taskPanel != panelPreviewScan {
		t.Fatalf("enter should open previews and start discovery: page=%v running=%v panel=%v cmd=%v", m.page, m.running, m.taskPanel, cmd != nil)
	}
	if len(m.previewScanModules()) != 3 {
		t.Fatalf("scan modules = %+v", m.previewScanModules())
	}
}

func TestCLIAvailabilityDoesNotAffectTaskReadiness(t *testing.T) {
	m := richModel()
	beforeReadiness := plainStyled(m.readinessRows(100))
	beforeChecks := m.report.FailedChecks(m.selection.Platform)
	beforeSync, _ := m.actionAvailability(actionSync)
	beforeBuild, _ := m.actionAvailability(actionBuild)
	beforeRun, _ := m.actionAvailability(actionRun)

	next, _ := m.Update(cliMsg{report: androidcli.Report{Status: androidcli.StatusMissing, OS: "darwin", Arch: "arm64"}})
	m = next.(Model)

	if after := plainStyled(m.readinessRows(100)); after != beforeReadiness {
		t.Errorf("CLI check changed readiness:\nbefore:\n%s\nafter:\n%s", beforeReadiness, after)
	}
	if m.report.FailedChecks(m.selection.Platform) != beforeChecks {
		t.Fatal("CLI check changed failed environment checks")
	}
	if ok, _ := m.actionAvailability(actionSync); ok != beforeSync {
		t.Fatal("CLI check changed Sync availability")
	}
	if ok, _ := m.actionAvailability(actionBuild); ok != beforeBuild {
		t.Fatal("CLI check changed Build availability")
	}
	if ok, _ := m.actionAvailability(actionRun); ok != beforeRun {
		t.Fatal("CLI check changed Run availability")
	}
}
