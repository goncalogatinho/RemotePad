//go:build windows

package main

import (
	"flag"
	"runtime"
	"time"
)

const version = "0.2.0"

func init() { runtime.LockOSThread() } // Win32 UI must stay on the main thread

func main() {
	apiAddr := flag.String("api", "127.0.0.1:3262", "VIIPER API address")
	usbAddr := flag.String("usb", "127.0.0.1:3261", "VIIPER USB/IP address")
	minimized := flag.Bool("minimized", false, "start hidden in the tray")
	flag.Parse()

	if !singleInstance() {
		msgBox("RemotePad is already running. Look for it in the tray.")
		return
	}
	if err := initXInput(); err != nil {
		msgBox("XInput is not available: " + err.Error())
		return
	}
	timerPrecision(true)
	defer timerPrecision(false)

	sh := &Shared{}
	sh.update(func(s *Snapshot) { s.Slot = -1 })
	sh.Log("info", "remotepad %s", version)

	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		runBridge(sh, *apiAddr, *usbAddr, stop)
		close(done)
	}()

	if err := runUI(sh, *minimized); err != nil {
		msgBox(err.Error())
	}
	close(stop)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}
