//go:build windows

package main

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	xinputDLL       = syscall.NewLazyDLL("xinput1_4.dll")
	procSetState    = xinputDLL.NewProc("XInputSetState")
	procGetStateEx  uintptr
	errNotConnected = errors.New("controller not connected")
)

const errDeviceNotConnected = 1167

type xinputState struct {
	Packet  uint32
	Buttons uint16
	LT, RT  uint8
	LX, LY  int16
	RX, RY  int16
	_       uint32 // XINPUT_STATE_EX padding
}

type xinputVibration struct{ Left, Right uint16 }

func initXInput() error {
	if err := xinputDLL.Load(); err != nil {
		return err
	}
	// XInputGetStateEx is exported by ordinal 100 only.
	gpa := syscall.NewLazyDLL("kernel32.dll").NewProc("GetProcAddress")
	p, _, e := gpa.Call(xinputDLL.Handle(), 100)
	if p == 0 {
		return fmt.Errorf("XInputGetStateEx (ordinal 100): %v", e)
	}
	procGetStateEx = p
	return nil
}

func readPad(user uint32) (PadState, error) {
	var st xinputState
	r, _, _ := syscall.SyscallN(procGetStateEx, uintptr(user), uintptr(unsafe.Pointer(&st)))
	if r == errDeviceNotConnected {
		return PadState{}, errNotConnected
	}
	if r != 0 {
		return PadState{}, syscall.Errno(r)
	}
	return PadState{st.Buttons, st.LT, st.RT, st.LX, st.LY, st.RX, st.RY}, nil
}

// findPad returns the first connected XInput slot, or -1.
func findPad() int {
	for i := uint32(0); i < 4; i++ {
		if _, err := readPad(i); err == nil {
			return int(i)
		}
	}
	return -1
}

func setRumble(user uint32, large, small uint8) {
	v := xinputVibration{uint16(large) * 257, uint16(small) * 257}
	procSetState.Call(uintptr(user), uintptr(unsafe.Pointer(&v)))
}
