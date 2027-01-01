package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

func previewTestModel(t *testing.T) Model {
	t.Helper()
	cache := t.TempDir()
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusFound, Version: "1.1.17205650", Path: "/usr/local/bin/android", OS: "darwin", Arch: "arm64"})
	m.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp, project.Variant{Name: "debug"}),
		project.NewModule(":feature", "feature", project.KindAndroidLibrary, project.Variant{Name: "debug"}),
		project.NewModule(":paper", "paper", project.KindAndroidLibrary, project.Variant{Name: "debug"}),
	}))
	m.userCacheDir = func() (string, error) { return cache, nil }
	return m
}

func previewSampleResults() []androidcli.ModuleResult {
	return []androidcli.ModuleResult{
		{
			Module:  ":app",
			Variant: "debug",
			Previews: []androidcli.Preview{
				{FQN: "com.app.HomeScreenKt.HomeScreenPreview", File: "HomeScreen.kt"},
				{FQN: "com.app.HomeScreenKt.HomeScreenDarkPreview", File: "HomeScreen.kt"},
				{FQN: "com.app.ProfileScreenKt.ProfilePreview", File: "ProfileScreen.kt"},
			},
		},
		{
			Module:  ":feature",
			Variant: "debug",
			Previews: []androidcli.Preview{
				{FQN: "com.feature.HomeScreenKt.HomeScreenPreview", File: "HomeScreen.kt"},
			},
		},
		{
			Module:  ":paper",
			Variant: "debug",
			Err:     "error: No workspace found for :paper",
		},
	}
}

func startPreviewPage(t *testing.T, m Model) Model {
	t.Helper()
	next, _ := m.Update(key("c"))
	m = next.(Model)
	next, _ = m.Update(key("enter"))
	m = next.(Model)
	if m.page != pagePreviews || !m.running {
		t.Fatalf("preview discovery did not start: page=%v running=%v", m.page, m.running)
	}
	m.previewScan = &androidcli.Scan{}
	return m
}

func finishPreviewDiscovery(t *testing.T, m Model, results []androidcli.ModuleResult) Model {
	t.Helper()
	next, _ := m.Update(previewScanEventMsg{
		event: androidcli.ScanEvent{Kind: androidcli.ScanDone, Results: results, Total: len(results)},
		ok:    true,
	})
	return next.(Model)
}

func discoveredPreviewModel(t *testing.T, results []androidcli.ModuleResult) Model {
	t.Helper()
	m := previewTestModel(t)
	m = startPreviewPage(t, m)
	return finishPreviewDiscovery(t, m, results)
}

