package ui

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type previewKey struct {
	Module  string
	Variant string
	File    string
	FQN     string
}

type previewEntry struct {
	key    previewKey
	dir    string
	images []string
}

func (e previewEntry) generated() bool {
	return len(e.images) > 0
}

func (e previewEntry) name() string {
	parts := strings.Split(e.key.FQN, ".")
	if len(parts) == 0 {
		return e.key.FQN
	}
	return parts[len(parts)-1]
}

type previewState struct {
	results    []androidcli.ModuleResult
	entries    []previewEntry
	index      map[previewKey]int
	cursor     int
	status     string
	statusKind textKind
	scanIndex  int
	scanTotal  int
	scanModule string
	renderFQN  string
	finished   bool
}

type previewScanStartedMsg struct {
	scan *androidcli.Scan
	err  error
}

type previewScanEventMsg struct {
	event androidcli.ScanEvent
	ok    bool
}

type previewRenderStartedMsg struct {
	run *runner.Session
	err error
}

type previewRenderEventMsg struct {
	event runner.Event
	ok    bool
}

type previewOpenedMsg struct {
	err error
}

func (m Model) previewScanModules() []androidcli.Module {
	var modules []androidcli.Module
	for _, module := range m.projectModel.Modules {
		if !isAndroidModule(module) {
			continue
		}
		names := make([]string, 0, len(module.Variants))
		for _, variant := range module.Variants {
			names = append(names, variant.Name)
		}
		all := module.Kind == project.KindAndroidApp || module.Kind == project.KindComposeMultiplatform
		modules = append(modules, androidcli.Module{
			Path:    module.Path,
			Variant: androidcli.DefaultVariant(names),
			All:     all,
		})
	}
	return modules
}

func (m *Model) startPreviewDiscovery() tea.Cmd {
	if m.running {
		return nil
	}
	modules := m.previewScanModules()
	if len(modules) == 0 {
		m.preview = previewState{status: previewNoModules, statusKind: textError, finished: true}
		return nil
	}
	m.page = pagePreviews
	m.running = true
	m.taskPanel = panelPreviewScan
	m.previewScan = nil
	m.previewRender = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.preview = previewState{scanTotal: len(modules)}
	m.output = nil
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	env := android.GradleEnv(m.report, os.Environ())
	path := m.cliReport.Path
	dir := m.projectDir
	return tea.Batch(startPreviewScanCmd(path, dir, modules, env), spinnerTickCmd())
}

func (m *Model) restartPreviewDiscovery() tea.Cmd {
	if m.running {
		return nil
	}
	m.preview.results = nil
	m.preview.entries = nil
	m.preview.index = nil
	m.preview.cursor = 0
	m.preview.status = ""
	m.preview.finished = false
	return m.startPreviewDiscovery()
}

func startPreviewScanCmd(path, dir string, modules []androidcli.Module, env []string) tea.Cmd {
	return func() tea.Msg {
		return previewScanStartedMsg{scan: androidcli.StartScan(androidcli.ScanOptions{
			Path:    path,
			Dir:     dir,
			Env:     env,
			Modules: modules,
		})}
	}
}

func waitPreviewScanCmd(scan *androidcli.Scan) tea.Cmd {
	return func() tea.Msg {
		event, ok := scan.Next()
		return previewScanEventMsg{event: event, ok: ok}
	}
}

func cancelScanCmd(scan *androidcli.Scan) tea.Cmd {
	return func() tea.Msg {
		scan.Cancel()
		return nil
	}
}

