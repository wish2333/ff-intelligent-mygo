//go:build windows

package proc

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
)

const (
	processSuspendResume = 0x0800
	createNoWindow       = 0x08000000
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	ntdll            = syscall.NewLazyDLL("ntdll.dll")
	openProcessProc  = kernel32.NewProc("OpenProcess")
	closeHandleProc  = kernel32.NewProc("CloseHandle")
	ntSuspendProcess = ntdll.NewProc("NtSuspendProcess")
	ntResumeProcess  = ntdll.NewProc("NtResumeProcess")
)

func configureCmdPlatform(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNoWindow,
	}
}

func suspendPlatform(pid int) error {
	return callNtProcess(pid, ntSuspendProcess, "NtSuspendProcess")
}

func resumePlatform(pid int) error {
	return callNtProcess(pid, ntResumeProcess, "NtResumeProcess")
}

func callNtProcess(pid int, fn *syscall.LazyProc, name string) error {
	handle, _, err := openProcessProc.Call(
		uintptr(processSuspendResume),
		0,
		uintptr(uint32(pid)),
	)
	if handle == 0 {
		return fmt.Errorf("OpenProcess(%d) failed: %w", pid, err)
	}
	defer closeHandleProc.Call(handle)

	status, _, _ := fn.Call(handle)
	if status != 0 {
		return fmt.Errorf("%s(%d) failed: NTSTATUS=0x%08X", name, pid, uint32(status))
	}
	return nil
}

func killTreePlatform(pid int) error {
	cmd := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid))
	configureCmdPlatform(cmd)
	return cmd.Run()
}
