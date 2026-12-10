package modules

import (
	"math"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestNaturalPerimeterStagingAndOverlays(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(101))
	m := NewNatural()
	_ = m.SetParams(engine.Params{"food_distribution": "clusters", "cluster_count": 3})
	m.Init(w)
	for i := range w.Agents {
		a := &w.Agents[i]
		nearEdge := a.X <= 40 || a.X >= w.Bounds-40 || a.Y <= 40 || a.Y >= w.Bounds-40
		if !nearEdge {
			t.Fatalf("agent %d at (%.1f, %.1f) not staged on perimeter", a.ID, a.X, a.Y)
		}
		if a.HomeX != a.X || a.HomeY != a.Y {
			t.Fatalf("agent %d home mismatch", a.ID)
		}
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

func TestHawkDovePerimeterAndFieldOverlay(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(201))
	m := NewHawkDove()
	m.Init(w)
	for i := range w.Agents {
		a := &w.Agents[i]
		nearEdge := a.X <= 40 || a.X >= w.Bounds-40 || a.Y <= 40 || a.Y >= w.Bounds-40
		if !nearEdge {
			t.Fatalf("hawk-dove agent %d at (%.1f, %.1f) not staged on perimeter", a.ID, a.X, a.Y)
		}
	}
	overlays := m.Overlays(w)
	if len(overlays) == 0 || overlays[0].Kind != engine.OverlayRect {
		t.Fatalf("expected contest field OverlayRect, got %+v", overlays)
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