func TestPreviewDiscoveryProgressAndResults(t *testing.T) {
	m := previewTestModel(t)
	m = startPreviewPage(t, m)

	next, cmd := m.Update(previewScanEventMsg{
		event: androidcli.ScanEvent{Kind: androidcli.ScanModuleStarted, Index: 1, Total: 3, Module: ":app"},
		ok:    true,
	})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("scan event should schedule the next wait")
	}
	text := plain(m.renderPreviews(120, 40))
	for _, want := range []string{"Scanning 1/3: :app", "cancel", "log"} {
		if !strings.Contains(text, want) {
			t.Errorf("scanning screen missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(previewScanEventMsg{
		event: androidcli.ScanEvent{Kind: androidcli.ScanOutput, Line: "Downloading gradle pack..."},
		ok:    true,
	})
	m = next.(Model)
	if !strings.Contains(plain(m.renderPreviews(120, 40)), "Downloading gradle pack") {
		t.Errorf("streamed output should appear while scanning:\n%s", plain(m.renderPreviews(120, 40)))
	}
	if got := m.output[len(m.output)-1]; got != "Downloading gradle pack..." {
		t.Fatalf("output line = %q", got)
	}
	if strings.Contains(strings.Join([]string{previewScanningStart}, ""), "%d") {
		t.Fatal("unexpected format")
	}

	m = finishPreviewDiscovery(t, m, previewSampleResults())
	if m.running || !m.preview.finished {
		t.Fatalf("discovery should finish: running=%v finished=%v", m.running, m.preview.finished)
	}
	if len(m.preview.entries) != 4 {
		t.Fatalf("entries = %d, want 4: %+v", len(m.preview.entries), m.preview.entries)
	}
	order := []string{
		"com.app.HomeScreenKt.HomeScreenPreview",
		"com.app.HomeScreenKt.HomeScreenDarkPreview",
		"com.app.ProfileScreenKt.ProfilePreview",
		"com.feature.HomeScreenKt.HomeScreenPreview",
	}
	for i, want := range order {
		if m.preview.entries[i].key.FQN != want {
			t.Errorf("entry %d = %s, want %s", i, m.preview.entries[i].key.FQN, want)
		}
	}
	text = plain(m.renderPreviews(120, 50))
	for _, want := range []string{
		":app", "HomeScreen.kt", "HomeScreenPreview", "HomeScreenDarkPreview",
		"ProfileScreen.kt", "ProfilePreview", ":feature", ":paper",
		"error: No workspace found for :paper", "Some modules failed",
		"↑↓ select", "enter render and open", "o open", "R rescan", "esc back",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("preview list missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "␣") {
		t.Fatal("unexpected placeholder")
	}
}

func TestPreviewFlavoredTargetUsesVariantReference(t *testing.T) {
	m := modelWithCLI(androidcli.Report{Status: androidcli.StatusFound, Version: "1.1.17205650", Path: "/usr/local/bin/android", OS: "darwin", Arch: "arm64"})
	m.applyDiscoveredModel(project.NewModel([]project.Module{
		project.NewModule(":app", "app", project.KindAndroidApp,
			project.Variant{Name: "devDebug"},
			project.Variant{Name: "prodDebug"},
		),
	}))
	cache := t.TempDir()
	m.userCacheDir = func() (string, error) { return cache, nil }
	modules := m.previewScanModules()
	if len(modules) != 1 || modules[0].Variant != "devDebug" || !modules[0].All {
		t.Fatalf("scan modules = %+v", modules)
	}
	m = startPreviewPage(t, m)
	m = finishPreviewDiscovery(t, m, []androidcli.ModuleResult{{
		Module:  ":app",
		Variant: "devDebug",
		All:     true,
		Previews: []androidcli.Preview{
			{FQN: "com.app.HomeScreenKt.HomeScreenPreview", File: "HomeScreen.kt"},
		},
	}})
	m, _ = startRenderFromList(t, m)
	if !strings.Contains(m.output[0], ":app@devDebug") {
		t.Fatalf("render command should include variant reference: %q", m.output[0])
	}
}

func TestPreviewListNavigationSkipsHeadersAndKeepsDuplicatesDistinct(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	if m.preview.cursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.preview.cursor)
	}
	for i := 1; i < 4; i++ {
		next, _ := m.Update(key("down"))
		m = next.(Model)
		if m.preview.cursor != i {
			t.Fatalf("cursor after %d downs = %d, want %d", i, m.preview.cursor, i)
		}
	}
	next, _ := m.Update(key("down"))
	m = next.(Model)
	if m.preview.cursor != 3 {
		t.Fatalf("cursor should clamp at last preview: %d", m.preview.cursor)
	}
	next, _ = m.Update(key("up"))
	m = next.(Model)
	if m.preview.cursor != 2 {
		t.Fatalf("cursor after up = %d, want 2", m.preview.cursor)
	}
	entry, _ := m.selectedPreview()
	if entry.key.Module != ":app" || entry.key.FQN != "com.app.ProfileScreenKt.ProfilePreview" {
		t.Fatalf("selected entry = %+v", entry.key)
	}
}

