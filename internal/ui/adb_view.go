package ui

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/adbtools"
	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/platform"
)

type adbMsg struct {
	report adbtools.Report
}

type adbCaptureStartedMsg struct {
	capture *adbtools.Capture
	err     error
}

type adbCaptureEventMsg struct {
	event adbtools.CaptureEvent
	ok    bool
}

type adbFolderOpenedMsg struct {
	err        error
	keepStatus bool
}

func (m Model) showADBToolsTile() bool {
	return m.showCLIToolsTile()
}

func (m Model) adbAvailable() bool {
	if !m.envChecked {
		return false
	}
	for _, check := range m.report.Checks {
		if check.ID == android.CheckAdb {
			return check.OK
		}
	}
	return false
}

func (m Model) adbTileStatus() (string, textKind) {
	if !m.envChecked {
		return tileStatusAdbNotChecked, textMuted
	}
	if m.adbAvailable() {
		return tileStatusAdbFound, textOK
	}
	return tileStatusAdbMissing, textError
}

func (m Model) detectADBCmd() tea.Cmd {
	detect := m.detectADB
	if detect == nil {
		report := m.report
		detect = func() adbtools.Report {
			return adbtools.Detect(adbtools.OSEnv(report.AdbPath))
		}
	}
	return func() tea.Msg {
		return adbMsg{report: detect()}
	}
}

func (m Model) adbFound() bool {
	return m.adbChecked && m.adbReport.Status == adbtools.StatusFound
}

func (m Model) adbScreenshotsEnabled() bool {
	return m.adbFound()
}

func (m Model) adbScreenshotsReason() string {
	if !m.adbChecked {
		return adbReasonChecking
	}
	if m.adbReport.Status == adbtools.StatusMissing {
		return adbReasonMissing
	}
	return adbReasonFoundUnchecked
}

func (m Model) adbResolvedDevice() (runItem, bool) {
	if !m.adbScreenshotsEnabled() {
		return runItem{}, false
	}
	return m.readyRunItem()
}

func (m Model) adbDeviceStatus() (string, textKind) {
	if item, ok := m.adbResolvedDevice(); ok {
		return "● " + runItemDisplayName(item), textAccent
	}
	if len(m.readyDeviceIndexes()) > 1 {
		return tileStatusChooseDevice, textWarning
	}
	if len(m.runTargets) > 0 {
		return tileStatusNoReadyDevice, textWarning
	}
	return tileStatusNoDevice, textError
}

func (m Model) adbScreenshotsSpec() actionSpec {
	spec := actionSpec{
		key:      "enter",
		label:    adbScreenshotsName,
		subtitle: adbScreenshotsSubtitle,
		visual:   m.visualFor(adbScreenshotsControlID()),
	}
	if m.adbScreenshotsEnabled() {
		spec.statusText, spec.statusTextKind = m.adbDeviceStatus()
		return spec
	}
	spec.disabled = true
	spec.statusText = adbScreenshotsDisabled
	spec.statusTextKind = textMuted
	return spec
}

func (m Model) adbCacheRoot() string {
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
	return adbtools.CacheRoot(userCache, os.TempDir())
}

func (m Model) adbScreenshotDir(serial string) string {
	return adbtools.DeviceDir(m.adbCacheRoot(), serial)
}

func (m *Model) setADBStatus(text string, kind textKind) {
	m.adbStatus = text
	m.adbStatusKind = kind
}

func (m Model) activeADBCapture() bool {
	return m.running && m.taskPanel == panelADBCapture
}

func (m Model) adbStatusLine() string {
	text := m.adbStatus
	if text == "" {
		return ""
	}
	if m.activeADBCapture() && text == adbCapturingStatus {
		text += " " + spinnerFrames[m.spinnerFrame%len(spinnerFrames)]
	}
	return text
}

func (m *Model) openADBTools() tea.Cmd {
	m.page = pageADBTools
	m.blocker = nil
	if !m.adbChecked {
		return m.detectADBCmd()
	}
	return nil
}

func (m *Model) handleADBKey(key string) tea.Cmd {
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
		m.page = pageDashboard
	case "enter":
		return m.startADBCapture()
	case "o":
		return m.openADBSelectedFolder()
	case "l":
		if m.hasOutput() {
			m.toggleFullscreen()
		}
	case "R":
		m.adbChecked = false
		m.setADBStatus("", textNormal)
		detect := m.detectADBCmd()
		refresh := m.refreshRunState()
		return batchOrNil([]tea.Cmd{detect, refresh})
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.scrollOutputKey(key)
	}
	return nil
}

