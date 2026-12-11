package render

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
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

func TestGazeVectorHeadingAndTargets(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(1))
	a := engine.Agent{ID: 1, Alive: true, X: 200, Y: 200}
	w.AddAgent(a)
	partner := engine.Agent{ID: 2, Alive: true, X: 200, Y: 230}
	w.AddAgent(partner)
	w.AddFood(engine.FoodItem{ID: 10, X: 240, Y: 240, Amount: 1})

	// Stationary with no targets or heading -> (0, 0).
	if gx, gy := gazeVector(w, &w.Agents[0]); gx != 0 || gy != 0 {
		t.Fatalf("stationary gaze = (%v, %v), want (0, 0)", gx, gy)
	}

	// Velocity takes top priority (strength 1.0).
	w.Agents[0].VX, w.Agents[0].VY = 1.5, 0
	gx, gy := gazeVector(w, &w.Agents[0])
	if mag := math.Hypot(gx, gy); math.Abs(mag-1.0) > 1e-6 || gx <= 0 || gy <= 0 {
		t.Fatalf("velocity (+X) gaze = (%v, %v) mag=%v, want (+,+), mag=1.0", gx, gy, mag)
	}

	// Partner gaze when stationary (strength 0.9, +Y -> iso (-, +)).
	w.Agents[0].VX, w.Agents[0].VY = 0, 0
	w.Agents[0].Partner = 2
	gx, gy = gazeVector(w, &w.Agents[0])
	if mag := math.Hypot(gx, gy); math.Abs(mag-0.9) > 1e-6 || gx >= 0 || gy <= 0 {
		t.Fatalf("partner (+Y) gaze = (%v, %v) mag=%v, want (-,+), mag=0.9", gx, gy, mag)
	}

	// Food target gaze when no partner (strength 0.9, +X,+Y -> iso (0, +1)).
	w.Agents[0].Partner = 0
	w.Agents[0].Target = 10
	gx, gy = gazeVector(w, &w.Agents[0])
	if mag := math.Hypot(gx, gy); math.Abs(mag-0.9) > 1e-6 || math.Abs(gx) > 1e-6 || gy <= 0 {
		t.Fatalf("food target (+X,+Y) gaze = (%v, %v) mag=%v, want (0,+), mag=0.9", gx, gy, mag)
	}

	// Heading fallback when stationary without partner or target (strength 0.55).
	w.Agents[0].Target = 0
	w.Agents[0].Heading = math.Pi / 2
	gx, gy = gazeVector(w, &w.Agents[0])
	if mag := math.Hypot(gx, gy); math.Abs(mag-0.55) > 1e-6 || gx >= 0 || gy <= 0 {
		t.Fatalf("heading (pi/2) gaze = (%v, %v) mag=%v, want (-,+), mag=0.55", gx, gy, mag)
	}
}

func TestBlobSquashStretchAndLunge(t *testing.T) {
	sx, sy := blobSquashStretch(0, 0, 0, 0)
	if sx != 1 || sy != 1 {
		t.Fatalf("neutral squash/stretch = (%v, %v), want (1, 1)", sx, sy)
	}
	sxHop, syHop := blobSquashStretch(1.0, 0, 0, 0)
	if sxHop >= 1 || syHop <= 1 {
		t.Fatalf("hop squash/stretch = (%v, %v), want narrow+tall", sxHop, syHop)
	}
	sxEat, syEat := blobSquashStretch(0, 0.25, 0, 0)
	if sxEat == 1 || syEat == 1 {
		t.Fatalf("eat squash/stretch = (%v, %v), want non-unit deformation", sxEat, syEat)
	}
	sxSplit, sySplit := blobSquashStretch(0, 0, 0.20, 0)
	if sxSplit == 1 || sySplit == 1 {
		t.Fatalf("split squash/stretch = (%v, %v), want non-unit deformation", sxSplit, sySplit)
	}
	sxImp, syImp := blobSquashStretch(0, 0, 0, 1.0)
	if sxImp <= 1 || syImp >= 1 {
		t.Fatalf("impact squash/stretch = (%v, %v), want wide+squashed", sxImp, syImp)
	}
	for _, pair := range [][2]float64{
		{sxHop, syHop}, {sxEat, syEat}, {sxSplit, sySplit}, {sxImp, syImp},
	} {
		if pair[0] < 0.72 || pair[0] > 1.35 || pair[1] < 0.72 || pair[1] > 1.35 {
			t.Fatalf("squash/stretch %v exceeded clamp [0.72, 1.35]", pair)
		}
	}

	if ox, oy := lungeOffset(1, 0, 0, 20); ox != 0 || oy != 0 {
		t.Fatalf("zero impactT lunge = (%v, %v), want (0, 0)", ox, oy)
	}
	ox1, oy1 := lungeOffset(1, 0, 0.5, 20)
	ox2, oy2 := lungeOffset(-1, 0, 0.5, 20)
	if ox1 <= 0 || oy1 != 0 || math.Abs(ox1+ox2) > 1e-9 || oy2 != 0 {
		t.Fatalf("lunge symmetry failed: (%v,%v) vs (%v,%v)", ox1, oy1, ox2, oy2)
	}
}

