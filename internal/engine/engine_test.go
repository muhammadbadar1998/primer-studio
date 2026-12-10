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

func TestCompactDeadAgentsPreservesLiveOrderAndIndex(t *testing.T) {
	w := NewWorld(400, 30, NewRNG(9))
	var liveIDs []int
	var deadIDs []int
	for i := 0; i < 10; i++ {
		idx := w.AddAgent(Agent{X: float64(i * 10), Y: 20})
		id := w.Agents[idx].ID
		if i%2 == 0 {
			w.Agents[idx].Alive = false
			deadIDs = append(deadIDs, id)
		} else {
			liveIDs = append(liveIDs, id)
		}
	}
	removed := w.CompactDeadAgents()
	if removed != len(deadIDs) {
		t.Fatalf("removed = %d, want %d", removed, len(deadIDs))
	}
	if len(w.Agents) != len(liveIDs) || len(w.Index) != len(liveIDs) {
		t.Fatalf("len(Agents)=%d len(Index)=%d, want %d", len(w.Agents), len(w.Index), len(liveIDs))
	}
	for i, wantID := range liveIDs {
		if w.Agents[i].ID != wantID {
			t.Fatalf("order[%d] = %d, want %d", i, w.Agents[i].ID, wantID)
		}
		if gotIdx, ok := w.Find(wantID); !ok || gotIdx != i {
			t.Fatalf("Find(%d) = (%d, %v), want (%d, true)", wantID, gotIdx, ok, i)
		}
	}
	for _, deadID := range deadIDs {
		if _, ok := w.Find(deadID); ok {
			t.Fatalf("Find(%d) succeeded after compaction", deadID)
		}
	}
}

func TestEngineCompactsDeadAgentsAcrossDays(t *testing.T) {
	e := newTestEngine(t, 13)
	for i := 0; i < 40; i++ {
		e.StepDay()
	}
	e.View(func(w *World, _ Module) {
		alive := w.AliveCount()
		if len(w.Agents) != alive {
			t.Fatalf("len(Agents)=%d, want AliveCount=%d", len(w.Agents), alive)
		}
		if len(w.Index) != alive {
			t.Fatalf("len(Index)=%d, want AliveCount=%d", len(w.Index), alive)
		}
	})
}

func TestTurboRunsAndAllowsConcurrentReads(t *testing.T) {
	e := newTestEngine(t, 21)
	turbo := e.StartTurbo(25, nil)
	for turbo.Running() {
		e.View(func(w *World, _ Module) {
			_ = w.AliveCount()
		})
	}
	turbo.Wait()
	if e.Day() != 25 {
		t.Fatalf("turbo stopped at day %d, want 25", e.Day())
	}

	turbo2 := e.StartTurbo(5000, nil)
	turbo2.Cancel()
	turbo2.Wait()
	if turbo2.Running() {
		t.Fatal("turbo still running after Cancel+Wait")
	}
}

type accountingTestModule struct {
	testModule
}

func (m *accountingTestModule) BeginDay(w *World) {
	m.testModule.BeginDay(w)
	if w.Day > 0 {
		for k := 0; k < 2; k++ {
			w.AddAgent(Agent{X: 100 + float64(k)*10, Y: 100, Size: 1})
			w.BornToday++
		}
	}
}

func (m *accountingTestModule) EndDay(w *World) {
	killed := 0
	for i := range w.Agents {
		if w.Agents[i].Alive && killed < 3 {
			w.Agents[i].Alive = false
			w.DiedToday++
			killed++
		}
	}
}

func (m *accountingTestModule) Clone() Module {
	return &accountingTestModule{testModule: testModule{params: m.Params()}}
}

func TestLastDaySummaryCapturesDeathsBirthsAndDeterminism(t *testing.T) {
	e1, err := NewEngine(Config{Seed: 99, TicksPerDay: 20, Bounds: 800}, &accountingTestModule{})
	if err != nil {
		t.Fatal(err)
	}
	e2, err := NewEngine(Config{Seed: 99, TicksPerDay: 20, Bounds: 800}, &accountingTestModule{})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := e1.LastDaySummary(); ok {
		t.Fatal("LastDaySummary should be false before day 0 completes")
	}

	e1.StepDay()
	e2.StepDay()

	sum, ok := e1.LastDaySummary()
	if !ok {
		t.Fatal("expected LastDaySummary after StepDay")
	}
	if sum.Day != 0 || sum.Died != 3 || sum.Survived != 9 || sum.Born != 2 {
		t.Fatalf("DaySummary = %+v, want Day=0 Survived=9 Born=2 Died=3", sum)
	}
	if len(sum.Ghosts) != 3 {
		t.Fatalf("len(Ghosts) = %d, want 3", len(sum.Ghosts))
	}
	if len(sum.NewbornIDs) != 2 {
		t.Fatalf("len(NewbornIDs) = %d, want 2", len(sum.NewbornIDs))
	}

	var sig1, sig2 [32]byte
	e1.View(func(w *World, _ Module) { sig1 = w.Signature() })
	e2.View(func(w *World, _ Module) { sig2 = w.Signature() })
	if sig1 != sig2 {
		t.Fatal("world signatures diverged between identical seeded engines")
	}

	e1.Reset()
	if _, ok := e1.LastDaySummary(); ok {
		t.Fatal("Reset should clear LastDaySummary")
	}
}