func (m Model) adbCaptureOptions(serial string) (adbtools.CaptureOptions, bool) {
	adbPath := strings.TrimSpace(m.adbReport.Path)
	if adbPath == "" {
		adbPath = strings.TrimSpace(m.report.AdbPath)
	}
	if adbPath == "" {
		return adbtools.CaptureOptions{}, false
	}
	return adbtools.CaptureOptions{
		AdbPath:   adbPath,
		Serial:    serial,
		CacheRoot: m.adbCacheRoot(),
		Env:       m.toolEnv(),
		Now:       m.now,
	}, true
}

func (m *Model) startADBCapture() tea.Cmd {
	if m.running {
		return nil
	}
	item, ok := m.adbResolvedDevice()
	if !ok {
		return nil
	}
	options, ok := m.adbCaptureOptions(item.serial)
	if !ok {
		return nil
	}
	m.freezeActions()
	m.running = true
	m.taskPanel = panelADBCapture
	m.adbCapture = nil
	m.cancelRequested = false
	m.spinnerFrame = 0
	m.beginTask()
	m.setADBStatus(adbCapturingStatus, textAccent)
	m.output = []string{"$ adb " + strings.Join(adbtools.ScreenshotArgs(item.serial), " ")}
	m.outputMode = outputExpanded
	m.outputScroll = 0
	m.outputFollow = true
	log.Printf("start Capture screenshot: serial=%s", item.serial)
	return tea.Batch(startADBCaptureCmd(options), spinnerTickCmd())
}

func startADBCaptureCmd(options adbtools.CaptureOptions) tea.Cmd {
	return func() tea.Msg {
		capture, err := adbtools.StartCapture(options)
		if err != nil {
			log.Printf("start Capture screenshot failed: %v", err)
		}
		return adbCaptureStartedMsg{capture: capture, err: err}
	}
}

func waitADBCaptureCmd(capture *adbtools.Capture) tea.Cmd {
	return func() tea.Msg {
		event, ok := capture.Next()
		return adbCaptureEventMsg{event: event, ok: ok}
	}
}

func cancelADBCaptureCmd(capture *adbtools.Capture) tea.Cmd {
	return func() tea.Msg {
		capture.Cancel()
		return nil
	}
}

func (m Model) handleADBCaptureStarted(msg adbCaptureStartedMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelADBCapture {
		if msg.capture != nil {
			return m, cancelADBCaptureCmd(msg.capture)
		}
		return m, nil
	}
	if msg.err != nil {
		return m, m.finishADBCapture(adbtools.CaptureResult{Err: msg.err})
	}
	if msg.capture == nil {
		return m, m.finishADBCapture(adbtools.CaptureResult{Err: errors.New(adbCaptureClosedMessage)})
	}
	m.adbCapture = msg.capture
	cmds := []tea.Cmd{waitADBCaptureCmd(msg.capture)}
	if m.cancelRequested {
		cmds = append(cmds, cancelADBCaptureCmd(msg.capture))
	}
	return m, batchOrNil(cmds)
}

func (m Model) handleADBCaptureEvent(msg adbCaptureEventMsg) (tea.Model, tea.Cmd) {
	if !m.running || m.taskPanel != panelADBCapture || m.adbCapture == nil {
		return m, nil
	}
	if !msg.ok {
		return m, m.finishADBCapture(adbtools.CaptureResult{Err: errors.New(adbCaptureClosedMessage)})
	}
	switch msg.event.Kind {
	case adbtools.CaptureOutputLine:
		m.appendOutput(msg.event.Line)
		return m, waitADBCaptureCmd(m.adbCapture)
	case adbtools.CaptureFinished:
		return m, m.finishADBCapture(msg.event.Result)
	}
	return m, waitADBCaptureCmd(m.adbCapture)
}

