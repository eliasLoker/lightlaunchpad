package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type actionKey string

const (
	actionSync    actionKey = "sync"
	actionRefresh actionKey = "refresh"
	actionBuild   actionKey = "build"
	actionRun     actionKey = "run"
	actionAVD     actionKey = "avd"
)

type drawerKind int

const (
	drawerNone drawerKind = iota
	drawerTargets
	drawerDevices
	drawerEnv
)

type outputMode int

const (
	outputHidden outputMode = iota
	outputCompact
	outputExpanded
)

type platformKind string

const (
	platformAndroid platformKind = "android"
	platformDesktop platformKind = "desktop"
)

type fakeTarget struct {
	id         string
	module     string
	moduleKind string
	name       string
	platform   platformKind
	detail     string
}

func (t fakeTarget) display() string {
	return t.module + " · " + t.name
}

type fakeModule struct {
	name      string
	kind      string
	targetIDs []string
}

type deviceState string

const (
	deviceReady        deviceState = "ready"
	deviceStopped      deviceState = "stopped"
	deviceUnauthorized deviceState = "unauthorized"
	deviceOffline      deviceState = "offline"
)

type fakeDevice struct {
	name   string
	kind   string
	state  deviceState
	detail string
}

type targetSession struct {
	synced       bool
	syncState    string
	syncDuration string
	built        bool
	buildState   string
	buildReason  string
	buildTime    string
	runState     string
	refreshState string
	resultLine   string
}

type blocker struct {
	title  string
	reason string
	fix    string
}

type taskLine struct {
	at   time.Duration
	text string
}

type taskStep struct {
	at    time.Duration
	label string
}

