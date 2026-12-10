package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestHawkDovePayoffs(t *testing.T) {
	m := NewHawkDove()
	cases := []struct {
		a, b         bool
		wantA, wantB float64
	}{
		{true, false, 1.5, 0.5},
		{false, true, 0.5, 1.5},
		{true, true, -0.5, -0.5},
		{false, false, 1, 1},
	}
	for _, c := range cases {
		a, b := m.Payoffs(c.a, c.b)
		if math.Abs(a-c.wantA) > 1e-12 || math.Abs(b-c.wantB) > 1e-12 {
			t.Fatalf("payoffs(%v,%v) = %v,%v want %v,%v", c.a, c.b, a, b, c.wantA, c.wantB)
		}
	}
}

func TestHawkDoveESSMatchesMatrixNotVC(t *testing.T) {
	m := NewHawkDove()
	if got := m.MatrixESS(); math.Abs(got-1.0/3.0) > 1e-12 {
		t.Fatalf("matrix ESS %v, want 1/3", got)
	}
	if got := m.ClassicESS(); math.Abs(got-2.0/3.0) > 1e-12 {
		t.Fatalf("V/C reference %v, want 2/3", got)
	}
	if math.Abs(m.MatrixESS()-m.ClassicESS()) < 1e-6 {
		t.Fatal("the two equilibria were silently collapsed")
	}
	_ = m.SetParams(engine.Params{"v": 3.0, "c": 2.0, "steal_share": 0.5})
	if got := m.MatrixESS(); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("matrix ESS with V>=C = %v, want 0.5", got)
	}
	if got := m.ClassicESS(); got != 1 {
		t.Fatalf("V/C reference with V>=C = %v, want 1", got)
	}
}

func TestHawkDoveLoneTake(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(3))
	m := NewHawkDove()
	m.Init(w)
	for i := 1; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	a := &w.Agents[0]
	a.X, a.Y = 100, 100
	w.Foods = nil
	w.RebuildFoodIndex()
	w.AddFood(engine.FoodItem{ID: 1, X: 100, Y: 100, Amount: 2, Kind: engine.FoodPair})
	w.NextFoodID = 1
	w.RebuildFoodIndex()
	w.RebuildGrids()
	w.TickInDay = int(0.9 * float64(w.TicksPerDay))
	a.ClaimFood = 1
	w.Foods[0].ClaimA = a.ID
	m.Step(w)
	if math.Abs(a.Food-1.0) > 1e-9 {
		t.Fatalf("lone forager food = %v, want 1", a.Food)
	}
	if w.Foods[0].Amount != 1 {
		t.Fatalf("pair amount = %v, want 1 remaining", w.Foods[0].Amount)
	}
}

func TestHawkDoveContestResolvesOnce(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(4))
	m := NewHawkDove()
	m.Init(w)
	for i := 2; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	a, b := &w.Agents[0], &w.Agents[1]
	a.Strategy, b.Strategy = 0, 1
	a.X, a.Y, b.X, b.Y = 100, 100, 103, 100
	w.Foods = nil
	w.RebuildFoodIndex()
	w.AddFood(engine.FoodItem{X: 100, Y: 100, Amount: 2, Kind: engine.FoodPair})
	w.NextFoodID = 1
	w.RebuildFoodIndex()
	w.RebuildGrids()
	a.ClaimFood, b.ClaimFood = 1, 1
	w.Foods[0].ClaimA, w.Foods[0].ClaimB = a.ID, b.ID
	m.Step(w)
	if math.Abs(a.Food-1.5) > 1e-9 || math.Abs(b.Food-0.5) > 1e-9 {
		t.Fatalf("contest payoffs = %v,%v", a.Food, b.Food)
	}
	if !w.Foods[0].Resolved {
		t.Fatal("pair not resolved")
	}
	m.Step(w)
	if math.Abs(a.Food-1.5) > 1e-9 {
		t.Fatal("resolved pair paid twice")
	}
}

func TestHawkDoveMutationAndDeterminism(t *testing.T) {
	m := NewHawkDove()
	m.params["mutation_hawk"] = 1.0
	a := engine.Agent{Strategy: 1}
	m.mutate(&a, engine.NewRNG(1))
	if a.Strategy != 0 {
		t.Fatal("hawk mutation did not flip strategy")
	}
	e1, _ := engine.NewEngine(engine.Config{Seed: 8, TicksPerDay: 40, Bounds: 400}, NewHawkDove())
	e2, _ := engine.NewEngine(engine.Config{Seed: 8, TicksPerDay: 40, Bounds: 400}, NewHawkDove())
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("hawk-dove diverged for equal seeds")
	}
}

func TestDailyConversion(t *testing.T) {
	rng := engine.NewRNG(5)
	survived := 0
	for i := 0; i < 2000; i++ {
		if SurvivalRoll(rng, 0.5) {
			survived++
		}
	}
	if survived < 850 || survived > 1150 {
		t.Fatalf("survival at 0.5 = %d/2000", survived)
	}
	reproduced := 0
	for i := 0; i < 2000; i++ {
		if ReproductionRoll(rng, 1.5) {
			reproduced++
		}
	}
	if reproduced < 850 || reproduced > 1150 {
		t.Fatalf("reproduction at 1.5 = %d/2000", reproduced)
	}
	if !ReproductionRoll(rng, 2.0) {
		t.Fatal("score 2 did not reproduce")
	}
	if SurvivalRoll(rng, 0) {
		t.Fatal("score 0 survived")
	}
}

func TestHawkDoveMeanFoodAndChartSpec(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(9))
	m := NewHawkDove()
	m.Init(w)
	for i := 2; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	a, b := &w.Agents[0], &w.Agents[1]
	a.Strategy, b.Strategy = 1, 1
	f := &engine.FoodItem{X: 100, Y: 100, Amount: 2, Kind: engine.FoodPair}
	m.resolve(w, a, b, f)
	tel := m.Telemetry(w)
	meanFood, ok := tel.Value("mean_food")
	if !ok || meanFood <= 0 {
		t.Fatalf("expected positive mean_food after contest, got %v (ok=%v)", meanFood, ok)
	}
	hasChart := false
	for _, c := range m.Charts() {
		if c.Kind == engine.ChartHawkDove {
			hasChart = true
		}
	}
	if !hasChart {
		t.Fatal("HawkDove.Charts() missing ChartHawkDove")
	}
}
