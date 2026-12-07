//go:build windows

package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

// Snapshot is what the UI reads each frame.
type Snapshot struct {
	State   DS4State
	Slot    int    // XInput slot, -1 when no pad
	DS4     string // "" when no virtual DS4
	Hint    string // last pressed mapping
	Logs    []string
	Version int // bumps on every log line
}

// Shared is the state the bridge writes and the UI reads.
type Shared struct {
	mu sync.Mutex
	s  Snapshot
}

func (sh *Shared) Snap() Snapshot {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	c := sh.s
	c.Logs = append([]string(nil), sh.s.Logs...)
	return c
}

func (sh *Shared) Log(level, f string, a ...any) {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	line := fmt.Sprintf("%s  %-5s  %s", time.Now().Format("15:04:05.000"), level, fmt.Sprintf(f, a...))
	sh.s.Logs = append(sh.s.Logs, line)
	if n := len(sh.s.Logs); n > 50 {
		sh.s.Logs = sh.s.Logs[n-50:]
	}
	sh.s.Version++
}

func (sh *Shared) update(fn func(s *Snapshot)) {
	sh.mu.Lock()
	fn(&sh.s)
	sh.mu.Unlock()
}

var pressNames = []struct {
	bit  uint16
	name string
}{
	{dsCross, "A → cross"}, {dsCircle, "B → circle"}, {dsSquare, "X → square"},
	{dsTriangle, "Y → triangle"}, {dsL1, "LB → L1"}, {dsR1, "RB → R1"},
	{dsL2, "LT → L2"}, {dsR2, "RT → R2"}, {dsL3, "LS → L3"}, {dsR3, "RS → R3"},
	{dsShare, "view+menu → share"}, {dsOptions, "menu → options"},
	{dsTouchpad, "view → touchpad"}, {dsPS, "xbox → PS"},
}

var dpadNames = []struct {
	bit  uint8
	name string
}{{dpUp, "dpad up"}, {dpDown, "dpad down"}, {dpLeft, "dpad left"}, {dpRight, "dpad right"}}

// pressedNames lists the mappings that went down between two states.
func pressedNames(prev, cur DS4State) []string {
	var out []string
	for _, p := range pressNames {
		if cur.Buttons&p.bit != 0 && prev.Buttons&p.bit == 0 {
			out = append(out, p.name)
		}
	}
	for _, d := range dpadNames {
		if cur.Dpad&d.bit != 0 && prev.Dpad&d.bit == 0 {
			out = append(out, d.name)
		}
	}
	return out
}

// startServer makes sure a VIIPER server answers on apiAddr.
func startServer(sh *Shared, apiAddr, usbAddr string) bool {
	if info, err := ping(apiAddr); err == nil {
		sh.Log("info", "viiper %s already running on %s", info.Version, apiAddr)
		return true
	}
	if _, err := startViiper(apiAddr, usbAddr); err != nil {
		sh.Log("error", "%v", err)
		return false
	}
	var err error
	for i := 0; i < 50; i++ {
		var info pingReply
		if info, err = ping(apiAddr); err == nil {
			sh.Log("info", "viiper %s ready on %s", info.Version, apiAddr)
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	sh.Log("error", "viiper did not answer: %v", err)
	return false
}

// runBridge polls the Xbox pad and streams it to VIIPER until stop closes.
func runBridge(sh *Shared, apiAddr, usbAddr string, stop <-chan struct{}) {
	if !startServer(sh, apiAddr, usbAddr) {
		<-stop
		return
	}
	var (
		conn     net.Conn
		bus      uint32
		haveBus  bool
		slot     = -1
		fb       = make(chan Feedback, 4)
		lastTry  time.Time
		lastFind time.Time
		lastErr  string
		prev     = NeutralDS4()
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
			if slot >= 0 && f.Rumble {
				setRumble(uint32(slot), f.Large, f.Small)
			}
		case <-ticker.C:
		}

		if conn == nil && time.Since(lastTry) > 2*time.Second {
			lastTry = time.Now()
			var err error
			if !haveBus {
				bus, err = createBus(apiAddr)
				haveBus = err == nil
			}
			var dev string
			if err == nil {
				if dev, err = addDS4(apiAddr, bus); err == nil {
					conn, err = openStream(apiAddr, bus, dev, fb)
				}
			}
			if err != nil {
				haveBus = false
				if err.Error() != lastErr {
					sh.Log("error", "virtual ds4: %v", err)
					lastErr = err.Error()
				}
			} else {
				lastErr = ""
				sh.Log("info", "virtual ds4 created · bus %d", bus)
				sh.update(func(s *Snapshot) { s.DS4 = fmt.Sprintf("ds4 bus %d", bus) })
			}
		}

		state := NeutralDS4()
		if slot < 0 && time.Since(lastFind) > 500*time.Millisecond {
			lastFind = time.Now()
			if slot = findPad(); slot >= 0 {
				sh.Log("info", "xbox pad #%d connected", slot+1)
			}
		}
		if slot >= 0 {
			if p, err := readPad(uint32(slot)); err != nil {
				sh.Log("warn", "pad lost · sending neutral state")
				slot = -1
			} else {
				state = MapPad(p)
			}
		}

		if conn != nil {
			conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
			if _, err := conn.Write(state.Encode()); err != nil {
				conn.Close()
				conn = nil
				sh.Log("warn", "ds4 stream lost · reconnecting")
				sh.update(func(s *Snapshot) { s.DS4 = "" })
			}
		}

		names := pressedNames(prev, state)
		for _, n := range names {
			sh.Log("input", "%s", n)
		}
		prev = state
		cur := slot
		sh.update(func(s *Snapshot) {
			s.State, s.Slot = state, cur
			if len(names) > 0 {
				s.Hint = names[len(names)-1]
			}
		})
	}
}
