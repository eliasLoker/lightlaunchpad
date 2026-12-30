package runner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

type Kind int

const (
	KindLine Kind = iota
	KindExited
)

type Source int

const (
	SourceStdout Source = iota
	SourceStderr
)

type Event struct {
	Kind   Kind
	Source Source
	Line   string
	Result Result
}

type Result struct {
	ExitCode int
	Canceled bool
	Duration time.Duration
	Err      error
}

type Spec struct {
	Name string
	Path string
	Args []string
	Dir  string
	Env  []string
}

type Session struct {
	cmd        *exec.Cmd
	group      *processGroup
	events     chan Event
	exited     chan struct{}
	canceled   atomic.Bool
	cancelOnce sync.Once
	started    time.Time
}

const (
	cancelGrace = 2 * time.Second
	maxLineSize = 1024 * 1024
)

func Start(spec Spec) (*Session, error) {
	if spec.Path == "" {
		return nil, fmt.Errorf("start %s: empty command", spec.Name)
	}
	cmd := exec.Command(spec.Path, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = spec.Env

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: stdout pipe: %w", spec.Name, err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: stderr pipe: %w", spec.Name, err)
	}
	group, err := newProcessGroup(cmd)
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}

	if err := cmd.Start(); err != nil {
		group.close()
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}
	if err := group.afterStart(cmd.Process.Pid); err != nil {
		group.kill()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		group.close()
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}

	s := &Session{
		cmd:     cmd,
		group:   group,
		events:  make(chan Event, 64),
		exited:  make(chan struct{}),
		started: time.Now(),
	}
	go s.run(stdout, stderr)
	return s, nil
}

func (s *Session) Events() <-chan Event {
	return s.events
}

func (s *Session) Done() <-chan struct{} {
	return s.exited
}

func (s *Session) Cancel() {
	s.cancelOnce.Do(func() {
		s.canceled.Store(true)
		s.group.terminate()
		go func() {
			select {
			case <-s.exited:
			case <-time.After(cancelGrace):
				s.group.kill()
			}
		}()
	})
}

func (s *Session) run(stdout, stderr io.Reader) {
	var wg sync.WaitGroup
	read := func(r io.Reader, source Source) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
		for scanner.Scan() {
			s.events <- Event{Kind: KindLine, Source: source, Line: scanner.Text()}
		}
	}

	wg.Add(2)
	go read(stdout, SourceStdout)
	go read(stderr, SourceStderr)
	wg.Wait()

	err := s.cmd.Wait()
	if s.canceled.Load() {
		s.group.kill()
	}
	s.group.close()
	close(s.exited)

	res := Result{
		Duration: time.Since(s.started),
		Canceled: s.canceled.Load(),
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.Err = err
		}
	}

	s.events <- Event{Kind: KindExited, Result: res}
	close(s.events)
}
