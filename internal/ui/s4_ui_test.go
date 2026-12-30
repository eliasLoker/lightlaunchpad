package ui

import (
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/sync"
)

func finishSyncTask(m Model, res sync.Result) Model {
	next, _ := m.Update(syncEventMsg{
		panel: panelSync,
		event: sync.Event{Kind: sync.EventFinished, Result: &res},
		ok:    true,
	})
	return next.(Model)
}

func TestRefreshResultIsSeparateFromSync(t *testing.T) {
	m := richModel()
	target := m.selection
	tk := keyForSelection(target)

	next, _ := m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	m = finishSyncTask(m, sync.Result{Succeeded: true, Duration: 1500 * time.Millisecond, Target: target})

	if st := m.refreshStates[tk]; st != nil {
		t.Fatalf("plain sync must not populate refresh state: %+v", st)
	}
	if status, _ := m.actionState(actionRefresh); status != actionIdle {
		t.Fatalf("refresh action status after plain sync = %v, want idle", status)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, unwanted := range []string{"✓ refreshed", "Dependencies refreshed"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("plain sync screen should not contain %q:\n%s", unwanted, text)
		}
	}
	for _, want := range []string{"✓ synced", "● SYNC synced 1.5s"} {
		if !strings.Contains(text, want) {
			t.Errorf("plain sync screen missing %q:\n%s", want, text)
		}
	}

	next, _ = m.Update(key("d"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	m = finishSyncTask(m, sync.Result{Succeeded: true, Duration: 1700 * time.Millisecond, Target: target})

	refresh := m.refreshStates[tk]
	if refresh == nil || refresh.status != actionSuccess || refresh.summary != "Dependencies refreshed · 1.7s" || refresh.duration != 1700*time.Millisecond {
		t.Fatalf("refresh state = %+v", refresh)
	}
	text = plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"✓ refreshed", "✓ synced", "Dependencies refreshed · 1.7s", "● SYNC synced 1.7s"} {
		if !strings.Contains(text, want) {
			t.Errorf("refresh screen missing %q:\n%s", want, text)
		}
	}

	other := target
	other.Variant = "release"
	m.selection = other
	otherKey := keyForSelection(other)
	if st := m.refreshStates[otherKey]; st != nil {
		t.Fatalf("other target must not inherit refresh state: %+v", st)
	}
	if status, _ := m.actionState(actionRefresh); status != actionIdle {
		t.Fatalf("other target refresh status = %v, want idle", status)
	}
	text = plain(renderDashboard(m, 120, 40))
	if strings.Contains(text, "Dependencies refreshed") {
		t.Errorf("other target screen should not show previous refresh result:\n%s", text)
	}
	for _, want := range []string{"! SYNC needed", "○ not refreshed"} {
		if !strings.Contains(text, want) {
			t.Errorf("other target screen missing %q:\n%s", want, text)
		}
	}

	m.selection = target
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "Dependencies refreshed · 1.7s") {
		t.Errorf("remembered target should keep refresh result:\n%s", text)
	}
}

