package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestWriteAssets renders the README images from the same tile layout the
// app draws. It only runs when asked:
//
//	REMOTEPAD_ASSETS=1 go test -run TestWriteAssets
func TestWriteAssets(t *testing.T) {
	if os.Getenv("REMOTEPAD_ASSETS") == "" {
		t.Skip("set REMOTEPAD_ASSETS=1 to regenerate assets/")
	}
	os.MkdirAll("assets", 0o755)
	lit := DS4State{Buttons: dsCross | dsR1, R2: 180, AccelZ: accelRestZ, RX: 90, RY: -40}
	writePNG(t, "assets/banner.png", renderTiles(1440, 560, 2, lit, true))
	writePNG(t, "assets/logo.png", renderTiles(512, 512, 1, NeutralDS4(), true))
}

func renderTiles(w, h, scale int, s DS4State, live bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	mix := func(a float64) color.RGBA {
		c := func(i int) uint8 { return uint8(colBgPNG[i] + (colPinkPNG[i]-colBgPNG[i])*a) }
		return color.RGBA{c(0), c(1), c(2), 255}
	}
	ts := tileSize * scale
	box := func(x0, y0 int, a float64) {
		col := mix(a)
		for y := y0 + scale; y < y0+ts; y++ {
			for x := x0 + scale; x < x0+ts; x++ {
				if x >= 0 && y >= 0 && x < w && y < h {
					img.SetRGBA(x, y, col)
				}
			}
		}
	}
	bg := mix(0)
	for i := range img.Pix {
		img.Pix[i] = []uint8{bg.R, bg.G, bg.B, 255}[i%4]
	}
	ox := (w - gridW*ts) / 2
	oy := (h - gridH*ts) / 2
	// Faint grid across the whole image, aligned with the pad.
	for y := oy%ts - ts; y < h; y += ts {
		for x := ox%ts - ts; x < w; x += ts {
			box(x, y, 0.035)
		}
	}
	for i, t := range BuildGrid() {
		if t.Region == regNone {
			continue
		}
		box(ox+(i%gridW)*ts, oy+(i/gridW)*ts, TileAlpha(t, live, s, 4))
	}
	return img
}

var (
	colBgPNG   = [3]float64{10, 10, 11}
	colPinkPNG = [3]float64{201, 143, 163}
)

func writePNG(t *testing.T, path string, img image.Image) {
	f, err := os.Create(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
