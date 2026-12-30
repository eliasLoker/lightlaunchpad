package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/androidcli"
	"lightlaunchpad/internal/build"
	"lightlaunchpad/internal/run"
	"lightlaunchpad/internal/runner"
	"lightlaunchpad/internal/sound"
	"lightlaunchpad/internal/sync"
)

func recordingSoundModel() (Model, *[]sound.Kind) {
	m := richModel()
	played := []sound.Kind{}
	m.playSound = func(kind sound.Kind) error {
		played = append(played, kind)
		return nil
	}
	return m, &played
}

func executeSoundCommand(t *testing.T, cmd tea.Cmd, played *[]sound.Kind) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a sound command")
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		if len(batch) == 0 || batch[0] == nil {
			t.Fatalf("sound batch is empty: %+v", batch)
		}
		_ = batch[0]()
	}
}

func finishSyncSound(m Model, startKey string, result sync.Result) (Model, tea.Cmd) {
	next, _ := m.Update(key(startKey))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	next, cmd := m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &result},
		ok:    true,
	})
	return next.(Model), cmd
}

func TestCompletionSoundsForSyncAndRefresh(t *testing.T) {
	cases := []struct {
		name      string
		startKey  string
		result    sync.Result
		want      sound.Kind
		wantSound bool
	}{
		{"sync success", "s", sync.Result{Succeeded: true, Duration: time.Second}, sound.KindSuccess, true},
		{"sync failure", "s", sync.Result{Err: errors.New("resolve failed")}, sound.KindError, true},
		{"refresh success", "d", sync.Result{Succeeded: true, Duration: time.Second}, sound.KindSuccess, true},
		{"refresh failure", "d", sync.Result{ExitCode: 1}, sound.KindError, true},
		{"sync canceled", "s", sync.Result{Canceled: true}, 0, false},
		{"refresh canceled", "d", sync.Result{Canceled: true}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, played := recordingSoundModel()
			_, cmd := finishSyncSound(m, tc.startKey, tc.result)
			if !tc.wantSound {
				if cmd != nil {
					t.Fatal("canceled task must not play a sound")
				}
				return
			}
			executeSoundCommand(t, cmd, played)
			if len(*played) != 1 || (*played)[0] != tc.want {
				t.Fatalf("played = %v, want [%v]", *played, tc.want)
			}
		})
	}
}

func TestStartFailuresPlayErrorOnlyForActions(t *testing.T) {
	t.Run("sync", func(t *testing.T) {
		m, played := recordingSoundModel()
		next, _ := m.Update(key("s"))
		m = next.(Model)
		_, cmd := m.Update(taskStartFailedMsg{panel: panelSync, err: errors.New("cannot start")})
		executeSoundCommand(t, cmd, played)
		if len(*played) != 1 || (*played)[0] != sound.KindError {
			t.Fatalf("played = %v", *played)
		}
	})
	t.Run("build", func(t *testing.T) {
		m, played := recordingSoundModel()
		next, _ := m.Update(key("b"))
		m = next.(Model)
		_, cmd := m.Update(buildStartFailedMsg{panel: panelBuild, err: errors.New("cannot start")})
		executeSoundCommand(t, cmd, played)
		if len(*played) != 1 || (*played)[0] != sound.KindError {
			t.Fatalf("played = %v", *played)
		}
	})
	t.Run("run", func(t *testing.T) {
		m, played := recordingSoundModel()
		next, _ := m.Update(key("r"))
		m = next.(Model)
		_, cmd := m.Update(runStartFailedMsg{panel: panelRun, err: errors.New("cannot start")})
		executeSoundCommand(t, cmd, played)
		if len(*played) != 1 || (*played)[0] != sound.KindError {
			t.Fatalf("played = %v", *played)
		}
	})
	t.Run("desktop", func(t *testing.T) {
		m := desktopModelWithEnv()
		played := []sound.Kind{}
		m.playSound = func(kind sound.Kind) error {
			played = append(played, kind)
			return nil
		}
		next, _ := m.Update(key("r"))
		m = next.(Model)
		_, cmd := m.Update(desktopStartMsg{key: m.activeKey, err: errors.New("cannot start")})
		executeSoundCommand(t, cmd, &played)
		if len(played) != 1 || played[0] != sound.KindError {
			t.Fatalf("played = %v", played)
		}
	})
}

