package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"lightlaunchpad/internal/daemon"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

func startActionKey(m Model, k string) (Model, tea.Cmd) {
	next, cmd := m.Update(key(k))
	m = next.(Model)
	if m.confirm != nil {
		next, cmd = m.Update(specialKey(tea.KeyEnter))
		m = next.(Model)
	}
	return m, cmd
}

func TestRefreshDialogShowsRisksAndFooter(t *testing.T) {
	m := discoveredAndroidModel()
	next, cmd := m.Update(key("d"))
	m = next.(Model)
	if cmd != nil || m.running {
		t.Fatal("refresh key should open a confirmation without starting a task")
	}
	if m.confirm == nil || m.confirm.action != actionRefresh {
		t.Fatalf("confirmation = %+v", m.confirm)
	}
	for _, want := range []string{":app", "Debug"} {
		if !strings.Contains(m.confirm.title, want) {
			t.Errorf("title = %q, want %q", m.confirm.title, want)
		}
	}
	for _, want := range []string{
		"re-resolves every dependency",
		"--refresh-dependencies",
		"several minutes",
		"network",
		"Dynamic and changing versions",
		"Project files are not modified",
		"Gradle cache",
		"not refreshed",
	} {
		if !strings.Contains(m.confirm.message, want) {
			t.Errorf("risk message missing %q", want)
		}
	}
	text := plain(m.View().Content)
	for _, want := range []string{"[Esc] Cancel", "[Enter] Refresh", "enter confirm", "esc cancel"} {
		if !strings.Contains(text, want) {
			t.Errorf("dialog screen missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"q quit", "M sound", "sync"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("dialog footer should not show %q:\n%s", unwanted, text)
		}
	}
}

func TestRefreshDialogKeyboardFlow(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("d"))
	m = next.(Model)

	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.confirm != nil || m.running || m.blocker != nil {
		t.Fatal("esc should cancel without changing state")
	}

	next, _ = m.Update(key("d"))
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	m = next.(Model)
	if m.confirm != nil || m.running {
		t.Fatal("ctrl+c should cancel the dialog instead of quitting")
	}

	next, _ = m.Update(key("d"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.confirm != nil || !m.running || m.activeAction() != actionRefresh {
		t.Fatal("enter should confirm and start the existing refresh task")
	}
}

func TestRefreshCancelLeavesStateUnchanged(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{"esc", specialKey(tea.KeyEscape)},
		{"ctrl+c", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := sizedModel(discoveredAndroidModel(), 120, 40)
			outputBefore := strings.Join(m.output, "\n")
			modeBefore := m.outputMode
			scrollBefore := m.outputScroll
			followBefore := m.outputFollow
			targetsBefore := len(m.targetStates)
			refreshBefore := len(m.refreshStates)
			daemonBefore := m.daemonStatus

			next, _ := m.Update(key("d"))
			m = next.(Model)
			next, _ = m.Update(tc.key)
			m = next.(Model)

			if m.confirm != nil || m.running || m.activeAction() != actionNone || m.blocker != nil {
				t.Fatal("cancelling refresh must not start a task or change state")
			}
			if len(m.targetStates) != targetsBefore || len(m.refreshStates) != refreshBefore {
				t.Fatal("cancelling refresh must not change target or refresh results")
			}
			if strings.Join(m.output, "\n") != outputBefore || m.outputMode != modeBefore || m.outputScroll != scrollBefore || m.outputFollow != followBefore {
				t.Fatal("cancelling refresh must not change output state")
			}
			if m.daemonStatus != daemonBefore {
				t.Fatal("cancelling refresh must not change daemon status")
			}
		})
	}
}

func TestConfirmIgnoresOtherKeysAndInactiveActions(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("d"))
	m = next.(Model)
	for _, msg := range []tea.KeyPressMsg{key("q"), key("s"), key("g"), key("M"), tea.KeyPressMsg{Code: tea.KeyTab}} {
		next, cmd := m.Update(msg)
		m = next.(Model)
		if cmd != nil || m.confirm == nil || m.running || m.page != pageDashboard || m.soundMuted {
			t.Fatalf("%v should be inert while confirming", msg)
		}
	}

	m = dashboardModel()
	next, _ = m.Update(key("d"))
	m = next.(Model)
	if m.confirm != nil || m.blocker == nil {
		t.Fatal("unavailable refresh must show its blocker, not a dialog")
	}

	m = discoveredAndroidModel()
	next, _ = m.Update(key("s"))
	m = next.(Model)
	next, _ = m.Update(key("g"))
	m = next.(Model)
	if m.confirm != nil {
		t.Fatal("locked action must not open a dialog while a task runs")
	}
}

