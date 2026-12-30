package run

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

//go:embed desktop.gradle
var desktopInfoScript []byte

const infoMarkerPrefix = "@@LIGHLLAUNCHPAD_INFO@@"

type DesktopOptions struct {
	Dir         string
	GradlewPath string
	JavaPath    string
	Env         []string
	Target      project.Target
}

type desktopInfo struct {
	MainClass string   `json:"mainClass"`
	Classpath []string `json:"classpath"`
	JavaPath  string   `json:"javaPath"`
}

type Desktop struct {
	options DesktopOptions

	events   chan Event
	canceled atomic.Bool

	mu       sync.Mutex
	current  func()
	finished bool
}

func StartDesktop(options DesktopOptions) (*Desktop, error) {
	if options.Dir == "" {
		return nil, errors.New("start desktop: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start desktop: gradlew path is empty")
	}
	if options.JavaPath == "" {
		options.JavaPath = "java"
	}
	if options.Target.Module == "" {
		return nil, errors.New("start desktop: module is empty")
	}
	if options.Target.Platform != project.PlatformDesktop {
		return nil, errors.New("start desktop: target is not desktop")
	}
	desktop := &Desktop{
		options: options,
		events:  make(chan Event, 64),
	}
	go desktop.execute()
	return desktop, nil
}

func (d *Desktop) Next() (Event, bool) {
	event, ok := <-d.events
	return event, ok
}

func (d *Desktop) Cancel() {
	d.canceled.Store(true)
	d.mu.Lock()
	cancel := d.current
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (d *Desktop) setCancel(cancel func()) {
	d.mu.Lock()
	d.current = cancel
	d.mu.Unlock()
	if d.canceled.Load() && cancel != nil {
		cancel()
	}
}

func (d *Desktop) clearCancel() {
	d.mu.Lock()
	d.current = nil
	d.mu.Unlock()
}

func (d *Desktop) emit(event Event) {
	d.events <- event
}

func (d *Desktop) emitOutput(line string) {
	d.emit(Event{Kind: EventOutput, Line: line})
}

func (d *Desktop) finish(result Result) {
	d.mu.Lock()
	if d.finished {
		d.mu.Unlock()
		return
	}
	d.finished = true
	d.mu.Unlock()
	d.emit(Event{Kind: EventFinished, Result: &result})
	close(d.events)
}

func (d *Desktop) finishFailure(err error, exitCode int, started time.Time) {
	reason := err.Error()
	d.finish(Result{
		ExitCode: exitCode,
		Duration: time.Since(started),
		Err:      err,
		Reason:   reason,
	})
}

func (d *Desktop) execute() {
	started := time.Now()
	d.emit(Event{Kind: EventStage, Stage: StagePreparing})
	info, err := d.resolveInfo()
	if err != nil {
		if d.canceled.Load() || errors.Is(err, errCanceled) {
			d.finish(Result{Canceled: true, Duration: time.Since(started)})
			return
		}
		d.finishFailure(err, 0, started)
		return
	}
	if d.canceled.Load() {
		d.finish(Result{Canceled: true, Duration: time.Since(started)})
		return
	}

	d.emit(Event{Kind: EventStage, Stage: StageLaunching})
	javaPath := d.options.JavaPath
	if info.JavaPath != "" {
		javaPath = info.JavaPath
	}
	d.emitOutput("$ " + javaPath + " -cp " + strings.Join(info.Classpath, string(os.PathListSeparator)) + " " + info.MainClass)
	args := append([]string{"-cp", strings.Join(info.Classpath, string(os.PathListSeparator)), info.MainClass}, d.extraArgs()...)
	session, err := runner.Start(runner.Spec{
		Name: "Desktop app",
		Path: javaPath,
		Args: args,
		Dir:  d.options.Dir,
		Env:  d.options.Env,
	})
	if err != nil {
		d.finishFailure(err, 0, started)
		return
	}
	d.setCancel(session.Cancel)
	defer d.clearCancel()

	d.emit(Event{Kind: EventStarted})
	appStarted := time.Now()
	for {
		event, ok := <-session.Events()
		if !ok {
			d.finishFailure(errors.New("desktop app closed unexpectedly"), 0, appStarted)
			return
		}
		switch event.Kind {
		case runner.KindLine:
			d.emitOutput(event.Line)
		case runner.KindExited:
			result := Result{
				Canceled: event.Result.Canceled,
				ExitCode: event.Result.ExitCode,
				Duration: time.Since(appStarted),
				Err:      event.Result.Err,
			}
			if d.canceled.Load() {
				result.Canceled = true
				d.finish(Result{Canceled: true, Duration: time.Since(appStarted)})
				return
			}
			if result.Err == nil && result.ExitCode != 0 {
				result.Reason = fmt.Sprintf("Exit code %d", result.ExitCode)
			}
			d.finish(result)
			return
		}
	}
}

func (d *Desktop) extraArgs() []string {
	return nil
}

func (d *Desktop) resolveInfo() (desktopInfo, error) {
	tempDir, err := os.MkdirTemp("", "lightlaunchpad-desktop-*")
	if err != nil {
		return desktopInfo{}, fmt.Errorf("start desktop: create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)
	scriptPath := filepath.Join(tempDir, "desktop.gradle")
	if err := os.WriteFile(scriptPath, desktopInfoScript, 0o600); err != nil {
		return desktopInfo{}, fmt.Errorf("start desktop: write init script: %w", err)
	}
	commandPath, commandArgs := android.GradleCommand(d.options.GradlewPath, []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", scriptPath,
		"-PllpModule=" + d.options.Target.Module,
		d.options.Target.Module + ":llpDesktopInfo",
	})
	session, err := runner.Start(runner.Spec{
		Name: "Desktop",
		Path: commandPath,
		Args: commandArgs,
		Dir:  d.options.Dir,
		Env:  d.options.Env,
	})
	if err != nil {
		return desktopInfo{}, err
	}
	d.setCancel(session.Cancel)
	defer d.clearCancel()

	var info desktopInfo
	found := false
	for {
		event, ok := <-session.Events()
		if !ok {
			if d.canceled.Load() {
				return desktopInfo{}, errCanceled
			}
			return desktopInfo{}, errors.New("desktop info closed unexpectedly")
		}
		switch event.Kind {
		case runner.KindLine:
			if payload, isMarker := infoMarker(event.Line); isMarker {
				if json.Unmarshal(payload, &info) == nil && info.MainClass != "" && len(info.Classpath) > 0 {
					found = true
				}
				continue
			}
			d.emitOutput(event.Line)
		case runner.KindExited:
			if d.canceled.Load() {
				return desktopInfo{}, errCanceled
			}
			if event.Result.ExitCode != 0 || event.Result.Err != nil {
				reason := "Gradle failed"
				if event.Result.ExitCode != 0 {
					reason = fmt.Sprintf("Exit code %d", event.Result.ExitCode)
				}
				if event.Result.Err != nil {
					reason = event.Result.Err.Error()
				}
				return desktopInfo{}, errors.New(reason)
			}
			if !found {
				return desktopInfo{}, errors.New("No desktop main class found")
			}
			return info, nil
		}
	}
}

func infoMarker(line string) ([]byte, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, infoMarkerPrefix) {
		return nil, false
	}
	return []byte(strings.TrimSpace(strings.TrimPrefix(trimmed, infoMarkerPrefix))), true
}
