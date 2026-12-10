package modules

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestModulesEmitRichInteractionEvents(t *testing.T) {
	t.Run("HawkDove", func(t *testing.T) {
		w := engine.NewWorld(400, 100, engine.NewRNG(1))
		m := NewHawkDove()
		aIdx := w.AddAgent(engine.Agent{X: 100, Y: 100, Strategy: 0})
		bIdx := w.AddAgent(engine.Agent{X: 105, Y: 100, Strategy: 0})
		f := &engine.FoodItem{X: 102, Y: 100, Amount: 2, Kind: engine.FoodPair}
		m.resolve(w, &w.Agents[aIdx], &w.Agents[bIdx], f)
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeFight {
			t.Fatalf("H vs H event = %+v, want linked OutcomeFight", got)
		}

		w.Agents[bIdx].Strategy = 1
		m.resolve(w, &w.Agents[aIdx], &w.Agents[bIdx], f)
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeSteal {
			t.Fatalf("H vs D event = %+v, want linked OutcomeSteal", got)
		}

		w.Agents[aIdx].Strategy = 1
		m.resolve(w, &w.Agents[aIdx], &w.Agents[bIdx], f)
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeShare {
			t.Fatalf("D vs D event = %+v, want linked OutcomeShare", got)
		}
	})

	t.Run("PD", func(t *testing.T) {
		w := engine.NewWorld(400, 100, engine.NewRNG(2))
		m := NewPD()
		_ = m.SetParams(engine.Params{"noise": 0.0, "rounds": 4})
		aIdx := w.AddAgent(engine.Agent{X: 200, Y: 200, HomeX: 200, HomeY: 200, Strategy: StrategyAC})
		bIdx := w.AddAgent(engine.Agent{X: 204, Y: 200, HomeX: 200, HomeY: 200, Strategy: StrategyAC})
		w.Agents[aIdx].Partner = w.Agents[bIdx].ID
		w.Agents[bIdx].Partner = w.Agents[aIdx].ID
		m.Step(w)
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeCoopMutual {
			t.Fatalf("AC vs AC event = %+v, want linked OutcomeCoopMutual", got)
		}

		w2 := engine.NewWorld(400, 100, engine.NewRNG(3))
		m2 := NewPD()
		_ = m2.SetParams(engine.Params{"noise": 0.0, "rounds": 4})
		cIdx := w2.AddAgent(engine.Agent{X: 200, Y: 200, HomeX: 200, HomeY: 200, Strategy: StrategyAD})
		dIdx := w2.AddAgent(engine.Agent{X: 204, Y: 200, HomeX: 200, HomeY: 200, Strategy: StrategyAD})
		w2.Agents[cIdx].Partner = w2.Agents[dIdx].ID
		w2.Agents[dIdx].Partner = w2.Agents[cIdx].ID
		m2.Step(w2)
		if got := w2.Events[len(w2.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeDefectMutual {
			t.Fatalf("AD vs AD event = %+v, want linked OutcomeDefectMutual", got)
		}

		grudger := engine.Agent{Strategy: StrategyGrudger, Grudge: true, Alive: true}
		if vis := m2.Visual(w2, &grudger); vis.Ring != engine.RingInfected {
			t.Fatalf("grudger with grudge ring = %v, want RingInfected", vis.Ring)
		}
	})

	t.Run("Market", func(t *testing.T) {
		w, m, buyer, seller := marketRig(t)
		if !m.execute(w, buyer, seller) {
			t.Fatal("expected trade to succeed")
		}
		buyer.Traded = true
		seller.Traded = true
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeTradeDeal {
			t.Fatalf("deal event = %+v, want linked OutcomeTradeDeal", got)
		}
		if vis := m.Visual(w, buyer); vis.Ring != engine.RingRecovered {
			t.Fatalf("traded buyer ring = %v, want RingRecovered", vis.Ring)
		}

		w2, m2, b2, s2 := marketRig(t)
		b2.WTP = 5
		b2.Bid = 5
		if m2.execute(w2, b2, s2) {
			t.Fatal("expected trade to be rejected")
		}
		b2.Traded = true
		if got := w2.Events[len(w2.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeNoDeal {
			t.Fatalf("no-deal event = %+v, want linked OutcomeNoDeal", got)
		}
		if vis := m2.Visual(w2, b2); vis.Alpha >= 1 {
			t.Fatalf("untraded buyer alpha = %v, want < 1", vis.Alpha)
		}
	})

	t.Run("Altruism", func(t *testing.T) {
		w := engine.NewWorld(400, 100, engine.NewRNG(4))
		m := NewAltruism()
		_ = m.SetParams(engine.Params{"recognition": "unconditional", "caller_risk": 0.0, "escape_chance": 1.0})
		pIdx := w.AddAgent(engine.Agent{Kind: 1, X: 100, Y: 100, Size: 1.5})
		tIdx := w.AddAgent(engine.Agent{Kind: 0, X: 104, Y: 100, TagGene: 1})
		cIdx := w.AddAgent(engine.Agent{Kind: 0, X: 115, Y: 100, AltruismGene: 1, TagGene: 1})
		w.RebuildGrids()
		m.attack(w, &w.Agents[pIdx], &w.Agents[tIdx])

		foundCall := false
		for _, ev := range w.Events {
			if ev.Kind == engine.EventCall && ev.Outcome == engine.OutcomeAlarmCall && ev.Radius > 0 {
				foundCall = true
				break
			}
		}
		if !foundCall {
			t.Fatalf("expected OutcomeAlarmCall with Radius > 0 in events: %+v", w.Events)
		}
		if vis := m.Visual(w, &w.Agents[tIdx]); vis.Ring != engine.RingQuarantine {
			t.Fatalf("warned target ring = %v, want RingQuarantine", vis.Ring)
		}
		_ = cIdx
	})

	t.Run("Epidemic", func(t *testing.T) {
		w := engine.NewWorld(400, 100, engine.NewRNG(5))
		m := NewEpidemic()
		iIdx := w.AddAgent(engine.Agent{X: 100, Y: 100, InfectionState: StateI})
		sIdx := w.AddAgent(engine.Agent{X: 110, Y: 100, InfectionState: StateS})
		m.infectFrom(w, &w.Agents[iIdx], &w.Agents[sIdx], w.Tick)
		if got := w.Events[len(w.Events)-1]; !got.HasLink || got.Outcome != engine.OutcomeInfect {
			t.Fatalf("infection event = %+v, want linked OutcomeInfect", got)
		}
	})

	t.Run("RPS", func(t *testing.T) {
		w := engine.NewWorld(400, 100, engine.NewRNG(6))
		m := NewRPS()
		_ = m.SetParams(engine.Params{"mode": "spatial", "interaction_radius": 50})
		w.AddAgent(engine.Agent{X: 100, Y: 100, Morph: MorphRock, LastInteractionTick: -100})
		w.AddAgent(engine.Agent{X: 108, Y: 100, Morph: MorphScissors, LastInteractionTick: 0})
		w.RebuildGrids()
		m.Step(w)
		found := false
		for _, ev := range w.Events {
			if ev.Outcome == engine.OutcomeDominated && ev.HasLink && ev.Role == engine.RoleSecondary {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected OutcomeDominated linked event with winner role, got %+v", w.Events)
		}
	})
}
