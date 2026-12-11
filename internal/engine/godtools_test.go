package engine

import (
	"math"
	"sync"
	"testing"
)

type godToolTestModule struct {
	testModule
	id ModuleID
}

func (m *godToolTestModule) ID() ModuleID {
	if m.id != "" {
		return m.id
	}
	return "godtool_test"
}
func (m *godToolTestModule) Clone() Module {
	return &godToolTestModule{testModule: testModule{params: m.Params()}, id: m.id}
}
func (m *godToolTestModule) Init(*World)     {}
func (m *godToolTestModule) BeginDay(*World) {}

func TestGodToolDropFoodAtClampsDeduplicatesAndUpdatesGrid(t *testing.T) {
	e, err := NewEngine(Config{Seed: 11, Bounds: 400, TicksPerDay: 120}, &godToolTestModule{id: ModuleNatural})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// Out-of-bounds coordinates are clamped inside [16, Bounds-16].
	id1, ok := e.DropFoodAt(-50, 999)
	if !ok || id1 <= 0 {
		t.Fatalf("DropFoodAt(-50, 999) = (%d, %v), want valid id", id1, ok)
	}
	e.View(func(w *World, _ Module) {
		idx, found := w.FindFood(id1)
		if !found {
			t.Fatalf("dropped food %d not in FoodIndex", id1)
		}
		f := w.Foods[idx]
		if f.X != 16 || f.Y != 384 {
			t.Fatalf("clamped food pos = (%v, %v), want (16, 384)", f.X, f.Y)
		}
		if len(w.Events) == 0 || w.Events[len(w.Events)-1].Kind != EventFood {
			t.Fatalf("expected EventFood emitted, got %+v", w.Events)
		}
		if near := w.FoodGrid.QueryCircle(16, 384, 20, nil); len(near) == 0 {
			t.Fatal("FoodGrid was not rebuilt after DropFoodAt")
		}
	})

	// Dropping too close (<14 units) must be rejected so drag-paint spaces pellets.
	if idDup, okDup := e.DropFoodAt(20, 380); okDup || idDup != 0 {
		t.Fatalf("crowded DropFoodAt = (%d, %v), want (0, false)", idDup, okDup)
	}

	// Dropping sufficiently far succeeds.
	id2, ok2 := e.DropFoodAt(100, 100)
	if !ok2 || id2 <= id1 {
		t.Fatalf("spaced DropFoodAt = (%d, %v), want id > %d", id2, ok2, id1)
	}

	// Hawk-Dove uses FoodPair (Amount=2).
	eHD, err := NewEngine(Config{Seed: 12, Bounds: 400, TicksPerDay: 120}, &godToolTestModule{id: ModuleHawkDove})
	if err != nil {
		t.Fatalf("NewEngine HD: %v", err)
	}
	hdID, okHD := eHD.DropFoodAt(120, 120)
	if !okHD {
		t.Fatal("DropFoodAt on HawkDove failed")
	}
	eHD.View(func(w *World, _ Module) {
		idx, _ := w.FindFood(hdID)
		if w.Foods[idx].Kind != FoodPair || w.Foods[idx].Amount != 2 {
			t.Fatalf("HawkDove dropped food = %+v, want FoodPair Amount=2", w.Foods[idx])
		}
	})
}

func TestGodToolSpawnAndZapTieBreakAndCap(t *testing.T) {
	e, err := NewEngine(Config{Seed: 22, Bounds: 400, MaxAgents: 3, TicksPerDay: 120}, &godToolTestModule{})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// Add two equidistant agents at (100, 100) so tie-break picks smaller ID.
	id1, lbl1, ok1 := e.SpawnAt(100, 100, 0)
	id2, _, ok2 := e.SpawnAt(100, 100, 1)
	id3, _, ok3 := e.SpawnAt(300, 300, 0)
	if !ok1 || !ok2 || !ok3 || lbl1 != "Blob" {
		t.Fatalf("SpawnAt results = (%d,%q,%v), (%d,%v), (%d,%v)", id1, lbl1, ok1, id2, ok2, id3, ok3)
	}
	// MaxAgents=3 cap enforced.
	if id4, _, ok4 := e.SpawnAt(250, 250, 0); ok4 || id4 != 0 {
		t.Fatalf("SpawnAt over MaxAgents = (%d, %v), want (0, false)", id4, ok4)
	}

	// ZapAt at (100, 100) must pick smaller ID (id1) deterministically.
	zID, zLbl, zOK := e.ZapAt(100, 100, 24)
	if !zOK || zID != id1 || zLbl != "Zapped" {
		t.Fatalf("ZapAt(100,100) = (%d, %q, %v), want (%d, Zapped, true)", zID, zLbl, zOK, id1)
	}
	if e.Population() != 2 {
		t.Fatalf("Population after ZapAt = %d, want 2", e.Population())
	}

	// ZapAgent on remaining id2 removes it too; repeating on dead id2 returns false.
	if lbl, ok := e.ZapAgent(id2); !ok || lbl != "Zapped" {
		t.Fatalf("ZapAgent(%d) = (%q, %v), want (Zapped, true)", id2, lbl, ok)
	}
	if _, ok := e.ZapAgent(id2); ok {
		t.Fatalf("ZapAgent on already-dead agent %d unexpectedly succeeded", id2)
	}
	if e.Population() != 1 {
		t.Fatalf("Population after second zap = %d, want 1", e.Population())
	}
}

