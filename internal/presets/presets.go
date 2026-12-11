// Package presets contains the twelve typed built-in Primer Studio scenarios.
package presets

import (
	"fmt"
	"sort"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
)

// Variant is one side of a preset (A, or an optional B).
type Variant struct {
	Module   engine.ModuleID
	Label    string
	Params   engine.Params
	Schedule []engine.ScheduledChange
}

// Preset is a typed scenario with an optional A/B comparison.
type Preset struct {
	ID          string
	Name        string
	Description string
	Seed        int64
	TicksPerDay int
	A           Variant
	B           *Variant
}

// All returns the twelve built-in presets in display order.
func All() []Preset {
	return []Preset{
		{
			ID: "natural-speed-size", Name: "Natural Selection: Speed vs Size Trade-off",
			Description: "Uniform food with costly speed and size; watch the trait distribution drift.",
			Seed:        101, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleNatural, Label: "A", Params: engine.Params{
				"starting_population": 80, "food_count": 220, "c_v": 0.008, "c_basal": 0.002,
				"mutation_prob": 0.06, "predation": false,
			}},
		},
		{
			ID: "natural-sense-scarce", Name: "Natural Selection: Sense Radius in Scarce Food",
			Description: "Scarce clustered food, expensive sense, stronger mutation; sense should be selected carefully.",
			Seed:        102, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleNatural, Label: "A", Params: engine.Params{
				"starting_population": 60, "food_count": 90, "food_distribution": "clusters",
				"cluster_count": 3, "cluster_radius": 50, "c_r": 0.0012, "mutation_prob": 0.1,
				"mutation_sense": 8, "max_sense": 200,
			}},
		},
		{
			ID: "hawk-dove-balanced", Name: "Aggression: Balanced Hawk-Dove Equilibrium",
			Description: "V=2, C=3, 50/50 initial mix; plot the exact matrix ESS and the V/C reference.",
			Seed:        201, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleHawkDove, Label: "A", Params: engine.Params{
				"v": 2.0, "c": 3.0, "steal_share": 0.5, "initial_hawk_share": 0.5,
				"mutation_hawk": 0.01, "starting_population": 60,
			}},
		},
		{
			ID: "hawk-dove-takeover", Name: "Aggression: Total Hawk Takeover",
			Description: "V≥C makes hawk/hawk profitable; hawks should invade the small initial hawk share.",
			Seed:        202, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleHawkDove, Label: "A", Params: engine.Params{
				"v": 3.0, "c": 2.0, "steal_share": 0.5, "initial_hawk_share": 0.1,
				"mutation_hawk": 0.005, "starting_population": 60,
			}},
		},
		{
			ID: "green-beard-collapse", Name: "Altruism: Rise & Collapse of Green Beards",
			Description: "Green-beard recognition with high tag mutation; fake beards should invade.",
			Seed:        301, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleAltruism, Label: "A", Params: engine.Params{
				"recognition": "green_beard", "starting_population": 80, "predators": 12,
				"starting_altruist_share": 0.8, "starting_beard_share": 0.8,
				"tag_mutation": 0.2, "altruism_mutation": 0.08, "trees": 12,
			}},
		},
		{
			ID: "kin-hamilton", Name: "Kin Selection: Hamilton's Rule in Action",
			Description: "Kin recognition with high relatedness and tuned B/C; watch rB−C cross zero.",
			Seed:        302, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleAltruism, Label: "A", Params: engine.Params{
				"recognition": "kin", "starting_population": 80, "predators": 10,
				"starting_altruist_share": 0.7, "benefit": 2.0, "cost": 0.5,
				"kin_call_strength": 8, "tag_mutation": 0.01, "altruism_mutation": 0.01,
			}},
		},
		{
			ID: "tit-for-tat", Name: "Teamwork: Tit-for-Tat vs Defectors",
			Description: "Always Cooperate, Tit-for-Tat, and Always Defect with low noise, six rounds/day.",
			Seed:        401, TicksPerDay: 300,
			A: Variant{Module: engine.ModulePD, Label: "A", Params: engine.Params{
				"starting_population": 52, "rounds": 6, "noise": 0.01,
				"count_ac": 12, "count_tft": 30, "count_ad": 10,
				"count_gtft": 0, "count_grudger": 0, "count_pavlov": 0, "count_random": 0,
				"enable_gtft": false, "enable_grudger": false, "enable_pavlov": false, "enable_random": false,
			}},
		},
		{
			ID: "rps-spatial-vs-mixed", Name: "Cyclic Dominance: Spatial vs Well-Mixed RPS",
			Description: "Same seed, two structures: A is well-mixed, B is spatial. Compare waves and cycles.",
			Seed:        501, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleRPS, Label: "A well-mixed", Params: engine.Params{
				"mode": "well_mixed", "starting_population": 120, "interactions_per_day": 4,
			}},
			B: &Variant{Module: engine.ModuleRPS, Label: "B spatial", Params: engine.Params{
				"mode": "spatial", "starting_population": 120, "interactions_per_day": 4,
			}},
		},
		{
			ID: "market-ceiling-shock", Name: "Economics: Invisible Hand + Price Ceiling Shock",
			Description: "A free market from day 0, then a price ceiling at day 25; use the shock button for supply.",
			Seed:        601, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleMarket, Label: "A", Params: engine.Params{
				"buyer_count": 60, "seller_count": 60, "demand_high": 70, "supply_high": 50,
				"initial_margin": 0.1, "adjustment_step": 0.8,
			}, Schedule: []engine.ScheduledChange{
				{Day: 25, Label: "Price ceiling", Params: engine.Params{"price_ceiling": 22.0}},
			}},
		},
		{
			ID: "epidemic-endemic-waves", Name: "Epidemiology: Endemic Waning Immunity Waves",
			Description: "Two communities with waning immunity and moderate transmission; expect recurring waves.",
			Seed:        701, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleEpidemic, Label: "A", Params: engine.Params{
				"population": 260, "communities": 2, "bridge_rate": 0.01, "beta": 0.28,
				"incubation_days": 4, "infectious_days": 10, "cfr": 0.01,
				"immunity_days": 60, "vaccination_rate": 0.002, "initial_infected": 8,
			}},
		},
		{
			ID: "society-commons", Name: "Society: Tragedy of the Commons vs Private Plots",
			Description: "Same seed, two institutions: A is open commons, B enforces private family plots.",
			Seed:        801, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleSociety, Label: "A commons", Params: engine.Params{
				"property_regime": "commons", "carrying_capacity": 85, "raider_share": 0.20, "starting_population": 52,
			}},
			B: &Variant{Module: engine.ModuleSociety, Label: "B private plots", Params: engine.Params{
				"property_regime": "private", "carrying_capacity": 85, "raider_share": 0.20, "starting_population": 52,
			}},
		},
		{
			ID: "society-drought-granaries", Name: "Society: Drought & Granaries",
			Description: "Builders stock shared granaries before severe drought strikes on Day 12.",
			Seed:        802, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleSociety, Label: "A", Params: engine.Params{
				"property_regime": "private", "carrying_capacity": 100, "tax_rate": 0.18, "starting_population": 48,
			}, Schedule: []engine.ScheduledChange{
				{Day: 12, Label: "Severe Drought", Params: engine.Params{"drought_severity": 0.80}},
				{Day: 22, Label: "Rains Return", Params: engine.Params{"drought_severity": 0.10}},
			}},
		},
		{
			ID: "society-living-civ", Name: "Society: Living Civilization",
			Description: "Evolving citizens build shelters & granaries, then face a Day-10 drought and Day-16 plague outbreak.",
			Seed:        803, TicksPerDay: 300,
			A: Variant{Module: engine.ModuleSociety, Label: "A", Params: engine.Params{
				"property_regime": "private", "carrying_capacity": 140, "regrowth_rate": 0.45,
				"tax_rate": 0.16, "raider_share": 0.10, "starting_population": 44,
				"evolve_traits": true, "trait_mutation": 0.16,
			}, Schedule: []engine.ScheduledChange{
				{Day: 10, Label: "Drought Strikes", Params: engine.Params{"drought_severity": 0.50}},
				{Day: 16, Label: "Plague Outbreak", Params: engine.Params{"drought_severity": 0.05, "plague_enabled": true, "plague_beta": 0.22}},
			}},
		},
	}
}

