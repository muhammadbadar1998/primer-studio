package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestRPSPayoffMatrix(t *testing.T) {
	m := NewRPS()
	want := map[[2]int]float64{
		{MorphRock, MorphRock}:         0,
		{MorphRock, MorphPaper}:        -1,
		{MorphRock, MorphScissors}:     1,
		{MorphPaper, MorphRock}:        1,
		{MorphPaper, MorphPaper}:       0,
		{MorphPaper, MorphScissors}:    -1,
		{MorphScissors, MorphRock}:     -1,
		{MorphScissors, MorphPaper}:    1,
		{MorphScissors, MorphScissors}: 0,
	}
	for key, value := range want {
		if got := m.payoff(key[0], key[1]); got != value {
			t.Fatalf("payoff(%d,%d)=%v want %v", key[0], key[1], got, value)
		}
	}
}

func TestRPSSimplexProjection(t *testing.T) {
	h := math.Sqrt(3) / 2
	cases := []struct {
		r, p, s float64
		x, y    float64
	}{
		{1, 0, 0, 0.5, 0},
		{0, 1, 0, 0, h},
		{0, 0, 1, 1, h},
		{1.0 / 3, 1.0 / 3, 1.0 / 3, 0.5, 2 * h / 3},
	}
	for _, c := range cases {
		x, y := SimplexPoint(c.r, c.p, c.s)
		if math.Abs(x-c.x) > 1e-12 || math.Abs(y-c.y) > 1e-12 {
			t.Fatalf("SimplexPoint(%v,%v,%v)=(%v,%v) want (%v,%v)", c.r, c.p, c.s, x, y, c.x, c.y)
		}
	}
	if s := 1.0/3 + 1.0/3 + 1.0/3; math.Abs(s-1) > 1e-12 {
		t.Fatal("shares do not sum to 1")
	}
}

func TestRPSPartnerSelection(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(2))
	a := engine.Agent{X: 100, Y: 100, Size: 1, Speed: 1, Alive: true}
	near := engine.Agent{X: 110, Y: 100, Size: 1, Speed: 1, Alive: true}
	far := engine.Agent{X: 300, Y: 300, Size: 1, Speed: 1, Alive: true}
	w.AddAgent(a)
	w.AddAgent(near)
	w.AddAgent(far)
	w.RebuildGrids()
	m := NewRPS()
	partner, ok := m.choosePartner(w, &w.Agents[0], "spatial", 40)
	if !ok || partner != w.Agents[1].ID {
		t.Fatalf("spatial partner %d/%v, want nearest", partner, ok)
	}
	for i := 0; i < 30; i++ {
		partner, ok := m.choosePartner(w, &w.Agents[0], "well_mixed", 0)
		if !ok || partner == w.Agents[0].ID {
			t.Fatal("well-mixed partner invalid")
		}
	}
}

func TestRPSMutation(t *testing.T) {
	m := NewRPS()
	m.params["mutation_rate"] = 1.0
	a := engine.Agent{Morph: MorphRock}
	m.mutate(&a, engine.NewRNG(1))
	if a.Morph < 0 || a.Morph > 2 {
		t.Fatal("mutation produced an invalid morph")
	}
}

func TestRPSDeterministicAndInvariants(t *testing.T) {
	e1, _ := engine.NewEngine(engine.Config{Seed: 44, TicksPerDay: 60, Bounds: 500}, NewRPS())
	e2, _ := engine.NewEngine(engine.Config{Seed: 44, TicksPerDay: 60, Bounds: 500}, NewRPS())
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	var tel engine.Telemetry
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("RPS diverged for equal seeds")
	}
	tel = e1.Telemetry()
	r, _ := tel.Value("p_rock")
	p, _ := tel.Value("p_paper")
	s, _ := tel.Value("p_scissors")
	if math.Abs(r+p+s-1) > 1e-9 {
		t.Fatalf("morph shares sum to %v", r+p+s)
	}
	if e1.Population() > 1000 {
		t.Fatal("population exceeded the cap")
	}
}

func TestRPSWellMixedDiffersFromSpatial(t *testing.T) {
	mixed := NewRPS()
	_ = mixed.SetParams(engine.Params{"mode": "well_mixed"})
	spatial := NewRPS()
	_ = spatial.SetParams(engine.Params{"mode": "spatial"})
	em, _ := engine.NewEngine(engine.Config{Seed: 77, TicksPerDay: 60, Bounds: 500}, mixed)
	es, _ := engine.NewEngine(engine.Config{Seed: 77, TicksPerDay: 60, Bounds: 500}, spatial)
	for i := 0; i < 4; i++ {
		em.StepDay()
		es.StepDay()
	}
	var sm, ss [32]byte
	em.View(func(w *engine.World, _ engine.Module) { sm = w.Signature() })
	es.View(func(w *engine.World, _ engine.Module) { ss = w.Signature() })
	if sm == ss {
		t.Fatal("well-mixed and spatial modes produced identical trajectories")
	}
}