func TestPreviewListEmptyState(t *testing.T) {
	results := []androidcli.ModuleResult{
		{Module: ":app", Variant: "debug"},
		{Module: ":lib", Variant: "debug"},
	}
	m := discoveredPreviewModel(t, results)
	text := plain(m.renderPreviews(120, 40))
	for _, want := range []string{"No Compose @Preview functions found", "rescan with [R]"} {
		if !strings.Contains(text, want) {
			t.Errorf("empty state missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "enter render and open") {
		t.Errorf("empty state should not show render hints:\n%s", text)
	}
}

func TestPreviewListShowsGeneratedMarkerFromCache(t *testing.T) {
	m := previewTestModel(t)
	key := previewKey{Module: ":app", Variant: "debug", File: "HomeScreen.kt", FQN: "com.app.HomeScreenKt.HomeScreenPreview"}
	dir := m.previewDir(key)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "HomeScreenPreview_0.png"), []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	m = startPreviewPage(t, m)
	m = finishPreviewDiscovery(t, m, previewSampleResults())
	if !m.preview.entries[0].generated() {
		t.Fatal("cached preview should be marked generated")
	}
	if m.preview.entries[1].generated() {
		t.Fatal("preview without a cached PNG must not be generated")
	}
	text := plain(m.renderPreviews(120, 50))
	if !strings.Contains(text, "HomeScreenPreview  ✓ generated") {
		t.Errorf("list should show generated marker:\n%s", text)
	}
	if !strings.Contains(text, "enter regenerate") {
		t.Errorf("generated selection should show regenerate hint:\n%s", text)
	}
}

func TestPreviewDiscoveryCancelReturnsToCLITools(t *testing.T) {
	m := previewTestModel(t)
	m = startPreviewPage(t, m)
	m.previewScan = androidcli.StartScan(androidcli.ScanOptions{})

	next, cmd := m.Update(key("esc"))
	m = next.(Model)
	if cmd == nil || !m.running {
		t.Fatal("esc should request discovery cancellation")
	}
	_ = cmd()

	next, _ = m.Update(previewScanEventMsg{
		event: androidcli.ScanEvent{Kind: androidcli.ScanDone, Canceled: true},
		ok:    true,
	})
	m = next.(Model)
	if m.page != pageCLITools || m.running {
		t.Fatalf("cancel should return to Android CLI: page=%v running=%v", m.page, m.running)
	}
	if len(m.preview.results) != 0 || len(m.preview.entries) != 0 {
		t.Fatal("cancel should discard discovery results")
	}
}

func startRenderFromList(t *testing.T, m Model) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(key("enter"))
	m = next.(Model)
	if cmd == nil || !m.running || m.taskPanel != panelPreviewRender || m.page != pagePreviews {
		t.Fatalf("render should start: running=%v panel=%v page=%v", m.running, m.taskPanel, m.page)
	}
	m.previewRender = &runner.Session{}
	return m, cmd
}

func createPreviewPNG(t *testing.T, dir, fqn, index string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := androidcli.PreviewBaseName(fqn)
	if index != "" {
		name = strings.TrimSuffix(name, ".png") + "_" + index + ".png"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPreviewRenderSuccessOpensImageAndKeepsSelection(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	var opened []string
	m.openImage = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	next, _ := m.Update(key("down"))
	m = next.(Model)
	selected := m.preview.cursor
	entry, _ := m.selectedPreview()

	m, _ = startRenderFromList(t, m)
	if !strings.Contains(m.output[0], "android preview render --fqn="+entry.key.FQN) {
		t.Fatalf("render command = %q", m.output[0])
	}
	if !strings.Contains(m.output[0], "--output="+androidcli.OutputBase(entry.dir, entry.key.FQN)) {
		t.Fatalf("render command missing output base: %q", m.output[0])
	}
	if !strings.Contains(plain(m.renderPreviews(120, 40)), "Rendering "+entry.key.FQN) {
		t.Errorf("render progress missing:\n%s", plain(m.renderPreviews(120, 40)))
	}

	image := createPreviewPNG(t, entry.dir, entry.key.FQN, "0")
	payload := `{"success": true, "results": [{"methodFqn": "` + entry.key.FQN + `", "imagePath": "` + image + `"}]}`
	next, cmd := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindLine, Source: runner.SourceStdout, Line: payload},
		ok:    true,
	})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("render event should schedule the next wait")
	}
	next, openCmd := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0}},
		ok:    true,
	})
	m = next.(Model)
	if m.running || m.page != pagePreviews {
		t.Fatalf("render finish: running=%v page=%v", m.running, m.page)
	}
	if m.preview.cursor != selected {
		t.Fatalf("cursor = %d, want %d", m.preview.cursor, selected)
	}
	if openCmd == nil {
		t.Fatal("successful render should open the preview folder")
	}
	if len(opened) != 0 {
		t.Fatal("opener should run through the command, not eagerly")
	}
	msg := openCmd()
	next, _ = m.Update(msg)
	m = next.(Model)
	if len(opened) != 1 || opened[0] != entry.dir {
		t.Fatalf("opened = %v, want folder [%s]", opened, entry.dir)
	}
	entry, _ = m.selectedPreview()
	if !entry.generated() {
		t.Fatal("rendered preview should be marked generated")
	}
	if m.preview.status != previewOpened {
		t.Fatalf("status = %q, want %q", m.preview.status, previewOpened)
	}
	text := plain(m.renderPreviews(120, 50))
	for _, want := range []string{previewOpened, "✓ generated", "enter regenerate"} {
		if !strings.Contains(text, want) {
			t.Errorf("list after render missing %q:\n%s", want, text)
		}
	}
}

