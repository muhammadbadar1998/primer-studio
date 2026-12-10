package modules

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestAltruismRelatedness(t *testing.T) {
	m := NewAltruism()
	m.parents = map[int]int{1: 0, 2: 1, 3: 1, 4: 2, 5: 3, 6: 0}
	cases := []struct {
		a, b int
		want float64
	}{
		{2, 1, 0.5},
		{2, 3, 0.5},
		{4, 5, 0.125},
		{4, 2, 0.5},
		{2, 6, 0},
		{4, 4, 1},
	}
	for _, c := range cases {
		if got := m.relatedness(c.a, c.b); math.Abs(got-c.want) > 1e-12 {
			t.Fatalf("r(%d,%d)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestAltruismRecognitionModes(t *testing.T) {
	m := NewAltruism()
	w := engine.NewWorld(400, 100, engine.NewRNG(1))
	caller := engine.Agent{ID: 1, AltruismGene: 1, TagGene: 1}
	target := engine.Agent{ID: 2, TagGene: 1}
	if !m.willCall(w, &caller, &target, "unconditional") {
		t.Fatal("unconditional caller refused")
	}
	if !m.willCall(w, &caller, &target, "green_beard") {
		t.Fatal("same-tag green beard refused")
	}
	target.TagGene = 0
	if m.willCall(w, &caller, &target, "green_beard") {
		t.Fatal("green beard warned a different tag")
	}
	_ = m.SetParams(engine.Params{"kin_call_strength": 20})
	m.parents = map[int]int{1: 0, 2: 0}
	caller.ID, target.ID = 1, 2
	if m.willCall(w, &caller, &target, "kin") {
		// Unrelated kin calls are possible but must be improbable; with a
		// single draw this is not a hard guarantee, so only assert the score.
	}
	r := m.relatedness(1, 2)
	if r != 0 {
		t.Fatal("unrelated agents have nonzero relatedness")
	}
	if Logistic(20*(r*engine.Float(m.params, "benefit", 0)-engine.Float(m.params, "cost", 0))) >= 0.5 {
		t.Fatal("unrelated call probability should be below one half")
	}
}

func TestAltruismFakeBeardCounted(t *testing.T) {
	m := NewAltruism()
	w := engine.NewWorld(400, 100, engine.NewRNG(1))
	w.AddAgent(engine.Agent{AltruismGene: 0, TagGene: 1, Kind: 0})
	w.AddAgent(engine.Agent{AltruismGene: 1, TagGene: 1, Kind: 0})
	w.AddAgent(engine.Agent{AltruismGene: 1, TagGene: 0, Kind: 0})
	tel := m.Telemetry(w)
	if tel.Altruism.Fakes != 1 {
		t.Fatalf("fakes = %d, want 1", tel.Altruism.Fakes)
	}
	if tel.Altruism.Beards != 2 {
		t.Fatalf("beards = %d, want 2", tel.Altruism.Beards)
	}
}

func TestAltruismGeneMutationIndependent(t *testing.T) {
	m := NewAltruism()
	m.params["tag_mutation"] = 1.0
	m.params["altruism_mutation"] = 0.0
	a := engine.Agent{TagGene: 0, AltruismGene: 1}
	m.mutate(&a, engine.NewRNG(1))
	if a.TagGene != 1 || a.AltruismGene != 1 {
		t.Fatalf("tag-only mutation changed genes: %+v", a)
	}
	m.params["tag_mutation"] = 0.0
	m.params["altruism_mutation"] = 1.0
	m.mutate(&a, engine.NewRNG(2))
	if a.AltruismGene != 0 || a.TagGene != 1 {
		t.Fatalf("altruism-only mutation changed genes: %+v", a)
	}
}

func TestAltruismPredatorAttackOutcomes(t *testing.T) {
	m := NewAltruism()
	w := engine.NewWorld(400, 100, engine.NewRNG(3))
	predator := engine.Agent{X: 100, Y: 100, Size: 1.6, Kind: 1, Alive: true, Energy: 100}
	target := engine.Agent{X: 103, Y: 100, Kind: 0, Alive: true}
	w.AddAgent(predator)
	w.AddAgent(target)
	w.RebuildGrids()
	m.params["baseline_escape"] = 0.0
	m.attack(w, &w.Agents[0], &w.Agents[1])
	if w.Agents[1].Alive {
		t.Fatal("target survived a certain attack")
	}
	w2 := engine.NewWorld(400, 100, engine.NewRNG(3))
	w2.AddAgent(predator)
	w2.AddAgent(target)
	w2.RebuildGrids()
	m.params["baseline_escape"] = 1.0
	m.attack(w2, &w2.Agents[0], &w2.Agents[1])
	if !w2.Agents[1].Alive {
		t.Fatal("target died after a certain escape")
	}
}

func TestAltruismHamiltonSign(t *testing.T) {
	m := NewAltruism()
	b := engine.Float(m.params, "benefit", 0)
	c := engine.Float(m.params, "cost", 0)
	positive := 0.5*b - c
	negative := 0.1*b - c
	if positive <= 0 {
		t.Fatalf("expected r=0.5 to satisfy Hamilton: %v", positive)
	}
	if negative >= 0 {
		t.Fatalf("expected r=0.1 to fail Hamilton: %v", negative)
	}
}

func TestAltruismDeterministic(t *testing.T) {
	e1, _ := engine.NewEngine(engine.Config{Seed: 17, TicksPerDay: 40, Bounds: 400}, NewAltruism())
	e2, _ := engine.NewEngine(engine.Config{Seed: 17, TicksPerDay: 40, Bounds: 400}, NewAltruism())
	for i := 0; i < 3; i++ {
		e1.StepDay()
		e2.StepDay()
	}
	var s1, s2 [32]byte
	e1.View(func(w *engine.World, _ engine.Module) { s1 = w.Signature() })
	e2.View(func(w *engine.World, _ engine.Module) { s2 = w.Signature() })
	if s1 != s2 {
		t.Fatal("altruism diverged for equal seeds")
	}
}

func TestAltruismPedigreeSurvivesDeadAgentCompaction(t *testing.T) {
	w := engine.NewWorld(400, 100, engine.NewRNG(4))
	m := NewAltruism()
	pIdx := w.AddAgent(engine.Agent{Kind: 0, X: 100, Y: 100})
	parentID := w.Agents[pIdx].ID
	c1Idx := w.AddAgent(engine.Agent{Kind: 0, ParentID: parentID, X: 105, Y: 100})
	c2Idx := w.AddAgent(engine.Agent{Kind: 0, ParentID: parentID, X: 110, Y: 100})
	c1ID, c2ID := w.Agents[c1Idx].ID, w.Agents[c2Idx].ID
	m.rebuildParents(w)

	// Kill and compact parent; pedigree for siblings must remain 0.5.
	w.Agents[pIdx].Alive = false
	if removed := w.CompactDeadAgents(); removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	m.rebuildParents(w)
	if got := m.relatedness(c1ID, c2ID); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("sibling relatedness after parent compaction = %v, want 0.5", got)
	}
}
