//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObject    = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJob  = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJob = kernel32.NewProc("AssignProcessToJobObject")
	winmm                  = syscall.NewLazyDLL("winmm.dll")
	procTimeBeginPeriod    = winmm.NewProc("timeBeginPeriod")
	procTimeEndPeriod      = winmm.NewProc("timeEndPeriod")
)

type jobBasicLimit struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobExtendedLimit struct {
	Basic                 jobBasicLimit
	IoInfo                [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

const (
	jobObjectExtendedLimitInformation = 9
	jobLimitKillOnJobClose            = 0x2000
	createNoWindow                    = 0x08000000
	processSetQuota                   = 0x0100
	processTerminate                  = 0x0001
)

// startViiper launches viiper.exe (next to this exe) hidden, inside a
// kill-on-close job so it dies with us.
func startViiper(apiAddr, usbAddr string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(filepath.Dir(self), "viiper.exe")
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("viiper.exe not found next to the app (%s)", path)
	}
	job, _, e := procCreateJobObject.Call(0, 0)
	if job == 0 {
		return nil, fmt.Errorf("CreateJobObject: %v", e)
	}
	var info jobExtendedLimit
	info.Basic.LimitFlags = jobLimitKillOnJobClose
	if r, _, e := procSetInformationJob.Call(job, jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info)); r == 0 {
		return nil, fmt.Errorf("SetInformationJobObject: %v", e)
	}
	// The job handle is intentionally never closed: the OS closes it when
	// this process exits, which kills viiper.exe.
	cmd := exec.Command(path, "server", "--api.addr="+apiAddr, "--usb.addr="+usbAddr, "--no-tray")
	cmd.Dir = filepath.Dir(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	h, err := syscall.OpenProcess(processSetQuota|processTerminate, false, uint32(cmd.Process.Pid))
	if err == nil {
		r, _, e := procAssignProcessToJob.Call(job, uintptr(h))
		syscall.CloseHandle(h)
		if r == 0 {
			cmd.Process.Kill()
			return nil, fmt.Errorf("AssignProcessToJobObject: %v", e)
		}
	}
	return cmd, nil
}

func timerPrecision(on bool) {
	if on {
		procTimeBeginPeriod.Call(1)
	} else {
		procTimeEndPeriod.Call(1)
	}
}