func TestImpactEventTriggersFlashAndRecoil(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(2))
	w.Tick = 10
	w.AddAgent(engine.Agent{ID: 1, Alive: true, X: 100, Y: 100})
	w.AddAgent(engine.Agent{ID: 2, Alive: true, X: 112, Y: 100})
	w.Events = append(w.Events, engine.Event{
		ID:        1,
		Kind:      engine.EventContest,
		Outcome:   engine.OutcomeFight,
		TargetID:  1,
		X:         100,
		Y:         100,
		X2:        112,
		Y2:        100,
		HasLink:   true,
		StartTick: 10,
		TTL:       20,
	})

	var arena Arena
	arena.ingestEvents(w, false)
	s1 := arena.smooth[1]
	s2 := arena.smooth[2]
	if s1.flashFrames != 3 || s2.flashFrames != 3 {
		t.Fatalf("flashFrames = (%d, %d), want (3, 3)", s1.flashFrames, s2.flashFrames)
	}
	if s1.impactTimer <= 0 || s2.impactTimer <= 0 {
		t.Fatalf("impactTimers = (%v, %v), want > 0", s1.impactTimer, s2.impactTimer)
	}
	if s1.lungeX <= 0 || math.Abs(float64(s1.lungeX+s2.lungeX)) > 1e-5 || math.Abs(float64(s1.lungeY+s2.lungeY)) > 1e-5 {
		t.Fatalf("lunge/recoil not opposite: (%v,%v) vs (%v,%v)", s1.lungeX, s1.lungeY, s2.lungeX, s2.lungeY)
	}

	// Idempotent on repeated ingest of same event ID.
	s1.flashFrames = 1
	arena.smooth[1] = s1
	arena.ingestEvents(w, false)
	if arena.smooth[1].flashFrames != 1 {
		t.Fatalf("re-ingested same event: flashFrames = %d, want 1", arena.smooth[1].flashFrames)
	}

	// Tick jump resets flash and kinetic timers.
	arena.ingestEvents(w, true)
	if arena.smooth[1].flashFrames != 0 || arena.smooth[1].impactTimer != 0 {
		t.Fatalf("tickJump did not reset kinetic state: %+v", arena.smooth[1])
	}
}

