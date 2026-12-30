//go:build !unix && !windows

package runner

import (
	"os"
	"os/exec"
)

type processGroup struct {
	cmd *exec.Cmd
}

func newProcessGroup(cmd *exec.Cmd) (*processGroup, error) {
	return &processGroup{cmd: cmd}, nil
}

func (g *processGroup) afterStart(pid int) error {
	return nil
}

func (g *processGroup) terminate() {
	if p, err := os.FindProcess(g.cmd.Process.Pid); err == nil {
		_ = p.Kill()
	}
}

func (g *processGroup) kill() {
	g.terminate()
}

func (g *processGroup) close() {}