func (m *Model) finishADBCapture(res adbtools.CaptureResult) tea.Cmd {
	m.running = false
	m.frozenActions = nil
	m.adbCapture = nil
	m.cancelRequested = false
	m.endTask()
	log.Printf("task %s finished: exit=%d canceled=%v err=%v", adbCaptureTaskName, res.ExitCode, res.Canceled, res.Err)
	var cmds []tea.Cmd
	success := false
	needsRefresh := false
	switch {
	case res.Canceled:
		m.setADBStatus(adbCaptureCanceled, textMuted)
		if !outputContains(m.output, adbCaptureCanceled) {
			m.appendOutput(adbCaptureCanceled)
		}
	case res.Err != nil:
		needsRefresh = true
		m.setADBStatus(adbCaptureFailedPrefix+sanitizeText(res.Err.Error()), textError)
		if !outputContains(m.output, res.Err.Error()) {
			m.appendOutput(res.Err.Error())
		}
	case res.ExitCode != 0:
		needsRefresh = true
		reason := exitCodeReason(res.ExitCode)
		m.setADBStatus(adbCaptureFailedPrefix+reason, textError)
		if !outputContains(m.output, reason) {
			m.appendOutput(reason)
		}
	default:
		name := res.FileName
		if name == "" && res.Path != "" {
			name = filepath.Base(res.Path)
		}
		if res.Path == "" {
			needsRefresh = true
			m.setADBStatus(adbCaptureFailedPrefix+adbCaptureEmptyPath, textError)
			break
		}
		success = true
		m.setADBStatus(adbSavedStatus(name), textOK)
		m.appendOutput(adbSavedOutputPrefix + res.Path)
		cmds = append(cmds, m.openADBFolderCmd(filepath.Dir(res.Path), true))
	}
	m.finishOutput(success)
	if needsRefresh {
		cmds = append(cmds, m.refreshRunState())
	}
	return batchOrNil(cmds)
}

func (m Model) openADBFolderCmd(path string, keepStatus bool) tea.Cmd {
	open := m.openFolder
	goos := runtime.GOOS
	return func() tea.Msg {
		var err error
		if open != nil {
			err = open(path)
		} else {
			err = platform.OpenFile(goos, path)
		}
		return adbFolderOpenedMsg{err: err, keepStatus: keepStatus}
	}
}

func (m Model) handleADBFolderOpened(msg adbFolderOpenedMsg) (tea.Model, tea.Cmd) {
	if m.running {
		return m, nil
	}
	if msg.err != nil {
		m.setADBStatus(adbOpenFailedPrefix+sanitizeText(msg.err.Error()), textError)
		return m, nil
	}
	if !msg.keepStatus {
		m.setADBStatus(adbFolderOpened, textOK)
	}
	return m, nil
}

func (m *Model) openADBSelectedFolder() tea.Cmd {
	if m.running {
		return nil
	}
	item, ok := m.adbResolvedDevice()
	if !ok {
		return nil
	}
	dir := m.adbScreenshotDir(item.serial)
	if len(adbtools.ScreenshotFiles(dir)) == 0 {
		m.setADBStatus(adbOpenMissing, textWarning)
		return nil
	}
	m.setADBStatus(adbOpeningFolder, textAccent)
	return m.openADBFolderCmd(dir, false)
}

func (m Model) adbDeviceHint() string {
	if !m.adbScreenshotsEnabled() {
		return ""
	}
	if _, ok := m.adbResolvedDevice(); ok {
		return ""
	}
	if len(m.readyDeviceIndexes()) > 1 {
		return adbMultipleDeviceHint
	}
	if len(m.runTargets) > 0 {
		return adbNoReadyDeviceHint
	}
	return adbNoDeviceHint
}

func (m Model) adbFooterHints() []hint {
	if m.outputMode == outputFullscreen && m.hasOutput() {
		return m.baseFooterHints()
	}
	if m.running {
		return m.baseFooterHints()
	}
	hints := []hint{
		{key: "enter", label: hintCapture, priority: 1},
		{key: "esc", label: hintBack, priority: 1},
		{key: "o", label: hintOpenFolder, priority: 2},
		{key: "R", label: hintRefresh, priority: 2},
	}
	if m.hasOutput() {
		hints = append(hints, hint{key: "l", label: hintLog, priority: 2})
	}
	return hints
}

func (m Model) adbLayout(w, h int) (header, body []screenRow, innerH, cw, footerH int) {
	innerH = h - 2
	cw = max(w-4, 2)
	if innerH >= 9 {
		footerH = 2
	} else if innerH >= 4 {
		footerH = 1
	}
	header = m.headerRows(cw, h)
	if len(header) == 1 && innerH-1-footerH < 4 {
		header = nil
	}
	if len(header) > 1 && innerH-len(header)-footerH < 2 {
		header = nil
	}
	bodyH := max(innerH-len(header)-footerH, 0)
	body = m.adbBodyRows(cw, bodyH)
	return header, body, innerH, cw, footerH
}

