package ui

import (
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

func TestBuiltinChallengesAndBudgetSpending(t *testing.T) {
	all := BuiltinChallenges()
	if len(all) != 4 {
		t.Fatalf("len(BuiltinChallenges) = %d, want 4", len(all))
	}
	app := NewApp()
	for _, c := range all {
		app.loadChallenge(c)
		if app.playing {
			t.Fatalf("loadChallenge(%q) should stay paused", c.ID)
		}
		if !app.sides[0].challenge.Active || app.sides[0].challenge.Rule.ID != c.ID {
			t.Fatalf("challenge %q did not activate cleanly", c.ID)
		}
	}

	var cs ChallengeState
	cs.Start(storage.ChallengeRule{
		Name:        "Budget Test",
		GoalKind:    "survive_pop",
		TargetDay:   10,
		FoodBudget:  2,
		SpawnBudget: 0,
		ZapBudget:   -1,
	})
	if !cs.CanSpend(engine.ToolDropFood) || !cs.TrySpend(engine.ToolDropFood) || !cs.TrySpend(engine.ToolDropFood) {
		t.Fatal("first 2 food spends should succeed")
	}
	if cs.CanSpend(engine.ToolDropFood) || cs.TrySpend(engine.ToolDropFood) {
		t.Fatal("3rd food spend should be rejected when budget=2")
	}
	if cs.CanSpend(engine.ToolSpawn) || cs.TrySpend(engine.ToolSpawn) {
		t.Fatal("spawn spend should be rejected when budget=0")
	}
	for i := 0; i < 5; i++ {
		if !cs.TrySpend(engine.ToolZap) {
			t.Fatal("unlimited (-1) zap budget should never exhaust")
		}
	}
}

func TestChallengeEvaluateWinAndLossModes(t *testing.T) {
	// 1. keep_faction_alive: survives through TargetDay -> Win; extinction -> Loss.
	var csKeep ChallengeState
	csKeep.Start(storage.ChallengeRule{
		Name: "Save Doves", GoalKind: "keep_faction_alive", FactionKey: "dove", Threshold: 1, TargetDay: 10,
	})
	w := engine.NewWorld(800, 300, engine.NewRNG(1))
	w.Day = 10
	w.Tick = 3000
	res, won, _ := csKeep.Evaluate(w, []FactionSlice{{Key: "hawk", Label: "Hawks", Count: 5}, {Key: "dove", Label: "Doves", Count: 3}})
	if !res || !won {
		t.Fatalf("keep_faction_alive at TargetDay = (%v, %v), want (true, true)", res, won)
	}

	csKeep.Start(csKeep.Rule)
	w.Day = 4
	res, won, reason := csKeep.Evaluate(w, []FactionSlice{{Key: "hawk", Label: "Hawks", Count: 8}, {Key: "dove", Label: "Doves", Count: 0}})
	if !res || won || !strings.Contains(reason, "extinct") {
		t.Fatalf("keep_faction_alive extinction = (%v, %v, %q)", res, won, reason)
	}

	// 2. speed_record: immediate win once threshold reached; loss at TargetDay if missed.
	var csSpd ChallengeState
	csSpd.Start(storage.ChallengeRule{Name: "Sprinter", GoalKind: "speed_record", Threshold: 2.1, TargetDay: 10})
	w.AddAgent(engine.Agent{Alive: true, Speed: 2.15})
	w.Day = 6
	if res, won, _ := csSpd.Evaluate(w, nil); !res || !won {
		t.Fatalf("speed_record hit = (%v, %v), want (true, true)", res, won)
	}
	csSpd.Start(csSpd.Rule)
	w.Agents[0].Speed = 1.8
	w.Day = 10
	if res, won, _ := csSpd.Evaluate(w, nil); !res || won {
		t.Fatalf("speed_record miss at TargetDay = (%v, %v), want (true, false)", res, won)
	}

	// 3. keep_infected_below: immediate loss on breach; win on TargetDay containment.
	var csEpi ChallengeState
	csEpi.Start(storage.ChallengeRule{Name: "Contain", GoalKind: "keep_infected_below", Threshold: 0.30, TargetDay: 10})
	wEpi := engine.NewWorld(800, 300, engine.NewRNG(2))
	wEpi.Day = 3
	wEpi.Tick = 100
	for i := 0; i < 10; i++ {
		st := 0
		if i < 4 {
			st = 2 // 40% > 30%
		}
		wEpi.AddAgent(engine.Agent{Alive: true, InfectionState: st})
	}
	if res, won, _ := csEpi.Evaluate(wEpi, nil); !res || won {
		t.Fatalf("keep_infected_below breach = (%v, %v), want (true, false)", res, won)
	}
	csEpi.Start(csEpi.Rule)
	wEpi.Agents[3].InfectionState = 3 // 30% <= 30%
	wEpi.Day = 10
	if res, won, _ := csEpi.Evaluate(wEpi, nil); !res || !won {
		t.Fatalf("keep_infected_below contained = (%v, %v), want (true, true)", res, won)
	}

	// 4. faction_majority: resolves at TargetDay.
	var csMaj ChallengeState
	csMaj.Start(storage.ChallengeRule{Name: "Coop", GoalKind: "faction_majority", FactionKey: "coop", Threshold: 0.60, TargetDay: 10})
	w.Day = 10
	if res, won, _ := csMaj.Evaluate(w, []FactionSlice{{Key: "coop", Label: "Cooperators", Count: 7}, {Key: "defect", Label: "Defectors", Count: 3}}); !res || !won {
		t.Fatalf("faction_majority 70%% = (%v, %v), want (true, true)", res, won)
	}
}

func TestComputeMVPDeterministic(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(3))
	w.AddAgent(engine.Agent{ID: 10, AgeDays: 5, Offspring: 2, Speed: 1.5})
	w.AddAgent(engine.Agent{ID: 4, AgeDays: 5, Offspring: 2, Speed: 1.5})
	deadIdx := w.AddAgent(engine.Agent{ID: 1, AgeDays: 20, Offspring: 10, Speed: 3.0})
	w.Agents[deadIdx].Alive = false // dead ignored

	mvp := ComputeMVP(w)
	if !mvp.Found || mvp.ID != 4 {
		t.Fatalf("ComputeMVP = %+v, want ID 4 (tie-break smaller ID, ignoring dead)", mvp)
	}
}