func TestParticlePoolZeroAllocAndKinds(t *testing.T) {
	th := LightTheme()
	w := engine.NewWorld(800, 300, engine.NewRNG(3))
	w.Tick = 9
	w.AddAgent(engine.Agent{ID: 1, Alive: true, X: 300, Y: 300, VX: 2.0, VY: 0.4})

	var pool ParticlePool
	pool.Update(w, th, 1.0/60.0, true)

	w.Tick = 10
	w.Events = append(w.Events,
		engine.Event{ID: 1, Kind: engine.EventFood, X: 200, Y: 200, TargetID: 1, StartTick: 10, TTL: 20},
		engine.Event{ID: 2, Kind: engine.EventContest, Outcome: engine.OutcomeFight, X: 250, Y: 250, X2: 260, Y2: 255, HasLink: true, StartTick: 10, TTL: 20},
		engine.Event{ID: 3, Kind: engine.EventReproduced, X: 320, Y: 280, TargetID: 1, StartTick: 10, TTL: 20},
	)
	w.Tick = 10
	pool.Update(w, th, 1.0/60.0, true)
	// Trigger dust with tickDelta=1 and w.Tick - dustTick >= 4.
	w.Tick = 13
	pool.Update(w, th, 1.0/60.0, true)
	w.Tick = 14
	pool.Update(w, th, 1.0/60.0, true)

	if pool.ActiveCount() == 0 {
		t.Fatal("expected active particles after events and sprinting agent")
	}
	var seen [5]bool
	for i := range pool.slots {
		if pool.slots[i].active {
			seen[pool.slots[i].kind] = true
		}
	}
	for k, ok := range seen {
		if !ok {
			t.Fatalf("missing ParticleKind %d in active slots", k)
		}
	}

	// Expire all particles cleanly.
	for i := 0; i < 80; i++ {
		w.Tick++
		pool.Update(w, th, 1.0/30.0, false)
	}
	if pool.ActiveCount() != 0 {
		t.Fatalf("expected all particles expired, got ActiveCount=%d", pool.ActiveCount())
	}

	// Zero heap allocations during steady-state particle emission & update.
	w.Events = append(w.Events[:0], engine.Event{ID: 10, Kind: engine.EventFood, X: 200, Y: 200, StartTick: w.Tick, TTL: 20})
	allocs := testing.AllocsPerRun(20, func() {
		w.Tick++
		w.Events[0].ID++
		w.Events[0].StartTick = w.Tick
		pool.Update(w, th, 1.0/60.0, true)
	})
	if allocs != 0 {
		t.Fatalf("ParticlePool.Update allocated %v times per run, want 0", allocs)
	}
}

func TestDayAtmosphereProgressionAndContrast(t *testing.T) {
	luma := func(c [3]uint8) float64 {
		return 0.2126*float64(c[0]) + 0.7152*float64(c[1]) + 0.0722*float64(c[2])
	}
	for _, th := range []*Theme{LightTheme(), DarkTheme()} {
		if DayAtmosphere(th, -0.2) != DayAtmosphere(th, 0) {
			t.Fatalf("DayAtmosphere did not clamp < 0 for dark=%v", th.Dark)
		}
		if DayAtmosphere(th, 1.4) != DayAtmosphere(th, 1) {
			t.Fatalf("DayAtmosphere did not clamp > 1 for dark=%v", th.Dark)
		}
		morn := DayAtmosphere(th, 0.0)
		noon := DayAtmosphere(th, 0.5)
		dusk := DayAtmosphere(th, 1.0)
		if morn.SheenShift >= 0 || noon.SheenShift != 0 || dusk.SheenShift <= 0 {
			t.Fatalf("SheenShift progression invalid (dark=%v): morn=%v noon=%v dusk=%v", th.Dark, morn.SheenShift, noon.SheenShift, dusk.SheenShift)
		}
		if morn.DuskWash.A != 0 || noon.DuskWash.A != 0 || dusk.DuskWash.A == 0 {
			t.Fatalf("DuskWash alpha invalid (dark=%v): morn=%d noon=%d dusk=%d", th.Dark, morn.DuskWash.A, noon.DuskWash.A, dusk.DuskWash.A)
		}
		if dusk.BoardTop == noon.BoardTop {
			t.Fatalf("dusk BoardTop should shift from noon (dark=%v)", th.Dark)
		}
	}

	dark := DarkTheme()
	dusk := DayAtmosphere(dark, 1.0)
	panelL := luma([3]uint8{dark.Panel.R, dark.Panel.G, dark.Panel.B})
	boardL := luma([3]uint8{dusk.BoardTop.R, dusk.BoardTop.G, dusk.BoardTop.B})
	charcoal := dark.Role(engine.RoleCharcoal)
	charL := luma([3]uint8{charcoal.R, charcoal.G, charcoal.B})
	if boardL-panelL < 35 {
		t.Fatalf("dark dusk tabletop not distinct from panel: boardL=%.1f panelL=%.1f", boardL, panelL)
	}
	if math.Abs(boardL-charL) < 15 {
		t.Fatalf("dark dusk tabletop lacks contrast vs charcoal predator: boardL=%.1f charL=%.1f", boardL, charL)
	}
}

