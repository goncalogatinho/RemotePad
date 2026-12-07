package main

import (
	"encoding/binary"
	"testing"
)

func TestFaceAndShoulderButtons(t *testing.T) {
	cases := []struct {
		name string
		x    uint16
		want uint16
	}{
		{"A", xA, dsCross}, {"B", xB, dsCircle}, {"X", xX, dsSquare}, {"Y", xY, dsTriangle},
		{"LB", xLB, dsL1}, {"RB", xRB, dsR1}, {"LS", xLThumb, dsL3}, {"RS", xRThumb, dsR3},
		{"Guide", xGuide, dsPS}, {"View", xView, dsTouchpad}, {"Menu", xMenu, dsOptions},
		{"View+Menu", xView | xMenu, dsShare},
	}
	for _, c := range cases {
		if got := MapPad(PadState{Buttons: c.x}).Buttons; got != c.want {
			t.Errorf("%s: got %#04x want %#04x", c.name, got, c.want)
		}
	}
}

func TestTriggers(t *testing.T) {
	s := MapPad(PadState{LeftTrigger: 0, RightTrigger: 200})
	if s.L2 != 0 || s.Buttons&dsL2 != 0 {
		t.Errorf("L2 released wrong: %+v", s)
	}
	if s.R2 != 200 || s.Buttons&dsR2 == 0 {
		t.Errorf("R2 pressed wrong: %+v", s)
	}
	if s := MapPad(PadState{LeftTrigger: 1}); s.Buttons&dsL2 == 0 {
		t.Error("L2 digital bit missing at 1")
	}
}

func TestDpad(t *testing.T) {
	s := MapPad(PadState{Buttons: xDpadUp | xDpadLeft})
	if s.Dpad != dpUp|dpLeft {
		t.Errorf("dpad %d", s.Dpad)
	}
	s = MapPad(PadState{Buttons: xDpadDown | xDpadRight})
	if s.Dpad != dpDown|dpRight {
		t.Errorf("dpad %d", s.Dpad)
	}
}

func TestSticks(t *testing.T) {
	s := MapPad(PadState{LX: 32767, LY: 32767, RX: -32768, RY: -32768})
	if s.LX != 127 || s.LY != -127 || s.RX != -128 || s.RY != 127 {
		t.Errorf("extremes: %+v", s)
	}
	s = MapPad(PadState{})
	if s.LX != 0 || s.LY != 0 || s.RX != 0 || s.RY != 0 {
		t.Errorf("center: %+v", s)
	}
	if s := MapPad(PadState{LY: 10000}); s.LY >= 0 {
		t.Errorf("up should be negative, got %d", s.LY)
	}
}

func TestEncode(t *testing.T) {
	s := DS4State{LX: -1, LY: 2, RX: 3, RY: -4, Buttons: 0x1234, Dpad: 5, L2: 6, R2: 7, AccelZ: accelRestZ}
	b := s.Encode()
	if len(b) != 31 {
		t.Fatalf("len %d", len(b))
	}
	if b[0] != 0xFF || b[1] != 2 || b[2] != 3 || b[3] != 0xFC {
		t.Errorf("axes % x", b[:4])
	}
	if binary.LittleEndian.Uint16(b[4:]) != 0x1234 || b[6] != 5 || b[7] != 6 || b[8] != 7 {
		t.Errorf("buttons % x", b[4:9])
	}
	for i := 9; i < 29; i++ {
		if b[i] != 0 {
			t.Errorf("byte %d = %d, want 0", i, b[i])
		}
	}
	if int16(binary.LittleEndian.Uint16(b[29:])) != -8192 {
		t.Error("accel Z")
	}
}

func TestNeutral(t *testing.T) {
	if MapPad(PadState{}) != NeutralDS4() {
		t.Error("idle pad should map to neutral DS4")
	}
}