func (m Model) handlePreviewScanStarted(msg previewScanStartedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.finishPreviewScanFailure(msg.err)
		return m, nil
	}
	if !m.running || m.taskPanel != panelPreviewScan {
		if msg.scan != nil {
			return m, cancelScanCmd(msg.scan)
		}
		return m, nil
	}
	m.previewScan = msg.scan
	cmds := []tea.Cmd{waitPreviewScanCmd(msg.scan)}
	if m.cancelRequested {
		cmds = append(cmds, cancelScanCmd(msg.scan))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handlePreviewScanEvent(msg previewScanEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelPreviewScan || m.previewScan == nil {
		return m, nil
	}
	if !msg.ok {
		m.finishPreviewScan(androidcli.ScanEvent{Kind: androidcli.ScanDone, Canceled: true})
		return m, nil
	}
	event := msg.event
	switch event.Kind {
	case androidcli.ScanModuleStarted:
		m.preview.scanIndex = event.Index
		m.preview.scanTotal = event.Total
		m.preview.scanModule = event.Module
		m.appendOutput("$ android preview list " + normalizePreviewModule(event.Module))
		return m, waitPreviewScanCmd(m.previewScan)
	case androidcli.ScanOutput:
		m.appendOutput(event.Line)
		return m, waitPreviewScanCmd(m.previewScan)
	case androidcli.ScanModuleFinished:
		m.preview.results = append(m.preview.results, event.Result)
		return m, waitPreviewScanCmd(m.previewScan)
	case androidcli.ScanDone:
		m.finishPreviewScan(event)
		return m, nil
	}
	return m, waitPreviewScanCmd(m.previewScan)
}

func normalizePreviewModule(module string) string {
	if strings.HasPrefix(module, ":") {
		return module
	}
	return ":" + module
}

func (m *Model) finishPreviewScanFailure(err error) {
	m.running = false
	m.previewScan = nil
	m.cancelRequested = false
	m.endTask()
	m.finishOutput(false)
	m.preview.status = previewFailureStatus(err.Error())
	m.preview.statusKind = textError
	m.preview.finished = true
}

func (m *Model) finishPreviewScan(event androidcli.ScanEvent) {
	m.running = false
	m.previewScan = nil
	m.cancelRequested = false
	m.endTask()
	if event.Canceled {
		m.preview = previewState{}
		m.page = pageCLITools
		m.finishOutput(true)
		return
	}
	m.preview.results = filterDependencyDuplicates(event.Results)
	m.preview.finished = true
	m.preview.cursor = 0
	m.rebuildPreviewEntries()
	failed := false
	for _, result := range event.Results {
		if result.Err != "" {
			failed = true
		}
	}
	if failed {
		m.preview.status = previewScanFailedStatus
		m.preview.statusKind = textWarning
	} else {
		m.preview.status = ""
	}
	m.finishOutput(!failed)
}

func filterDependencyDuplicates(results []androidcli.ModuleResult) []androidcli.ModuleResult {
	owned := make(map[string]bool)
	for _, result := range results {
		if result.Err != "" || result.All {
			continue
		}
		for _, preview := range result.Previews {
			owned[preview.FQN] = true
		}
	}
	if len(owned) == 0 {
		return results
	}
	out := make([]androidcli.ModuleResult, 0, len(results))
	for _, result := range results {
		if result.Err == "" && result.All {
			filtered := make([]androidcli.Preview, 0, len(result.Previews))
			for _, preview := range result.Previews {
				if owned[preview.FQN] {
					continue
				}
				filtered = append(filtered, preview)
			}
			result.Previews = filtered
		}
		out = append(out, result)
	}
	return out
}

func (m *Model) previewCacheRoot() string {
	var userCache string
	var err error
	if m.userCacheDir != nil {
		userCache, err = m.userCacheDir()
	} else {
		userCache, err = os.UserCacheDir()
	}
	if err != nil {
		userCache = ""
	}
	return androidcli.CacheRoot(userCache, os.TempDir())
}

func (m Model) previewDir(key previewKey) string {
	var userCache string
	var err error
	if m.userCacheDir != nil {
		userCache, err = m.userCacheDir()
	} else {
		userCache, err = os.UserCacheDir()
	}
	if err != nil {
		userCache = ""
	}
	return androidcli.SafePreviewDir(userCache, os.TempDir(), m.projectDir, key.Module, key.Variant, key.File)
}

func (m *Model) rebuildPreviewEntries() {
	entries := make([]previewEntry, 0)
	index := make(map[previewKey]int)
	for _, result := range m.preview.results {
		if result.Err != "" {
			continue
		}
		for _, group := range androidcli.GroupByFile(result.Previews) {
			for _, preview := range group.Previews {
				key := previewKey{
					Module:  result.Module,
					Variant: result.Variant,
					File:    group.File,
					FQN:     preview.FQN,
				}
				dir := m.previewDir(key)
				images := androidcli.PreviewImages(dir, preview.FQN)
				index[key] = len(entries)
				entries = append(entries, previewEntry{key: key, dir: dir, images: images})
			}
		}
	}
	m.preview.entries = entries
	m.preview.index = index
	if len(entries) == 0 {
		m.preview.cursor = 0
	} else if m.preview.cursor >= len(entries) {
		m.preview.cursor = len(entries) - 1
	}
}

func (m Model) selectedPreview() (previewEntry, bool) {
	if m.preview.cursor < 0 || m.preview.cursor >= len(m.preview.entries) {
		return previewEntry{}, false
	}
	return m.preview.entries[m.preview.cursor], true
}

func (m *Model) movePreviewCursor(delta int) {
	if len(m.preview.entries) == 0 {
		return
	}
	m.preview.cursor = clamp(m.preview.cursor+delta, 0, len(m.preview.entries)-1)
}

func (m *Model) handlePreviewsKey(key string) tea.Cmd {
	if m.outputMode == outputFullscreen && m.hasOutput() {
		switch key {
		case "esc", "l":
			m.toggleFullscreen()
		case "up", "down", "pgup", "pgdown", "home", "end":
			m.scrollOutputKey(key)
		}
		return nil
	}
	switch key {
	case "esc":
		m.page = pageCLITools
	case "l":
		if m.outputMode != outputHidden && len(m.output) > 0 {
			m.toggleFullscreen()
		}
	case "up":
		m.movePreviewCursor(-1)
	case "down":
		m.movePreviewCursor(1)
	case "pgup":
		m.movePreviewCursor(-10)
	case "pgdown":
		m.movePreviewCursor(10)
	case "R":
		return m.restartPreviewDiscovery()
	case "enter":
		return m.startPreviewRender()
	case "o":
		return m.openSelectedPreview()
	}
	return nil
}

func (m *Model) setPreviewStatus(text string, kind textKind) {
	m.preview.status = text
	m.preview.statusKind = kind
}

func (m *Model) startPreviewRender() tea.Cmd {
	if m.running {
		return nil
	}
	entry, ok := m.selectedPreview()
	if !ok {
		return nil
	}
	if err := os.MkdirAll(entry.dir, 0o755); err != nil {
		m.setPreviewStatus(previewFailureStatus(err.Error()), textError)
		return nil
	}
	target := androidcli.TargetRef(entry.key.Module, entry.key.Variant)
	outputBase := androidcli.OutputBase(entry.dir, entry.key.FQN)
	env := android.GradleEnv(m.report, os.Environ())
	m.running = true
	m.taskPanel = panelPreviewRender
	m.previewRender = nil
	m.previewRenderKey = entry.key
	m.previewStdout = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.setPreviewStatus("", textNormal)
	m.preview.renderFQN = entry.key.FQN
	m.output = []string{fmt.Sprintf("$ android preview render --fqn=%s --output=%s %s", entry.key.FQN, outputBase, target)}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	spec := androidcli.RenderSpec(m.cliReport.Path, m.projectDir, entry.key.Module, entry.key.Variant, entry.key.FQN, outputBase, env)
	return tea.Batch(startPreviewRenderCmd(spec), spinnerTickCmd())
}

func startPreviewRenderCmd(spec runner.Spec) tea.Cmd {
	return func() tea.Msg {
		run, err := runner.Start(spec)
		return previewRenderStartedMsg{run: run, err: err}
	}
}

func waitPreviewRenderCmd(run *runner.Session) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-run.Events()
		return previewRenderEventMsg{event: event, ok: ok}
	}
}

