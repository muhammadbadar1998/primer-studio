package modules

import (
	"math"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestNaturalBoardStagingAndOverlays(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(101))
	m := NewNatural()
	_ = m.SetParams(engine.Params{"food_distribution": "clusters", "cluster_count": 3})
	m.Init(w)
	minX, maxX := w.Bounds, 0.0
	minY, maxY := w.Bounds, 0.0
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.X < 30 || a.X > w.Bounds-30 || a.Y < 30 || a.Y > w.Bounds-30 {
			t.Fatalf("agent %d at (%.1f, %.1f) outside interior [30, %.0f]", a.ID, a.X, a.Y, w.Bounds-30)
		}
		if a.HomeX != a.X || a.HomeY != a.Y {
			t.Fatalf("agent %d home mismatch", a.ID)
		}
		minX = math.Min(minX, a.X)
		maxX = math.Max(maxX, a.X)
		minY = math.Min(minY, a.Y)
		maxY = math.Max(maxY, a.Y)
	}
	if maxX-minX < 0.65*w.Bounds || maxY-minY < 0.65*w.Bounds {
		t.Fatalf("natural agents not spread across board: span (%.1f x %.1f)", maxX-minX, maxY-minY)
	}
	m.BeginDay(w)
	for i := range w.Foods {
		f := &w.Foods[i]
		if f.X < 24 || f.X > w.Bounds-24 || f.Y < 24 || f.Y > w.Bounds-24 {
			t.Fatalf("food %d spawned outside central field: (%.1f, %.1f)", f.ID, f.X, f.Y)
		}
	}
	overlays := m.Overlays(w)
	hasRect, circles := false, 0
	for _, o := range overlays {
		if o.Kind == engine.OverlayRect {
			hasRect = true
		}
		if o.Kind == engine.OverlayCircle {
			circles++
		}
	}
	if !hasRect || circles != 3 {
		t.Fatalf("overlays: hasRect=%v circles=%d, want true and 3", hasRect, circles)
	}

	eng, err := engine.NewEngine(engine.Config{Seed: 101, TicksPerDay: 300, Bounds: 800, ModuleID: engine.ModuleNatural}, NewNatural())
	if err != nil {
		t.Fatal(err)
	}
	for day := 0; day < 20; day++ {
		eng.StepDay()
	}
	if pop := eng.Population(); pop < 20 {
		t.Fatalf("20-day natural selection population collapsed to %d", pop)
	}
}

func TestPDStagingSpacedAndPacedRounds(t *testing.T) {
	eng, err := engine.NewEngine(engine.Config{Seed: 401, TicksPerDay: 300, Bounds: 800, ModuleID: engine.ModulePD}, NewPD())
	if err != nil {
		t.Fatal(err)
	}
	eng.View(func(w *engine.World, _ engine.Module) {
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive || a.Partner == 0 || a.ID > a.Partner {
				continue
			}
			pi, ok := w.Find(a.Partner)
			if !ok {
				t.Fatalf("missing partner %d", a.Partner)
			}
			b := &w.Agents[pi]
			if a.HomeX == b.HomeX && a.HomeY == b.HomeY {
				t.Fatalf("partners %d and %d share identical seat (%.1f, %.1f)", a.ID, b.ID, a.HomeX, a.HomeY)
			}
		}
	})

	// Advance to the final tick of day 0 (before BeginDay(1) resets daily flags)
	// and confirm pairs played all 6 rounds and marked Traded.
	for tick := 0; tick < 299; tick++ {
		eng.StepTick()
	}
	eng.View(func(w *engine.World, _ engine.Module) {
		if w.Day != 0 || w.TickInDay != 299 {
			t.Fatalf("expected day 0 tick 299, got day %d tick %d", w.Day, w.TickInDay)
		}
		traded := 0
		for i := range w.Agents {
			if w.Agents[i].Alive && w.Agents[i].Traded {
				if w.Agents[i].Target != 6 {
					t.Fatalf("agent %d completed %d rounds, want 6", w.Agents[i].ID, w.Agents[i].Target)
				}
				traded++
			}
		}
		if traded == 0 {
			t.Fatal("no PD agents completed rounds on day 0")
		}
	})
}