// Find returns a preset by ID.
func Find(id string) (Preset, bool) {
	for _, p := range All() {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// IDs returns the preset IDs in display order.
func IDs() []string {
	all := All()
	out := make([]string, len(all))
	for i, p := range all {
		out[i] = p.ID
	}
	return out
}

// SortedIDs returns a sorted copy for deterministic menus/tests.
func SortedIDs() []string {
	out := IDs()
	sort.Strings(out)
	return out
}

// Variant returns the selected side, defaulting to A.
func (p Preset) Variant(side int) Variant {
	if side == 1 && p.B != nil {
		return *p.B
	}
	return p.A
}

// Build constructs an engine for a side. ticksPerDay <= 0 uses the preset value.
func (p Preset) Build(side int, ticksPerDay int) (*engine.Engine, error) {
	v := p.Variant(side)
	module, ok := modules.NewModule(v.Module)
	if !ok {
		return nil, fmt.Errorf("preset %s: unknown module %s", p.ID, v.Module)
	}
	if err := module.SetParams(v.Params); err != nil {
		return nil, fmt.Errorf("preset %s: %w", p.ID, err)
	}
	ticks := p.TicksPerDay
	if ticksPerDay > 0 {
		ticks = ticksPerDay
	}
	eng, err := engine.NewEngine(engine.Config{
		Seed: p.Seed, TicksPerDay: ticks, ModuleID: v.Module, Name: p.Name,
	}, module)
	if err != nil {
		return nil, err
	}
	if len(v.Schedule) > 0 {
		if err := eng.SetSchedule(v.Schedule); err != nil {
			return nil, fmt.Errorf("preset %s: %w", p.ID, err)
		}
	}
	return eng, nil
}

// Validate checks module existence, parameter validity, and schedules for both
// variants without running the simulation.
func (p Preset) Validate() error {
	for side := 0; side < 2; side++ {
		if side == 1 && p.B == nil {
			break
		}
		v := p.Variant(side)
		module, ok := modules.NewModule(v.Module)
		if !ok {
			return fmt.Errorf("preset %s: unknown module %s", p.ID, v.Module)
		}
		if err := module.SetParams(v.Params); err != nil {
			return fmt.Errorf("preset %s side %d: %w", p.ID, side, err)
		}
		if err := engine.ValidateSchedule(module.ParamSpecs(), v.Schedule); err != nil {
			return fmt.Errorf("preset %s side %d: %w", p.ID, side, err)
		}
	}
	if p.Seed == 0 {
		return fmt.Errorf("preset %s: seed must be nonzero", p.ID)
	}
	return nil
}