func TestConfirmRejectsKeyRepeatUntilFreshEnter(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("d"))
	m = next.(Model)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, IsRepeat: true})
	m = next.(Model)
	if m.confirm == nil || m.running {
		t.Fatal("repeated enter must not confirm the dialog")
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.confirm != nil || !m.running {
		t.Fatal("a new enter press should confirm")
	}
}

func TestConfirmRechecksAvailabilityOnConfirm(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("d"))
	m = next.(Model)
	m.selection = project.Target{}
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if cmd != nil || m.running || m.confirm != nil {
		t.Fatal("confirm should not start when availability changed")
	}
	if m.blocker == nil || !strings.Contains(m.blocker.reason, "No launchable target") {
		t.Fatalf("blocker after recheck = %+v", m.blocker)
	}
}

func TestConfirmMouseArmingAndBackgroundBlocking(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 120, 40)
	action := regionByID(t, m, actionControlID(actionRefresh))
	x, y := centerOf(action)
	clicked, cmd := mouseClick(m, x, y)
	if cmd != nil || clicked.confirm == nil || clicked.running {
		t.Fatal("mouse click should open the dialog without starting")
	}
	if clicked.confirm.mouseArmed {
		t.Fatal("mouse-opened dialog must ignore mouse until movement")
	}
	accept := regionByID(t, clicked, confirmControlID(true))
	ax, ay := centerOf(accept)
	unarmed, _ := mouseClick(clicked, ax, ay)
	if unarmed.running || unarmed.confirm == nil {
		t.Fatal("double click must not activate the confirmation button")
	}

	armed := mouseMotion(unarmed, 1, 1)
	build := regionByID(t, sizedModel(discoveredAndroidModel(), 120, 40), actionControlID(actionBuild))
	bx, by := centerOf(build)
	blockedHover := mouseMotion(armed, bx, by)
	if blockedHover.hoveredControl.kind == controlAction {
		t.Fatalf("background action must not hover while confirming: %+v", blockedHover.hoveredControl)
	}

	confirmed, cmd := mouseClick(armed, ax, ay)
	if !confirmed.running || cmd == nil || confirmed.confirm != nil || confirmed.activeAction() != actionRefresh {
		t.Fatal("armed click on Refresh should confirm")
	}
}

func TestConfirmBlocksBackgroundClick(t *testing.T) {
	base := sizedModel(discoveredAndroidModel(), 120, 40)
	next, _ := base.Update(key("d"))
	m := next.(Model)
	build := regionByID(t, base, actionControlID(actionBuild))
	bx, by := centerOf(build)
	clicked, cmd := mouseClick(m, bx, by)
	if clicked.running || clicked.activeAction() != actionNone || cmd != nil {
		t.Fatal("click on a background action must not activate it")
	}
	if clicked.blocker != nil {
		t.Fatalf("background action click must not set a blocker: %+v", clicked.blocker)
	}
}

func TestConfirmCancelButtonClickCancels(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 120, 40)
	next, _ := m.Update(key("d"))
	m = next.(Model)
	cancel := regionByID(t, m, confirmControlID(false))
	x, y := centerOf(cancel)
	clicked, cmd := mouseClick(m, x, y)
	if cmd != nil || clicked.confirm != nil || clicked.running || clicked.blocker != nil {
		t.Fatal("clicking Cancel should close the dialog without changing state")
	}
}

func TestConfirmOutsideClickCancels(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 120, 40)
	next, _ := m.Update(key("d"))
	m = next.(Model)
	p := m.computeScreenPlan(120, 40)
	card := p.confirmCard
	clicked, cmd := mouseClick(m, 2, card.y-1)
	if clicked.confirm != nil || clicked.running || cmd != nil {
		t.Fatal("click outside the card should cancel")
	}
}

