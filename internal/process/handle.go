package process

import (
	"io"
	"os"
	"os/exec"
)

type Handle struct {
	cmd    *exec.Cmd
	Stdin  io.WriteCloser
	Stdout io.ReadCloser
	Stderr io.ReadCloser
}

func (h Handle) Start() error {
	return h.cmd.Start()
}

func (h Handle) Wait() error {
	return h.cmd.Wait()
}

func (h Handle) Signal(sig os.Signal) error {
	return h.cmd.Process.Signal(sig)
}