func TestCompletionSoundsForBuild(t *testing.T) {
	cases := []struct {
		name   string
		result runner.Result
		want   sound.Kind
		wantOK bool
	}{
		{"success", runner.Result{Duration: time.Second}, sound.KindSuccess, true},
		{"failure", runner.Result{ExitCode: 1}, sound.KindError, true},
		{"canceled", runner.Result{Canceled: true}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, played := recordingSoundModel()
			next, _ := m.Update(key("b"))
			m = next.(Model)
			m.buildRun = &build.Run{}
			next, cmd := m.Update(buildEventMsg{
				panel: panelBuild,
				event: runner.Event{Kind: runner.KindExited, Result: tc.result},
				ok:    true,
			})
			m = next.(Model)
			if !tc.wantOK {
				if cmd != nil {
					t.Fatal("canceled build must not play a sound")
				}
				return
			}
			executeSoundCommand(t, cmd, played)
			if len(*played) != 1 || (*played)[0] != tc.want {
				t.Fatalf("played = %v, want [%v]", *played, tc.want)
			}
		})
	}
}

func TestCompletionSoundsForRunLaunch(t *testing.T) {
	cases := []struct {
		name   string
		result run.Result
		want   sound.Kind
		wantOK bool
	}{
		{"success", run.Result{Duration: time.Second}, sound.KindSuccess, true},
		{"failure", run.Result{ExitCode: 1}, sound.KindError, true},
		{"canceled", run.Result{Canceled: true}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, played := recordingSoundModel()
			next, _ := m.Update(key("r"))
			m = next.(Model)
			m.runRun = &run.Run{}
			if !tc.wantOK {
				if cmd := m.finishRun(tc.result); cmd != nil {
					t.Fatal("canceled run must not play a sound")
				}
				if len(*played) != 0 {
					t.Fatalf("canceled run played %v", *played)
				}
				return
			}
			next, cmd := m.Update(runEventMsg{
				panel: panelRun,
				event: run.Event{Kind: run.EventFinished, Result: &tc.result},
				ok:    true,
			})
			if cmd == nil {
				t.Fatal("run completion should schedule a sound")
			}
			executeSoundCommand(t, cmd, played)
			if len(*played) != 1 || (*played)[0] != tc.want {
				t.Fatalf("played = %v, want [%v]", *played, tc.want)
			}
		})
	}
}

func TestDesktopRunSoundsOnLaunchNotExit(t *testing.T) {
	m := desktopModelWithEnv()
	played := []sound.Kind{}
	m.playSound = func(kind sound.Kind) error {
		played = append(played, kind)
		return nil
	}
	next, _ := m.Update(key("r"))
	m = next.(Model)
	desktop := &run.Desktop{}
	m.desktopRun = desktop
	next, cmd := m.Update(desktopEventMsg{
		key:   m.activeKey,
		run:   desktop,
		event: run.Event{Kind: run.EventStarted},
		ok:    true,
	})
	m = next.(Model)
	executeSoundCommand(t, cmd, &played)
	if len(played) != 1 || played[0] != sound.KindSuccess {
		t.Fatalf("launch played = %v, want success", played)
	}
	if got := m.finishDesktop(m.activeKey, run.Result{Duration: time.Minute}); got != nil {
		t.Fatal("closing a started desktop app must not play a sound")
	}
	if len(played) != 1 {
		t.Fatalf("desktop exit played extra sounds: %v", played)
	}
}

func TestDesktopRunStartupFailurePlaysError(t *testing.T) {
	m := desktopModelWithEnv()
	played := []sound.Kind{}
	m.playSound = func(kind sound.Kind) error {
		played = append(played, kind)
		return nil
	}
	next, _ := m.Update(key("r"))
	m = next.(Model)
	cmd := m.finishDesktop(m.activeKey, run.Result{ExitCode: 1})
	executeSoundCommand(t, cmd, &played)
	if len(played) != 1 || played[0] != sound.KindError {
		t.Fatalf("startup failure played = %v, want error", played)
	}
}

