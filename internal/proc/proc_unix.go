//go:build !windows

package proc

import (
	"os/exec"
	"syscall"
)

func configureCmdPlatform(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func suspendPlatform(pid int) error {
	return syscall.Kill(-pid, syscall.SIGSTOP)
}

func resumePlatform(pid int) error {
	return syscall.Kill(-pid, syscall.SIGCONT)
}

func killTreePlatform(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil {
		return syscall.Kill(pid, syscall.SIGKILL)
	}
	return nil
}
