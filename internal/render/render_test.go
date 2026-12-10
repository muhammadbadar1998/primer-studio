package render

import (
	"image"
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

func TestWorldBadgeLimitAndAmbientFilter(t *testing.T) {
	if got := WorldBadgeLimit(0.5); got != 6 {
		t.Fatalf("WorldBadgeLimit(0.5) = %d, want 6", got)
	}
	if got := WorldBadgeLimit(1.0); got != 6 {
		t.Fatalf("WorldBadgeLimit(1.0) = %d, want 6", got)
	}
	if got := WorldBadgeLimit(2.0); got != 3 {
		t.Fatalf("WorldBadgeLimit(2.0) = %d, want 3", got)
	}
	if got := WorldBadgeLimit(5.0); got != 0 {
		t.Fatalf("WorldBadgeLimit(5.0) = %d, want 0", got)
	}
	if got := WorldBadgeLimit(20.0); got != 0 {
		t.Fatalf("WorldBadgeLimit(20.0) = %d, want 0", got)
	}

	for _, kind := range []engine.EventKind{engine.EventFood, engine.EventDied, engine.EventWarned} {
		if IsAmbientEvent(engine.Event{Kind: kind}) {
			t.Fatalf("IsAmbientEvent(%v) = true, want false", kind)
		}
	}
	for _, kind := range []engine.EventKind{engine.EventContest, engine.EventTrade, engine.EventCall, engine.EventInfected, engine.EventReproduced, engine.EventMutated} {
		if !IsAmbientEvent(engine.Event{Kind: kind}) {
			t.Fatalf("IsAmbientEvent(%v) = false, want true", kind)
		}
	}
}

func TestEventLabelOutcomesAndBadgeOverlap(t *testing.T) {
	cases := []struct {
		ev   engine.Event
		want string
	}{
		{engine.Event{Outcome: engine.OutcomeFight}, "H×H Fight"},
		{engine.Event{Outcome: engine.OutcomeSteal}, "Hawk Steals"},
		{engine.Event{Outcome: engine.OutcomeShare, Value: 1}, "Share +1"},
		{engine.Event{Outcome: engine.OutcomeCoopMutual}, "C/C Coop"},
		{engine.Event{Outcome: engine.OutcomeCoopBetrayed}, "C/D Betray"},
		{engine.Event{Outcome: engine.OutcomeDefectMutual}, "D/D Defect"},
		{engine.Event{Outcome: engine.OutcomeTradeDeal, Value: 25}, "$25"},
		{engine.Event{Outcome: engine.OutcomeNoDeal}, "No deal"},
		{engine.Event{Outcome: engine.OutcomeAlarmCall}, "Alarm!"},
	}
	for _, tc := range cases {
		if got := EventLabel(tc.ev); got != tc.want {
			t.Fatalf("EventLabel(%+v) = %q, want %q", tc.ev, got, tc.want)
		}
	}

	a := image.Rect(100, 100, 160, 117)
	near := image.Rect(162, 100, 210, 117) // within 4px margin
	far := image.Rect(166, 100, 210, 117)
	if !badgesOverlap(a, near) {
		t.Fatal("expected badgesOverlap true within 4px margin")
	}
	if badgesOverlap(a, far) {
		t.Fatal("expected badgesOverlap false outside 4px margin")
	}
}
