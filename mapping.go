package main

import "encoding/binary"

// XInput button bits (wButtons). Guide is only reported by XInputGetStateEx.
const (
	xDpadUp    = 0x0001
	xDpadDown  = 0x0002
	xDpadLeft  = 0x0004
	xDpadRight = 0x0008
	xMenu      = 0x0010 // START
	xView      = 0x0020 // BACK
	xLThumb    = 0x0040
	xRThumb    = 0x0080
	xLB        = 0x0100
	xRB        = 0x0200
	xGuide     = 0x0400
	xA         = 0x1000
	xB         = 0x2000
	xX         = 0x4000
	xY         = 0x8000
)

// VIIPER DualShock 4 button bits.
const (
	dsPS       = 0x0001
	dsTouchpad = 0x0002
	dsSquare   = 0x0010
	dsCross    = 0x0020
	dsCircle   = 0x0040
	dsTriangle = 0x0080
	dsL1       = 0x0100
	dsR1       = 0x0200
	dsL2       = 0x0400
	dsR2       = 0x0800
	dsShare    = 0x1000
	dsOptions  = 0x2000
	dsL3       = 0x4000
	dsR3       = 0x8000
)

// VIIPER DualShock 4 d-pad bits.
const (
	dpUp    = 1
	dpDown  = 2
	dpLeft  = 4
	dpRight = 8
)

const (
	ds4PacketSize = 31
	accelRestZ    = -8192
)

// PadState is the raw XInput gamepad state.
type PadState struct {
	Buttons      uint16
	LeftTrigger  uint8
	RightTrigger uint8
	LX, LY       int16
	RX, RY       int16
}

// DS4State is the state sent to VIIPER.
type DS4State struct {
	LX, LY, RX, RY int8
	Buttons        uint16
	Dpad           uint8
	L2, R2         uint8
	AccelZ         int16
}

// NeutralDS4 is a controller at rest.
func NeutralDS4() DS4State { return DS4State{AccelZ: accelRestZ} }

func axis(v int16) int8 { return int8(v >> 8) }

// axisInv inverts an XInput Y axis (up = positive) into DS4 (up = negative).
func axisInv(v int16) int8 {
	n := -(int(v) >> 8)
	if n > 127 {
		n = 127
	}
	return int8(n)
}

// MapPad converts an Xbox pad state into a DS4 state.
func MapPad(p PadState) DS4State {
	s := NeutralDS4()
	b := p.Buttons
	simple := []struct{ x, d uint16 }{
		{xA, dsCross}, {xB, dsCircle}, {xX, dsSquare}, {xY, dsTriangle},
		{xLB, dsL1}, {xRB, dsR1}, {xLThumb, dsL3}, {xRThumb, dsR3},
		{xGuide, dsPS},
	}
	for _, m := range simple {
		if b&m.x != 0 {
			s.Buttons |= m.d
		}
	}
	view, menu := b&xView != 0, b&xMenu != 0
	switch {
	case view && menu:
		s.Buttons |= dsShare
	case view:
		s.Buttons |= dsTouchpad
	case menu:
		s.Buttons |= dsOptions
	}
	s.L2, s.R2 = p.LeftTrigger, p.RightTrigger
	if s.L2 > 0 {
		s.Buttons |= dsL2
	}
	if s.R2 > 0 {
		s.Buttons |= dsR2
	}
	if b&xDpadUp != 0 {
		s.Dpad |= dpUp
	}
	if b&xDpadDown != 0 {
		s.Dpad |= dpDown
	}
	if b&xDpadLeft != 0 {
		s.Dpad |= dpLeft
	}
	if b&xDpadRight != 0 {
		s.Dpad |= dpRight
	}
	s.LX, s.LY = axis(p.LX), axisInv(p.LY)
	s.RX, s.RY = axis(p.RX), axisInv(p.RY)
	return s
}

// Encode writes the 31-byte VIIPER DS4 input packet (little-endian).
func (s DS4State) Encode() []byte {
	b := make([]byte, ds4PacketSize)
	b[0], b[1], b[2], b[3] = byte(s.LX), byte(s.LY), byte(s.RX), byte(s.RY)
	binary.LittleEndian.PutUint16(b[4:], s.Buttons)
	b[6] = s.Dpad
	b[7], b[8] = s.L2, s.R2
	// b[9:19] touch1/touch2 (inactive), b[19:25] gyro = 0, b[25:31] accel
	binary.LittleEndian.PutUint16(b[29:], uint16(s.AccelZ))
	return b
}