func cancelRenderCmd(run *runner.Session) tea.Cmd {
	return func() tea.Msg {
		run.Cancel()
		return nil
	}
}

func (m Model) handlePreviewRenderStarted(msg previewRenderStartedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		if m.running && m.taskPanel == panelPreviewRender {
			return m, m.finishPreviewRender(runner.Result{Err: msg.err})
		}
		return m, nil
	}
	if !m.running || m.taskPanel != panelPreviewRender {
		if msg.run != nil {
			return m, cancelRenderCmd(msg.run)
		}
		return m, nil
	}
	m.previewRender = msg.run
	cmds := []tea.Cmd{waitPreviewRenderCmd(msg.run)}
	if m.cancelRequested {
		cmds = append(cmds, cancelRenderCmd(msg.run))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handlePreviewRenderEvent(msg previewRenderEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelPreviewRender || m.previewRender == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishPreviewRender(runner.Result{Err: errors.New("render process closed unexpectedly")})
	}
	switch msg.event.Kind {
	case runner.KindLine:
		m.appendOutput(msg.event.Line)
		if msg.event.Source == runner.SourceStdout {
			m.previewStdout = append(m.previewStdout, msg.event.Line)
		}
		return m, waitPreviewRenderCmd(m.previewRender)
	case runner.KindExited:
		return m, m.finishPreviewRender(msg.event.Result)
	}
	return m, waitPreviewRenderCmd(m.previewRender)
}

