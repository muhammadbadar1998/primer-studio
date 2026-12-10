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

func TestBlobRadiusScaleAndFloor(t *testing.T) {
	if got := BlobRadius(1.0, 1.0); math.Abs(got-15.0) > 1e-9 {
		t.Fatalf("BlobRadius(1, 1) = %v, want 15.0", got)
	}
	if got := BlobRadius(1.0, 0.5); math.Abs(got-7.5) > 1e-9 {
		t.Fatalf("BlobRadius(1, 0.5) = %v, want 7.5", got)
	}
	if got := BlobRadius(0.5, 0.1); got != 7.2 {
		t.Fatalf("BlobRadius(0.5, 0.1) = %v, want 7.2 floor", got)
	}
	if got := BlobRadius(-1.0, 1.0); math.Abs(got-7.5) > 1e-9 {
		t.Fatalf("BlobRadius(-1, 1) = %v, want 7.5 (clamped size)", got)
	}
}

func TestWalkBobStationaryAndMoving(t *testing.T) {
	if lift, frac := walkBob(10, 1, 0, 0, 10); lift != 0 || frac != 0 {
		t.Fatalf("stationary walkBob = (%v, %v), want (0, 0)", lift, frac)
	}
	if lift, frac := walkBob(10, 1, 0.05, 0.05, 10); lift != 0 || frac != 0 {
		t.Fatalf("sub-threshold walkBob = (%v, %v), want (0, 0)", lift, frac)
	}
	maxLift := 0.0
	for tick := 0; tick < 20; tick++ {
		lift, frac := walkBob(tick, 7, 1.5, 0, 10)
		if lift < 0 || lift > 1.6+1e-9 || frac < 0 || frac > 1+1e-9 {
			t.Fatalf("tick %d out of bounds: lift=%v frac=%v", tick, lift, frac)
		}
		if lift > maxLift {
			maxLift = lift
		}
	}
	if maxLift <= 0.1 {
		t.Fatalf("moving blob did not bounce: maxLift=%v", maxLift)
	}
}

func TestSoftSeparationUnstacksClumps(t *testing.T) {
	makeOrder := func() []drawAgent {
		order := make([]drawAgent, 0, 6)
		for id := 1; id <= 5; id++ {
			order = append(order, drawAgent{
				a:      &engine.Agent{ID: id, Alive: true},
				sx:     200,
				sy:     200,
				radius: 10,
			})
		}
		order = append(order, drawAgent{
			a:      &engine.Agent{ID: 6, Alive: true},
			sx:     500,
			sy:     300,
			radius: 10,
		})
		return order
	}

	var a1, a2 Arena
	o1 := makeOrder()
	o2 := makeOrder()
	a1.separateDrawAgents(o1, 0.5)
	a2.separateDrawAgents(o2, 0.5)

	if o1[5].sx != 500 || o1[5].sy != 300 {
		t.Fatalf("far agent moved to (%v, %v), want (500, 300)", o1[5].sx, o1[5].sy)
	}
	for i := 0; i < 5; i++ {
		if o1[i].sx != o2[i].sx || o1[i].sy != o2[i].sy {
			t.Fatalf("non-deterministic separation at %d: (%v,%v) vs (%v,%v)", i, o1[i].sx, o1[i].sy, o2[i].sx, o2[i].sy)
		}
		for j := i + 1; j < 5; j++ {
			d := math.Hypot(float64(o1[i].sx-o1[j].sx), float64(o1[i].sy-o1[j].sy))
			if d < 1.0 {
				t.Fatalf("clump agents %d and %d stayed stacked (dist=%v)", i, j, d)
			}
		}
	}

	// Dense heap must respect maxDisp clamp.
	heap := make([]drawAgent, 25)
	for i := range heap {
		heap[i] = drawAgent{a: &engine.Agent{ID: i + 1, Alive: true}, sx: 300, sy: 300, radius: 10}
	}
	a1.separateDrawAgents(heap, 0.5)
	maxDisp := 26.0 // max(10*2.6, 20*0.5)
	for i := range heap {
		d := math.Hypot(float64(heap[i].sx-300), float64(heap[i].sy-300))
		if d > maxDisp+1e-3 {
			t.Fatalf("dense heap agent %d exceeded maxDisp: %v > %v", i, d, maxDisp)
		}
	}
}

func TestPickAgentUsesSeparatedFrontmostOrder(t *testing.T) {
	arena := Arena{
		order: []drawAgent{
			{a: &engine.Agent{ID: 1, Alive: true}, sx: 100, sy: 100, bobY: 0, radius: 10, visual: engine.AgentVisual{Alpha: 1}},
			{a: &engine.Agent{ID: 2, Alive: true}, sx: 104, sy: 102, bobY: 4, radius: 10, visual: engine.AgentVisual{Alpha: 1}},
			{a: &engine.Agent{ID: 3, Alive: true}, sx: 104, sy: 102, bobY: 0, radius: 10, visual: engine.AgentVisual{Alpha: 0}},
		},
	}
	if got := arena.PickAgent(104, 98, 2); got != 2 {
		t.Fatalf("PickAgent(104, 98) = %d, want 2 (frontmost visible)", got)
	}
	if got := arena.PickAgent(300, 300, 5); got != 0 {
		t.Fatalf("PickAgent(300, 300) = %d, want 0", got)
	}
}

