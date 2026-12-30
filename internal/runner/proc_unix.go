//go:build unix

package runner

import (
	"os/exec"
	"syscall"
)

type processGroup struct {
	cmd *exec.Cmd
}

func newProcessGroup(cmd *exec.Cmd) (*processGroup, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return &processGroup{cmd: cmd}, nil
}

func (g *processGroup) afterStart(pid int) error {
	return nil
}

func (g *processGroup) terminate() {
	_ = syscall.Kill(-g.cmd.Process.Pid, syscall.SIGTERM)
}

func (g *processGroup) kill() {
	_ = syscall.Kill(-g.cmd.Process.Pid, syscall.SIGKILL)
}

func (g *processGroup) close() {}