func TestMarketTwoSidedStagingAndStallSpread(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(601))
	m := NewMarket()
	m.Init(w)
	center := w.Bounds / 2
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Kind == 0 && a.X >= center {
			t.Fatalf("buyer %d initialized east of center: x=%.1f", a.ID, a.X)
		}
		if a.Kind == 1 && a.X <= center {
			t.Fatalf("seller %d initialized west of center: x=%.1f", a.ID, a.X)
		}
	}
	m.BeginDay(w)
	maxDist := 0.0
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Kind == 0 && a.Partner != 0 {
			pi, _ := w.Find(a.Partner)
			b := &w.Agents[pi]
			if a.HomeX == b.HomeX && a.HomeY == b.HomeY {
				t.Fatalf("buyer %d and seller %d share identical stall coordinates", a.ID, b.ID)
			}
			d := math.Hypot(a.HomeX-center, a.HomeY-center)
			if d > maxDist {
				maxDist = d
			}
		}
	}
	if maxDist <= 45 {
		t.Fatalf("plaza stalls stayed too bunched: maxDist=%.1f", maxDist)
	}
	hasBuyers, hasSellers := false, false
	for _, o := range m.Overlays(w) {
		if o.Kind == engine.OverlayLabel && o.Label == "Buyers" {
			hasBuyers = true
		}
		if o.Kind == engine.OverlayLabel && o.Label == "Sellers" {
			hasSellers = true
		}
	}
	if !hasBuyers || !hasSellers {
		t.Fatalf("missing side labels in Market overlays: buyers=%v sellers=%v", hasBuyers, hasSellers)
	}
}

func TestHawkDoveBoardStagingAndFieldOverlay(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(201))
	m := NewHawkDove()
	m.Init(w)
	minX, maxX := w.Bounds, 0.0
	minY, maxY := w.Bounds, 0.0
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.X < 30 || a.X > w.Bounds-30 || a.Y < 30 || a.Y > w.Bounds-30 {
			t.Fatalf("hawk-dove agent %d at (%.1f, %.1f) outside interior [30, %.0f]", a.ID, a.X, a.Y, w.Bounds-30)
		}
		minX = math.Min(minX, a.X)
		maxX = math.Max(maxX, a.X)
		minY = math.Min(minY, a.Y)
		maxY = math.Max(maxY, a.Y)
	}
	if maxX-minX < 0.65*w.Bounds || maxY-minY < 0.65*w.Bounds {
		t.Fatalf("hawk-dove agents not spread across board: span (%.1f x %.1f)", maxX-minX, maxY-minY)
	}
	overlays := m.Overlays(w)
	if len(overlays) == 0 || overlays[0].Kind != engine.OverlayRect {
		t.Fatalf("expected contest field OverlayRect, got %+v", overlays)
	}
}

func TestSteerArrivalBrakingStopsWithoutVibration(t *testing.T) {
	a := engine.Agent{ID: 1, X: 100, Y: 100}
	for tick := 0; tick < 80; tick++ {
		Steer(&a, 120, 100, 1.8)
		if a.X > 120.5 {
			t.Fatalf("tick %d overshot target: X=%.3f", tick, a.X)
		}
	}
	if math.Hypot(a.X-120, a.Y-100) > 0.01 {
		t.Fatalf("agent did not settle at (120, 100): (%.4f, %.4f)", a.X, a.Y)
	}
	if a.VX != 0 || a.VY != 0 {
		t.Fatalf("settled agent retained residual velocity: (%.4f, %.4f)", a.VX, a.VY)
	}
}

