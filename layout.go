package main

import "math"

// The gamepad is drawn as a grid of small square tiles. The outline is a
// smooth path in a 432x246 canvas; each tile takes the region under its
// centre.

const (
	tileSize = 6
	gridW    = 72
	gridH    = 41
	canvasW  = gridW * tileSize
	canvasH  = gridH * tileSize
)

// Region ids. regNone is empty space, regBody is the shell.
const (
	regNone = iota - 1
	regBody
	regL1
	regR1
	regUp
	regDown
	regLeft
	regRight
	regTriangle
	regCross
	regSquare
	regCircle
	regLS
	regRS
	regTouchpad
	regShare
	regOptions
	regPS
	regCount
)

type pt struct{ x, y float64 }

func cubic(p0, p1, p2, p3 pt, n int) []pt {
	out := make([]pt, 0, n)
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		out = append(out, pt{a*p0.x + b*p1.x + c*p2.x + d*p3.x, a*p0.y + b*p1.y + c*p2.y + d*p3.y})
	}
	return out
}

// bodyOutline returns the shell as a closed polygon.
func bodyOutline() []pt {
	type seg struct{ c1, c2, end pt }
	start := pt{216, 50}
	segs := []seg{
		{pt{260, 50}, pt{290, 42}, pt{328, 42}},
		{pt{378, 42}, pt{404, 62}, pt{414, 102}},
		{pt{426, 152}, pt{436, 202}, pt{420, 224}},
		{pt{404, 244}, pt{374, 238}, pt{360, 216}},
		{pt{346, 194}, pt{332, 178}, pt{300, 176}},
		{pt{244, 176}, pt{188, 176}, pt{132, 176}}, // straight line
		{pt{100, 178}, pt{86, 194}, pt{72, 216}},
		{pt{58, 238}, pt{28, 244}, pt{12, 224}},
		{pt{-4, 202}, pt{6, 152}, pt{18, 102}},
		{pt{28, 62}, pt{54, 42}, pt{104, 42}},
		{pt{142, 42}, pt{172, 50}, pt{216, 50}},
	}
	poly := []pt{start}
	cur := start
	for _, s := range segs {
		poly = append(poly, cubic(cur, s.c1, s.c2, s.end, 24)...)
		cur = s.end
	}
	return poly
}

func inPoly(p pt, poly []pt) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
			in = !in
		}
	}
	return in
}

func inRoundRect(p pt, x, y, w, h, r float64) bool {
	if p.x < x || p.y < y || p.x > x+w || p.y > y+h {
		return false
	}
	cx := math.Max(x+r, math.Min(p.x, x+w-r))
	cy := math.Max(y+r, math.Min(p.y, y+h-r))
	return (p.x-cx)*(p.x-cx)+(p.y-cy)*(p.y-cy) <= r*r
}

func inCircle(p pt, cx, cy, r float64) bool {
	return (p.x-cx)*(p.x-cx)+(p.y-cy)*(p.y-cy) <= r*r
}

// regionAt returns the region under a canvas point. Buttons sit on top of
// the shell, which sits on top of the shoulder buttons.
func regionAt(p pt, body []pt) int {
	switch {
	case inCircle(p, 216, 128, 9):
		return regPS
	case inRoundRect(p, 270, 64, 10, 18, 4):
		return regOptions
	case inRoundRect(p, 152, 64, 10, 18, 4):
		return regShare
	case inRoundRect(p, 178, 58, 76, 46, 6):
		return regTouchpad
	case inCircle(p, 268, 152, 21):
		return regRS
	case inCircle(p, 164, 152, 21):
		return regLS
	case inCircle(p, 348, 108, 11):
		return regCircle
	case inCircle(p, 300, 108, 11):
		return regSquare
	case inCircle(p, 324, 132, 11):
		return regCross
	case inCircle(p, 324, 84, 11):
		return regTriangle
	case inRoundRect(p, 122, 99, 22, 20, 3):
		return regRight
	case inRoundRect(p, 78, 99, 22, 20, 3):
		return regLeft
	case inRoundRect(p, 101, 116, 20, 22, 3):
		return regDown
	case inRoundRect(p, 101, 78, 20, 22, 3):
		return regUp
	case inPoly(p, body):
		return regBody
	case inRoundRect(p, 276, 24, 80, 16, 7):
		return regR1
	case inRoundRect(p, 76, 24, 80, 16, 7):
		return regL1
	}
	return regNone
}

