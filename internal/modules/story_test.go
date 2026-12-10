package modules

import (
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
