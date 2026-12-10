package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func naturalWorld(t *testing.T, seed int64) (*engine.World, *Natural) {
	t.Helper()
	w := engine.NewWorld(800, 120, engine.NewRNG(seed))
	m := NewNatural()
	m.Init(w)
	m.BeginDay(w)
	return w, m
}

func TestNaturalEnergyCostExact(t *testing.T) {
	m := NewNatural()
	p := m.Params()
	size, speed, sense := 1.2, 1.7, 80.0
	want := engine.Float(p, "c_v", 0)*size*size*size*speed*speed + engine.Float(p, "c_r", 0)*sense/100 + engine.Float(p, "c_basal", 0)*size*size
	if got := m.EnergyCost(size, speed, sense); math.Abs(got-want) > 1e-12 {
		t.Fatalf("energy cost %v, want %v", got, want)
	}
}

func TestNaturalInitAndHomeReturn(t *testing.T) {
	w, m := naturalWorld(t, 4)
	if got := w.AliveCount(); got != 80 {
		t.Fatalf("init spawned %d agents, want 80", got)
	}
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Lineage != a.ID || a.HomeX != a.X || a.HomeY != a.Y {
			t.Fatalf("agent %d not initialized with home/lineage", a.ID)
		}
	}
	for i := 1; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	a := &w.Agents[0]
	a.Food = 2
	a.X = a.HomeX
	a.Y = a.HomeY
	m.EndDay(w)
	if !a.Alive {
		t.Fatal("agent at home with food died")
	}
	if len(m.births) != 1 {
		t.Fatalf("reproduction queue %d, want 1", len(m.births))
	}
	before := w.AliveCount()
	m.BeginDay(w)
	if w.AliveCount() != before+1 {
		t.Fatal("queued offspring was not spawned")
	}
}

func TestNaturalOutsideHomeBandDies(t *testing.T) {
	w, m := naturalWorld(t, 5)
	for i := 1; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	a := &w.Agents[0]
	a.Food = 3
	a.X = a.HomeX + 200
	m.EndDay(w)
	if a.Alive {
		t.Fatal("agent far from home survived")
	}
}

func TestNaturalFoodDistributions(t *testing.T) {
	for _, mode := range []string{"uniform", "clusters", "seasonal"} {
		w := engine.NewWorld(800, 120, engine.NewRNG(9))
		m := NewNatural()
		if err := m.SetParams(engine.Params{"food_distribution": mode, "food_count": 40}); err != nil {
			t.Fatal(err)
		}
		m.Init(w)
		m.BeginDay(w)
		if len(w.Foods) == 0 {
			t.Fatalf("%s spawned no food", mode)
		}
	}
	w0 := engine.NewWorld(800, 120, engine.NewRNG(2))
	m0 := NewNatural()
	_ = m0.SetParams(engine.Params{"food_distribution": "seasonal", "food_count": 100, "season_period": 8})
	m0.Init(w0)
	m0.BeginDay(w0)
	day0 := len(w0.Foods)

	w2 := engine.NewWorld(800, 120, engine.NewRNG(3))
	w2.Day = 2
	m2 := NewNatural()
	_ = m2.SetParams(engine.Params{"food_distribution": "seasonal", "food_count": 100, "season_period": 8})
	m2.Init(w2)
	m2.BeginDay(w2)
	day2 := len(w2.Foods)
	if day0 == day2 {
		t.Fatalf("seasonal food did not vary: %d vs %d", day0, day2)
	}
}

func TestNaturalMutationHeritableAndBounded(t *testing.T) {
	w, m := naturalWorld(t, 7)
	parent := engine.Agent{Speed: 1.1, Size: 0.9, Sense: 70, HomeX: 100, HomeY: 100, Alive: true, Generation: 1}
	parent.ID = 500
	w.Agents[0] = parent
	w.Index[500] = 0
	m.births = []int{500}
	m.params["mutation_prob"] = 1.0
	m.params["mutation_speed"] = 0.3
	m.params["mutation_size"] = 0.3
	m.params["mutation_sense"] = 20.0
	before := len(w.Agents)
	m.BeginDay(w)
	if len(w.Agents) != before+1 {
		t.Fatal("offspring not created")
	}
	child := &w.Agents[len(w.Agents)-1]
	if child.Speed < engine.Float(m.params, "min_speed", 0) || child.Speed > engine.Float(m.params, "max_speed", 0) {
		t.Fatal("speed escaped bounds")
	}
	if child.Size < engine.Float(m.params, "min_size", 0) || child.Size > engine.Float(m.params, "max_size", 0) {
		t.Fatal("size escaped bounds")
	}
	if child.Generation != 2 || child.ParentID != 500 {
		t.Fatal("pedigree not recorded")
	}
}

func TestNaturalPredationRatio(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(8))
	m := NewNatural()
	m.Init(w)
	big := &w.Agents[0]
	small := &w.Agents[1]
	big.Size = 2.0
	small.Size = 0.8
	big.X, big.Y = 100, 100
	small.X, small.Y = 105, 100
	for i := 2; i < len(w.Agents); i++ {
		w.Agents[i].Alive = false
	}
	w.RebuildGrids()
	prey, ok := m.findPrey(w, big)
	if !ok || prey != small.ID {
		t.Fatalf("predation found %d/%v, want %d", prey, ok, small.ID)
	}
	big.Size = 0.9
	if _, ok := m.findPrey(w, big); ok {
		t.Fatal("predation ignored size ratio")
	}
}

func TestNaturalDeterministic(t *testing.T) {
	a, err := engine.NewEngine(engine.Config{Seed: 21, TicksPerDay: 40, Bounds: 500}, NewNatural())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := engine.NewEngine(engine.Config{Seed: 21, TicksPerDay: 40, Bounds: 500}, NewNatural())
	for i := 0; i < 3; i++ {
		a.StepDay()
		b.StepDay()
	}
	var sa, sb [32]byte
	a.View(func(w *engine.World, _ engine.Module) { sa = w.Signature() })
	b.View(func(w *engine.World, _ engine.Module) { sb = w.Signature() })
	if sa != sb {
		t.Fatal("natural selection diverged for equal seeds")
	}
}

func TestNaturalBoundsAndTelemetry(t *testing.T) {
	w, m := naturalWorld(t, 12)
	w.RebuildGrids()
	for i := 0; i < 5; i++ {
		m.Step(w)
	}
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Alive && (a.X < 0 || a.X > w.Bounds || a.Y < 0 || a.Y > w.Bounds) {
			t.Fatalf("agent out of bounds: %+v", a)
		}
	}
	tel := m.Telemetry(w)
	if tel.Population != w.AliveCount() {
		t.Fatal("telemetry population mismatch")
	}
	if _, ok := tel.Value("mean_energy"); !ok {
		t.Fatal("missing telemetry metric")
	}
	if len(tel.Histograms) != 3 {
		t.Fatal("missing histograms")
	}
}

func TestNaturalFoodDoesNotAccumulateAcrossDays(t *testing.T) {
	m := NewNatural()
	if err := m.SetParams(engine.Params{"food_count": 60}); err != nil {
		t.Fatal(err)
	}
	eng, err := engine.NewEngine(engine.Config{Seed: 31, TicksPerDay: 60, Bounds: 600}, m)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 15; i++ {
		eng.StepDay()
		eng.View(func(w *engine.World, _ engine.Module) {
			if len(w.Foods) > 60 {
				t.Fatalf("day %d food slice grew to %d (> 60)", w.Day, len(w.Foods))
			}
		})
	}
}
