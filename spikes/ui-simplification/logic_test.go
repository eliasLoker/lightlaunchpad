package main

import (
	"strings"
	"testing"
	"time"
)

func TestFirstRunSyncDiscoversAndBuilds(t *testing.T) {
	base := time.Now()
	m := newModel(0)
	m.width, m.height = 80, 24
	m.startTaskAt(actionSync, -1, base)
	if !m.running || m.taskKind != actionSync {
		t.Fatal("sync did not start")
	}
	m.onTick(base.Add(5 * time.Second))
	if !m.discovered || m.selected != "app-debug" {
		t.Fatalf("discovery failed: discovered=%v selected=%q", m.discovered, m.selected)
	}
	if m.outputMode != outputCompact {
		t.Fatalf("success output should collapse, got %v", m.outputMode)
	}
	if !strings.Contains(m.session("app-debug").resultLine, "Sync finished") {
		t.Fatalf("result line missing: %q", m.session("app-debug").resultLine)
	}
	m.startTaskAt(actionBuild, -1, base)
	m.onTick(base.Add(5 * time.Second))
	s := m.session("app-debug")
	if !s.built || s.buildState != "success" {
		t.Fatalf("build did not succeed: %+v", s)
	}
	m.startTaskAt(actionRefresh, -1, base)
	m.onTick(base.Add(5 * time.Second))
	if !strings.Contains(s.resultLine, "Dependencies refreshed ·") {
		t.Fatalf("refresh result missing: %q", s.resultLine)
	}
}

func TestCancelAndScrolledOutput(t *testing.T) {
	base := time.Now()
	m := newModel(1)
	m.width, m.height = 80, 24
	m.startTaskAt(actionBuild, -1, base)
	m.cancelTask()
	if m.running {
		t.Fatal("cancel left task running")
	}
	if m.outputMode != outputExpanded {
		t.Fatalf("cancel should keep output expanded, got %v", m.outputMode)
	}
	if !strings.Contains(m.output[len(m.output)-1], "Cancelled") {
		t.Fatalf("cancel line missing: %q", m.output[len(m.output)-1])
	}
	if got := m.session("app-debug").resultLine; !strings.Contains(got, "Build cancelled") {
		t.Fatalf("cancel result missing: %q", got)
	}
}

func TestOutputCollapseRespectsScroll(t *testing.T) {
	base := time.Now()
	m := newModel(1)
	m.width, m.height = 60, 16
	m.startTaskAt(actionBuild, -1, base)
	for i := 0; i < 30; i++ {
		m.output = append(m.output, "line")
	}
	m.outputFollow = false
	m.outputScroll = 0
	m.onTick(base.Add(5 * time.Second))
	if m.outputMode != outputExpanded {
		t.Fatalf("scrolled output must not collapse, got %v", m.outputMode)
	}
	if m.outputScroll != 0 {
		t.Fatalf("scroll position lost: %d", m.outputScroll)
	}
}

func TestDesktopRunStopAndTaskSet(t *testing.T) {
	m := newModel(1)
	m.width, m.height = 100, 30
	m.openTargetDrawer()
	for i, target := range m.targets {
		if target.id == "desktop-run" {
			m.targetCur = i
		}
	}
	m.handleTargetKey("enter")
	if m.selected != "desktop-run" {
		t.Fatalf("desktop target not selected: %q", m.selected)
	}
	m.pressAction(actionRun)
	if m.desktopTarget != "desktop-run" {
		t.Fatal("desktop run did not start")
	}
	before := len(m.actionLines(96))
	m.startTaskAt(actionSync, -1, time.Now())
	after := len(m.actionLines(96))
	if before != after {
		t.Fatalf("action set changed during task: %d -> %d", before, after)
	}
	info := m.readiness()
	if !strings.Contains(info.primary, "SYNC") {
		t.Fatalf("running readiness missing: %q", info.primary)
	}
	m.cancelTask()
	if m.desktopTarget != "desktop-run" {
		t.Fatal("cancelling sync stopped desktop app")
	}
	m.handleKey("esc")
	if m.desktopTarget != "" {
		t.Fatal("esc did not stop desktop app")
	}
	if !strings.Contains(m.session("desktop-run").resultLine, "Desktop app stopped") {
		t.Fatalf("desktop stop result missing: %q", m.session("desktop-run").resultLine)
	}
}