func TestPreviewRenderKeepsAllConfigurationsAndPrunesStale(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	entry, _ := m.selectedPreview()
	stale := createPreviewPNG(t, entry.dir, entry.key.FQN, "9")
	secondDirFile := filepath.Join(entry.dir, "HomeScreenPreview_1.png")
	m, _ = startRenderFromList(t, m)
	first := filepath.Join(entry.dir, "HomeScreenPreview_0.png")
	if err := os.WriteFile(first, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secondDirFile, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	payload := `{"success": true, "results": [{"methodFqn": "` + entry.key.FQN + `", "imagePath": "` + first + `"}, {"methodFqn": "` + entry.key.FQN + `", "imagePath": "` + secondDirFile + `"}]}`
	next, _ := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindLine, Source: runner.SourceStdout, Line: payload},
		ok:    true,
	})
	m = next.(Model)
	next, openCmd := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0}},
		ok:    true,
	})
	m = next.(Model)
	if openCmd == nil {
		t.Fatal("expected folder opener command")
	}
	entry, _ = m.selectedPreview()
	if len(entry.images) != 2 {
		t.Fatalf("images = %v, want two configurations", entry.images)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("first configuration missing: %v", err)
	}
	if _, err := os.Stat(secondDirFile); err != nil {
		t.Fatalf("second configuration missing: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale image should be pruned after success: %v", err)
	}
	if !strings.Contains(plain(m.renderPreviews(120, 40)), "✓ generated · 2") {
		t.Errorf("list should show configuration count:\n%s", plain(m.renderPreviews(120, 40)))
	}
}

func TestPreviewRenderFailureShowsReasonAndLog(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	m, _ = startRenderFromList(t, m)
	next, _ := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindLine, Source: runner.SourceStderr, Line: "error: Validation error in com.nope.X"},
		ok:    true,
	})
	m = next.(Model)
	next, _ = m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}},
		ok:    true,
	})
	m = next.(Model)
	if m.running || m.page != pagePreviews {
		t.Fatalf("failure should stay on list: running=%v page=%v", m.running, m.page)
	}
	if !strings.Contains(m.preview.status, "Validation error") || !strings.Contains(m.preview.status, "press [L]") {
		t.Fatalf("failure status = %q", m.preview.status)
	}
	if m.preview.entries[0].generated() {
		t.Fatal("failed render must not mark preview generated")
	}
	if !strings.Contains(plain(m.renderPreviews(120, 40)), "Validation error") {
		t.Error("status should render on the list")
	}

	next, _ = m.Update(key("l"))
	m = next.(Model)
	if m.outputMode != outputFullscreen {
		t.Fatalf("l should open the full log, mode=%v", m.outputMode)
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pagePreviews || m.outputMode == outputFullscreen {
		t.Fatalf("first esc should only close the log: page=%v mode=%v", m.page, m.outputMode)
	}
	next, _ = m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageCLITools {
		t.Fatalf("esc from list should return to Android CLI, page=%v", m.page)
	}
}