func TestScreenShakeDecayAndIntensity(t *testing.T) {
	sh := ScreenShake{Intensity: 1.0}
	if ox, oy := sh.Update(0.016); ox != 0 || oy != 0 {
		t.Fatalf("idle ScreenShake returned (%v, %v), want (0, 0)", ox, oy)
	}
	sh.Add(0.8)
	sh.phase = 0.2
	ox, oy := sh.Update(0.016)
	if ox == 0 && oy == 0 {
		t.Fatal("active ScreenShake returned (0, 0)")
	}
	for i := 0; i < 40; i++ {
		sh.Update(0.02)
	}
	if ox2, oy2 := sh.Update(0.02); ox2 != 0 || oy2 != 0 {
		t.Fatalf("ScreenShake did not decay to (0, 0): (%v, %v)", ox2, oy2)
	}

	shZero := ScreenShake{Intensity: 0}
	shZero.Add(1.0)
	if ox, oy := shZero.Update(0.016); ox != 0 || oy != 0 {
		t.Fatalf("zero-intensity ScreenShake returned (%v, %v), want (0, 0)", ox, oy)
	}
}

func TestZapVisualsStrikeAndScorchLifecycle(t *testing.T) {
	var zv ZapVisuals
	zv.AddStrike(250, 320)
	if !zv.bolts[0].active || !zv.scorches[0].active {
		t.Fatal("AddStrike did not activate bolt and scorch")
	}
	zv.Update(0.35)
	if zv.bolts[0].active {
		t.Fatal("bolt should expire after 0.35s")
	}
	if !zv.scorches[0].active {
		t.Fatal("scorch mark should linger after bolt fades")
	}
	zv.Update(6.0)
	if zv.scorches[0].active {
		t.Fatal("scorch mark should expire after 6s")
	}
}

func TestBlobExpressionsAndIdleBlink(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(5))
	w.Tick = 100
	a := &engine.Agent{ID: 7, Energy: 100}

	if got := blobExpression(engine.ModuleNatural, w, a, 0, 0, 0); got != ExprNeutral {
		t.Fatalf("calm agent expr = %v, want ExprNeutral", got)
	}
	if got := blobExpression(engine.ModuleNatural, w, a, 0.5, 0, 0); got != ExprHappy {
		t.Fatalf("eating agent expr = %v, want ExprHappy", got)
	}
	a.WarnedUntil = 150
	if got := blobExpression(engine.ModuleAltruism, w, a, 0, 0, 0); got != ExprPanic {
		t.Fatalf("warned agent expr = %v, want ExprPanic", got)
	}
	a.WarnedUntil = 0
	a.Strategy = 0
	if got := blobExpression(engine.ModuleHawkDove, w, a, 0, 0, 0); got != ExprAngry {
		t.Fatalf("hawk expr = %v, want ExprAngry", got)
	}

	blinks := 0
	for frame := 0; frame < 210; frame++ {
		if isBlinking(frame, 7) {
			blinks++
		}
	}
	if blinks != 5 {
		t.Fatalf("blink count in 210-frame cycle = %d, want 5", blinks)
	}
}

func TestDioramaPaletteBiomeAndContrast(t *testing.T) {
	luma := func(c [3]uint8) float64 {
		return 0.2126*float64(c[0]) + 0.7152*float64(c[1]) + 0.0722*float64(c[2])
	}
	dark := DarkTheme()
	baseDark := DayAtmosphere(dark, 0.5)
	natTop, natSide, tuft, pebble := DioramaPalette(dark, engine.ModuleNatural, baseDark)
	mktTop, _, _, _ := DioramaPalette(dark, engine.ModuleMarket, baseDark)
	epiTop, _, _, _ := DioramaPalette(dark, engine.ModuleEpidemic, baseDark)

	if natTop == mktTop || natTop == epiTop || natSide == baseDark.BoardSide {
		t.Fatalf("diorama biome palettes did not differentiate: nat=%v mkt=%v epi=%v", natTop, mktTop, epiTop)
	}
	if tuft.A == 0 || pebble.A == 0 {
		t.Fatalf("diorama tuft/pebble alpha invalid: tuft=%v pebble=%v", tuft, pebble)
	}

	panelL := luma([3]uint8{dark.Panel.R, dark.Panel.G, dark.Panel.B})
	boardL := luma([3]uint8{natTop.R, natTop.G, natTop.B})
	charcoal := dark.Role(engine.RoleCharcoal)
	charL := luma([3]uint8{charcoal.R, charcoal.G, charcoal.B})
	if boardL-panelL < 35 {
		t.Fatalf("dark diorama tabletop lacks contrast vs panel: boardL=%.1f panelL=%.1f", boardL, panelL)
	}
	if math.Abs(boardL-charL) < 15 {
		t.Fatalf("dark diorama tabletop lacks contrast vs charcoal predator: boardL=%.1f charL=%.1f", boardL, charL)
	}
}

