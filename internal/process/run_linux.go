package process

import (
	"fmt"
	"os/exec"
	"syscall"
)

func Run(workDir string, prog string, args ...string) (*Handle, error) {
	cmd := exec.Command(prog, args...)
	cmd.Dir = workDir
	cmd.Env = []string{
		"JAVA_TOOL_OPTIONS=-Dcom.mojang.eula.agree=true",
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:   true,            // put the child in its own process group
		Pdeathsig: syscall.SIGKILL, // kill the child if the parent dies
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("stderr: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start cmd: %w", err)
	}

	return &Handle{
		cmd:    cmd,
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
	}, nil
}