func previewFailureReason(lines []string, exitCode int) string {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(sanitizeText(lines[i]))
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "failed") || strings.Contains(lower, "could not") {
			return line
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(sanitizeText(lines[i]))
		if line == "" || strings.HasPrefix(line, "$ ") || strings.HasPrefix(line, "Build log:") {
			continue
		}
		return line
	}
	if exitCode != 0 {
		return exitCodeReason(exitCode)
	}
	return ""
}

func (m *Model) finishPreviewRender(res runner.Result) tea.Cmd {
	m.running = false
	m.previewRender = nil
	m.cancelRequested = false
	m.endTask()
	key := m.previewRenderKey
	m.preview.renderFQN = ""
	var openCmd tea.Cmd
	success := false
	switch {
	case res.Canceled:
		m.setPreviewStatus(previewRenderCanceled, textMuted)
	case res.Err != nil:
		m.setPreviewStatus(previewFailureStatus(res.Err.Error()), textError)
	case res.ExitCode != 0:
		reason := previewFailureReason(m.output, res.ExitCode)
		if reason == "" {
			reason = exitCodeReason(res.ExitCode)
		}
		m.setPreviewStatus(previewFailureStatus(reason), textError)
	default:
		results, err := androidcli.ParseRenderOutput([]byte(strings.Join(m.previewStdout, "\n")))
		if err != nil {
			m.setPreviewStatus(previewFailureStatus(err.Error()), textError)
			break
		}
		dir := m.previewDir(key)
		keep := make([]string, 0, len(results))
		for _, result := range results {
			keep = append(keep, result.ImagePath)
		}
		_ = androidcli.PrunePreviewImages(dir, key.FQN, keep)
		images := androidcli.PreviewImages(dir, key.FQN)
		if idx, ok := m.preview.index[key]; ok {
			dir = m.preview.entries[idx].dir
			m.preview.entries[idx].images = images
		}
		if len(images) == 0 {
			m.setPreviewStatus(previewFailureStatus(previewNoImage), textError)
			break
		}
		success = true
		m.setPreviewStatus(previewRenderedOpening, textAccent)
		openCmd = m.openImageCmd(dir)
	}
	m.finishOutput(success)
	return openCmd
}

func (m Model) openImageCmd(path string) tea.Cmd {
	open := m.openImage
	goos := runtime.GOOS
	return func() tea.Msg {
		var err error
		if open != nil {
			err = open(path)
		} else {
			err = androidcli.OpenFile(goos, path)
		}
		return previewOpenedMsg{err: err}
	}
}

func (m Model) handlePreviewOpened(msg previewOpenedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.setPreviewStatus(previewOpenFailedStatus(msg.err), textError)
		return m, nil
	}
	m.setPreviewStatus(previewOpened, textOK)
	return m, nil
}

func (m *Model) openSelectedPreview() tea.Cmd {
	entry, ok := m.selectedPreview()
	if !ok {
		return nil
	}
	if !entry.generated() {
		m.setPreviewStatus(previewOpenMissing, textWarning)
		return nil
	}
	m.setPreviewStatus(previewOpeningFolder, textAccent)
	return m.openImageCmd(entry.dir)
}

func (m Model) previewFooterHints() []hint {
	if m.running || (m.outputMode == outputFullscreen && m.hasOutput()) {
		return m.footerHints()
	}
	hints := []hint{}
	if len(m.preview.entries) > 0 {
		hints = append(hints, hint{key: "↑↓", label: hintSelect, priority: 1})
		label := hintRender
		if entry, ok := m.selectedPreview(); ok && entry.generated() {
			label = hintRegenerate
		}
		hints = append(hints, hint{key: "enter", label: label, priority: 1})
		hints = append(hints, hint{key: "o", label: hintOpen, priority: 2})
	}
	hints = append(hints, hint{key: "R", label: hintRescan, priority: 2})
	if m.hasOutput() {
		hints = append(hints, hint{key: "l", label: hintLog, priority: 2})
	}
	hints = append(hints, hint{key: "esc", label: hintBack, priority: 2})
	return hints
}
