package render

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/assets"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestLessAgentIsometricDepth(t *testing.T) {
	a := drawAgent{a: &engine.Agent{ID: 1, X: 100, Y: 10}} // depth 110
	b := drawAgent{a: &engine.Agent{ID: 2, X: 10, Y: 50}}  // depth 60
	if !lessAgent(b, a) || lessAgent(a, b) {
		t.Fatalf("expected (10,50) depth 60 to sort before (100,10) depth 110")
	}

	c := drawAgent{a: &engine.Agent{ID: 5, X: 40, Y: 60}}  // depth 100
	d := drawAgent{a: &engine.Agent{ID: 12, X: 70, Y: 30}} // depth 100
	if !lessAgent(c, d) || lessAgent(d, c) {
		t.Fatalf("equal depth 100 should tie-break by smaller ID")
	}
}

func TestWorldCircleRadiiMatchesProjection(t *testing.T) {
	cam := Camera{OriginX: 300, OriginY: 180, Zoom: 1.35}
	const cx, cy, r = 400.0, 250.0, 75.0
	sx0, sy0 := cam.WorldToScreen(cx, cy)
	rx, ry := cam.WorldCircleRadii(r)
	if rx <= 0 || ry <= 0 {
		t.Fatalf("invalid radii: (%v, %v)", rx, ry)
	}
	for k := 0; k < 8; k++ {
		ang := float64(k) * math.Pi / 4
		px, py := cam.WorldToScreen(cx+r*math.Cos(ang), cy+r*math.Sin(ang))
		dx := px - sx0
		dy := py - sy0
		e := (dx*dx)/(rx*rx) + (dy*dy)/(ry*ry)
		if math.Abs(e-1) > 1e-9 {
			t.Fatalf("angle %v projected outside ellipse: (dx/rx)^2+(dy/ry)^2 = %v", ang, e)
		}
	}
}

func TestBoardSlabMetricsClampAndScale(t *testing.T) {
	tLo, sLo := boardSlabMetrics(0.05)
	if tLo != 4 || sLo != 4 {
		t.Fatalf("low zoom clamp = (%v, %v), want (4, 4)", tLo, sLo)
	}
	tMid, sMid := boardSlabMetrics(1.0)
	if tMid != 16 || sMid != 14 {
		t.Fatalf("1x zoom = (%v, %v), want (16, 14)", tMid, sMid)
	}
	tHi, sHi := boardSlabMetrics(4.0)
	if tHi != 28 || sHi != 24 {
		t.Fatalf("high zoom clamp = (%v, %v), want (28, 24)", tHi, sHi)
	}
}

func TestTextFaceCaching(t *testing.T) {
	fonts, err := assets.Load()
	if err != nil {
		t.Fatalf("assets.Load: %v", err)
	}
	txt := NewText(fonts)
	f1 := txt.face(12, false, false)
	f2 := txt.face(12, false, false)
	if f1 != f2 {
		t.Fatal("expected identical face pointer for identical (12, false, false) key")
	}
	fBold := txt.face(12, true, false)
	fMono := txt.face(12, false, true)
	fBig := txt.face(14, false, false)
	if fBold == f1 || fMono == f1 || fBig == f1 {
		t.Fatal("distinct face keys returned the same cached face pointer")
	}
}