func (m Model) adbBodyRows(cw, bodyH int) []screenRow {
	if bodyH <= 0 {
		return nil
	}
	if m.outputMode == outputFullscreen && m.hasOutput() {
		rows, _ := m.planFullscreenBody(cw, bodyH)
		return rows
	}
	rows := m.adbMainRows(cw)
	if len(rows) > bodyH {
		return rows[:bodyH]
	}
	remaining := bodyH - len(rows)
	if remaining >= 2 && m.hasOutput() {
		outBlock := remaining
		if m.outputMode == outputCompact && !m.running {
			outBlock = m.fitOutputBlock(cw, min(3, remaining))
			for len(rows) < bodyH-outBlock {
				rows = append(rows, screenRow{kind: rowContent})
			}
		}
		div, content, _ := m.outputBlock(cw, outBlock)
		rows = append(rows, div)
		rows = append(rows, content...)
	}
	for len(rows) < bodyH {
		rows = append(rows, screenRow{kind: rowContent})
	}
	if len(rows) > bodyH {
		rows = rows[:bodyH]
	}
	return rows
}

func (m Model) adbMainRows(cw int) []screenRow {
	indent := "  "
	if cw < 36 {
		indent = ""
	}
	width := max(cw-ansi.StringWidth(indent), 4)
	var out []screenRow
	add := func(text string, kind textKind) {
		for _, line := range wrapStyledLine(sanitizeText(text), width, indent, kind) {
			out = append(out, screenRow{kind: rowContent, text: styleText(line)})
		}
	}
	statusTone := textMuted
	status := []infoLine{{text: adbStatusTitle, kind: textAccent}}
	switch {
	case !m.adbChecked:
		status = append(status, infoLine{text: adbStatusChecking, kind: textMuted})
	case m.adbReport.Status == adbtools.StatusMissing:
		statusTone = textError
		status = append(status,
			infoLine{text: adbStatusMissing, kind: textError},
			infoLine{text: adbInstallLabel + adbtools.InstallHint(m.adbReport.OS), kind: textMuted},
			infoLine{text: adbDocsLabel + m.adbReport.DocsURL, kind: textAccent},
		)
	default:
		statusTone = textOK
		status = append(status, infoLine{text: adbFoundLine(m.adbReport.Version, m.adbReport.Path), kind: textOK})
	}
	for _, line := range renderInfoBox(cw, statusTone, status) {
		out = append(out, screenRow{kind: rowContent, text: line})
	}
	add("", textNormal)
	add(adbToolsTitle, textAccent)
	out = append(out, m.singleTileRows(m.adbScreenshotsSpec(), adbScreenshotsControlID(), cw)...)
	if !m.adbScreenshotsEnabled() {
		add(m.adbScreenshotsReason(), textWarning)
		if m.adbChecked && m.adbReport.Status == adbtools.StatusMissing {
			add("", textNormal)
			add(adbMissingExplanation, textMuted)
			add(adbRecheckHint, textMuted)
		}
	} else if hint := m.adbDeviceHint(); hint != "" {
		add("", textNormal)
		add(hint, textMuted)
	}
	if line := m.adbStatusLine(); line != "" {
		add("", textNormal)
		add(line, m.adbStatusKind)
	}
	return out
}

func (m Model) renderADBTools(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < 4 || h < 2 {
		return m.renderTiny(w, h)
	}
	header, body, innerH, cw, footerH := m.adbLayout(w, h)
	footerText := ""
	if footerH > 0 {
		footerText = m.renderHints(m.adbFooterHints(), cw)
	}
	lines := make([]string, 0, h)
	lines = append(lines, renderBorderTop(w))
	idx := 0
	for _, row := range header {
		if idx >= innerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for _, row := range body {
		if idx >= innerH-footerH {
			break
		}
		lines = append(lines, renderScreenRow(w, row))
		idx++
	}
	for idx < innerH-footerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	if footerH == 2 && idx < innerH {
		lines = append(lines, renderDividerRow(w, "", ""))
		idx++
	}
	if footerH > 0 && idx < innerH {
		lines = append(lines, renderContentRow(w, footerText))
		idx++
	}
	for idx < innerH {
		lines = append(lines, renderContentRow(w, ""))
		idx++
	}
	lines = append(lines, renderBorderBottom(w))
	for len(lines) < h {
		lines = append(lines, "")
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}