func TestConfirmRiskTextScrollsWithPinnedButtons(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 64, 14)
	next, _ := m.Update(key("d"))
	m = next.(Model)
	top := plain(renderDashboard(m, 64, 14))
	for _, want := range []string{"Cancel", "Refresh", "▼"} {
		if !strings.Contains(top, want) {
			t.Errorf("short dialog missing %q:\n%s", want, top)
		}
	}
	if !strings.Contains(top, "re-resolves") {
		t.Errorf("short dialog should start at the first risk line:\n%s", top)
	}
	next, _ = m.Update(specialKey(tea.KeyEnd))
	m = next.(Model)
	bottom := plain(renderDashboard(m, 64, 14))
	for _, want := range []string{"Cancel", "Refresh", "▲", "refreshed."} {
		if !strings.Contains(bottom, want) {
			t.Errorf("scrolled dialog missing %q:\n%s", want, bottom)
		}
	}
}

func TestConfirmRiskTextWrapsWithoutLosingLines(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  string
	}{
		{"refresh", "d"},
		{"daemon", "g"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := sizedModel(discoveredAndroidModel(), 24, 30)
			next, _ := m.Update(key(tc.key))
			m = next.(Model)
			if m.confirm == nil {
				t.Fatalf("%q should open a confirmation", tc.key)
			}
			width := m.confirmMessageWidth(24)
			lines := m.confirmMessageLines(24)
			if len(lines) < 2 {
				t.Fatalf("risk text should wrap, got %d line(s)", len(lines))
			}
			joined := strings.Join(strings.Fields(strings.Join(lines, " ")), "")
			want := strings.Join(strings.Fields(m.confirm.message), "")
			if joined != want {
				t.Fatalf("wrapped risk text lost or changed content:\n got: %q\nwant: %q", joined, want)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > width {
					t.Errorf("wrapped line exceeds %d columns: %q", width, line)
				}
			}
		})
	}
}

func TestConfirmNarrowButtonsStackCancelFirst(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 24, 24)
	next, _ := m.Update(key("d"))
	m = next.(Model)
	text := plain(renderDashboard(m, 24, 24))
	cancel := strings.LastIndex(text, "[Esc] Cancel")
	confirm := strings.LastIndex(text, "[Enter] Refresh")
	if cancel < 0 || confirm < 0 || cancel > confirm {
		t.Fatalf("narrow dialog should stack [Esc] Cancel above [Enter] Refresh:\n%s", text)
	}
}

func TestConfirmNarrowDaemonButtonKeepsKey(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 24, 24)
	next, _ := m.Update(key("g"))
	m = next.(Model)
	text := plain(renderDashboard(m, 24, 24))
	for _, want := range []string{"[Esc] Cancel", "[Enter]"} {
		if !strings.Contains(text, want) {
			t.Fatalf("narrow daemon dialog missing %q:\n%s", want, text)
		}
	}
}

func TestStopDaemonAvailableWithoutTargetAndConfirmation(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	if ok, b := m.actionAvailability(actionStopDaemon); !ok {
		t.Fatalf("daemon should be available without a target: %+v", b)
	}
	next, _ = m.Update(key("g"))
	m = next.(Model)
	if m.confirm == nil || m.confirm.action != actionStopDaemon {
		t.Fatal("g should open the stop daemon confirmation")
	}
	if m.confirm.title != confirmDaemonTitle {
		t.Fatalf("title = %q", m.confirm.title)
	}
	for _, want := range []string{
		"./gradlew --stop",
		"every daemon",
		"busy daemons",
		"other projects",
		"same Gradle version can fail",
		"other Gradle versions are not affected",
		"cold daemon",
		"Project files are not modified",
	} {
		if !strings.Contains(m.confirm.message, want) {
			t.Errorf("daemon risk message missing %q", want)
		}
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"[Esc] Cancel", "[Enter] Stop daemons"} {
		if !strings.Contains(text, want) {
			t.Errorf("daemon dialog missing %q:\n%s", want, text)
		}
	}
	next, cmd := m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.running || cmd == nil || m.taskPanel != panelDaemon || m.activeAction() != actionStopDaemon {
		t.Fatal("confirming should start stop daemon")
	}
	if len(m.output) != 1 || m.output[0] != "$ ./gradlew --stop" {
		t.Fatalf("output = %q", m.output)
	}
}