func TestRefreshFailureAndCancellationStates(t *testing.T) {
	m := richModel()
	target := m.selection
	tk := keyForSelection(target)

	next, _ := m.Update(key("d"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	m = finishSyncTask(m, sync.Result{
		ExitCode:    1,
		Reason:      "Could not resolve foo:bar",
		FailedPhase: sync.PhaseResolveDependencies,
		Target:      target,
	})

	refresh := m.refreshStates[tk]
	if refresh == nil || refresh.status != actionFailure || refresh.summary != "Could not resolve foo:bar" {
		t.Fatalf("refresh failure state = %+v", refresh)
	}
	text := plain(renderDashboard(m, 120, 40))
	for _, want := range []string{"Refresh: Could not resolve foo:bar", "✗ failed", "✗ SYNC failed"} {
		if !strings.Contains(text, want) {
			t.Errorf("refresh failure screen missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Sync: Could not resolve foo:bar") {
		t.Errorf("refresh failure must be attributed to Refresh:\n%s", text)
	}

	next, _ = m.Update(key("s"))
	m = next.(Model)
	m.syncRun = &sync.Run{}
	m = finishSyncTask(m, sync.Result{Succeeded: true, Duration: 1300 * time.Millisecond, Target: target})
	text = plain(renderDashboard(m, 120, 40))
	if !strings.Contains(text, "Refresh: Could not resolve foo:bar") {
		t.Errorf("previous refresh failure should stay attributed to Refresh:\n%s", text)
	}

	canceled := richModel()
	next, _ = canceled.Update(key("d"))
	canceled = next.(Model)
	canceled.syncRun = &sync.Run{}
	canceled = finishSyncTask(canceled, sync.Result{Canceled: true, Target: canceled.selection})
	refresh = canceled.refreshStates[keyForSelection(canceled.selection)]
	if refresh == nil || refresh.status != actionCanceled {
		t.Fatalf("refresh canceled state = %+v", refresh)
	}
	specs := canceled.actionSpecs()
	for _, spec := range specs {
		if spec.action == actionRefresh && spec.status != actionCanceled {
			t.Errorf("refresh tile status after cancel = %v, want canceled", spec.status)
		}
	}
	text = plain(renderDashboard(canceled, 120, 40))
	for _, want := range []string{"■ cancelled", "■ SYNC cancelled"} {
		if !strings.Contains(text, want) {
			t.Errorf("refresh cancel screen missing %q:\n%s", want, text)
		}
	}
}

func TestRefreshBeforeDiscoveryExplainsItself(t *testing.T) {
	m := firstRunModel(readyReport())
	next, cmd := m.Update(key("d"))
	m = next.(Model)
	if m.running || cmd != nil {
		t.Fatal("refresh before discovery must not start a task")
	}
	text := plain(renderDashboard(m, 100, 24))
	for _, want := range []string{"Refresh dependencies unavailable", "Sync must discover the project first", "Run Sync (s)"} {
		if !strings.Contains(text, want) {
			t.Errorf("pre-discovery refresh screen missing %q:\n%s", want, text)
		}
	}
}

func TestActionBarStatesAcrossSizes(t *testing.T) {
	m := richModel()
	tk := keyForSelection(m.selection)
	m.targetStates[tk] = &targetState{status: actionSuccess, summary: "Synced · 1.5s", duration: 1500 * time.Millisecond, phases: initialPhaseResults()}
	m.refreshStates[tk] = &refreshState{status: actionSuccess, summary: "Dependencies refreshed · 1.2s", duration: 1200 * time.Millisecond}
	m.buildStates[tk] = &buildState{status: actionSuccess, summary: "Built · 1.5s", duration: 1500 * time.Millisecond}
	m.runStates[tk] = &runState{status: actionSuccess, summary: "Launched · 1.5s", duration: 1500 * time.Millisecond}

	wide := styledLinesContent(m.actionLines(96, 24))
	for _, want := range []string{"SYNC", "✓ synced", "BUILD", "✓ built", "RUN", "✓ launched", "REFRESH", "✓ refreshed"} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide action tiles missing %q:\n%s", want, wide)
		}
	}
	compact := styledLinesContent(m.actionLines(56, 14))
	for _, want := range []string{"SYNC ✓", "BUILD ✓", "RUN ✓", "REFRESH DEPS ✓"} {
		if !strings.Contains(compact, want) {
			t.Errorf("compact buttons missing %q:\n%s", want, compact)
		}
	}
	narrow := m.actionLines(26, 24)
	if len(narrow) < 2 {
		t.Fatalf("narrow action buttons should wrap: %q", styledLinesContent(narrow))
	}
	joined := styledLinesContent(narrow)
	for _, want := range []string{"SYNC ✓", "BUILD ✓", "RUN ✓", "REFRESH DEPS ✓"} {
		if !strings.Contains(joined, want) {
			t.Errorf("narrow wrapped buttons missing %q:\n%s", want, joined)
		}
	}

	for _, size := range [][2]int{{120, 40}, {60, 16}, {30, 24}} {
		content := renderDashboard(m, size[0], size[1])
		assertScreenSize(t, content, size[0], size[1])
	}

	for _, state := range []actionStatus{actionFailure, actionCanceled} {
		failed := richModel()
		fk := keyForSelection(failed.selection)
		failed.refreshStates[fk] = &refreshState{status: state, summary: "reason"}
		specs := failed.actionSpecs()
		for _, spec := range specs {
			if spec.action != actionRefresh {
				continue
			}
			label := compactButtonLabel(spec)
			if state == actionFailure && !strings.Contains(label, "✗") {
				t.Errorf("failure compact label = %q", label)
			}
			if state == actionCanceled && !strings.Contains(label, "■") {
				t.Errorf("cancel compact label = %q", label)
			}
		}
		content := renderDashboard(failed, 60, 16)
		assertScreenSize(t, content, 60, 16)
	}
}

func TestRunningReadinessShowsPhaseStageAndElapsed(t *testing.T) {
	base := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	t.Run("sync phase and elapsed", func(t *testing.T) {
		m := richModel()
		m.now = func() time.Time { return base }
		next, _ := m.Update(key("s"))
		m = next.(Model)
		m.now = func() time.Time { return base.Add(2 * time.Second) }
		next, _ = m.Update(spinnerTickMsg{})
		m = next.(Model)
		if m.taskElapsed != 2*time.Second {
			t.Fatalf("elapsed = %v, want 2s", m.taskElapsed)
		}
		text := plain(renderDashboard(m, 120, 40))
		for _, want := range []string{"SYNC", "Configure project", "2s"} {
			if !strings.Contains(text, want) {
				t.Errorf("running sync readiness missing %q:\n%s", want, text)
			}
		}
		m.syncRun = &sync.Run{}
		m = finishSyncTask(m, sync.Result{Succeeded: true, Target: m.selection})
		if m.taskElapsed != 0 || !m.taskStarted.IsZero() {
			t.Errorf("task clock not reset after finish: elapsed=%v started=%v", m.taskElapsed, m.taskStarted)
		}
	})

	t.Run("refresh phase and elapsed", func(t *testing.T) {
		m := richModel()
		m.now = func() time.Time { return base }
		next, _ := m.Update(key("d"))
		m = next.(Model)
		m.syncRun = &sync.Run{}
		next, _ = m.Update(syncEventMsg{
			panel: panelSync,
			event: sync.Event{Kind: sync.EventPhase, Phase: sync.PhaseUpdate{Phase: sync.PhaseConfigure, Status: sync.PhaseDone}},
			ok:    true,
		})
		m = next.(Model)
		next, _ = m.Update(syncEventMsg{
			panel: panelSync,
			event: sync.Event{Kind: sync.EventPhase, Phase: sync.PhaseUpdate{Phase: sync.PhaseResolveDependencies, Status: sync.PhaseRunning}},
			ok:    true,
		})
		m = next.(Model)
		m.now = func() time.Time { return base.Add(2100 * time.Millisecond) }
		next, _ = m.Update(spinnerTickMsg{})
		m = next.(Model)
		text := plain(renderDashboard(m, 120, 40))
		for _, want := range []string{"REFRESH", "Resolve dependencies", "2.1s"} {
			if !strings.Contains(text, want) {
				t.Errorf("running refresh readiness missing %q:\n%s", want, text)
			}
		}
	})

	t.Run("build elapsed", func(t *testing.T) {
		m := richModel()
		m.now = func() time.Time { return base }
		next, _ := m.Update(key("b"))
		m = next.(Model)
		m.now = func() time.Time { return base.Add(1500 * time.Millisecond) }
		next, _ = m.Update(spinnerTickMsg{})
		m = next.(Model)
		text := plain(renderDashboard(m, 120, 40))
		for _, want := range []string{"BUILD", "1.5s"} {
			if !strings.Contains(text, want) {
				t.Errorf("running build readiness missing %q:\n%s", want, text)
			}
		}
	})

	t.Run("run stage and elapsed", func(t *testing.T) {
		m := richModel()
		m.now = func() time.Time { return base }
		next, _ := m.Update(key("r"))
		m = next.(Model)
		if !m.running {
			t.Fatal("run should start with a single ready device")
		}
		m.now = func() time.Time { return base.Add(1200 * time.Millisecond) }
		next, _ = m.Update(spinnerTickMsg{})
		m = next.(Model)
		text := plain(renderDashboard(m, 120, 40))
		for _, want := range []string{"RUN", "Preparing", "1.2s"} {
			if !strings.Contains(text, want) {
				t.Errorf("running run readiness missing %q:\n%s", want, text)
			}
		}
	})
}

func TestRefreshStateUsesTargetKey(t *testing.T) {
	m := desktopReadyModel(readyReport())
	tk := keyForSelection(m.selection)
	m.targetStates[tk] = &targetState{status: actionSuccess, summary: "Dependencies refreshed · 1s", duration: time.Second, action: actionRefresh}
	m.refreshStates[tk] = &refreshState{status: actionSuccess, summary: "Dependencies refreshed · 1s", duration: time.Second}
	text := plain(renderDashboard(m, 100, 24))
	if !strings.Contains(text, "Dependencies refreshed · 1s") || !strings.Contains(text, "✓ refreshed") {
		t.Errorf("desktop refresh result missing:\n%s", text)
	}
	if m.selection.Platform != project.PlatformDesktop {
		t.Fatalf("platform = %v", m.selection.Platform)
	}
}
