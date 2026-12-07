package main

import "testing"

func TestGridHasEveryRegion(t *testing.T) {
	g := BuildGrid()
	if len(g) != gridW*gridH {
		t.Fatalf("len %d", len(g))
	}
	count := make([]int, regCount)
	for _, c := range g {
		if c.Region >= 0 {
			count[c.Region]++
		}
	}
	for r := 0; r < regCount; r++ {
		if count[r] == 0 {
			t.Errorf("region %d has no tiles", r)
		}
	}
	if count[regBody] < 600 {
		t.Errorf("body too small: %d tiles", count[regBody])
	}
}

func TestGridSymmetric(t *testing.T) {
	g := BuildGrid()
	diff := 0
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW/2; x++ {
			a := g[y*gridW+x].Region != regNone
			b := g[y*gridW+gridW-1-x].Region != regNone
			if a != b {
				diff++
			}
		}
	}
	if diff > 12 {
		t.Errorf("silhouette not symmetric: %d mismatches", diff)
	}
}

func TestEdgesAroundButtons(t *testing.T) {
	edges := 0
	for _, c := range BuildGrid() {
		if c.Edge {
			edges++
			if c.Region != regBody {
				t.Fatal("edge on non-body tile")
			}
		}
	}
	if edges == 0 {
		t.Error("no edge tiles")
	}
}

func TestRegionLevel(t *testing.T) {
	s := MapPad(PadState{Buttons: xA | xDpadUp})
	if RegionLevel(regCross, s) != 1 || RegionLevel(regUp, s) != 1 {
		t.Error("pressed regions should be 1")
	}
	if RegionLevel(regCircle, s) != 0 || RegionLevel(regLS, s) != 0 {
		t.Error("idle regions should be 0")
	}
	if l := RegionLevel(regL1, MapPad(PadState{LeftTrigger: 255})); l < 0.6 || l > 0.75 {
		t.Errorf("trigger glow %v", l)
	}
	if l := RegionLevel(regLS, MapPad(PadState{LX: 32767})); l <= 0 {
		t.Error("stick deflection should light the stick")
	}
}

func TestTileAlphaRange(t *testing.T) {
	s := MapPad(PadState{Buttons: 0xFFFF, LeftTrigger: 255})
	for _, c := range BuildGrid() {
		for _, live := range []bool{true, false} {
			a := TileAlpha(c, live, s, 7)
			if a < 0 || a > 1 {
				t.Fatalf("alpha %v out of range", a)
			}
		}
	}
}