func TestStopDaemonBlockedWithoutWrapperOrJDK(t *testing.T) {
	for _, tc := range []struct {
		name string
		idx  int
		hint string
	}{
		{"wrapper", 1, "Generate the Gradle wrapper"},
		{"jdk", 2, "Set JAVA_HOME or install a JDK"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := dashboardModel()
			report := readyReport()
			report.Checks[tc.idx].OK = false
			report.Checks[tc.idx].Hint = tc.hint
			next, _ := m.Update(envMsg{report: report})
			m = next.(Model)
			next, _ = m.Update(key("g"))
			m = next.(Model)
			if m.confirm != nil || m.running {
				t.Fatal("blocked daemon must not open a dialog")
			}
			if m.blocker == nil || m.blocker.title != "Stop Gradle daemon blocked" || !strings.Contains(m.blocker.reason, tc.hint) {
				t.Fatalf("blocker = %+v", m.blocker)
			}
			text := plain(renderDashboard(m, 100, 24))
			for _, want := range []string{"Stop Gradle daemon blocked", tc.hint} {
				if !strings.Contains(text, want) {
					t.Errorf("blocked screen missing %q:\n%s", want, text)
				}
			}
		})
	}
}

func TestStopDaemonTaskStatesStreamAndSilence(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(envMsg{report: readyReport()})
	m = next.(Model)
	next, _ = m.Update(key("g"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	m.daemonRun = &daemon.Run{}
	targetBefore := len(m.targetStates)
	refreshBefore := len(m.refreshStates)

	next, _ = m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindLine, Line: "Stopping Daemon(s)"}, ok: true})
	m = next.(Model)
	if !strings.Contains(strings.Join(m.output, "\n"), "Stopping Daemon(s)") {
		t.Fatalf("daemon output not streamed: %q", m.output)
	}
	next, cmd := m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0}}, ok: true})
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("daemon task should finish silently")
	}
	if m.daemonStatus != actionSuccess {
		t.Fatalf("daemon status = %v", m.daemonStatus)
	}
	if len(m.targetStates) != targetBefore || len(m.refreshStates) != refreshBefore {
		t.Fatal("daemon must not change target readiness or results")
	}
	if status, _ := m.actionState(actionStopDaemon); status != actionSuccess {
		t.Fatalf("stored daemon status = %v", status)
	}
	text := plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "✓ done") {
		t.Errorf("daemon action should show done:\n%s", text)
	}
	other := m.selection
	other.Variant = "release"
	m.selection = other
	if status, _ := m.actionState(actionStopDaemon); status != actionSuccess {
		t.Fatal("daemon result should be project scoped")
	}
}

func TestStopDaemonNeverPlaysSound(t *testing.T) {
	cases := []struct {
		name string
		run  func(Model) (Model, tea.Cmd)
	}{
		{
			name: "success",
			run: func(m Model) (Model, tea.Cmd) {
				m.daemonRun = &daemon.Run{}
				next, cmd := m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 0}}, ok: true})
				return next.(Model), cmd
			},
		},
		{
			name: "failure",
			run: func(m Model) (Model, tea.Cmd) {
				m.daemonRun = &daemon.Run{}
				next, cmd := m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}}, ok: true})
				return next.(Model), cmd
			},
		},
		{
			name: "canceled",
			run: func(m Model) (Model, tea.Cmd) {
				m.daemonRun = &daemon.Run{}
				next, cmd := m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}}, ok: true})
				return next.(Model), cmd
			},
		},
		{
			name: "start failure",
			run: func(m Model) (Model, tea.Cmd) {
				next, cmd := m.Update(daemonStartFailedMsg{err: errors.New("cannot start")})
				return next.(Model), cmd
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, played := recordingSoundModel()
			m = sizedModel(m, 120, 40)
			next, _ := m.Update(key("g"))
			m = next.(Model)
			next, _ = m.Update(specialKey(tea.KeyEnter))
			m = next.(Model)
			if !m.running || m.activeAction() != actionStopDaemon {
				t.Fatal("confirming should start stop daemon")
			}
			m, cmd := tc.run(m)
			if cmd != nil || m.running {
				t.Fatal("stop daemon completion must be silent and finish the task")
			}
			if len(*played) != 0 {
				t.Fatalf("stop daemon played completion sound: %v", *played)
			}
		})
	}
}

