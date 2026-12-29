package runner

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

type Stream struct {
	cmd        *exec.Cmd
	stdout     io.ReadCloser
	done       chan struct{}
	waitOnce   sync.Once
	waitErr    error
	canceled   atomic.Bool
	cancelOnce sync.Once
}

func StartStream(spec Spec) (*Stream, error) {
	if spec.Path == "" {
		return nil, fmt.Errorf("start %s: empty command", spec.Name)
	}
	cmd := exec.Command(spec.Path, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = spec.Env
	cmd.Stderr = io.Discard

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: stdout pipe: %w", spec.Name, err)
	}
	setProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", spec.Name, err)
	}
	return &Stream{
		cmd:    cmd,
		stdout: stdout,
		done:   make(chan struct{}),
	}, nil
}

func (s *Stream) Stdout() io.Reader {
	return s.stdout
}

func (s *Stream) Done() <-chan struct{} {
	return s.done
}

func (s *Stream) Wait() error {
	s.waitOnce.Do(func() {
		s.waitErr = s.cmd.Wait()
		close(s.done)
	})
	return s.waitErr
}

func (s *Stream) Cancel() {
	s.cancelOnce.Do(func() {
		s.canceled.Store(true)
		pid := s.cmd.Process.Pid
		terminateGroup(pid)
		go func() {
			select {
			case <-s.done:
			case <-time.After(cancelGrace):
				killGroup(pid)
			}
		}()
	})
}
