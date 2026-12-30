package run

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type Stage string

const (
	StagePreparing   Stage = "preparing"
	StageStartingAVD Stage = "starting-avd"
	StageWaitingBoot Stage = "waiting-boot"
	StageInstalling  Stage = "installing"
	StageLaunching   Stage = "launching"
)

func (s Stage) Label() string {
	switch s {
	case StagePreparing:
		return "Preparing"
	case StageStartingAVD:
		return "Starting AVD"
	case StageWaitingBoot:
		return "Waiting for boot"
	case StageInstalling:
		return "Installing"
	case StageLaunching:
		return "Launching"
	default:
		return "Running"
	}
}

type EventKind int

const (
	EventOutput EventKind = iota
	EventStage
	EventStarted
	EventFinished
)

type Event struct {
	Kind   EventKind
	Line   string
	Stage  Stage
	Result *Result
}

type Result struct {
	Canceled bool
	ExitCode int
	Duration time.Duration
	Err      error
	Reason   string
}

type Options struct {
	Dir          string
	GradlewPath  string
	AdbPath      string
	EmulatorPath string
	Env          []string
	Target       project.Target
	Device       Device
	StartAVD     string
	PollInterval time.Duration
	BootTimeout  time.Duration
}

const (
	defaultPollInterval = 500 * time.Millisecond
	defaultBootTimeout  = 5 * time.Minute
)

type Run struct {
	options Options

	events   chan Event
	canceled atomic.Bool

	mu           sync.Mutex
	current      func()
	emulator     *runner.Session
	emulatorStop chan struct{}
	emulatorAck  chan struct{}
}

func Start(options Options) (*Run, error) {
	if options.Dir == "" {
		return nil, errors.New("start run: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start run: gradlew path is empty")
	}
	if options.AdbPath == "" {
		return nil, errors.New("start run: adb path is empty")
	}
	if options.Target.Module == "" {
		return nil, errors.New("start run: module is empty")
	}
	if options.Target.Variant == "" {
		return nil, errors.New("start run: variant is empty")
	}
	if options.StartAVD != "" {
		if options.EmulatorPath == "" {
			return nil, errors.New("start run: emulator path is empty")
		}
	} else if options.Device.Serial == "" {
		return nil, errors.New("start run: device serial is empty")
	}
	if options.PollInterval <= 0 {
		options.PollInterval = defaultPollInterval
	}
	if options.BootTimeout <= 0 {
		options.BootTimeout = defaultBootTimeout
	}

	run := &Run{
		options: options,
		events:  make(chan Event, 64),
	}
	go run.execute()
	return run, nil
}

func (r *Run) Next() (Event, bool) {
	event, ok := <-r.events
	return event, ok
}

func (r *Run) Cancel() {
	r.canceled.Store(true)
	r.mu.Lock()
	cancel := r.current
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (r *Run) setCancel(cancel func()) {
	r.mu.Lock()
	r.current = cancel
	canceled := r.canceled.Load()
	r.mu.Unlock()
	if canceled && cancel != nil {
		cancel()
	}
}

func (r *Run) clearCancel() {
	r.mu.Lock()
	r.current = nil
	r.mu.Unlock()
}

func (r *Run) emit(event Event) {
	r.events <- event
}

func (r *Run) emitOutput(line string) {
	r.emit(Event{Kind: EventOutput, Line: line})
}

func (r *Run) emitStage(stage Stage) {
	r.emit(Event{Kind: EventStage, Stage: stage})
}

func (r *Run) finish(result Result) {
	r.emit(Event{Kind: EventFinished, Result: &result})
	close(r.events)
}

func (r *Run) finishFailure(err error, exitCode int, started time.Time) {
	reason := err.Error()
	r.finish(Result{
		ExitCode: exitCode,
		Duration: time.Since(started),
		Err:      err,
		Reason:   reason,
	})
}

func (r *Run) finishCanceled(started time.Time) {
	r.finish(Result{Canceled: true, Duration: time.Since(started)})
}

func (r *Run) execute() {
	started := time.Now()
	device := r.options.Device

	if r.options.StartAVD != "" {
		avd := r.options.StartAVD
		r.emitStage(StageStartingAVD)
		r.emitOutput("$ emulator -avd " + avd)
		if err := r.startEmulator(avd); err != nil {
			r.finishFailure(err, 0, started)
			return
		}
		r.emitStage(StageWaitingBoot)
		serial, err := r.waitForAVD(avd)
		r.stopEmulatorOutput()
		if err != nil {
			r.killEmulator()
			if r.canceled.Load() || errors.Is(err, errCanceled) {
				r.finishCanceled(started)
				return
			}
			r.finishFailure(err, 0, started)
			return
		}
		r.clearCancel()
		device = Device{Serial: serial, State: "device"}
	}

	if r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	if err := r.validateDevice(device.Serial); err != nil {
		if r.canceled.Load() {
			r.finishCanceled(started)
			return
		}
		r.finishFailure(err, 0, started)
		return
	}

	r.emitStage(StageInstalling)
	r.emitOutput("$ " + InstallCommandLine(r.options.Target))
	commandPath, commandArgs := android.GradleCommand(r.options.GradlewPath, InstallArgs(r.options.Target))
	res, lines, err := r.runProcess(runner.Spec{
		Name: "Run",
		Path: commandPath,
		Args: commandArgs,
		Dir:  r.options.Dir,
		Env:  r.options.Env,
	})
	if err != nil {
		r.finishFailure(err, 0, started)
		return
	}
	if res.Canceled || r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	if res.ExitCode != 0 {
		reason := whatWentWrong(lines)
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		r.finishFailure(errors.New(reason), res.ExitCode, started)
		return
	}

	if r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	r.emitStage(StageLaunching)
	if err := r.validateDevice(device.Serial); err != nil {
		if r.canceled.Load() {
			r.finishCanceled(started)
			return
		}
		r.finishFailure(err, 0, started)
		return
	}
	appID, err := ApplicationID(r.options.Dir, r.options.Target)
	if err != nil {
		if r.canceled.Load() {
			r.finishCanceled(started)
			return
		}
		r.finishFailure(err, 0, started)
		return
	}
	if r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	r.emitOutput(fmt.Sprintf("$ adb -s %s shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER %s", device.Serial, appID))
	component, err := ResolveActivity(r.options.AdbPath, device.Serial, appID, r.options.Env)
	if err != nil {
		if r.canceled.Load() {
			r.finishCanceled(started)
			return
		}
		r.finishFailure(err, 0, started)
		return
	}
	r.emitOutput(component)
	if r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	r.emitOutput(fmt.Sprintf("$ adb -s %s shell am start -n %s", device.Serial, component))
	out, err := StartActivity(r.options.AdbPath, device.Serial, component, r.options.Env)
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(strings.TrimSuffix(line, "\r")); line != "" {
			r.emitOutput(line)
		}
	}
	if err != nil {
		if r.canceled.Load() {
			r.finishCanceled(started)
			return
		}
		r.finishFailure(err, 0, started)
		return
	}
	if r.canceled.Load() {
		r.finishCanceled(started)
		return
	}
	r.finish(Result{Duration: time.Since(started)})
}