func TestBoardCacheKeyQuantizationAndInvalidation(t *testing.T) {
	light := LightTheme()
	dark := DarkTheme()
	cam := Camera{OriginX: 500, OriginY: 200, Zoom: 0.75}
	style := BoardStyle{Diorama: true, ShowGrid: false}

	k0 := makeBoardCacheKey(900, 600, light, cam, 800, 0.50, engine.ModuleSociety, style)
	// Sub-bucket dayProgress change should still hit the same key.
	kSame := makeBoardCacheKey(900, 600, light, cam, 800, 0.501, engine.ModuleSociety, style)
	if k0 != kSame {
		t.Fatalf("expected tiny dayProgress jitter to reuse board cache key: %+v vs %+v", k0, kSame)
	}

	checks := []struct {
		name string
		key  boardCacheKey
	}{
		{"size", makeBoardCacheKey(920, 600, light, cam, 800, 0.50, engine.ModuleSociety, style)},
		{"theme", makeBoardCacheKey(900, 600, dark, cam, 800, 0.50, engine.ModuleSociety, style)},
		{"module", makeBoardCacheKey(900, 600, light, cam, 800, 0.50, engine.ModuleMarket, style)},
		{"zoom", makeBoardCacheKey(900, 600, light, Camera{OriginX: 500, OriginY: 200, Zoom: 0.80}, 800, 0.50, engine.ModuleSociety, style)},
		{"pan", makeBoardCacheKey(900, 600, light, Camera{OriginX: 505, OriginY: 200, Zoom: 0.75}, 800, 0.50, engine.ModuleSociety, style)},
		{"diorama", makeBoardCacheKey(900, 600, light, cam, 800, 0.50, engine.ModuleSociety, BoardStyle{Diorama: false, ShowGrid: false})},
		{"grid", makeBoardCacheKey(900, 600, light, cam, 800, 0.50, engine.ModuleSociety, BoardStyle{Diorama: true, ShowGrid: true})},
		{"dayBucket", makeBoardCacheKey(900, 600, light, cam, 800, 0.90, engine.ModuleSociety, style)},
	}
	for _, tc := range checks {
		if tc.key == k0 {
			t.Fatalf("changing %s failed to invalidate board cache key", tc.name)
		}
	}
}

func TestNineSliceRoundRectVertices(t *testing.T) {
	var verts [16]ebiten.Vertex
	clr := WithAlpha(LightTheme().Accent, 0x80)
	if !buildNineSliceVertices(10, 20, 120, 40, 8, clr, &verts) {
		t.Fatal("buildNineSliceVertices returned false for valid rect")
	}
	for i, v := range verts {
		if v.DstX < 10 || v.DstX > 130 || v.DstY < 20 || v.DstY > 60 {
			t.Fatalf("vertex[%d] out of rect bounds: (%v, %v)", i, v.DstX, v.DstY)
		}
		if math.Abs(float64(v.ColorA)-float64(clr.A)/255.0) > 1e-4 {
			t.Fatalf("vertex[%d] alpha = %v, want %.4f", i, v.ColorA, float64(clr.A)/255.0)
		}
	}
	// Large radius clamps cleanly to min(w/2, h/2).
	if !buildNineSliceVertices(0, 0, 20, 12, 50, clr, &verts) {
		t.Fatal("clamped radius rect returned false")
	}
	if verts[5].DstX != 6 || verts[6].DstX != 14 {
		t.Fatalf("corner radius not clamped to h/2=6: inner Xs = (%v, %v)", verts[5].DstX, verts[6].DstX)
	}
	if buildNineSliceVertices(0, 0, 0, 10, 4, clr, &verts) {
		t.Fatal("empty rect should return false")
	}
}

