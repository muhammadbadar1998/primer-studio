package modules

import (
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestAllModulesImplementStoryteller(t *testing.T) {
	for _, id := range IDs() {
		mod, ok := NewModule(id)
		if !ok {
			t.Fatalf("module %s not registered", id)
		}
		st, ok := mod.(engine.Storyteller)
		if !ok {
			t.Fatalf("module %s does not implement engine.Storyteller", id)
		}
		eng, err := engine.NewEngine(engine.Config{Seed: 17, TicksPerDay: 40, Bounds: 600, ModuleID: id}, mod)
		if err != nil {
			t.Fatalf("NewEngine(%s): %v", id, err)
		}
		eng.StepDay()
		eng.View(func(w *engine.World, m engine.Module) {
			before := w.Signature()
			story := st.Story(w)
			if story.Phase == "" {
				t.Fatalf("%s Story().Phase is empty", id)
			}
			if story.Summary == "" {
				t.Fatalf("%s Story().Summary is empty", id)
			}
			if len(story.Legend) < 2 {
				t.Fatalf("%s Story().Legend len = %d, want >= 2", id, len(story.Legend))
			}
			for i, item := range story.Legend {
				if item.Label == "" {
					t.Fatalf("%s legend[%d].Label is empty", id, i)
				}
			}
			for i := range w.Agents {
				if w.Agents[i].Alive {
					if lbl := st.BriefLabel(w, &w.Agents[i]); lbl == "" {
						t.Fatalf("%s BriefLabel returned empty for agent %d", id, w.Agents[i].ID)
					}
					break
				}
			}
			if after := w.Signature(); after != before {
				t.Fatalf("%s Storyteller mutated world state", id)
			}
		})
	}
}

func TestStoryCountsMatchWorldPopulation(t *testing.T) {
	sumBlobCounts := func(story engine.StageStory) int {
		total := 0
		for _, item := range story.Legend {
			if item.Swatch == engine.SwatchBlob && item.HasCount {
				total += item.Count
			}
		}
		return total
	}

	for _, id := range []engine.ModuleID{
		engine.ModuleHawkDove,
		engine.ModuleAltruism,
		engine.ModulePD,
		engine.ModuleRPS,
		engine.ModuleMarket,
		engine.ModuleEpidemic,
		engine.ModuleSociety,
	} {
		mod, _ := NewModule(id)
		eng, err := engine.NewEngine(engine.Config{Seed: 23, TicksPerDay: 30, Bounds: 600, ModuleID: id}, mod)
		if err != nil {
			t.Fatalf("NewEngine(%s): %v", id, err)
		}
		eng.StepDay()
		eng.View(func(w *engine.World, m engine.Module) {
			st := m.(engine.Storyteller)
			story := st.Story(w)
			got := sumBlobCounts(story)
			want := w.AliveCount()
			if got != want {
				t.Fatalf("%s legend blob count sum = %d, want AliveCount %d", id, got, want)
			}
		})
	}
}

func TestDescribeAgentHumanReadableFields(t *testing.T) {
	fieldVal := func(info engine.AgentInfo, label string) (string, bool) {
		for _, f := range info.Fields {
			if f.Label == label {
				return f.Value, true
			}
		}
		return "", false
	}

	// PD: strategy in Title, Cooperated/Defected instead of 1/0.
	pd := NewPD()
	wPD := engine.NewWorld(400, 100, engine.NewRNG(1))
	agPD := engine.Agent{ID: 7, Strategy: StrategyTFT, LastOpponent: 9, LastOwnAction: ActionCooperate, LastOppAction: ActionDefect, Grudge: false}
	infoPD := pd.DescribeAgent(wPD, &agPD)
	if !strings.Contains(infoPD.Title, "Tit-for-Tat") {
		t.Fatalf("PD Title = %q, want strategy name", infoPD.Title)
	}
	if v, _ := fieldVal(infoPD, "Last action"); v != "Cooperated" {
		t.Fatalf("PD Last action = %q, want Cooperated", v)
	}
	if v, _ := fieldVal(infoPD, "Opponent action"); v != "Defected" {
		t.Fatalf("PD Opponent action = %q, want Defected", v)
	}

	// Altruism: Green beard / None instead of 1 / 0.
	alt := NewAltruism()
	wAlt := engine.NewWorld(400, 100, engine.NewRNG(2))
	agAlt := engine.Agent{ID: 3, Kind: 0, AltruismGene: 1, TagGene: 1}
	infoAlt := alt.DescribeAgent(wAlt, &agAlt)
	if !strings.Contains(infoAlt.Title, "True Beard") {
		t.Fatalf("Altruism Title = %q, want True Beard", infoAlt.Title)
	}
	if v, _ := fieldVal(infoAlt, "Beard tag"); v != "Green beard" {
		t.Fatalf("Altruism Beard tag = %q, want Green beard", v)
	}

	// Market: Buyer omits Marginal cost and shows Today's deal.
	mkt := NewMarket()
	wMkt := engine.NewWorld(400, 100, engine.NewRNG(3))
	buyer := engine.Agent{ID: 4, Kind: 0, WTP: 40, Bid: 32, Traded: true, DailyPayoff: 28}
	infoMkt := mkt.DescribeAgent(wMkt, &buyer)
	if _, hasMC := fieldVal(infoMkt, "Marginal cost"); hasMC {
		t.Fatal("Market Buyer info should not include Marginal cost")
	}
	if v, _ := fieldVal(infoMkt, "Today's deal"); !strings.Contains(v, "$28.00") {
		t.Fatalf("Market Today's deal = %q, want $28.00", v)
	}

	// Epidemic: Community A + Yes/No.
	epi := NewEpidemic()
	wEpi := engine.NewWorld(400, 100, engine.NewRNG(4))
	agEpi := engine.Agent{ID: 5, InfectionState: StateI, Community: 0, Quarantined: true, Symptomatic: true}
	infoEpi := epi.DescribeAgent(wEpi, &agEpi)
	if v, _ := fieldVal(infoEpi, "Community"); v != "Community A" {
		t.Fatalf("Epidemic Community = %q, want Community A", v)
	}
	if v, _ := fieldVal(infoEpi, "Quarantined"); v != "Yes" {
		t.Fatalf("Epidemic Quarantined = %q, want Yes", v)
	}
}