func TestEpidemicCommunityOverlaysReportLiveActiveCounts(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(701))
	m := NewEpidemic()
	_ = m.SetParams(engine.Params{"population": 40, "communities": 2, "initial_infected": 4, "quarantine": true})
	m.Init(w)
	w.Agents[0].Quarantined = true

	overlays := m.Overlays(w)
	foundA, foundB, foundQ := false, false, false
	for _, o := range overlays {
		if o.Kind == engine.OverlayCircle && strings.HasPrefix(o.Label, "Community A") {
			foundA = true
		}
		if o.Kind == engine.OverlayCircle && strings.HasPrefix(o.Label, "Community B") {
			foundB = true
		}
		if o.Kind == engine.OverlayQuarantine && o.Label == "Quarantine · 1" {
			foundQ = true
		}
	}
	if !foundA || !foundB || !foundQ {
		t.Fatalf("epidemic overlays missing live labels: A=%v B=%v Q=%v (%+v)", foundA, foundB, foundQ, overlays)
	}
}

func TestMarketStallLanesUseBoard(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(602))
	m := NewMarket()
	m.Init(w)
	m.BeginDay(w)

	minX, maxX := w.Bounds, 0.0
	minY, maxY := w.Bounds, 0.0
	type homeEntry struct {
		id      int
		partner int
		x, y    float64
	}
	var homes []homeEntry
	pairs := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Partner == 0 {
			continue
		}
		if a.HomeX < minX {
			minX = a.HomeX
		}
		if a.HomeX > maxX {
			maxX = a.HomeX
		}
		if a.HomeY < minY {
			minY = a.HomeY
		}
		if a.HomeY > maxY {
			maxY = a.HomeY
		}
		homes = append(homes, homeEntry{id: a.ID, partner: a.Partner, x: a.HomeX, y: a.HomeY})
		if a.Kind == 0 {
			pairs++
			pi, ok := w.Find(a.Partner)
			if !ok {
				t.Fatalf("missing partner %d", a.Partner)
			}
			b := &w.Agents[pi]
			d := math.Hypot(a.HomeX-b.HomeX, a.HomeY-b.HomeY)
			if math.Abs(d-28) > 0.01 {
				t.Fatalf("pair (%d, %d) home spacing = %.3f, want 28", a.ID, b.ID, d)
			}
		}
	}
	if pairs == 0 {
		t.Fatal("expected partnered market agents")
	}
	if maxX-minX < 0.45*w.Bounds || maxY-minY < 0.45*w.Bounds {
		t.Fatalf("market spans (%.1f x %.1f) too narrow for %.0f board", maxX-minX, maxY-minY, w.Bounds)
	}
	for i := 0; i < len(homes); i++ {
		for j := i + 1; j < len(homes); j++ {
			if homes[i].partner == homes[j].id {
				continue
			}
			d := math.Hypot(homes[i].x-homes[j].x, homes[i].y-homes[j].y)
			if d < 30 {
				t.Fatalf("agents %d and %d from different pairs too close: %.2f < 30", homes[i].id, homes[j].id, d)
			}
		}
	}
	foundLanes := false
	for _, o := range m.Overlays(w) {
		if o.Kind == engine.OverlayRect && o.Label == "Market lanes" {
			foundLanes = true
			if math.Abs((o.X2-o.X)-2*220) > 1e-6 {
				t.Fatalf("Market lanes width = %.2f, want 440", o.X2-o.X)
			}
		}
	}
	if !foundLanes {
		t.Fatal("missing OverlayRect labeled 'Market lanes'")
	}
}