type Model struct {
	width  int
	height int

	scenario   int
	discovered bool
	noLaunch   bool
	modules    []fakeModule
	targets    []fakeTarget
	selected   string
	targetCur  int

	devices         []fakeDevice
	selectedDevice  int
	deviceCursor    int
	deviceNotice    string
	deviceRefreshes int

	envScroll    int
	envRechecked int
	missingJDK   bool

	drawer     drawerKind
	fullscreen bool

	expanded *blocker

	output       []string
	outputTitle  string
	outputMode   outputMode
	outputScroll int
	outputFollow bool

	running      bool
	taskKind     actionKey
	taskTarget   string
	taskDevice   int
	taskStarted  time.Time
	taskDuration time.Duration
	taskSteps    []taskStep
	taskLines    []taskLine
	taskLinePos  int
	spinner      int

	desktopTarget string

	sessions     map[string]*targetSession
	updateLatest string
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func newModel(scenario int) *Model {
	m := &Model{
		width:          80,
		height:         24,
		scenario:       scenario,
		selectedDevice: -1,
		sessions:       map[string]*targetSession{},
		outputMode:     outputHidden,
		outputFollow:   true,
		taskLinePos:    0,
	}
	m.setupScenario()
	return m
}

func (m *Model) Init() tea.Cmd {
	if m.running {
		return tickCmd()
	}
	return nil
}

func (m *Model) selectedTarget() (fakeTarget, bool) {
	for _, t := range m.targets {
		if t.id == m.selected {
			return t, true
		}
	}
	return fakeTarget{}, false
}

func (m *Model) targetByID(id string) (fakeTarget, bool) {
	for _, t := range m.targets {
		if t.id == id {
			return t, true
		}
	}
	return fakeTarget{}, false
}

func (m *Model) session(id string) *targetSession {
	if s, ok := m.sessions[id]; ok {
		return s
	}
	s := &targetSession{}
	m.sessions[id] = s
	return s
}

func (m *Model) currentSession() *targetSession {
	return m.session(m.selected)
}

func (m *Model) setupScenario() {
	m.discovered = false
	m.noLaunch = false
	m.modules = nil
	m.targets = nil
	m.selected = ""
	m.devices = nil
	m.selectedDevice = -1
	m.deviceCursor = 0
	m.deviceNotice = ""
	m.deviceRefreshes = 0
	m.envScroll = 0
	m.envRechecked = 0
	m.missingJDK = false
	m.drawer = drawerNone
	m.fullscreen = false
	m.expanded = nil
	m.output = nil
	m.outputTitle = ""
	m.outputMode = outputHidden
	m.outputScroll = 0
	m.outputFollow = true
	m.running = false
	m.taskKind = ""
	m.taskTarget = ""
	m.taskDevice = -1
	m.taskLinePos = 0
	m.spinner = 0
	m.desktopTarget = ""
	m.sessions = map[string]*targetSession{}
	m.updateLatest = ""

	if m.scenario != 8 {
		m.modules = []fakeModule{
			{name: ":app", kind: "Android application", targetIDs: []string{"app-debug", "app-release"}},
			{name: ":core", kind: "Android library"},
			{name: ":desktop", kind: "Compose Desktop", targetIDs: []string{"desktop-run"}},
			{name: ":shared", kind: "Compose Multiplatform", targetIDs: []string{"shared-android", "shared-desktop"}},
		}
		m.targets = []fakeTarget{
			{id: "app-debug", module: ":app", moduleKind: "Android application", name: "Debug", platform: platformAndroid, detail: "android · debuggable"},
			{id: "app-release", module: ":app", moduleKind: "Android application", name: "Release", platform: platformAndroid, detail: "android · minified"},
			{id: "desktop-run", module: ":desktop", moduleKind: "Compose Desktop", name: "Desktop", platform: platformDesktop, detail: "jvm · MainKt"},
			{id: "shared-android", module: ":shared", moduleKind: "Compose Multiplatform", name: "Android Debug", platform: platformAndroid, detail: "android · debug"},
			{id: "shared-desktop", module: ":shared", moduleKind: "Compose Multiplatform", name: "Desktop", platform: platformDesktop, detail: "jvm · MainKt"},
		}
	} else {
		m.modules = []fakeModule{
			{name: ":core", kind: "Android library"},
		}
	}

	androidDevices := []fakeDevice{
		{name: "Pixel 8", kind: "device", state: deviceReady},
		{name: "Pixel 7", kind: "device", state: deviceUnauthorized, detail: "accept the USB debugging prompt"},
		{name: "Emulator Pixel 6", kind: "device", state: deviceOffline, detail: "restart the emulator"},
		{name: "AVD Medium Phone", kind: "avd", state: deviceStopped, detail: "enter starts it"},
	}

	switch m.scenario {
	case 0:
		m.seedSurfaceBasics()
	case 1:
		m.discovered = true
		m.selected = "app-debug"
		m.updateLatest = "0.4.0"
		m.devices = append([]fakeDevice(nil), androidDevices...)
		m.selectedDevice = 0
		m.seedSteady("app-debug", "12s")
		m.setOutput([]string{
			"$ ./gradlew :app:assembleDebug",
			"BUILD SUCCESSFUL in 12s",
		}, "last build 2m ago", outputCompact)
	case 2:
		m.discovered = true
		m.selected = "app-debug"
		m.updateLatest = "0.4.0"
		m.devices = append([]fakeDevice(nil), androidDevices...)
		m.selectedDevice = 0
		m.seedSteady("app-debug", "12s")
		s := m.session("app-debug")
		s.synced = true
		s.syncState = "success"
		s.syncDuration = "2m ago"
		m.nowStart(actionSync)
	case 3:
		m.discovered = true
		m.selected = "app-debug"
		m.updateLatest = "0.4.0"
		m.devices = append([]fakeDevice(nil), androidDevices...)
		m.selectedDevice = 0
		s := m.session("app-debug")
		s.synced = true
		s.syncState = "success"
		s.buildState = "fail"
		s.buildReason = "compileDebugKotlin failed"
		s.resultLine = "✗ Build failed · compileDebugKotlin failed"
		m.setOutput([]string{
			"$ ./gradlew :app:assembleDebug",
			"> Task :app:compileDebugKotlin FAILED",
			"What went wrong:",
			"* e: MainActivity.kt:42:18 Unresolved reference: foo",
			"BUILD FAILED in 3s",
		}, "build failed", outputExpanded)
	case 4:
		m.discovered = true
		m.selected = "desktop-run"
		m.updateLatest = "0.4.0"
		m.seedSteady("desktop-run", "8s")
		s := m.session("desktop-run")
		s.runState = "running"
		m.desktopTarget = "desktop-run"
		m.setOutput([]string{
			"$ ./gradlew :desktop:run",
			"Desktop app running · PID 4821",
		}, "desktop app running", outputCompact)
	case 5:
		m.discovered = true
		m.selected = "app-debug"
		m.updateLatest = "0.4.0"
		m.seedSteady("app-debug", "12s")
		m.setOutput([]string{
			"$ ./gradlew :app:assembleDebug",
			"BUILD SUCCESSFUL in 12s",
		}, "last build 2m ago", outputCompact)
	case 6:
		m.discovered = true
		m.selected = "app-debug"
		m.updateLatest = "0.4.0"
		m.devices = []fakeDevice{
			{name: "Pixel 8", kind: "device", state: deviceReady},
			{name: "Pixel 9", kind: "device", state: deviceReady},
			{name: "AVD Medium Phone", kind: "avd", state: deviceStopped, detail: "enter starts it"},
		}
		m.selectedDevice = 0
		m.seedSteady("app-debug", "12s")
		m.setOutput([]string{
			"$ ./gradlew :app:assembleDebug",
			"BUILD SUCCESSFUL in 12s",
		}, "last build 2m ago", outputCompact)
	case 7:
		m.missingJDK = true
		m.updateLatest = "0.4.0"
	case 8:
		m.discovered = true
		m.noLaunch = true
		m.setOutput([]string{
			"$ ./gradlew :core:syncProject --init-script /tmp/llp.init.gradle",
			"Sync finished · no launchable targets",
		}, "last sync 1m ago", outputCompact)
	}
}

func (m *Model) seedSurfaceBasics() {
	m.discovered = false
	m.selected = ""
	m.noLaunch = false
}

func (m *Model) seedSteady(id, duration string) {
	s := m.session(id)
	s.synced = true
	s.syncState = "success"
	s.built = true
	s.buildState = "success"
	s.buildTime = duration
}

func (m *Model) setOutput(lines []string, title string, mode outputMode) {
	m.output = append([]string(nil), lines...)
	m.outputTitle = title
	m.outputMode = mode
	m.outputScroll = 0
	m.outputFollow = true
	if mode != outputHidden {
		m.outputScroll = m.maxOutputScroll()
	}
}

func (m *Model) nowStart(kind actionKey) {
	now := time.Now()
	m.startTaskAt(kind, -1, now)
}

func scenarioName(index int) string {
	if index >= 0 && index < len(scenarioNames) {
		return scenarioNames[index]
	}
	return scenarioNames[0]
}

var scenarioNames = []string{
	"first-run",
	"steady",
	"sync-running",
	"build-failure",
	"desktop-running",
	"no-devices",
	"multiple-devices",
	"missing-jdk",
	"no-launchable",
}

var scenarioDescriptions = []string{
	"before discovery: Sync only, no Output region",
	"ready Android target, one device, update badge, compact Output",
	"Sync in progress with streaming Output and cancel",
	"failed Build with expanded Output and What went wrong",
	"running desktop app: Run slot becomes Stop app",
	"Android target with no devices: Run blocked",
	"several ready devices: Run opens the device drawer",
	"missing JDK: Sync blocked, Environment explains the fix",
	"Sync finished but no launchable target was discovered",
}