func TestDeviceDrawerAndAVDStart(t *testing.T) {
	base := time.Now()
	m := newModel(1)
	m.width, m.height = 80, 24
	m.handleKey("R")
	if m.drawer != drawerDevices {
		t.Fatal("R did not open device drawer")
	}
	m.deviceCursor = 1
	m.handleDeviceKey("enter")
	if m.deviceNotice == "" || m.drawer != drawerDevices {
		t.Fatal("unauthorized device should explain and keep drawer open")
	}
	m.deviceCursor = 3
	m.handleDeviceKey("enter")
	if !m.running || m.taskKind != actionAVD {
		t.Fatalf("stopped AVD did not start: running=%v kind=%q", m.running, m.taskKind)
	}
	m.cancelTask()
	m.startTaskAt(actionAVD, 3, base)
	m.onTick(base.Add(4 * time.Second))
	if m.devices[3].state != deviceReady || m.selectedDevice != 3 {
		t.Fatalf("AVD did not become ready: %+v selected=%d", m.devices[3], m.selectedDevice)
	}
}

func TestMultipleDevicesRunOpensDrawer(t *testing.T) {
	m := newModel(6)
	m.width, m.height = 80, 24
	m.pressAction(actionRun)
	if m.drawer != drawerDevices || m.running {
		t.Fatalf("run with multiple devices should open drawer: drawer=%v running=%v", m.drawer, m.running)
	}
}

func TestUpdateCopyRevealsOutput(t *testing.T) {
	m := newModel(7)
	m.width, m.height = 80, 24
	if m.outputMode != outputHidden {
		t.Fatalf("expected hidden output, got %v", m.outputMode)
	}
	m.handleKey("u")
	if m.outputMode == outputHidden || len(m.output) < 2 {
		t.Fatalf("update copy did not reveal output: mode=%v lines=%v", m.outputMode, m.output)
	}
	last := strings.Join(m.output[len(m.output)-2:], "\n")
	if !strings.Contains(last, "Update to v0.4.0") || !strings.Contains(last, "Copied") {
		t.Fatalf("update output missing command or copy result: %q", last)
	}
}

func TestPerTargetSessionState(t *testing.T) {
	base := time.Now()
	m := newModel(1)
	m.width, m.height = 80, 24
	m.startTaskAt(actionBuild, -1, base)
	m.onTick(base.Add(5 * time.Second))
	if !m.session("app-debug").built {
		t.Fatal("app-debug build missing")
	}
	m.openTargetDrawer()
	m.targetCur = 1
	m.handleTargetKey("enter")
	if m.selected != "app-release" {
		t.Fatalf("target not switched: %q", m.selected)
	}
	if m.currentSession().built {
		t.Fatal("build result leaked to another target")
	}
	info := m.readiness()
	if !strings.Contains(info.primary, "SYNC needed") {
		t.Fatalf("new target should report Sync needed: %q", info.primary)
	}
	m.openTargetDrawer()
	m.targetCur = 0
	m.handleTargetKey("enter")
	if !m.currentSession().built {
		t.Fatal("per-target build result lost")
	}
}

func TestEscPrecedence(t *testing.T) {
	base := time.Now()
	m := newModel(4)
	m.width, m.height = 80, 24
	m.handleKey("esc")
	if m.desktopTarget != "" {
		t.Fatal("esc did not stop desktop app last")
	}
	m = newModel(1)
	m.width, m.height = 80, 24
	m.openEnvDrawer()
	m.fullscreen = true
	m.startTaskAt(actionSync, -1, base)
	m.handleKey("esc")
	if m.running {
		t.Fatal("esc should cancel task first")
	}
	m.handleKey("esc")
	if m.fullscreen {
		t.Fatal("esc should close fullscreen second")
	}
	m.handleKey("esc")
	if m.drawer != drawerNone {
		t.Fatal("esc should close drawer third")
	}
}