func TestPreviewRenderCancelStaysOnList(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	m, _ = startRenderFromList(t, m)
	next, cmd := m.Update(key("esc"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("esc should request render cancellation")
	}
	next, _ = m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}},
		ok:    true,
	})
	m = next.(Model)
	if m.running || m.page != pagePreviews {
		t.Fatalf("cancel should stay on list: running=%v page=%v", m.running, m.page)
	}
	if m.preview.status != previewRenderCanceled {
		t.Fatalf("status = %q", m.preview.status)
	}
	if m.preview.entries[0].generated() {
		t.Fatal("canceled render must not mark preview generated")
	}
}

func TestPreviewOpenCachedAndMissing(t *testing.T) {
	m := previewTestModel(t)
	var opened []string
	m.openImage = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	keyID := previewKey{Module: ":app", Variant: "debug", File: "HomeScreen.kt", FQN: "com.app.HomeScreenKt.HomeScreenPreview"}
	dir := m.previewDir(keyID)
	createPreviewPNG(t, dir, keyID.FQN, "0")
	m = startPreviewPage(t, m)
	m = finishPreviewDiscovery(t, m, previewSampleResults())

	next, _ := m.Update(key("down"))
	m = next.(Model)
	next, cmd := m.Update(key("o"))
	m = next.(Model)
	if cmd != nil || m.running {
		t.Fatal("o on a preview without a PNG must not render or open")
	}
	if m.preview.status != previewOpenMissing {
		t.Fatalf("status = %q, want %q", m.preview.status, previewOpenMissing)
	}

	next, _ = m.Update(key("up"))
	m = next.(Model)
	next, cmd = m.Update(key("o"))
	m = next.(Model)
	if cmd == nil || m.running {
		t.Fatal("o on a generated preview should open the cached file without rendering")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if len(opened) != 1 || opened[0] != dir {
		t.Fatalf("opened = %v, want folder [%s]", opened, dir)
	}
	if m.preview.status != previewOpened {
		t.Fatalf("status = %q", m.preview.status)
	}
}

func TestPreviewOpenerFailureReported(t *testing.T) {
	m := previewTestModel(t)
	m.openImage = func(string) error { return errors.New("boom") }
	keyID := previewKey{Module: ":app", Variant: "debug", File: "HomeScreen.kt", FQN: "com.app.HomeScreenKt.HomeScreenPreview"}
	createPreviewPNG(t, m.previewDir(keyID), keyID.FQN, "0")
	m = startPreviewPage(t, m)
	m = finishPreviewDiscovery(t, m, previewSampleResults())

	next, cmd := m.Update(key("o"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("o should try to open the generated image")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if !strings.Contains(m.preview.status, "Could not open folder") || !strings.Contains(m.preview.status, "boom") {
		t.Fatalf("status = %q", m.preview.status)
	}
	if m.preview.statusKind != textError {
		t.Fatalf("status kind = %v", m.preview.statusKind)
	}
}

func TestPreviewRescanResetsCursorAndDiscardsResults(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	next, _ := m.Update(key("down"))
	m = next.(Model)
	next, _ = m.Update(key("down"))
	m = next.(Model)
	if m.preview.cursor != 2 {
		t.Fatalf("cursor = %d", m.preview.cursor)
	}
	next, cmd := m.Update(key("R"))
	m = next.(Model)
	if cmd == nil || !m.running || m.taskPanel != panelPreviewScan || m.page != pagePreviews {
		t.Fatalf("R should restart discovery: running=%v panel=%v", m.running, m.taskPanel)
	}
	if len(m.preview.results) != 0 || len(m.preview.entries) != 0 || m.preview.cursor != 0 {
		t.Fatalf("R should discard results and reset cursor: %+v", m.preview)
	}
	m.previewScan = &androidcli.Scan{}
	newResults := []androidcli.ModuleResult{{
		Module:  ":app",
		Variant: "debug",
		Previews: []androidcli.Preview{
			{FQN: "com.app.NewKt.NewPreview", File: "New.kt"},
		},
	}}
	m = finishPreviewDiscovery(t, m, newResults)
	if len(m.preview.entries) != 1 || m.preview.entries[0].key.FQN != "com.app.NewKt.NewPreview" {
		t.Fatalf("entries after rescan = %+v", m.preview.entries)
	}
}

func TestPreviewRenderOpenerFailureReported(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	m.openImage = func(string) error { return errors.New("no viewer") }
	m, _ = startRenderFromList(t, m)
	entry, _ := m.selectedPreview()
	image := createPreviewPNG(t, entry.dir, entry.key.FQN, "0")
	payload := `{"success": true, "results": [{"methodFqn": "` + entry.key.FQN + `", "imagePath": "` + image + `"}]}`
	next, _ := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindLine, Source: runner.SourceStdout, Line: payload},
		ok:    true,
	})
	m = next.(Model)
	next, openCmd := m.Update(previewRenderEventMsg{
		event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0}},
		ok:    true,
	})
	m = next.(Model)
	if openCmd == nil {
		t.Fatal("expected opener command")
	}
	next, _ = m.Update(openCmd())
	m = next.(Model)
	if !strings.Contains(m.preview.status, "no viewer") {
		t.Fatalf("status = %q", m.preview.status)
	}
	if !m.preview.entries[0].generated() {
		t.Fatal("rendered image should still be marked generated")
	}
}

