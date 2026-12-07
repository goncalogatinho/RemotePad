//go:build windows

package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const version = "0.1.0"

func main() {
	apiAddr := flag.String("api", "127.0.0.1:3262", "VIIPER API address")
	usbAddr := flag.String("usb", "127.0.0.1:3261", "VIIPER USB/IP address")
	flag.Parse()

	fmt.Printf("RemotePad %s - Xbox controller -> virtual DualShock 4 (VIIPER)\n\n", version)
	printMapping()

	if err := initXInput(); err != nil {
		fatal("XInput: %v", err)
	}
	timerPrecision(true)
	defer timerPrecision(false)

	if _, err := ping(*apiAddr); err == nil {
		fmt.Printf("A VIIPER server is already listening on %s, using it.\n", *apiAddr)
	} else {
		fmt.Println("Starting viiper.exe ...")
		cmd, err := startViiper(*apiAddr, *usbAddr)
		if err != nil {
			fatal("%v", err)
		}
		defer cmd.Process.Kill()
	}
	var info pingReply
	var err error
	for i := 0; i < 50; i++ {
		if info, err = ping(*apiAddr); err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		fatal("VIIPER did not answer on %s: %v", *apiAddr, err)
	}
	fmt.Printf("VIIPER %s ready on %s\n\n", info.Version, *apiAddr)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	run(*apiAddr, stop)
	fmt.Println("\nBye.")
}

func run(addr string, stop <-chan os.Signal) {
	var (
		conn     net.Conn
		bus      uint32
		slot     = -1
		fb       = make(chan Feedback, 4)
		status   string
		lastUI   time.Time
		lastTry  time.Time
		lastFind time.Time
		haveBus  bool
		ticker   = time.NewTicker(4 * time.Millisecond)
	)
	defer ticker.Stop()
	defer func() {
		if slot >= 0 {
			setRumble(uint32(slot), 0, 0)
		}
		if conn != nil {
			conn.Close()
		}
	}()

	for {
		select {
		case <-stop:
			return
		case f := <-fb:
			if slot >= 0 {
				if f.Rumble {
					setRumble(uint32(slot), f.Large, f.Small)
				}
			}
		case <-ticker.C:
		}

		// (Re)create the virtual DS4 if needed.
		if conn == nil && time.Since(lastTry) > 2*time.Second {
			lastTry = time.Now()
			var err error
			if !haveBus {
				bus, err = createBus(addr)
				haveBus = err == nil
			}
			if err == nil {
				var dev string
				if dev, err = addDS4(addr, bus); err == nil {
					conn, err = openStream(addr, bus, dev, fb)
					if err == nil {
						status = fmt.Sprintf("virtual DS4 bus %d dev %s", bus, dev)
					}
				}
			}
			if err != nil {
				haveBus = false
				status = "VIIPER error: " + err.Error()
			}
		}

		// Read the Xbox controller; fall back to neutral.
		state := NeutralDS4()
		pad := "waiting for Xbox controller"
		if slot < 0 && time.Since(lastFind) > 500*time.Millisecond {
			lastFind = time.Now()
			slot = findPad()
		}
		if slot >= 0 {
			p, err := readPad(uint32(slot))
			if err != nil {
				slot = -1
			} else {
				state = MapPad(p)
				pad = fmt.Sprintf("Xbox pad #%d", slot+1)
			}
		}

		if conn != nil {
			conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
			if _, err := conn.Write(state.Encode()); err != nil {
				conn.Close()
				conn = nil
				status = "stream lost, reconnecting: " + err.Error()
			}
		}

		if time.Since(lastUI) > 100*time.Millisecond {
			lastUI = time.Now()
			line := fmt.Sprintf("%s | %s | %s", pad, status, describe(state))
			if len(line) > 118 {
				line = line[:118]
			}
			fmt.Printf("\r%-118s", line)
		}
	}
}

func describe(s DS4State) string {
	names := []struct {
		b uint16
		n string
	}{{dsCross, "X"}, {dsCircle, "O"}, {dsSquare, "[]"}, {dsTriangle, "/\\"},
		{dsL1, "L1"}, {dsR1, "R1"}, {dsL2, "L2"}, {dsR2, "R2"}, {dsL3, "L3"}, {dsR3, "R3"},
		{dsShare, "SHARE"}, {dsOptions, "OPT"}, {dsTouchpad, "TPAD"}, {dsPS, "PS"}}
	var on []string
	for _, m := range names {
		if s.Buttons&m.b != 0 {
			on = append(on, m.n)
		}
	}
	return fmt.Sprintf("L(%4d,%4d) R(%4d,%4d) %s", s.LX, s.LY, s.RX, s.RY, strings.Join(on, " "))
}

func printMapping() {
	fmt.Print(`Mapping:
  A / B / X / Y   -> Cross / Circle / Square / Triangle
  LB / RB         -> L1 / R1
  LT / RT         -> L2 / R2 (analog)
  LS / RS click   -> L3 / R3
  View            -> Touchpad click
  Menu            -> Options
  View + Menu     -> Share
  Xbox            -> PS
  D-pad, sticks   -> D-pad, sticks
Press Ctrl+C to quit.

`)
}

func fatal(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+f+"\n", a...)
	fmt.Println("Press Enter to exit.")
	fmt.Scanln()
	os.Exit(1)
}
