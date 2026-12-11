package modules

import (
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestSocietyDeterminism(t *testing.T) {
	run := func() [32]byte {
		m := NewSociety()
		e, err := engine.NewEngine(engine.Config{
			Seed: 404, TicksPerDay: 60, Bounds: 800, ModuleID: engine.ModuleSociety,
		}, m)
		if err != nil {
			t.Fatal(err)
		}
		for day := 0; day < 10; day++ {
			e.StepDay()
		}
		var sig [32]byte
		e.View(func(w *engine.World, _ engine.Module) {
			sig = w.Signature()
		})
		return sig
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("society simulation not deterministic: %x != %x", a, b)
	}
}

func TestSocietyClonePreservesStructuresAndTrajectory(t *testing.T) {
	m := NewSociety()
	e1, err := engine.NewEngine(engine.Config{
		Seed: 505, TicksPerDay: 60, Bounds: 800, ModuleID: engine.ModuleSociety,
	}, m)
	if err != nil {
		t.Fatal(err)
	}
	for day := 0; day < 4; day++ {
		e1.StepDay()
	}

	var modClone engine.Module
	var wClone *engine.World
	e1.View(func(w *engine.World, mod engine.Module) {
		modClone = mod.Clone()
		wClone = w.Clone()
	})

	s1 := m.Story(wClone)
	s2 := modClone.(*Society).Story(wClone)
	if s1.Summary != s2.Summary || s1.Phase != s2.Phase {
		t.Fatalf("cloned Society story mismatch: %+v vs %+v", s1, s2)
	}

	// Step both worlds identically for 3 more days and compare signatures.
	for step := 0; step < 3; step++ {
		m.BeginDay(wClone)
		for tick := 0; tick < 60; tick++ {
			wClone.Tick++
			m.Step(wClone)
		}
		m.EndDay(wClone)
	}
	sig1 := wClone.Signature()

	e1.View(func(w *engine.World, _ engine.Module) {
		w2 := w.Clone()
		mc := modClone.(*Society)
		for step := 0; step < 3; step++ {
			mc.BeginDay(w2)
			for tick := 0; tick < 60; tick++ {
				w2.Tick++
				mc.Step(w2)
			}
			mc.EndDay(w2)
		}
		if sig2 := w2.Signature(); sig2 != sig1 {
			t.Fatalf("cloned module trajectory diverged: %x != %x", sig1, sig2)
		}
	})
}

func TestSocietyCarryingCapacityAndDrought(t *testing.T) {
	runRegrowth := func(drought float64) (minExcess, endFood int) {
		m := NewSociety()
		if err := m.SetParams(engine.Params{
			"carrying_capacity":   50,
			"starting_population": 12,
			"regrowth_rate":       0.50,
			"drought_severity":    drought,
		}); err != nil {
			t.Fatal(err)
		}
		w := engine.NewWorld(800, 40, engine.NewRNG(606))
		m.Init(w)
		w.ClearFood()
		for d := 0; d < 6; d++ {
			w.Day = d + 1
			m.BeginDay(w)
			if len(w.Foods) > 50 {
				minExcess = len(w.Foods) - 50
			}
			endFood = len(w.Foods)
		}
		return minExcess, endFood
	}

	excess0, foodWet := runRegrowth(0.0)
	excessDrought, foodDry := runRegrowth(0.85)
	if excess0 > 0 || excessDrought > 0 {
		t.Fatalf("food exceeded carrying capacity 50: wet_excess=%d dry_excess=%d", excess0, excessDrought)
	}
	if foodDry >= foodWet {
		t.Fatalf("severe drought did not reduce food regrowth: dry=%d >= wet=%d", foodDry, foodWet)
	}
}

func TestSocietyBuildersAndGranaryRationing(t *testing.T) {
	m := NewSociety()
	if err := m.SetParams(engine.Params{
		"starting_population": 20,
		"shelter_cost":        2.0,
		"granary_cost":        3.0,
		"carrying_capacity":   40,
		"role_switching":      false,
	}); err != nil {
		t.Fatal(err)
	}
	w := engine.NewWorld(800, 120, engine.NewRNG(707))
	m.Init(w)

	initialStructs := len(m.structures)
	// Give builders enough materials to construct new infrastructure cleanly.
	for i := range w.Agents {
		if w.Agents[i].Kind == SocietyBuilder {
			w.Agents[i].Surplus = 10
		}
	}
	for tick := 0; tick < 80; tick++ {
		w.Tick++
		m.Step(w)
	}
	if len(m.structures) <= initialStructs {
		t.Fatalf("builders did not build new structures: count stayed at %d", len(m.structures))
	}

	// Verify Granary rationing rescues hungry agents with Food=0 on a zero-food day.
	for i := range w.Agents {
		w.Agents[i].Food = 0
		w.Agents[i].Energy = 40
	}
	for i := range m.structures {
		if m.structures[i].Kind == societyStructGranary {
			m.structures[i].StoredFood = 25
		}
	}
	aliveBefore := w.AliveCount()
	m.EndDay(w)
	if aliveAfter := w.AliveCount(); aliveAfter != aliveBefore {
		t.Fatalf("granary rationing failed to prevent starvation: alive %d -> %d", aliveBefore, aliveAfter)
	}

	// Verify Shelter mitigates per-tick energy burn (55% vs 100%).
	mSh := NewSociety()
	wSh := engine.NewWorld(800, 120, engine.NewRNG(708))
	mSh.addStructure(societyStructure{Kind: societyStructShelter, X: 200, Y: 200})
	idxNear := wSh.AddAgent(engine.Agent{X: 205, Y: 205, Kind: SocietyForager, Energy: 100, Speed: 1, Sense: 60})
	idxFar := wSh.AddAgent(engine.Agent{X: 650, Y: 650, Kind: SocietyForager, Energy: 100, Speed: 1, Sense: 60})
	wSh.Tick = 1
	mSh.Step(wSh)
	drainNear := 100 - wSh.Agents[idxNear].Energy
	drainFar := 100 - wSh.Agents[idxFar].Energy
	if drainNear >= drainFar || drainNear <= 0 {
		t.Fatalf("shelter did not reduce energy drain: near=%.4f far=%.4f", drainNear, drainFar)
	}
}

func TestSocietyStorytellerAndDescribeAgent(t *testing.T) {
	m := NewSociety()
	w := engine.NewWorld(800, 100, engine.NewRNG(808))
	m.Init(w)

	if m.ID() != engine.ModuleSociety || m.Info().ID != engine.ModuleSociety {
		t.Fatalf("unexpected module identity: %q / %q", m.ID(), m.Info().ID)
	}
	if charts := m.Charts(); len(charts) < 5 || charts[len(charts)-1].Kind != engine.ChartSociety {
		t.Fatalf("missing ChartSociety in Charts(): %+v", charts)
	}
	if formulas := m.Formulas(); len(formulas) < 4 {
		t.Fatalf("expected >=4 formulas, got %d", len(formulas))
	}
	overlays := m.Overlays(w)
	hasShelter, hasGranary := false, false
	for _, o := range overlays {
		if o.Kind == engine.OverlayShelter {
			hasShelter = true
			if o.Label != "" {
				t.Fatalf("expected empty Shelter overlay label for clean diorama, got %q", o.Label)
			}
		}
		if o.Kind == engine.OverlayGranary {
			hasGranary = true
			if o.Label != "8/25" {
				t.Fatalf("starter Granary overlay label = %q, want 8/25", o.Label)
			}
		}
	}
	if !hasShelter || !hasGranary {
		t.Fatalf("expected starter Shelter and Granary overlays: shelter=%v granary=%v", hasShelter, hasGranary)
	}

	story := m.Story(w)
	if !strings.Contains(story.Summary, "1 shelter") || !strings.Contains(story.Summary, "1 granary") || strings.Contains(story.Summary, "Treasury") {
		t.Fatalf("unexpected Story summary pluralization/conciseness: %q", story.Summary)
	}

	tel := m.Telemetry(w)
	if tel.Society == nil || tel.Population != w.AliveCount() {
		t.Fatalf("unexpected telemetry: pop=%d alive=%d society=%+v", tel.Population, w.AliveCount(), tel.Society)
	}

	info := m.DescribeAgent(w, &w.Agents[0])
	if info.Title == "" || len(info.Fields) < 5 {
		t.Fatalf("DescribeAgent incomplete: %+v", info)
	}
	if lbl := m.BriefLabel(w, &w.Agents[0]); !strings.Contains(lbl, "food") {
		t.Fatalf("BriefLabel unexpected: %q", lbl)
	}
}

func TestSocietyTraitEvolutionAndPlagueSpread(t *testing.T) {
	runSim := func() (speedSpread float64, sawInfected, sawRecovered bool, sig [32]byte) {
		m := NewSociety()
		if err := m.SetParams(engine.Params{
			"property_regime":     "private",
			"carrying_capacity":   120,
			"starting_population": 48,
			"evolve_traits":       true,
			"trait_mutation":      0.45,
			"plague_enabled":      true,
			"plague_beta":         0.35,
		}); err != nil {
			t.Fatal(err)
		}
		e, err := engine.NewEngine(engine.Config{
			Seed: 803, TicksPerDay: 60, Bounds: 800, ModuleID: engine.ModuleSociety,
		}, m)
		if err != nil {
			t.Fatal(err)
		}
		for day := 0; day < 15; day++ {
			e.StepDay()
			e.View(func(w *engine.World, _ engine.Module) {
				for i := range w.Agents {
					a := &w.Agents[i]
					if !a.Alive {
						continue
					}
					if a.InfectionState == StateI {
						sawInfected = true
					} else if a.InfectionState == StateR {
						sawRecovered = true
					}
				}
			})
		}
		e.View(func(w *engine.World, mod engine.Module) {
			minSp, maxSp := 999.0, -999.0
			for i := range w.Agents {
				a := &w.Agents[i]
				if !a.Alive {
					continue
				}
				if a.Speed < minSp {
					minSp = a.Speed
				}
				if a.Speed > maxSp {
					maxSp = a.Speed
				}
			}
			if maxSp >= minSp {
				speedSpread = maxSp - minSp
			}
			tel := mod.Telemetry(w)
			if _, ok := tel.Value("speed"); !ok {
				t.Fatalf("expected speed trait in Telemetry when evolve_traits=true")
			}
			if _, ok := tel.Value("infected"); !ok {
				t.Fatalf("expected infected metric in Telemetry when plague_enabled=true")
			}
			sig = w.Signature()
		})
		return speedSpread, sawInfected, sawRecovered, sig
	}

	spreadA, infA, recA, sigA := runSim()
	spreadB, _, _, sigB := runSim()
	if sigA != sigB {
		t.Fatalf("living civilization society not deterministic: %x != %x", sigA, sigB)
	}
	if spreadA <= 0.02 || spreadB <= 0.02 {
		t.Fatalf("expected heritable trait spread > 0.02, got %.4f", spreadA)
	}
	if !infA || !recA {
		t.Fatalf("expected plague to seed/spread and recover within 10 days: infected=%v recovered=%v", infA, recA)
	}

	// Verify ApplySpecial heals infected agents within radius.
	mHeal := NewSociety()
	eHeal, err := engine.NewEngine(engine.Config{
		Seed: 804, TicksPerDay: 60, Bounds: 800, ModuleID: engine.ModuleSociety,
	}, mHeal)
	if err != nil {
		t.Fatal(err)
	}
	var targetID int
	eHeal.View(func(w *engine.World, _ engine.Module) {
		w.Agents[0].X = 200
		w.Agents[0].Y = 200
		w.Agents[0].InfectionState = StateI
		w.Agents[0].InfectiousUntil = w.Tick + 240
		targetID = w.Agents[0].ID
	})
	count, lbl := eHeal.ApplySpecialAt(200, 200, 60)
	if count == 0 || !strings.Contains(lbl, "Healing") {
		t.Fatalf("expected ApplySpecialAt to report Healing, got count=%d label=%q", count, lbl)
	}
	eHeal.View(func(w *engine.World, _ engine.Module) {
		idx, ok := w.Find(targetID)
		if !ok || w.Agents[idx].InfectionState != StateR {
			t.Fatalf("expected healed agent to transition to StateR, got state=%d", w.Agents[idx].InfectionState)
		}
	})
}