func TestEventCueKindCoverage(t *testing.T) {
	cases := []struct {
		ev   engine.Event
		want CueKind
	}{
		{engine.Event{Outcome: engine.OutcomeFight}, CueClash},
		{engine.Event{Outcome: engine.OutcomeSteal}, CueSteal},
		{engine.Event{Outcome: engine.OutcomeShare}, CueShare},
		{engine.Event{Outcome: engine.OutcomeDominated}, CueWin},
		{engine.Event{Outcome: engine.OutcomeTradeDeal}, CueTrade},
		{engine.Event{Outcome: engine.OutcomeNoDeal}, CueNoDeal},
		{engine.Event{Outcome: engine.OutcomeAlarmCall}, CueAlarm},
		{engine.Event{Outcome: engine.OutcomeInfect}, CueInfect},
		{engine.Event{Kind: engine.EventRecovered}, CueRecover},
		{engine.Event{Kind: engine.EventReproduced}, CueSplit},
		{engine.Event{Kind: engine.EventMutated}, CueMutate},
		{engine.Event{Kind: engine.EventFled}, CueFlee},
		{engine.Event{Kind: engine.EventDied}, CueNone},
	}
	for _, tc := range cases {
		if got := EventCueKind(tc.ev); got != tc.want {
			t.Fatalf("EventCueKind(%+v) = %v, want %v", tc.ev, got, tc.want)
		}
	}
}

func TestTabletopThemeContrast(t *testing.T) {
	luma := func(c [3]uint8) float64 {
		return 0.2126*float64(c[0]) + 0.7152*float64(c[1]) + 0.0722*float64(c[2])
	}
	dark := DarkTheme()
	panelL := luma([3]uint8{dark.Panel.R, dark.Panel.G, dark.Panel.B})
	boardL := luma([3]uint8{dark.BoardTop.R, dark.BoardTop.G, dark.BoardTop.B})
	charcoal := dark.Role(engine.RoleCharcoal)
	charL := luma([3]uint8{charcoal.R, charcoal.G, charcoal.B})
	if boardL-panelL < 35 {
		t.Fatalf("dark tabletop not distinct from panel: boardL=%.1f panelL=%.1f", boardL, panelL)
	}
	if math.Abs(boardL-charL) < 15 {
		t.Fatalf("dark tabletop lacks contrast vs charcoal predator: boardL=%.1f charL=%.1f", boardL, charL)
	}
	light := LightTheme()
	if light.BoardTop == light.Panel {
		t.Fatal("light tabletop should be warmer/distinct from pure white panel")
	}
}

func TestNewbornPopScaleCurve(t *testing.T) {
	if got := NewbornPopScale(-0.2); got != 0.25 {
		t.Fatalf("NewbornPopScale(-0.2) = %v, want 0.25", got)
	}
	if got := NewbornPopScale(0); got != 0.25 {
		t.Fatalf("NewbornPopScale(0) = %v, want 0.25", got)
	}
	if got := NewbornPopScale(1); got != 1.0 {
		t.Fatalf("NewbornPopScale(1) = %v, want 1.0", got)
	}
	if got := NewbornPopScale(1.5); got != 1.0 {
		t.Fatalf("NewbornPopScale(1.5) = %v, want 1.0", got)
	}
	peak := 0.0
	for i := 1; i < 100; i++ {
		if s := NewbornPopScale(float64(i) / 100.0); s > peak {
			peak = s
		}
	}
	if peak <= 1.0 {
		t.Fatalf("expected elastic overshoot > 1.0, got peak=%v", peak)
	}
}

func TestSoftSeparationOrderIndependentAndCalmBob(t *testing.T) {
	if lift, frac := walkBob(10, 1, 0.25, 0, 10); lift != 0 || frac != 0 {
		t.Fatalf("slow settling walkBob(0.25) = (%v, %v), want (0, 0)", lift, frac)
	}

	makeClump := func(reverse bool) []drawAgent {
		out := make([]drawAgent, 5)
		for i := 0; i < 5; i++ {
			id := i + 1
			if reverse {
				id = 5 - i
			}
			out[i] = drawAgent{
				a:      &engine.Agent{ID: id, Alive: true},
				sx:     200,
				sy:     200,
				radius: 10,
			}
		}
		return out
	}

	var a1, a2 Arena
	fwd := makeClump(false)
	rev := makeClump(true)
	a1.separateDrawAgents(fwd, 0.5)
	a2.separateDrawAgents(rev, 0.5)

	byID := func(list []drawAgent) map[int][2]float32 {
		m := make(map[int][2]float32, len(list))
		for _, d := range list {
			m[d.a.ID] = [2]float32{d.sx, d.sy}
		}
		return m
	}
	m1, m2 := byID(fwd), byID(rev)
	for id, p1 := range m1 {
		p2 := m2[id]
		if math.Hypot(float64(p1[0]-p2[0]), float64(p1[1]-p2[1])) > 1e-4 {
			t.Fatalf("Jacobi separation depended on slice order for ID %d: %v vs %v", id, p1, p2)
		}
	}
}
