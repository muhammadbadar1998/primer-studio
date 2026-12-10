package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func epidemicModule(t *testing.T, params engine.Params) *Epidemic {
	t.Helper()
	m := NewEpidemic()
	if params != nil {
		if err := m.SetParams(params); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func TestEpidemicIncubationCFRRecoveryWaning(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(1))
	m := epidemicModule(t, engine.Params{"beta": 0.0})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateE, InfectiousUntil: 0, X: 100, Y: 100})
	m.Step(w)
	if w.Agents[0].InfectionState != StateI {
		t.Fatalf("exposed agent state = %d, want infectious", w.Agents[0].InfectionState)
	}

	w2 := engine.NewWorld(600, 100, engine.NewRNG(1))
	m2 := epidemicModule(t, engine.Params{"beta": 0.0, "cfr": 1.0})
	w2.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 0, X: 100, Y: 100})
	m2.Step(w2)
	if w2.Agents[0].InfectionState != StateD || w2.Agents[0].Alive {
		t.Fatal("certain CFR did not kill the agent")
	}

	w3 := engine.NewWorld(600, 100, engine.NewRNG(1))
	m3 := epidemicModule(t, engine.Params{"beta": 0.0, "cfr": 0.0})
	w3.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 0, X: 100, Y: 100})
	m3.Step(w3)
	if w3.Agents[0].InfectionState != StateR {
		t.Fatal("zero CFR did not recover the agent")
	}

	w4 := engine.NewWorld(600, 100, engine.NewRNG(1))
	m4 := epidemicModule(t, engine.Params{"beta": 0.0, "immunity_days": 1})
	w4.AddAgent(engine.Agent{Alive: true, InfectionState: StateR, InfectiousUntil: 0, X: 100, Y: 100})
	m4.Step(w4)
	if w4.Agents[0].InfectionState != StateS {
		t.Fatal("waning immunity did not return to susceptible")
	}
}

func TestEpidemicTransmissionRadiusAndQuarantine(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(2))
	m := epidemicModule(t, engine.Params{"beta": 1.0, "incubation_days": 0, "distancing": 0.0, "asymptomatic_rate": 0.0, "transmission_radius": 20.0})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectiousUntil: 10000, Symptomatic: true, X: 100, Y: 100})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateS, X: 105, Y: 100})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateS, X: 300, Y: 300})
	w.RebuildGrids()
	m.Step(w)
	if w.Agents[1].InfectionState == StateS {
		t.Fatal("near susceptible not infected with beta=1")
	}
	if w.Agents[2].InfectionState != StateS {
		t.Fatal("far susceptible infected outside the radius")
	}

	w2 := engine.NewWorld(600, 100, engine.NewRNG(2))
	m2 := epidemicModule(t, engine.Params{"beta": 1.0, "incubation_days": 0, "asymptomatic_rate": 0.0})
	w2.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectiousUntil: 10000, Symptomatic: true, Quarantined: true, X: 100, Y: 100})
	w2.AddAgent(engine.Agent{Alive: true, InfectionState: StateS, X: 105, Y: 100})
	w2.RebuildGrids()
	m2.Step(w2)
	if w2.Agents[1].InfectionState != StateS {
		t.Fatal("quarantined agent transmitted")
	}
}

func TestEpidemicVaccinationAndTravel(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(3))
	m := epidemicModule(t, engine.Params{"population": 20, "communities": 2, "initial_infected": 0, "vaccination_rate": 1.0, "bridge_rate": 1.0})
	m.Init(w)
	before := make([]int, len(w.Agents))
	for i := range w.Agents {
		before[i] = w.Agents[i].Community
	}
	m.BeginDay(w)
	for i := range w.Agents {
		if w.Agents[i].InfectionState != StateR {
			t.Fatalf("agent %d not vaccinated: state %d", i, w.Agents[i].InfectionState)
		}
		if w.Agents[i].Community == before[i] {
			t.Fatalf("agent %d did not travel", i)
		}
	}
}

