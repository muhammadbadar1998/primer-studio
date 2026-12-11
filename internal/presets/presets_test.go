package presets

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestAllPresetsPresentAndValid(t *testing.T) {
	all := All()
	if len(all) != 13 {
		t.Fatalf("have %d presets, want 13", len(all))
	}
	seen := make(map[string]bool)
	for _, p := range all {
		if p.ID == "" || seen[p.ID] {
			t.Fatalf("duplicate or empty preset ID %q", p.ID)
		}
		seen[p.ID] = true
		if err := p.Validate(); err != nil {
			t.Fatalf("%s: %v", p.ID, err)
		}
	}
	for _, id := range []string{
		"natural-speed-size", "natural-sense-scarce", "hawk-dove-balanced",
		"hawk-dove-takeover", "green-beard-collapse", "kin-hamilton",
		"tit-for-tat", "rps-spatial-vs-mixed", "market-ceiling-shock", "epidemic-endemic-waves",
		"society-commons", "society-drought-granaries", "society-living-civ",
	} {
		if _, ok := Find(id); !ok {
			t.Fatalf("missing preset %s", id)
		}
	}
}

func TestAllPresetsRunHeadless(t *testing.T) {
	for _, p := range All() {
		for side := 0; side < 2; side++ {
			if side == 1 && p.B == nil {
				continue
			}
			eng, err := p.Build(side, 60)
			if err != nil {
				t.Fatalf("%s side %d: %v", p.ID, side, err)
			}
			for day := 0; day < 5; day++ {
				eng.StepDay()
			}
			if got := eng.Day(); got != 5 {
				t.Fatalf("%s side %d reached day %d, want 5", p.ID, side, got)
			}
			tel := eng.Telemetry()
			if tel.Population < 0 {
				t.Fatalf("%s produced a negative population", p.ID)
			}
		}
	}
}

func TestPresetABSharesSeed(t *testing.T) {
	p, _ := Find("rps-spatial-vs-mixed")
	if p.B == nil {
		t.Fatal("RPS preset has no B variant")
	}
	if p.A.Module != p.B.Module {
		t.Fatal("A/B module mismatch")
	}
	a, err := p.Build(0, 30)
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Build(1, 30)
	if err != nil {
		t.Fatal(err)
	}
	if a.Config().Seed != b.Config().Seed {
		t.Fatal("A/B seeds differ")
	}
	if got := a.Params()["mode"]; got != "well_mixed" {
		t.Fatalf("A mode = %v", got)
	}
	if got := b.Params()["mode"]; got != "spatial" {
		t.Fatalf("B mode = %v", got)
	}
}

func TestMarketPresetScheduleApplies(t *testing.T) {
	p, _ := Find("market-ceiling-shock")
	eng, err := p.Build(0, 20)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 26; i++ {
		eng.StepDay()
	}
	if got := engine.Float(eng.Params(), "price_ceiling", 0); got != 22 {
		t.Fatalf("price ceiling after schedule = %v, want 22", got)
	}
	if day, ok := eng.NextScheduledDay(25); ok {
		t.Fatalf("unexpected later scheduled day %d", day)
	}
}

func TestPresetValidationRejectsBadConfig(t *testing.T) {
	bad := Preset{
		ID: "bad", Name: "Bad", Seed: 1, TicksPerDay: 10,
		A: Variant{Module: engine.ModuleNatural, Params: engine.Params{"nope": 1}},
	}
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid preset accepted")
	}
	sched := Preset{
		ID: "sched", Name: "Sched", Seed: 1, TicksPerDay: 10,
		A: Variant{Module: engine.ModuleNatural, Params: engine.Params{},
			Schedule: []engine.ScheduledChange{{Day: 2, Label: "bad", Params: engine.Params{"food_count": 10, "starting_population": 20}}}},
	}
	if err := sched.Validate(); err == nil {
		t.Fatal("restart-only parameter accepted in a preset schedule")
	}
}

func TestEpidemicPresetStillOutbreaks(t *testing.T) {
	p, ok := Find("epidemic-endemic-waves")
	if !ok {
		t.Fatal("missing epidemic-endemic-waves preset")
	}
	eng, err := p.Build(0, 300)
	if err != nil {
		t.Fatal(err)
	}
	for day := 0; day < 20; day++ {
		eng.StepDay()
	}
	tel := eng.Telemetry()
	if tel.Epidemic == nil {
		t.Fatal("missing epidemic telemetry")
	}
	if tel.Epidemic.Cumulative < 24 {
		t.Fatalf("epidemic preset cumulative at day 20 = %d, want >= 24 (3x initial_infected)", tel.Epidemic.Cumulative)
	}
}

func TestLivingCivilizationPresetSchedule(t *testing.T) {
	p, ok := Find("society-living-civ")
	if !ok {
		t.Fatal("missing society-living-civ preset")
	}
	eng, err := p.Build(0, 300)
	if err != nil {
		t.Fatal(err)
	}
	for day := 0; day < 20; day++ {
		eng.StepDay()
	}
	if !engine.Bool(eng.Params(), "plague_enabled", false) {
		t.Fatal("expected Day-16 schedule to enable plague_enabled")
	}
	tel := eng.Telemetry()
	if tel.Population < 10 {
		t.Fatalf("expected living civilization to survive past day 20, pop=%d", tel.Population)
	}
	if _, ok := tel.Value("speed"); !ok {
		t.Fatal("expected speed trait in telemetry")
	}
	if _, ok := tel.Value("infected"); !ok {
		t.Fatal("expected infected metric in telemetry after Day-16 plague")
	}
}