func TestPreviewScreenSizes(t *testing.T) {
	m := discoveredPreviewModel(t, previewSampleResults())
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}, {20, 6}, {4, 2}, {3, 1}} {
		content := m.renderPreviews(size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}
}

func TestPreviewScrollKeepsSelectionVisible(t *testing.T) {
	var previews []androidcli.Preview
	for _, name := range []string{
		"OnePreview", "TwoPreview", "ThreePreview", "FourPreview", "FivePreview",
		"SixPreview", "SevenPreview", "EightPreview", "NinePreview", "TenPreview",
		"ElevenPreview", "TwelvePreview", "ThirteenPreview", "FourteenPreview",
		"FifteenPreview", "SixteenPreview", "SeventeenPreview", "EighteenPreview",
	} {
		previews = append(previews, androidcli.Preview{
			FQN:  "com.app.ManyKt." + name,
			File: "Many.kt",
		})
	}
	results := []androidcli.ModuleResult{{Module: ":app", Variant: "debug", Previews: previews}}
	m := discoveredPreviewModel(t, results)
	for i := 0; i < 15; i++ {
		next, _ := m.Update(key("down"))
		m = next.(Model)
	}
	text := plain(m.renderPreviews(80, 24))
	if !strings.Contains(text, "SixteenPreview") {
		t.Errorf("selected preview should be visible after scrolling:\n%s", text)
	}
	if strings.Contains(text, "OnePreview") {
		t.Errorf("far top preview should be scrolled out of view:\n%s", text)
	}
	if m.preview.cursor != 15 {
		t.Fatalf("cursor = %d, want 15", m.preview.cursor)
	}
}

func TestPreviewDependencyDuplicatesFiltered(t *testing.T) {
	shared := androidcli.Preview{FQN: "com.feature.SharedKt.SharedPreview", File: "Shared.kt"}
	appOwn := androidcli.Preview{FQN: "com.app.MainKt.MainPreview", File: "Main.kt"}
	results := []androidcli.ModuleResult{
		{Module: ":app", Variant: "debug", All: true, Previews: []androidcli.Preview{appOwn, shared}},
		{Module: ":feature", Variant: "debug", Previews: []androidcli.Preview{shared}},
	}
	filtered := filterDependencyDuplicates(results)
	if len(filtered[0].Previews) != 1 || filtered[0].Previews[0].FQN != appOwn.FQN {
		t.Fatalf("app previews = %+v, want only own preview", filtered[0].Previews)
	}
	if len(filtered[1].Previews) != 1 {
		t.Fatalf("library previews = %+v", filtered[1].Previews)
	}
}

func TestPreviewScanDoesNotBlockCLIRecheck(t *testing.T) {
	m := previewTestModel(t)
	m = startPreviewPage(t, m)
	m = finishPreviewDiscovery(t, m, previewSampleResults())
	next, _ := m.Update(key("esc"))
	m = next.(Model)
	if m.page != pageCLITools {
		t.Fatalf("page = %v", m.page)
	}
	if !m.cliScreenshotsEnabled() {
		t.Fatal("CLI state should still be available after previews")
	}
}

var _ = tea.KeyPressMsg{}