func TestTextMeasureAndTruncateCache(t *testing.T) {
	fonts, err := assets.Load()
	if err != nil {
		t.Fatalf("assets.Load: %v", err)
	}
	txt := NewText(fonts)
	w1, h1 := txt.Measure("Society & Commons", 12, true, false)
	w2, h2 := txt.Measure("Society & Commons", 12, true, false)
	if w1 <= 0 || w1 != w2 || h1 != h2 {
		t.Fatalf("cached Measure mismatch: (%v,%v) vs (%v,%v)", w1, h1, w2, h2)
	}
	if len(txt.measureCache) != 1 {
		t.Fatalf("measureCache len = %d, want 1", len(txt.measureCache))
	}

	s := "Survive the Drought with Limited Budgets"
	t1 := txt.Truncate(s, 72, 11, true, false)
	t2 := txt.Truncate(s, 72, 11, true, false)
	if t1 != t2 || !strings.HasSuffix(t1, "…") {
		t.Fatalf("Truncate cache mismatch or missing ellipsis: %q vs %q", t1, t2)
	}
	if tw, _ := txt.Measure(t1, 11, true, false); tw > 72.01 {
		t.Fatalf("truncated string width %.2f exceeds max 72", tw)
	}
}

func TestDiegeticCueFlagsForSocietyAndHunger(t *testing.T) {
	builder := &engine.Agent{Alive: true, Kind: 1, Surplus: 2.5, Energy: 90}
	if pips, log, coin, hungry := blobDiegeticCues(engine.ModuleSociety, builder); pips != 0 || !log || coin || hungry {
		t.Fatalf("builder cues = (%d, %v, %v, %v), want (0, true, false, false)", pips, log, coin, hungry)
	}

	trader := &engine.Agent{Alive: true, Kind: 2, Food: 2.0, Wealth: 8.5, Energy: 80}
	if pips, log, coin, hungry := blobDiegeticCues(engine.ModuleSociety, trader); pips != 2 || log || !coin || hungry {
		t.Fatalf("trader cues = (%d, %v, %v, %v), want (2, false, true, false)", pips, log, coin, hungry)
	}

	starving := &engine.Agent{Alive: true, Kind: 0, Food: 0, Energy: 15}
	if pips, _, _, hungry := blobDiegeticCues(engine.ModuleNatural, starving); pips != 0 || !hungry {
		t.Fatalf("starving natural cues = (%d, %v), want (0, true)", pips, hungry)
	}
}

func TestTextPixelSnap(t *testing.T) {
	sx, sy := snapTextPos(12.37, 45.82)
	if sx != 12 || sy != 46 {
		t.Fatalf("snapTextPos(12.37, 45.82) = (%v, %v), want (12, 46)", sx, sy)
	}
}

func TestApplyDroughtTintAndBoardCacheKey(t *testing.T) {
	light := LightTheme()
	cam := Camera{OriginX: 400, OriginY: 160, Zoom: 0.75}
	baseTop := light.BoardTop
	baseTuft := light.Role(engine.RoleTertiary)

	dryTop, dryTuft := ApplyDroughtTint(light, baseTop, baseTuft, 0.85)
	if dryTop == baseTop || dryTuft == baseTuft {
		t.Fatalf("expected drought to shift top & tuft toward ochre: top=%v tuft=%v", dryTop, dryTuft)
	}

	kWet := makeBoardCacheKey(900, 600, light, cam, 800, 0.5, engine.ModuleSociety, BoardStyle{Diorama: true, Drought: 0.0})
	kDry := makeBoardCacheKey(900, 600, light, cam, 800, 0.5, engine.ModuleSociety, BoardStyle{Diorama: true, Drought: 0.8})
	if kWet == kDry {
		t.Fatalf("drought severity change did not invalidate board cache key")
	}
}