func TestStopDaemonCancellationState(t *testing.T) {
	m := discoveredAndroidModel()
	next, _ := m.Update(key("g"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	m.daemonRun = &daemon.Run{}
	next, _ = m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{Canceled: true}}, ok: true})
	m = next.(Model)
	if m.daemonStatus != actionCanceled || m.running {
		t.Fatalf("canceled daemon = status %v running %v", m.daemonStatus, m.running)
	}
	text := plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "■ cancelled") {
		t.Errorf("daemon action should show cancelled:\n%s", text)
	}
}

func TestStopDaemonBeforeEnvironmentCheckIsBlocked(t *testing.T) {
	m := dashboardModel()
	next, _ := m.Update(key("g"))
	m = next.(Model)
	if m.confirm != nil || m.blocker == nil || !strings.Contains(m.blocker.title, "Stop Gradle daemon blocked") {
		t.Fatalf("blocker before check = %+v", m.blocker)
	}
	if !strings.Contains(plain(renderDashboard(m, 100, 24)), "STOP DAEMON") {
		t.Fatal("daemon action should be present before discovery")
	}
}

func TestConfirmButtonsStayVisibleOnTinyCards(t *testing.T) {
	for _, size := range [][2]int{{24, 10}, {24, 8}, {60, 8}} {
		m := sizedModel(discoveredAndroidModel(), size[0], size[1])
		next, _ := m.Update(key("d"))
		m = next.(Model)
		text := plain(renderDashboard(m, size[0], size[1]))
		for _, want := range []string{"Cancel", "Refresh"} {
			if !strings.Contains(text, want) {
				t.Errorf("%dx%d dialog missing %q:\n%s", size[0], size[1], want, text)
			}
		}
	}
}

func TestConfirmOverlayKeepsDashboardBehind(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 100, 40)
	title := "Refresh dependencies"
	if strings.Contains(plain(m.View().Content), title) {
		t.Fatal("confirmation should not be visible before opening")
	}
	next, _ := m.Update(key("d"))
	m = next.(Model)
	content := m.View().Content
	text := plain(content)
	for _, want := range []string{"[S] SYNC", "Output", title, "Cancel", "Refresh"} {
		if !strings.Contains(text, want) {
			t.Errorf("overlay screen missing %q:\n%s", want, text)
		}
	}
	if !strings.Contains(content, "\x1b[2m") {
		t.Fatal("background dashboard should be dimmed behind the dialog")
	}
	p := m.computeScreenPlan(100, 40)
	card := p.confirmCard
	if card.x <= 2 || card.y <= 1 || card.width >= 96 || card.height >= 38 {
		t.Fatalf("dialog card should float centered over the dashboard: %+v", card)
	}
}

func TestStopDaemonStatusLifecycleAndFailure(t *testing.T) {
	m := sizedModel(discoveredAndroidModel(), 120, 40)
	spec := m.actionSpecFor(actionStopDaemon)
	if line, _ := m.actionStatusLine(spec); spec.status != actionIdle || line != "○ idle" {
		t.Fatalf("initial daemon status = %v %q", spec.status, line)
	}
	next, _ := m.Update(key("g"))
	m = next.(Model)
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	spec = m.actionSpecFor(actionStopDaemon)
	if line, _ := m.actionStatusLine(spec); spec.status != actionRunning || line != "running…" {
		t.Fatalf("running daemon status = %v %q", spec.status, line)
	}
	m.daemonRun = &daemon.Run{}
	next, cmd := m.Update(daemonEventMsg{event: runner.Event{Kind: runner.KindExited, Result: runner.Result{ExitCode: 1}}, ok: true})
	m = next.(Model)
	if cmd != nil || m.daemonStatus != actionFailure {
		t.Fatalf("failed daemon should be silent: status=%v cmd=%v", m.daemonStatus, cmd != nil)
	}
	if text := plain(renderDashboard(m, 120, 40)); !strings.Contains(text, "✗ failed") {
		t.Errorf("daemon action should show failed:\n%s", text)
	}
}

func TestMaintenanceFooterHintSitsBeforeSound(t *testing.T) {
	m := richModel()
	text := plain(m.renderHints(m.footerHints(), 160))
	env := strings.Index(text, "e env")
	daemon := strings.Index(text, "g daemon")
	sound := strings.Index(text, "M sound on")
	if env < 0 || daemon < 0 || sound < 0 || !(env < daemon && daemon < sound) {
		t.Fatalf("footer hint order should be project, maintenance, sound: %q", text)
	}
}