func TestEpidemicR0AndTelemetry(t *testing.T) {
	if got := R0(0.5, 2, 7); math.Abs(got-7) > 1e-12 {
		t.Fatalf("R0=%v want 7", got)
	}
	w := engine.NewWorld(600, 100, engine.NewRNG(4))
	m := epidemicModule(t, engine.Params{"population": 30, "initial_infected": 3, "communities": 2})
	m.Init(w)
	tel := m.Telemetry(w)
	if tel.Epidemic == nil {
		t.Fatal("missing epidemic block")
	}
	if tel.Epidemic.Cumulative != 3 {
		t.Fatalf("cumulative = %d, want 3", tel.Epidemic.Cumulative)
	}
	if tel.Epidemic.R0 < 0 || tel.Epidemic.Rt < 0 {
		t.Fatal("negative R value")
	}
	if tel.Group("s")+tel.Group("e")+tel.Group("i")+tel.Group("r") != w.AliveCount() {
		t.Fatal("state counts do not sum to the population")
	}
}

func TestEpidemicDeathCounted(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(5))
	m := epidemicModule(t, engine.Params{"beta": 0.0, "cfr": 1.0})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 0, X: 100, Y: 100})
	m.Step(w)
	tel := m.Telemetry(w)
	if tel.Group("d") != 1 {
		t.Fatalf("dead count = %d, want 1", tel.Group("d"))
	}
}

func TestEpidemicDeterministic(t *testing.T) {
	e1, _ := engine.NewEngine(engine.Config{Seed: 61, TicksPerDay: 50, Bounds: 600}, epidemicModule(t, engine.Params{"population": 80}))
	e2, _ := engine.NewEngine(engine.Config{Seed: 61, TicksPerDay: 50, Bounds: 600}, epidemicModule(t, engine.Params{"population": 80}))
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("epidemic diverged for equal seeds")
	}
}

func TestEpidemicQuarantineSpreadsAgentsAndAges(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(8))
	m := epidemicModule(t, engine.Params{"beta": 0.4, "quarantine": true, "quarantine_delay": 0, "distancing": 0.0})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 1000, X: 100, Y: 100})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 1000, X: 110, Y: 100})
	m.Step(w)
	a, b := &w.Agents[0], &w.Agents[1]
	if !a.Quarantined || !b.Quarantined {
		t.Fatal("agents not quarantined")
	}
	if a.X == b.X && a.Y == b.Y {
		t.Fatalf("quarantined agents stacked at identical coordinates (%.1f, %.1f)", a.X, a.Y)
	}
	for i, ag := range []*engine.Agent{a, b} {
		if ag.X < w.Bounds-95 || ag.X > w.Bounds-15 || ag.Y < 15 || ag.Y > 95 {
			t.Fatalf("quarantined agent %d outside quarantine zone: (%.1f, %.1f)", i, ag.X, ag.Y)
		}
	}
	m.EndDay(w)
	if a.AgeDays != 1 || b.AgeDays != 1 {
		t.Fatalf("EndDay did not increment AgeDays: %d, %d", a.AgeDays, b.AgeDays)
	}

	r0None := m.Telemetry(w).Epidemic.R0
	_ = m.SetParams(engine.Params{"beta": 0.4, "quarantine": true, "quarantine_delay": 0, "distancing": 0.5})
	r0Half := m.Telemetry(w).Epidemic.R0
	if math.Abs(r0Half-r0None*0.5) > 1e-9 {
		t.Fatalf("distancing=0.5 R0=%v, want %v", r0Half, r0None*0.5)
	}
}

func TestEpidemicDeathCountSurvivesCompaction(t *testing.T) {
	w := engine.NewWorld(600, 100, engine.NewRNG(5))
	m := epidemicModule(t, engine.Params{"beta": 0.0, "cfr": 1.0})
	w.AddAgent(engine.Agent{Alive: true, InfectionState: StateI, InfectedTick: 0, InfectiousUntil: 0, X: 100, Y: 100})
	m.Step(w)
	if removed := w.CompactDeadAgents(); removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	tel := m.Telemetry(w)
	if tel.Group("d") != 1 || tel.Epidemic.D != 1 {
		t.Fatalf("dead count after compaction = group:%d epi:%d, want 1", tel.Group("d"), tel.Epidemic.D)
	}
}
