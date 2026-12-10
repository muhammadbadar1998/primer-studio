package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestPDActionsTableDriven(t *testing.T) {
	m := NewPD()
	rng := engine.NewRNG(1)
	cases := []struct {
		name       string
		strategy   int
		lastOwn    int
		lastOpp    int
		grudge     bool
		lastPayoff float64
		round      int
		want       int
	}{
		{"AC", StrategyAC, ActionDefect, ActionDefect, true, 0, 3, ActionCooperate},
		{"AD", StrategyAD, ActionCooperate, ActionCooperate, false, 2, 0, ActionDefect},
		{"TFT first", StrategyTFT, 0, 0, false, 0, 0, ActionCooperate},
		{"TFT mirrors defect", StrategyTFT, ActionCooperate, ActionDefect, false, 0, 2, ActionDefect},
		{"TFT mirrors coop", StrategyTFT, ActionDefect, ActionCooperate, false, 0, 2, ActionCooperate},
		{"Grudger clean", StrategyGrudger, 0, 0, false, 0, 2, ActionCooperate},
		{"Grudger burned", StrategyGrudger, 0, 0, true, 0, 2, ActionDefect},
		{"Pavlov win repeats", StrategyPavlov, ActionDefect, ActionCooperate, false, 2, 1, ActionDefect},
		{"Pavlov loss switches", StrategyPavlov, ActionDefect, ActionDefect, false, 0, 1, ActionCooperate},
	}
	for _, c := range cases {
		if got := m.Action(c.strategy, c.lastOwn, c.lastOpp, c.grudge, c.lastPayoff, c.round, rng); got != c.want {
			t.Fatalf("%s: action=%d want %d", c.name, got, c.want)
		}
	}
	m.params["forgiveness"] = 1.0
	if got := m.Action(StrategyGTFT, 0, ActionDefect, false, 0, 2, rng); got != ActionCooperate {
		t.Fatal("GTFT did not forgive")
	}
	m.params["forgiveness"] = 0.0
	if got := m.Action(StrategyGTFT, 0, ActionDefect, false, 0, 2, rng); got != ActionDefect {
		t.Fatal("GTFT forgave with zero forgiveness")
	}
}

func TestPDPlayRoundPayoffs(t *testing.T) {
	m := NewPD()
	m.params["noise"] = 0.0
	w := engine.NewWorld(400, 100, engine.NewRNG(1))
	a := engine.Agent{ID: 1, Strategy: StrategyAC, Alive: true}
	b := engine.Agent{ID: 2, Strategy: StrategyAC, Alive: true}
	w.AddAgent(a)
	w.AddAgent(b)
	a2 := &w.Agents[0]
	b2 := &w.Agents[1]
	for r := 0; r < 6; r++ {
		m.PlayRound(w, a2, b2, r)
	}
	if math.Abs(a2.Food-9) > 1e-9 || math.Abs(b2.Food-9) > 1e-9 {
		t.Fatalf("AC/AC payoffs %v,%v want 9,9", a2.Food, b2.Food)
	}
	if math.Abs(a2.DailyPayoff-9) > 1e-9 {
		t.Fatal("daily payoff not accumulated")
	}
}

func TestPDPairingReciprocalAndMemory(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(2))
	m := NewPD()
	for i := 1; i <= 4; i++ {
		w.AddAgent(engine.Agent{X: 100 + float64(i), Y: 100, Size: 1, Speed: 1, Alive: true, Strategy: StrategyTFT})
	}
	w.Agents[0].MemoryPartner = w.Agents[1].ID
	w.Agents[1].MemoryPartner = w.Agents[0].ID
	m.BeginDay(w)
	if w.Agents[0].Partner != w.Agents[1].ID || w.Agents[1].Partner != w.Agents[0].ID {
		t.Fatal("memory pairing was not retained")
	}
	for i := range w.Agents {
		if a := &w.Agents[i]; a.Partner != 0 {
			pi, ok := w.Find(a.Partner)
			if !ok || w.Agents[pi].Partner != a.ID {
				t.Fatalf("pairing not reciprocal for %d", a.ID)
			}
		}
	}
}

func TestPDMutationUsesEnabledStrategies(t *testing.T) {
	m := NewPD()
	_ = m.SetParams(engine.Params{"enable_ac": false, "enable_ad": false, "enable_tft": false, "enable_gtft": false, "enable_grudger": false, "enable_pavlov": true, "enable_random": true})
	m.params["strategy_mutation"] = 1.0
	for i := 0; i < 20; i++ {
		a := engine.Agent{Strategy: StrategyAC}
		m.mutate(&a, engine.NewRNG(int64(i)))
		if a.Strategy != StrategyPavlov && a.Strategy != StrategyRandom {
			t.Fatalf("mutation chose disabled strategy %d", a.Strategy)
		}
	}
}

func TestPDDeterministic(t *testing.T) {
	e1, _ := engine.NewEngine(engine.Config{Seed: 31, TicksPerDay: 60, Bounds: 500}, NewPD())
	e2, _ := engine.NewEngine(engine.Config{Seed: 31, TicksPerDay: 60, Bounds: 500}, NewPD())
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("PD diverged for equal seeds")
	}
}

func TestPDEndDayNormalizesByRounds(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(19))
	m := NewPD()
	_ = m.SetParams(engine.Params{"rounds": 6})
	for i := 0; i < 400; i++ {
		w.AddAgent(engine.Agent{Alive: true, Food: 3.0}) // 3.0 / 6 rounds = 0.5
	}
	m.EndDay(w)
	if len(m.births) != 0 {
		t.Fatalf("mutual defectors reproduced across 6 rounds: births=%d", len(m.births))
	}
	survived := w.AliveCount()
	if survived < 140 || survived > 260 {
		t.Fatalf("expected ~50%% survival at normalized score 0.5, got %d/400", survived)
	}

	w2 := engine.NewWorld(400, 100, engine.NewRNG(20))
	m2 := NewPD()
	_ = m2.SetParams(engine.Params{"rounds": 6})
	for i := 0; i < 100; i++ {
		w2.AddAgent(engine.Agent{Alive: true, Food: 9.0}) // 9.0 / 6 rounds = 1.5
	}
	m2.EndDay(w2)
	if w2.AliveCount() != 100 {
		t.Fatalf("cooperators died at normalized score 1.5: alive=%d/100", w2.AliveCount())
	}
}
