package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
)

const SchemaVersion = 1

// ScheduledChange is one delayed parameter application in a scenario file.
type ScheduledChange struct {
	Day    int           `json:"day"`
	Label  string        `json:"label"`
	Params engine.Params `json:"params"`
}

// ChallengeRule defines an editable playable objective and optional tool
// budgets persisted with a scenario. Negative budgets mean unlimited.
type ChallengeRule struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name"`
	GoalKind    string  `json:"goalKind"`
	FactionKey  string  `json:"factionKey,omitempty"`
	Threshold   float64 `json:"threshold"`
	TargetDay   int     `json:"targetDay"`
	FoodBudget  int     `json:"foodBudget"`
	SpawnBudget int     `json:"spawnBudget"`
	ZapBudget   int     `json:"zapBudget"`
}

// Variant is one side of an A/B scenario.
type Variant struct {
	Label    string            `json:"label"`
	Module   engine.ModuleID   `json:"module"`
	Params   engine.Params     `json:"params"`
	Schedule []ScheduledChange `json:"schedule,omitempty"`
}

// Scenario is the schema-versioned config saved, loaded, and imported by the UI.
type Scenario struct {
	SchemaVersion int               `json:"schemaVersion"`
	Name          string            `json:"name"`
	Module        engine.ModuleID   `json:"module"`
	Seed          int64             `json:"seed"`
	TicksPerDay   int               `json:"ticksPerDay"`
	Params        engine.Params     `json:"params"`
	Schedule      []ScheduledChange `json:"schedule"`
	VariantB      *Variant          `json:"variantB,omitempty"`
	Challenge     *ChallengeRule    `json:"challenge,omitempty"`
}

func (s Scenario) side(side int) Variant {
	if side == 1 && s.VariantB != nil {
		return *s.VariantB
	}
	return Variant{Label: "A", Module: s.Module, Params: s.Params, Schedule: s.Schedule}
}

func toEngineSchedule(in []ScheduledChange) []engine.ScheduledChange {
	out := make([]engine.ScheduledChange, len(in))
	for i, c := range in {
		out[i] = engine.ScheduledChange{Day: c.Day, Label: c.Label, Params: engine.CloneParams(c.Params)}
	}
	return out
}

// Validate checks schema version, module existence, parameter keys/ranges, and
// schedules for both sides. A partially invalid scenario is rejected whole.
func (s Scenario) Validate() error {
	if s.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schemaVersion %d (want %d)", s.SchemaVersion, SchemaVersion)
	}
	if s.Name == "" {
		return fmt.Errorf("name is required")
	}
	if s.TicksPerDay < 1 || s.TicksPerDay > 100000 {
		return fmt.Errorf("ticksPerDay out of range")
	}
	if s.Challenge != nil {
		if s.Challenge.TargetDay < 1 || s.Challenge.TargetDay > 10000 {
			return fmt.Errorf("challenge targetDay out of range")
		}
		if s.Challenge.GoalKind == "" {
			return fmt.Errorf("challenge goalKind is required")
		}
	}
	for side := 0; side < 2; side++ {
		if side == 1 && s.VariantB == nil {
			break
		}
		v := s.side(side)
		m, ok := modules.NewModule(v.Module)
		if !ok {
			return fmt.Errorf("side %d: unknown module %q", side, v.Module)
		}
		if err := m.SetParams(v.Params); err != nil {
			return fmt.Errorf("side %d: %w", side, err)
		}
		if err := engine.ValidateSchedule(m.ParamSpecs(), toEngineSchedule(v.Schedule)); err != nil {
			return fmt.Errorf("side %d: %w", side, err)
		}
	}
	return nil
}

// BuildEngine constructs a paused engine for a scenario side.
func (s Scenario) BuildEngine(side int, ticksPerDay int) (*engine.Engine, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	v := s.side(side)
	m, _ := modules.NewModule(v.Module)
	if err := m.SetParams(v.Params); err != nil {
		return nil, err
	}
	ticks := s.TicksPerDay
	if ticksPerDay > 0 {
		ticks = ticksPerDay
	}
	e, err := engine.NewEngine(engine.Config{
		Seed: s.Seed, TicksPerDay: ticks, ModuleID: v.Module, Name: s.Name,
	}, m)
	if err != nil {
		return nil, err
	}
	if err := e.SetSchedule(toEngineSchedule(v.Schedule)); err != nil {
		return nil, err
	}
	return e, nil
}

func (s Scenario) Marshal() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}

func Unmarshal(data []byte) (Scenario, error) {
	var s Scenario
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Scenario{}, err
	}
	if err := s.Validate(); err != nil {
		return Scenario{}, err
	}
	return s, nil
}

// sortedKeys returns map keys in stable order for CSV headers.
func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