func (r *Run) startEmulator(avd string) error {
	session, err := runner.Start(runner.Spec{
		Name: "Emulator",
		Path: r.options.EmulatorPath,
		Args: []string{"-avd", avd},
		Env:  r.options.Env,
	})
	if err != nil {
		return err
	}
	r.emulator = session
	stop := make(chan struct{})
	ack := make(chan struct{})
	r.emulatorStop = stop
	r.emulatorAck = ack
	go func() {
		active := true
		stopForwarding := func() {
			if active {
				active = false
				close(ack)
			}
		}
		for event := range session.Events() {
			if !active || event.Kind != runner.KindLine {
				continue
			}
			select {
			case <-stop:
				stopForwarding()
				continue
			default:
			}
			select {
			case r.events <- Event{Kind: EventOutput, Line: event.Line}:
			case <-stop:
				stopForwarding()
			}
		}
		stopForwarding()
	}()
	r.setCancel(session.Cancel)
	return nil
}

func (r *Run) stopEmulatorOutput() {
	if r.emulatorStop == nil {
		return
	}
	close(r.emulatorStop)
	<-r.emulatorAck
	r.emulatorStop = nil
	r.emulatorAck = nil
}

func (r *Run) killEmulator() {
	if r.emulator != nil {
		r.emulator.Cancel()
	}
	r.clearCancel()
}

var errCanceled = errors.New("canceled")

func (r *Run) waitForAVD(avd string) (string, error) {
	deadline := time.Now().Add(r.options.BootTimeout)
	names := map[string]string{}
	for {
		if r.canceled.Load() {
			return "", errCanceled
		}
		if r.emulator != nil {
			select {
			case <-r.emulator.Done():
				return "", errors.New("emulator exited before boot completed")
			default:
			}
		}
		devices, err := ListDevices(r.options.AdbPath, r.options.Env)
		if err == nil {
			for _, device := range devices {
				if !device.Emulator() || !device.Ready() {
					continue
				}
				name, known := names[device.Serial]
				if !known {
					resolved, err := AvdName(r.options.AdbPath, device.Serial, r.options.Env)
					if err != nil {
						continue
					}
					name = resolved
					names[device.Serial] = name
				}
				if !strings.EqualFold(name, avd) {
					continue
				}
				if r.bootCompleted(device.Serial) {
					return device.Serial, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("timed out waiting for AVD %s to boot", avd)
		}
		time.Sleep(r.options.PollInterval)
	}
}

func (r *Run) bootCompleted(serial string) bool {
	out, err := runOutput("adb", r.options.AdbPath, []string{
		"-s", serial, "shell", "getprop", "sys.boot_completed",
	}, "", r.options.Env)
	return err == nil && strings.TrimSpace(out) == "1"
}

func (r *Run) validateDevice(serial string) error {
	devices, err := ListDevices(r.options.AdbPath, r.options.Env)
	if err != nil {
		return err
	}
	for _, device := range devices {
		if device.Serial != serial {
			continue
		}
		switch device.State {
		case "device":
			return nil
		case "unauthorized":
			return fmt.Errorf("device %s is unauthorized · accept the debugging prompt", serial)
		case "offline":
			return fmt.Errorf("device %s is offline", serial)
		default:
			return fmt.Errorf("device %s is %s", serial, device.State)
		}
	}
	return fmt.Errorf("device %s is no longer connected", serial)
}

func (r *Run) runProcess(spec runner.Spec) (runner.Result, []string, error) {
	session, err := runner.Start(spec)
	if err != nil {
		return runner.Result{}, nil, err
	}
	r.setCancel(session.Cancel)
	defer r.clearCancel()

	var lines []string
	for {
		event, ok := <-session.Events()
		if !ok {
			return runner.Result{Canceled: r.canceled.Load()}, lines, errors.New("process closed before exit")
		}
		switch event.Kind {
		case runner.KindLine:
			lines = append(lines, event.Line)
			r.emitOutput(event.Line)
		case runner.KindExited:
			result := event.Result
			if r.canceled.Load() {
				result.Canceled = true
			}
			return result, lines, nil
		}
	}
}

func whatWentWrong(lines []string) string {
	for i, line := range lines {
		if !strings.Contains(line, "What went wrong") {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "*") {
				break
			}
			return trimmed
		}
	}
	return ""
}
