package modules

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestModuleGodToolsAllModules(t *testing.T) {
	for _, info := range AllInfos() {
		m, ok := NewModule(info.ID)
		if !ok {
			t.Fatalf("NewModule(%q) failed", info.ID)
		}
		e, err := engine.NewEngine(engine.Config{
			Seed:        7,
			Bounds:      800,
			TicksPerDay: 120,
			MaxAgents:   500,
			ModuleID:    info.ID,
		}, m)
		if err != nil {
			t.Fatalf("NewEngine(%q): %v", info.ID, err)
		}

		// Spawn two variants and verify module-appropriate roles/labels.
		id0, lbl0, ok0 := e.SpawnAt(320, 320, 0)
		id1, lbl1, ok1 := e.SpawnAt(480, 480, 1)
		if !ok0 || !ok1 || id0 <= 0 || id1 <= 0 || lbl0 == "" || lbl1 == "" {
			t.Fatalf("%s SpawnAt failed: (%d,%q,%v) (%d,%q,%v)", info.ID, id0, lbl0, ok0, id1, lbl1, ok1)
		}

		e.View(func(w *engine.World, _ engine.Module) {
			i0, f0 := w.Find(id0)
			i1, f1 := w.Find(id1)
			if !f0 || !f1 {
				t.Fatalf("%s spawned agents not found", info.ID)
			}
			a0, a1 := w.Agents[i0], w.Agents[i1]
			switch info.ID {
			case engine.ModuleNatural:
				if a0.Speed < 1.8 || a1.Size < 1.6 {
					t.Fatalf("natural spawned traits unexpected: fast=%+v giant=%+v", a0, a1)
				}
			case engine.ModuleHawkDove:
				if a0.Strategy != 0 || a1.Strategy != 1 {
					t.Fatalf("hawk_dove strategies = (%d, %d), want (0, 1)", a0.Strategy, a1.Strategy)
				}
			case engine.ModuleAltruism:
				if a0.Kind != 0 || a0.AltruismGene != 1 || a1.Kind != 1 {
					t.Fatalf("altruism kinds/genes = (%d/%d, %d), want (0/1, 1)", a0.Kind, a0.AltruismGene, a1.Kind)
				}
			case engine.ModulePD:
				if a0.Strategy != StrategyTFT || a1.Strategy != StrategyAD {
					t.Fatalf("pd strategies = (%d, %d), want (%d, %d)", a0.Strategy, a1.Strategy, StrategyTFT, StrategyAD)
				}
			case engine.ModuleRPS:
				if a0.Morph != MorphRock || a1.Morph != MorphPaper {
					t.Fatalf("rps morphs = (%d, %d), want (%d, %d)", a0.Morph, a1.Morph, MorphRock, MorphPaper)
				}
			case engine.ModuleMarket:
				if a0.Kind != 0 || a1.Kind != 1 || a0.WTP <= 0 || a1.MC <= 0 {
					t.Fatalf("market agents unexpected: buyer=%+v seller=%+v", a0, a1)
				}
			case engine.ModuleEpidemic:
				if a0.InfectionState != StateE && a0.InfectionState != StateI {
					t.Fatalf("epidemic Patient Zero state = %d, want StateE or StateI", a0.InfectionState)
				}
			case engine.ModuleSociety:
				if a0.Kind != SocietyForager || a1.Kind != SocietyBuilder {
					t.Fatalf("society kinds = (%d, %d), want (%d, %d)", a0.Kind, a1.Kind, SocietyForager, SocietyBuilder)
				}
			case engine.ModuleSandbox:
				if a0.Speed < 1.8 {
					t.Fatalf("sandbox Fast Mutant speed = %v, want >= 1.8", a0.Speed)
				}
			}
		})

		// Zap checks: Epidemic quarantines first then removes; others zap directly.
		popBefore := e.Population()
		zLbl, zOK := e.ZapAgent(id0)
		if !zOK {
			t.Fatalf("%s ZapAgent(%d) failed", info.ID, id0)
		}
		if info.ID == engine.ModuleEpidemic {
			if zLbl != "Quarantined" || e.Population() != popBefore {
				t.Fatalf("epidemic first ZapAgent = (%q, pop %d -> %d), want Quarantined and still alive", zLbl, popBefore, e.Population())
			}
			zLbl2, zOK2 := e.ZapAgent(id0)
			if !zOK2 || zLbl2 != "Removed" || e.Population() != popBefore-1 {
				t.Fatalf("epidemic second ZapAgent = (%q, %v, pop=%d), want Removed and pop=%d", zLbl2, zOK2, e.Population(), popBefore-1)
			}
		} else {
			if zLbl != "Zapped" || e.Population() != popBefore-1 {
				t.Fatalf("%s ZapAgent = (%q, pop=%d), want (Zapped, %d)", info.ID, zLbl, e.Population(), popBefore-1)
			}
		}

		// Simulation steps cleanly after god-tool edits.
		e.StepTick()
	}
}