func TestEpidemicCommunitiesFillBoard(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(702))
	m := NewEpidemic()
	if err := m.SetParams(engine.Params{"population": 200, "communities": 2}); err != nil {
		t.Fatal(err)
	}
	m.Init(w)

	wantR := 0.24 * w.Bounds
	for i := range w.Agents {
		a := &w.Agents[i]
		c := m.centers[a.Community]
		d := math.Hypot(a.X-c[0], a.Y-c[1])
		if d > wantR+1e-6 {
			t.Fatalf("agent %d at dist %.2f > %.2f from community %d center", a.ID, d, wantR, a.Community)
		}
	}
	circles := 0
	for _, o := range m.Overlays(w) {
		if o.Kind == engine.OverlayCircle {
			circles++
			if math.Abs(o.Radius-wantR) > 1e-6 {
				t.Fatalf("community circle radius = %.2f, want %.2f", o.Radius, wantR)
			}
		}
	}
	if circles != 2 {
		t.Fatalf("community circle count = %d, want 2", circles)
	}
	dist2C := math.Hypot(m.centers[0][0]-m.centers[1][0], m.centers[0][1]-m.centers[1][1])
	if dist2C <= 2*wantR {
		t.Fatalf("2-community discs overlap: center dist %.2f <= 2*%.2f", dist2C, wantR)
	}

	for _, n := range []int{3, 4} {
		ring, r := communityLayout(w.Bounds, n)
		centers := make([][2]float64, n)
		for i := 0; i < n; i++ {
			ang := 2 * math.Pi * float64(i) / float64(n)
			cx := w.Bounds/2 + math.Cos(ang)*ring
			cy := w.Bounds/2 + math.Sin(ang)*ring
			centers[i] = [2]float64{cx, cy}
			if cx-r < 0 || cx+r > w.Bounds || cy-r < 0 || cy+r > w.Bounds {
				t.Fatalf("n=%d community %d (%.1f, %.1f) r=%.1f extends outside [0, %.0f]", n, i, cx, cy, r, w.Bounds)
			}
		}
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				d := math.Hypot(centers[i][0]-centers[j][0], centers[i][1]-centers[j][1])
				if d <= 2*r {
					t.Fatalf("n=%d communities %d and %d overlap: dist %.2f <= 2*%.2f", n, i, j, d, r)
				}
			}
		}
	}
}

func TestPDWideBoothsAndRoundDots(t *testing.T) {
	eng, err := engine.NewEngine(engine.Config{Seed: 401, TicksPerDay: 300, Bounds: 800, ModuleID: engine.ModulePD}, NewPD())
	if err != nil {
		t.Fatal(err)
	}

	eng.View(func(w *engine.World, m engine.Module) {
		type homeEntry struct {
			id      int
			partner int
			x, y    float64
		}
		var homes []homeEntry
		pairs := 0
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive || a.Partner == 0 {
				continue
			}
			homes = append(homes, homeEntry{id: a.ID, partner: a.Partner, x: a.HomeX, y: a.HomeY})
			if a.ID < a.Partner {
				pairs++
				pi, _ := w.Find(a.Partner)
				b := &w.Agents[pi]
				d := math.Hypot(a.HomeX-b.HomeX, a.HomeY-b.HomeY)
				if d < 30 {
					t.Fatalf("partners %d and %d too close: %.2f < 30", a.ID, b.ID, d)
				}
			}
		}
		for i := 0; i < len(homes); i++ {
			for j := i + 1; j < len(homes); j++ {
				if homes[i].partner == homes[j].id {
					continue
				}
				d := math.Hypot(homes[i].x-homes[j].x, homes[i].y-homes[j].y)
				if d < 28 {
					t.Fatalf("PD agents %d and %d from different pairs too close: %.2f < 28", homes[i].id, homes[j].id, d)
				}
			}
		}
		dots := 0
		for _, o := range m.Overlays(w) {
			if o.Kind == engine.OverlayRoundDots {
				dots++
				if o.Total != 6 {
					t.Fatalf("round dots Total = %d, want 6", o.Total)
				}
			}
		}
		if dots != pairs {
			t.Fatalf("initial OverlayRoundDots count = %d, want %d pairs", dots, pairs)
		}
	})

	for tick := 0; tick < 299; tick++ {
		eng.StepTick()
	}
	eng.View(func(w *engine.World, m engine.Module) {
		completed := 0
		colored := 0
		for _, o := range m.Overlays(w) {
			if o.Kind == engine.OverlayRoundDots {
				if o.Count == 6 {
					completed++
				}
				if o.Color != engine.RoleNeutral {
					colored++
				}
			}
		}
		if completed == 0 || colored == 0 {
			t.Fatalf("expected completed non-neutral OverlayRoundDots at day end, got completed=%d colored=%d", completed, colored)
		}
	})
}
