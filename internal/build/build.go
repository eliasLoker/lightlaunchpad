package build

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	stdsync "sync"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

//go:embed desktop.gradle
var desktopScript []byte

type Options struct {
	Dir         string
	GradlewPath string
	Env         []string
	Target      project.Target
}

type Run struct {
	session     *runner.Session
	tempDir     string
	cleanupOnce stdsync.Once
}

func Start(options Options) (*Run, error) {
	if options.Dir == "" {
		return nil, errors.New("start build: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start build: gradlew path is empty")
	}
	if options.Target.Module == "" {
		return nil, errors.New("start build: module is empty")
	}
	if options.Target.Platform == project.PlatformDesktop {
		return startDesktop(options)
	}
	if options.Target.Variant == "" {
		return nil, errors.New("start build: variant is empty")
	}

	commandPath, commandArgs := android.GradleCommand(options.GradlewPath, Args(options.Target))
	session, err := runner.Start(runner.Spec{
		Name: "Build",
		Path: commandPath,
		Args: commandArgs,
		Dir:  options.Dir,
		Env:  options.Env,
	})
	if err != nil {
		return nil, err
	}
	return &Run{session: session}, nil
}

func startDesktop(options Options) (*Run, error) {
	tempDir, err := os.MkdirTemp("", "lightlaunchpad-build-*")
	if err != nil {
		return nil, fmt.Errorf("start build: create temp directory: %w", err)
	}
	scriptPath := filepath.Join(tempDir, "desktop.gradle")
	if err := os.WriteFile(scriptPath, desktopScript, 0o600); err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, fmt.Errorf("start build: write init script: %w", err)
	}
	commandPath, commandArgs := android.GradleCommand(options.GradlewPath, []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", scriptPath,
		"-PllpModule=" + options.Target.Module,
		Task(options.Target),
	})
	session, err := runner.Start(runner.Spec{
		Name: "Build",
		Path: commandPath,
		Args: commandArgs,
		Dir:  options.Dir,
		Env:  options.Env,
	})
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}
	run := &Run{session: session, tempDir: tempDir}
	go func() {
		<-session.Done()
		run.cleanup()
	}()
	return run, nil
}

func (r *Run) cleanup() {
	r.cleanupOnce.Do(func() {
		if r.tempDir != "" {
			_ = os.RemoveAll(r.tempDir)
		}
	})
}

func (r *Run) Cancel() {
	r.session.Cancel()
}

func (r *Run) Next() (runner.Event, bool) {
	event, ok := <-r.session.Events()
	if !ok {
		r.cleanup()
	}
	return event, ok
}

func Args(target project.Target) []string {
	return []string{
		Task(target),
		"--console=plain",
	}
}

func Task(target project.Target) string {
	if target.Platform == project.PlatformDesktop {
		return target.Module + ":llpDesktopBuild"
	}
	variant := project.Variant{Name: target.Variant}.Title()
	return target.Module + ":assemble" + variant
}

func CommandLine(target project.Target) string {
	return "./gradlew " + strings.Join(Args(target), " ")
}