// Tile is one cell of the gamepad picture.
type Tile struct {
	Region int
	Edge   bool    // shell tile touching a button: drawn darker
	Noise  float64 // fixed per-tile grain, 0..1
}

// BuildGrid rasterises the gamepad into gridW x gridH tiles.
func BuildGrid() []Tile {
	body := bodyOutline()
	g := make([]Tile, gridW*gridH)
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			c := pt{float64(x*tileSize) + tileSize/2, float64(y*tileSize) + tileSize/2}
			g[y*gridW+x] = Tile{Region: regionAt(c, body), Noise: hashNoise(x, y)}
		}
	}
	at := func(x, y int) int {
		if x < 0 || y < 0 || x >= gridW || y >= gridH {
			return regNone
		}
		return g[y*gridW+x].Region
	}
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			t := &g[y*gridW+x]
			if t.Region != regBody {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if at(x+d[0], y+d[1]) > regBody {
					t.Edge = true
				}
			}
		}
	}
	return g
}

func hashNoise(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xFFFF) / 65535
}

// RegionLevel says how "lit" a region is for a DS4 state, 0..1.
func RegionLevel(r int, s DS4State) float64 {
	bit := func(b uint16) float64 {
		if s.Buttons&b != 0 {
			return 1
		}
		return 0
	}
	dp := func(b uint8) float64 {
		if s.Dpad&b != 0 {
			return 1
		}
		return 0
	}
	stick := func(click uint16, x, y int8) float64 {
		if s.Buttons&click != 0 {
			return 1
		}
		m := math.Hypot(float64(x), float64(y)) / 128
		if m < 0.15 {
			return 0
		}
		return math.Min(m, 1) * 0.7
	}
	switch r {
	case regL1:
		return math.Max(bit(dsL1), float64(s.L2)/255*0.7)
	case regR1:
		return math.Max(bit(dsR1), float64(s.R2)/255*0.7)
	case regUp:
		return dp(dpUp)
	case regDown:
		return dp(dpDown)
	case regLeft:
		return dp(dpLeft)
	case regRight:
		return dp(dpRight)
	case regTriangle:
		return bit(dsTriangle)
	case regCross:
		return bit(dsCross)
	case regSquare:
		return bit(dsSquare)
	case regCircle:
		return bit(dsCircle)
	case regLS:
		return stick(dsL3, s.LX, s.LY)
	case regRS:
		return stick(dsR3, s.RX, s.RY)
	case regTouchpad:
		return bit(dsTouchpad)
	case regShare:
		return bit(dsShare)
	case regOptions:
		return bit(dsOptions)
	case regPS:
		return bit(dsPS)
	}
	return 0
}

// TileAlpha is the pink intensity (0..1) of a tile for one frame.
func TileAlpha(t Tile, live bool, s DS4State, frame int) float64 {
	switch {
	case t.Region == regNone:
		return 0
	case !live && t.Region > regBody:
		return 0.14
	case !live:
		return 0.04 + t.Noise*0.07
	case t.Region == regBody && t.Edge:
		return 0.02
	case t.Region == regBody && t.Noise < 0.15:
		return 0.04
	case t.Region == regBody:
		return 0.10 + t.Noise*0.14
	}
	base := 0.36 + t.Noise*0.14
	lvl := RegionLevel(t.Region, s)
	if lvl == 0 {
		return base
	}
	peak := 0.78 + 0.22*math.Sin(float64(frame)/3+t.Noise*6)
	return base + (peak-base)*lvl
}
