package sync

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	stdsync "sync"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

//go:embed init.gradle
var initScript []byte

type Options struct {
	Dir                 string
	GradlewPath         string
	Env                 []string
	Target              project.Target
	RefreshDependencies bool
}

type Run struct {
	session     *runner.Session
	tempDir     string
	state       *parserState
	initialSent bool
	done        bool
	cleanupOnce stdsync.Once
}

func Start(options Options) (*Run, error) {
	if options.Dir == "" {
		return nil, errors.New("start sync: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start sync: gradlew path is empty")
	}
	target := options.Target
	if target.Module == "" {
		target = project.DefaultSelection()
	}

	tempDir, err := os.MkdirTemp("", "lightlaunchpad-sync-*")
	if err != nil {
		return nil, fmt.Errorf("start sync: create temp directory: %w", err)
	}
	scriptPath := filepath.Join(tempDir, "init.gradle")
	if err := os.WriteFile(scriptPath, initScript, 0o600); err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("start sync: write init script: %w", err)
	}

	commandPath, commandArgs := android.GradleCommand(options.GradlewPath, invocationArgs(scriptPath, target, options.RefreshDependencies))
	session, err := runner.Start(runner.Spec{
		Name: "Sync",
		Path: commandPath,
		Args: commandArgs,
		Dir:  options.Dir,
		Env:  options.Env,
	})
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}

	run := &Run{
		session: session,
		tempDir: tempDir,
		state:   newParserState(),
	}
	go func() {
		<-session.Done()
		run.cleanup()
	}()
	return run, nil
}

func invocationArgs(scriptPath string, target project.Target, refreshDependencies bool) []string {
	args := []string{"--console=plain", "--no-configuration-cache", "--no-parallel"}
	if refreshDependencies {
		args = append(args, "--refresh-dependencies")
	}
	return append(args,
		"--init-script", scriptPath,
		"-PllpModule="+target.Module,
		"-PllpPlatform="+platformProperty(target.Platform),
		"-PllpVariant="+target.Variant,
		"llpSync",
	)
}

func platformProperty(platform project.Platform) string {
	if platform == "" {
		return string(project.PlatformAndroid)
	}
	return string(platform)
}

func (r *Run) cleanup() {
	r.cleanupOnce.Do(func() {
		_ = os.RemoveAll(r.tempDir)
	})
}

func (r *Run) Cancel() {
	r.session.Cancel()
}

func (r *Run) Next() (Event, bool) {
	if r.done {
		return Event{}, false
	}
	if !r.initialSent {
		r.initialSent = true
		return Event{
			Kind:  EventPhase,
			Phase: PhaseUpdate{Phase: PhaseConfigure, Status: PhaseRunning},
		}, true
	}
	for {
		event, ok := <-r.session.Events()
		if !ok {
			r.finishCleanup()
			return Event{}, false
		}
		switch event.Kind {
		case runner.KindLine:
			if raw, isMarker := markerPayload(event.Line); isMarker {
				var decoded marker
				if json.Unmarshal(raw, &decoded) == nil {
					if out, emit := r.state.apply(decoded); emit {
						return out, true
					}
				}
				continue
			}
			r.state.addOutput(event.Line)
			return Event{Kind: EventOutput, Line: event.Line}, true
		case runner.KindExited:
			r.finishCleanup()
			result := r.state.finish(event.Result)
			return Event{Kind: EventFinished, Result: &result}, true
		}
	}
}

func (r *Run) finishCleanup() {
	r.done = true
	r.cleanup()
}
