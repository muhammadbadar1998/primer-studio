package engine

import (
	"testing"
)

type testModule struct {
	params Params
	rng    *RNG
}

func (m *testModule) ID() ModuleID { return "test" }
func (m *testModule) Info() ModuleInfo {
	return ModuleInfo{ID: m.ID(), Name: "Test", Short: "Test"}
}
func (m *testModule) ParamSpecs() []ParamSpec {
	return []ParamSpec{
		{Key: "rate", Label: "Rate", Kind: ParamFloat, Min: 0, Max: 10, Default: 1.0, Apply: ApplyLive},
		{Key: "seed_only", Label: "Seed only", Kind: ParamInt, Min: 0, Max: 10, Default: 0, Apply: ApplyRestart},
	}
}
func (m *testModule) DefaultParams() Params { return DefaultsOf(m.ParamSpecs()) }
func (m *testModule) Params() Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return CloneParams(m.params)
}
func (m *testModule) SetParams(p Params) error {
	if err := ValidateParams(m.ParamSpecs(), p); err != nil {
		return err
	}
	m.params = Merge(m.DefaultParams(), p)
	return nil
}
func (m *testModule) Clone() Module {
	out := &testModule{params: m.Params()}
	return out
}
func (m *testModule) Init(w *World) {
	m.rng = w.RNG
	for i := 0; i < 12; i++ {
		w.AddAgent(Agent{
			X:      w.RNG.Float64() * w.Bounds,
			Y:      w.RNG.Float64() * w.Bounds,
			Energy: 5,
			Food:   1,
		})
	}
}
func (m *testModule) BeginDay(w *World) {
	for i := 0; i < 4; i++ {
		w.AddFood(FoodItem{X: w.RNG.Float64() * w.Bounds, Y: w.RNG.Float64() * w.Bounds, Amount: 1})
	}
}
func (m *testModule) Step(w *World) {
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		a.X += w.RNG.Range(-2, 2)
		a.Y += w.RNG.Range(-2, 2)
		if a.X < 0 {
			a.X = 0
		}
		if a.X > w.Bounds {
			a.X = w.Bounds
		}
		if a.Y < 0 {
			a.Y = 0
		}
		if a.Y > w.Bounds {
			a.Y = w.Bounds
		}
	}
}
func (m *testModule) EndDay(w *World) {
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Alive && w.RNG.Chance(0.02) {
			a.Alive = false
			w.DiedToday++
		}
	}
}
func (m *testModule) Telemetry(w *World) Telemetry {
	t := Telemetry{Population: w.AliveCount()}
	t.AddGroup("alive", "Alive", w.AliveCount())
	return t
}
func (m *testModule) Charts() []ChartSpec {
	return []ChartSpec{{Kind: ChartPopulation, Title: "Population"}}
}
func (m *testModule) Formulas() []FormulaLine { return nil }
func (m *testModule) DescribeAgent(w *World, a *Agent) AgentInfo {
	return AgentInfo{Title: "Agent", Fields: []InfoField{{Label: "ID", Value: "x"}}}
}
func (m *testModule) Visual(w *World, a *Agent) AgentVisual {
	return AgentVisual{Role: RolePrimary}
}
func (m *testModule) Overlays(w *World) []Overlay { return nil }

func newTestEngine(t *testing.T, seed int64) *Engine {
	t.Helper()
	e, err := NewEngine(Config{Seed: seed, TicksPerDay: 30, Bounds: 200}, &testModule{})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestDeterminismSameSeed(t *testing.T) {
	a := newTestEngine(t, 42)
	b := newTestEngine(t, 42)
	for i := 0; i < 4; i++ {
		a.StepDay()
		b.StepDay()
	}
	var sa, sb [32]byte
	a.View(func(w *World, _ Module) { sa = w.Signature() })
	b.View(func(w *World, _ Module) { sb = w.Signature() })
	if sa != sb {
		t.Fatal("engines with the same seed diverged")
	}
	c := newTestEngine(t, 43)
	for i := 0; i < 4; i++ {
		c.StepDay()
	}
	var sc [32]byte
	c.View(func(w *World, _ Module) { sc = w.Signature() })
	if sc == sa {
		t.Fatal("different seeds produced identical worlds")
	}
}

func TestFixedTickFrameIndependence(t *testing.T) {
	a := newTestEngine(t, 7)
	b := newTestEngine(t, 7)
	for i := 0; i < 6; i++ {
		a.StepTick()
	}
	if got := b.Advance(0.1, 1); got != 6 {
		t.Fatalf("Advance executed %d ticks, want 6", got)
	}
	var sa, sb [32]byte
	a.View(func(w *World, _ Module) { sa = w.Signature() })
	b.View(func(w *World, _ Module) { sb = w.Signature() })
	if sa != sb {
		t.Fatal("frame timing changed the simulation")
	}
}

func TestBranchReproducesUninterruptedRun(t *testing.T) {
	full := newTestEngine(t, 11)
	for i := 0; i < 3; i++ {
		full.StepDay()
	}
	branch, err := full.BranchAt(0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		branch.StepDay()
	}
	var sf, sb [32]byte
	full.View(func(w *World, _ Module) { sf = w.Signature() })
	branch.View(func(w *World, _ Module) { sb = w.Signature() })
	if sf != sb {
		t.Fatal("branch did not reproduce the uninterrupted run")
	}
	if branch.Playing() {
		t.Fatal("branch must start paused")
	}
}

func TestHistoryAndTelemetryCaps(t *testing.T) {
	h := NewHistory()
	h.MaxSnapshots = 3
	h.MaxTelemetry = 2
	for i := 0; i < 5; i++ {
		h.AddSnapshot(Snapshot{Day: i})
		h.AddTelemetry(Telemetry{Day: i})
	}
	if len(h.Snapshots) != 3 || h.Snapshots[0].Day != 2 {
		t.Fatalf("snapshot cap kept %+v", h.SnapshotDays())
	}
	if len(h.Telemetry) != 2 || h.Telemetry[0].Day != 3 {
		t.Fatalf("telemetry cap kept %+v", h.TelemetryDays())
	}
	if _, ok := h.SnapshotAt(4); !ok {
		t.Fatal("latest snapshot missing")
	}
	if _, ok := h.SnapshotAt(1); ok {
		t.Fatal("evicted snapshot still present")
	}
}

func TestSetParamsRestart(t *testing.T) {
	e := newTestEngine(t, 5)
	e.StepDay()
	day := e.Day()
	if err := e.SetParams(Params{"rate": 2.0}); err != nil {
		t.Fatal(err)
	}
	if e.Day() != day {
		t.Fatal("live parameter reset the engine")
	}
	if err := e.SetParams(Params{"seed_only": 4}); err != nil {
		t.Fatal(err)
	}
	if e.Day() != 0 {
		t.Fatalf("restart parameter did not reset: day=%d", e.Day())
	}
	if err := e.SetParams(Params{"bogus": 1}); err == nil {
		t.Fatal("unknown parameter accepted")
	}
}
