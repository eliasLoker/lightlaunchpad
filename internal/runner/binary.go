package runner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Binary struct {
	cmd        *exec.Cmd
	group      *processGroup
	stdout     io.ReadCloser
	stderrWG   sync.WaitGroup
	stderrMu   sync.Mutex
	stderr     []string
	canceled   atomic.Bool
	cancelOnce sync.Once
	exited     chan struct{}
	waitOnce   sync.Once
	result     Result
	started    time.Time
}

func StartBinary(spec Spec) (*Binary, error) {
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
	b := &Binary{
		cmd:     cmd,
		group:   group,
		stdout:  stdout,
		exited:  make(chan struct{}),
		started: time.Now(),
	}
	b.stderrWG.Add(1)
	go b.readStderr(stderr)
	return b, nil
}

func (b *Binary) Stdout() io.Reader {
	return b.stdout
}

func (b *Binary) StderrLines() []string {
	b.stderrMu.Lock()
	defer b.stderrMu.Unlock()
	return append([]string(nil), b.stderr...)
}

func (b *Binary) Wait() Result {
	b.waitOnce.Do(func() {
		b.stderrWG.Wait()
		err := b.cmd.Wait()
		if b.canceled.Load() {
			b.group.kill()
		}
		b.group.close()
		res := Result{
			Duration: time.Since(b.started),
			Canceled: b.canceled.Load(),
		}
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				res.ExitCode = exitErr.ExitCode()
			} else {
				res.Err = err
			}
		}
		b.result = res
		close(b.exited)
	})
	return b.result
}

func (b *Binary) Cancel() {
	b.cancelOnce.Do(func() {
		b.canceled.Store(true)
		b.group.terminate()
		go func() {
			select {
			case <-b.exited:
			case <-time.After(cancelGrace):
				b.group.kill()
			}
		}()
	})
}

func (b *Binary) readStderr(stderr io.Reader) {
	defer b.stderrWG.Done()
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		b.stderrMu.Lock()
		b.stderr = append(b.stderr, line)
		b.stderrMu.Unlock()
	}
}