func TestTrailMapSampleDecayAndReset(t *testing.T) {
	var tm TrailMap
	w := engine.NewWorld(800, 100, engine.NewRNG(1))
	w.AddAgent(engine.Agent{ID: 1, Alive: true, X: 200, Y: 200, VX: 1.5, VY: 0.5})

	for tick := 1; tick <= 12; tick++ {
		w.Tick = tick
		tm.Sample(w)
	}
	cellSize := w.Bounds / float64(trailGridN)
	idx := int(200/cellSize)*trailGridN + int(200/cellSize)
	peak := tm.cells[idx]
	if peak <= 0.20 {
		t.Fatalf("expected moving agent to build trail density > 0.20, got %v", peak)
	}

	// Stop agent and advance ticks: trail should decay smoothly.
	w.Agents[0].VX, w.Agents[0].VY = 0, 0
	for tick := 13; tick <= 60; tick++ {
		w.Tick = tick
		tm.Sample(w)
	}
	if tm.cells[idx] >= peak {
		t.Fatalf("idle trail cell did not decay: before=%v after=%v", peak, tm.cells[idx])
	}

	// World reset (Tick == 0) clears accumulated footpaths.
	w.Tick = 0
	tm.Sample(w)
	if tm.cells[idx] != 0 {
		t.Fatalf("Tick=0 did not reset trail cell, got %v", tm.cells[idx])
	}
}

func TestWeatherFXRainTriggerOnDroughtRecovery(t *testing.T) {
	var fx WeatherFX
	fx.Update(0.5, 0.80)
	if fx.rainTimer != 0 {
		t.Fatalf("expected no rain while drought starts at 0.80, got %v", fx.rainTimer)
	}
	fx.Update(0.5, 0.10)
	if fx.rainTimer <= 0 {
		t.Fatalf("expected drought recovery 0.80 -> 0.10 to trigger rainTimer > 0, got %v", fx.rainTimer)
	}
	for i := 0; i < 20; i++ {
		fx.Update(0.5, 0.10)
	}
	if fx.rainTimer != 0 {
		t.Fatalf("rainTimer should expire to 0, got %v", fx.rainTimer)
	}
}

func TestBobActiveSmoothAtHalfSpeed(t *testing.T) {
	var arena Arena
	for i := 0; i < 2; i++ {
		if arena.advanceBobActive(0) {
			t.Fatalf("paused Day-0 frame %d returned true, want false", i)
		}
	}

	for i, delta := range []int{1, 0, 1, 0} {
		if !arena.advanceBobActive(delta) {
			t.Fatalf("0.5x step %d (delta=%d) returned false, want true", i, delta)
		}
	}

	var quarter Arena
	for i, delta := range []int{1, 0, 0, 0, 1} {
		if !quarter.advanceBobActive(delta) {
			t.Fatalf("0.25x step %d (delta=%d) returned false, want true", i, delta)
		}
	}

	var settle Arena
	if !settle.advanceBobActive(1) {
		t.Fatal("active tick delta=1 returned false")
	}
	for idle := 1; idle <= 4; idle++ {
		if !settle.advanceBobActive(0) {
			t.Fatalf("idle grace frame %d returned false, want true", idle)
		}
	}
	if settle.advanceBobActive(0) {
		t.Fatal("5th consecutive idle frame returned true, want false")
	}
	if settle.advanceBobActive(0) {
		t.Fatal("6th consecutive idle frame returned true, want false")
	}

	var jump Arena
	if !jump.advanceBobActive(1) {
		t.Fatal("active tick delta=1 returned false")
	}
	if jump.advanceBobActive(5) {
		t.Fatal("fast-forward delta=5 returned true, want false")
	}
	if jump.advanceBobActive(0) {
		t.Fatal("idle frame after delta=5 returned true, want false")
	}

	var rewind Arena
	if !rewind.advanceBobActive(1) {
		t.Fatal("active tick delta=1 returned false")
	}
	if rewind.advanceBobActive(-1) {
		t.Fatal("backward delta=-1 returned true, want false")
	}
	if rewind.advanceBobActive(0) {
		t.Fatal("idle frame after delta=-1 returned true, want false")
	}
}
