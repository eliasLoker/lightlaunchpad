package daemon

import (
	"errors"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
)

type Options struct {
	Dir         string
	GradlewPath string
	Env         []string
}

type Run struct {
	session *runner.Session
}

func Start(options Options) (*Run, error) {
	if options.Dir == "" {
		return nil, errors.New("start stop daemon: project directory is empty")
	}
	if options.GradlewPath == "" {
		return nil, errors.New("start stop daemon: gradlew path is empty")
	}
	commandPath, commandArgs := android.GradleCommand(options.GradlewPath, []string{"--stop"})
	session, err := runner.Start(runner.Spec{
		Name: "Stop Gradle daemon",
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

func (r *Run) Cancel() {
	r.session.Cancel()
}

func (r *Run) Next() (runner.Event, bool) {
	event, ok := <-r.session.Events()
	return event, ok
}
