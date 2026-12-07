package modules

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func sandboxWith(t *testing.T, layer string, sir bool) *Sandbox {
	t.Helper()
	m := NewSandbox()
	params := engine.Params{"starting_population": 40, "food_count": 80, "social_layer": layer, "sir": sir}
	if err := m.SetParams(params); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSandboxLayersRunAndAreDeterministic(t *testing.T) {
	for _, layer := range []string{"none", "hawk_dove", "repeated_pd", "green_beard_kin"} {
		for _, sir := range []bool{false, true} {
			a, err := engine.NewEngine(engine.Config{Seed: 71, TicksPerDay: 40, Bounds: 500}, sandboxWith(t, layer, sir))
			if err != nil {
				t.Fatal(err)
			}
			b, _ := engine.NewEngine(engine.Config{Seed: 71, TicksPerDay: 40, Bounds: 500}, sandboxWith(t, layer, sir))
			for i := 0; i < 2; i++ {
				a.StepDay()
				b.StepDay()
			}
			var sa, sb [32]byte
			a.View(func(w *engine.World, _ engine.Module) { sa = w.Signature() })
			b.View(func(w *engine.World, _ engine.Module) { sb = w.Signature() })
			if sa != sb {
				t.Fatalf("sandbox %s sir=%v diverged", layer, sir)
			}
			tel := a.Telemetry()
			if sir && tel.Epidemic == nil {
				t.Fatalf("sandbox %s sir=true missing epidemic telemetry", layer)
			}
			if !sir && tel.Epidemic != nil {
				t.Fatalf("sandbox %s sir=false produced epidemic telemetry", layer)
			}
		}
	}
}

func TestSandboxSocialGenesAndSIR(t *testing.T) {
	w := engine.NewWorld(500, 40, engine.NewRNG(2))
	m := sandboxWith(t, "green_beard_kin", true)
	m.Init(w)
	altruists, beards, infected := 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.AltruismGene == 1 {
			altruists++
		}
		if a.TagGene == 1 {
			beards++
		}
		if a.InfectionState == StateI || a.InfectionState == StateE {
			infected++
		}
	}
	if altruists == 0 || beards == 0 {
		t.Fatalf("social genes not initialized: altruists=%d beards=%d", altruists, beards)
	}
	if infected == 0 {
		t.Fatal("SIR overlay did not seed infections")
	}
	before := m.calls
	m.greenBeardDay(w)
	if m.calls <= before && altruists > 1 {
		t.Fatal("green-beard transfer did not fire")
	}
	tel := m.Telemetry(w)
	if tel.Altruism == nil {
		t.Fatal("missing altruism telemetry")
	}
}

func TestSandboxRejectsUnknownParams(t *testing.T) {
	m := NewSandbox()
	if err := m.SetParams(engine.Params{"not_a_param": 1}); err == nil {
		t.Fatal("unknown sandbox parameter accepted")
	}
	if err := m.SetParams(engine.Params{"social_layer": "bogus"}); err == nil {
		t.Fatal("invalid social layer accepted")
	}
}