func TestGodToolConcurrencyRaceSafe(t *testing.T) {
	e, err := NewEngine(Config{Seed: 33, Bounds: 600, MaxAgents: 200, TicksPerDay: 120}, &testModule{})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			e.DropFoodAt(float64(30+i*15), 200)
			e.SpawnAt(float64(40+i*10), 150, i)
			e.ZapAt(float64(40+i*10), 150, 40)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			e.StepTick()
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			e.View(func(w *World, _ Module) {
				_ = w.AliveCount()
			})
		}
	}()
	wg.Wait()
}

func TestGodToolFoodBrushHerdAndZapKnockback(t *testing.T) {
	e, err := NewEngine(Config{Seed: 44, Bounds: 600, MaxAgents: 50, TicksPerDay: 120}, &godToolTestModule{id: ModuleNatural})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// DropFoodBrush scatters multiple spaced pellets.
	dropped := e.DropFoodBrush(300, 300, 40, 4)
	if dropped < 2 {
		t.Fatalf("DropFoodBrush dropped %d pellets, want >= 2", dropped)
	}

	// Spawn a target at (200, 200) and a bystander nearby at (225, 200).
	targetID, _, ok1 := e.SpawnAt(200, 200, 0)
	nearID, _, ok2 := e.SpawnAt(225, 200, 0)
	if !ok1 || !ok2 {
		t.Fatal("SpawnAt setup failed")
	}

	// Attract toward (260, 200) moves nearID closer to 260; repel moves it away.
	var xBefore float64
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(nearID)
		xBefore = w.Agents[idx].X
	})
	moved := e.ApplyForceAt(260, 200, 80, 1.8)
	if moved < 2 {
		t.Fatalf("ApplyForceAt moved %d agents, want >= 2", moved)
	}
	var xAfterAttract float64
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(nearID)
		xAfterAttract = w.Agents[idx].X
	})
	if xAfterAttract <= xBefore {
		t.Fatalf("attract force did not pull nearID toward +X: %.2f -> %.2f", xBefore, xAfterAttract)
	}

	// ZapWithKnockback eliminates targetID and pushes nearID outward (+X).
	var xPreZap float64
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(nearID)
		xPreZap = w.Agents[idx].X
	})
	zID, lbl, knocked, okZap := e.ZapWithKnockback(200, 200, 40, 2.5, targetID)
	if !okZap || zID != targetID || lbl != "Zapped" || knocked < 1 {
		t.Fatalf("ZapWithKnockback = (%d, %q, knocked=%d, ok=%v)", zID, lbl, knocked, okZap)
	}
	var xPostZap float64
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(nearID)
		xPostZap = w.Agents[idx].X
	})
	if xPostZap <= xPreZap {
		t.Fatalf("zap knockback did not push bystander outward: %.2f -> %.2f", xPreZap, xPostZap)
	}
}

func TestBarrierPlacementPhysicsEraseAndClone(t *testing.T) {
	e, err := NewEngine(Config{Seed: 55, Bounds: 600, MaxAgents: 50, TicksPerDay: 120}, &godToolTestModule{id: ModuleNatural})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	bID, ok := e.AddBarrierAt(300, 300, 18)
	if !ok || bID <= 0 {
		t.Fatalf("AddBarrierAt failed: (%d, %v)", bID, ok)
	}
	// Overlapping post within 0.85*radius is rejected cleanly.
	if _, dup := e.AddBarrierAt(304, 302, 18); dup {
		t.Fatal("duplicate overlapping barrier should be rejected")
	}

	// Place an agent inside the barrier moving left (-VX): StepTick must push it out and bounce VX.
	agID, _, spawned := e.SpawnAt(296, 300, 0)
	if !spawned {
		t.Fatal("SpawnAt failed")
	}
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(agID)
		w.Agents[idx].VX = -2.0
		w.Agents[idx].Size = 1.0
	})
	e.StepTick()
	e.View(func(w *World, _ Module) {
		idx, _ := w.Find(agID)
		ag := &w.Agents[idx]
		d := math.Hypot(ag.X-300, ag.Y-300)
		wantMin := 18.0 + 7.0 + ag.Size*3.0 - 1e-4
		if d < wantMin {
			t.Fatalf("agent stayed inside barrier after StepTick: dist=%.2f < want %.2f", d, wantMin)
		}
		cloned := w.Clone()
		if len(cloned.Barriers) != 1 || cloned.Barriers[0].ID != bID {
			t.Fatalf("World.Clone did not preserve barriers: %+v", cloned.Barriers)
		}
	})

	if removed := e.EraseBarriersAt(305, 300, 12); removed != 1 {
		t.Fatalf("EraseBarriersAt removed %d, want 1", removed)
	}
	e.AddBarrierAt(150, 150, 16)
	e.AddBarrierAt(220, 220, 16)
	if cleared := e.ClearBarriers(); cleared != 2 {
		t.Fatalf("ClearBarriers = %d, want 2", cleared)
	}
}
