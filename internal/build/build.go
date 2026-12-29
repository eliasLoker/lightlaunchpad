package build

import (
	"errors"
	"strings"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

type Options struct {
	Dir         string
	GradlewPath string
	Env         []string
	Target      project.Selection
}

type Run struct {
	session *runner.Session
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
	if options.Target.Variant == "" {
		return nil, errors.New("start build: variant is empty")
	}

	session, err := runner.Start(runner.Spec{
		Name: "Build",
		Path: options.GradlewPath,
		Args: Args(options.Target),
		Dir:  options.Dir,
		Env:  options.Env,
	})
	if err != nil {
		return nil, err
	}
	return &Run{session: session}, nil
}

func (r *Run) Cancel() {
	r.session.Cancel()
}

func (r *Run) Next() (runner.Event, bool) {
	event, ok := <-r.session.Events()
	return event, ok
}

func Args(target project.Selection) []string {
	return []string{
		Task(target),
		"--console=plain",
	}
}

func Task(target project.Selection) string {
	variant := project.Variant{Name: target.Variant}.Title()
	return target.Module + ":assemble" + variant
}

func CommandLine(target project.Selection) string {
	return "./gradlew " + strings.Join(Args(target), " ")
}