func TestMuteSuppressesSoundsAndWorksWhileRunning(t *testing.T) {
	m, played := recordingSoundModel()
	next, _ := m.Update(key("s"))
	m = next.(Model)
	if !m.running {
		t.Fatal("sync should be running")
	}
	next, _ = m.Update(key("M"))
	m = next.(Model)
	if !m.soundMuted {
		t.Fatal("M should mute sound while a task runs")
	}
	result := sync.Result{Succeeded: true, Duration: time.Second}
	next, cmd := m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &result},
		ok:    true,
	})
	m = next.(Model)
	if cmd != nil {
		t.Fatal("muted sync must not schedule a sound")
	}
	if len(*played) != 0 {
		t.Fatalf("muted sync played %v", *played)
	}
	if !strings.Contains(plain(renderDashboard(m, 120, 40)), "M sound off") {
		t.Fatalf("footer should show muted state:\n%s", plain(renderDashboard(m, 120, 40)))
	}
	next, _ = m.Update(key("M"))
	m = next.(Model)
	if m.soundMuted {
		t.Fatal("M should unmute sound")
	}
	executeSoundCommand(t, m.completionSound(actionSuccess), played)
	if len(*played) != 1 || (*played)[0] != sound.KindSuccess {
		t.Fatalf("unmuted played = %v", *played)
	}
}

func TestFooterSoundButtonIsClickableWhileRunning(t *testing.T) {
	w, h := 120, 40
	m := sizedModel(richModel(), w, h)
	next, _ := m.Update(key("s"))
	m = next.(Model)
	region := regionByID(t, m, soundControlID())
	x, y := centerOf(region)

	hovered := mouseMotion(m, x, y)
	if hovered.visualFor(soundControlID()) != controlHovered {
		t.Fatalf("sound hover visual = %v", hovered.visualFor(soundControlID()))
	}
	if renderDashboard(m, w, h) == renderDashboard(hovered, w, h) {
		t.Fatal("sound hover should change the button style")
	}
	if !strings.Contains(plain(renderDashboard(m, w, h)), "M sound on") {
		t.Fatal("running footer should show the sound button")
	}

	clicked, _ := mouseClick(m, x, y)
	if !clicked.soundMuted {
		t.Fatal("clicking the footer button should mute sound")
	}
	if got := clicked.View().MouseMode; got != tea.MouseModeAllMotion {
		t.Fatalf("running mouse mode after mute = %v, want all motion", got)
	}
	text := plain(renderDashboard(clicked, w, h))
	if !strings.Contains(text, "M sound off") || strings.Contains(text, "M sound on") {
		t.Fatalf("footer should show sound off after click:\n%s", text)
	}
}

func TestCLIPreviewTasksStaySilent(t *testing.T) {
	m, played := recordingSoundModel()
	m.running = true
	if cmd := m.finishPreviewRender(runner.Result{Err: errors.New("render failed")}); cmd != nil {
		t.Fatalf("failed preview render returned a command: %v", cmd != nil)
	}
	if len(*played) != 0 {
		t.Fatalf("preview render played sounds: %v", *played)
	}

	scan, scanPlayed := recordingSoundModel()
	scan.running = true
	scan.finishPreviewScan(androidcli.ScanEvent{Kind: androidcli.ScanDone})
	if len(*scanPlayed) != 0 {
		t.Fatalf("preview scan played sounds: %v", *scanPlayed)
	}
}

func TestFooterReservesSpaceForSoundButton(t *testing.T) {
	m := richModel()
	m.width, m.height = 80, 24
	full := plain(renderDashboard(m, 80, 24))
	if !strings.Contains(full, "M sound on") {
		t.Fatalf("footer missing sound button:\n%s", full)
	}
	lines := strings.Split(full, "\n")
	footer := lines[len(lines)-2]
	if !strings.Contains(footer, "M sound on") {
		t.Fatalf("footer row missing sound button: %q", footer)
	}
	narrow := plain(renderDashboard(m, 24, 12))
	if !strings.Contains(narrow, "M sound on") {
		t.Fatalf("narrow footer should keep the sound button:\n%s", narrow)
	}
	minimum := sizedModel(richModel(), 17, 12)
	minimumText := plain(renderDashboard(minimum, 17, 12))
	if !strings.Contains(minimumText, "M sound on") {
		t.Fatalf("minimum-width footer should keep the sound button:\n%s", minimumText)
	}
	next, _ := minimum.Update(key("M"))
	muted := next.(Model)
	if mutedText := plain(renderDashboard(muted, 17, 12)); !strings.Contains(mutedText, "M sound off") {
		t.Fatalf("minimum-width muted footer should keep the sound button:\n%s", mutedText)
	}
	tiny := plain(renderDashboard(m, 14, 12))
	if strings.Contains(tiny, "M sound on") {
		t.Fatalf("tiny footer cannot fit the sound button:\n%s", tiny)
	}
}
