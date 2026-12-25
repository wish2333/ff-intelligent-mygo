package proc

import "os/exec"

// ConfigureCmd prepares an exec.Cmd so that it runs in its own process group
// (Unix) or without spawning a visible console window (Windows).
func ConfigureCmd(cmd *exec.Cmd) {
	configureCmdPlatform(cmd)
}

// Suspend freezes a running process (and its process group on Unix).
func Suspend(pid int) error {
	return suspendPlatform(pid)
}

// Resume unfreezes a previously suspended process.
func Resume(pid int) error {
	return resumePlatform(pid)
}

// KillTree terminates a process and all of its child processes.
func KillTree(pid int) error {
	return killTreePlatform(pid)
}
