package process

import (
	"fmt"
	"os"
	"syscall"
)

type Process interface {
	Signal(sig syscall.Signal) error
}

type ProcessFinder func(pid int) (Process, error)

type osProcess struct {
	proc *os.Process
}

func (p *osProcess) Signal(sig syscall.Signal) error {
	return p.proc.Signal(sig)
}

func FindOSProcess(pid int) (Process, error) {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return nil, fmt.Errorf("find process %d: %w", pid, err)
	}
	return &osProcess{proc: proc}, nil
}

func Kill(pid int, finder ProcessFinder) error {
	proc, err := finder(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGTERM)
}

func ForceKill(pid int, finder ProcessFinder) error {
	proc, err := finder(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGKILL)
}
