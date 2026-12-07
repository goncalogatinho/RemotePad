package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// apiCall sends "<path> <payload>\0" and decodes the single JSON reply.
func apiCall(addr, path, payload string, out any) error {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	req := path
	if payload != "" {
		req += " " + payload
	}
	if _, err := c.Write([]byte(req + "\x00")); err != nil {
		return err
	}
	data, err := io.ReadAll(c)
	if err != nil && len(data) == 0 {
		return err
	}
	line := strings.TrimRight(strings.SplitN(string(data), "\n", 2)[0], "\x00\r ")
	var e struct {
		Error  any `json:"error"`
		Title  any `json:"title"`
		Detail any `json:"detail"`
	}
	if json.Unmarshal([]byte(line), &e) == nil && (e.Error != nil || e.Title != nil) {
		return fmt.Errorf("viiper %s: %s", path, line)
	}
	if err := json.Unmarshal([]byte(line), out); err != nil {
		return fmt.Errorf("viiper %s: bad reply %q", path, line)
	}
	return nil
}

type pingReply struct {
	Server  string `json:"server"`
	Version string `json:"version"`
}

func ping(addr string) (pingReply, error) {
	var r pingReply
	err := apiCall(addr, "ping", "", &r)
	if err == nil && r.Server != "VIIPER" {
		err = fmt.Errorf("unexpected server %q", r.Server)
	}
	return r, err
}

func createBus(addr string) (uint32, error) {
	var r struct {
		BusID uint32 `json:"busId"`
	}
	return r.BusID, apiCall(addr, "bus/create", "", &r)
}

func addDS4(addr string, bus uint32) (string, error) {
	var r struct {
		DevID string `json:"devId"`
	}
	err := apiCall(addr, fmt.Sprintf("bus/%d/add", bus), `{"type":"dualshock4"}`, &r)
	if err == nil && r.DevID == "" {
		err = fmt.Errorf("empty devId")
	}
	return r.DevID, err
}

// Feedback is the 8-byte output report forwarded by VIIPER.
type Feedback struct {
	Rumble            bool
	Small, Large      uint8
	R, G, B           uint8
	FlashOn, FlashOff uint8
}

func parseFeedback(b []byte) Feedback {
	return Feedback{b[0]&1 != 0, b[1], b[2], b[3], b[4], b[5], b[6], b[7]}
}

// openStream connects the device stream; feedback packets go to fb.
func openStream(addr string, bus uint32, dev string, fb chan<- Feedback) (net.Conn, error) {
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	if t, ok := c.(*net.TCPConn); ok {
		t.SetNoDelay(true)
	}
	if _, err := fmt.Fprintf(c, "bus/%d/%s\x00", bus, dev); err != nil {
		c.Close()
		return nil, err
	}
	go func() {
		buf := make([]byte, 8)
		for {
			if _, err := io.ReadFull(c, buf); err != nil {
				return
			}
			select {
			case fb <- parseFeedback(buf):
			default:
			}
		}
	}()
	return c, nil
}
