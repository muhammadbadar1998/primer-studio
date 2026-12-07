package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// ApplyMode declares when a parameter change takes effect.
type ApplyMode string

const (
	ApplyLive    ApplyMode = "live"
	ApplyNextDay ApplyMode = "next_day"
	ApplyRestart ApplyMode = "restart"
)

// ParamKind is the value kind of a parameter.
type ParamKind string

const (
	ParamFloat ParamKind = "float"
	ParamInt   ParamKind = "int"
	ParamBool  ParamKind = "bool"
	ParamEnum  ParamKind = "enum"
)

// Condition hides a parameter unless another parameter equals a value.
type Condition struct {
	Key    string
	Equals any
}

// ParamSpec declares one editable simulation parameter.
type ParamSpec struct {
	Key         string
	Label       string
	Group       string
	Section     string
	Tooltip     string
	Kind        ParamKind
	Min         float64
	Max         float64
	Step        float64
	Default     any
	Options     []string
	Format      string
	Apply       ApplyMode
	VisibleWhen *Condition
}

// Params is a JSON-friendly parameter bag. Numbers are float64 after decoding.
type Params map[string]any

func CloneParams(p Params) Params {
	out := make(Params, len(p))
	for k, v := range p {
		out[k] = v
	}
	return out
}

// Merge copies defaults and overlays overrides.
func Merge(defaults, overrides Params) Params {
	out := CloneParams(defaults)
	for k, v := range overrides {
		out[k] = v
	}
	return out
}

// DefaultsOf builds a parameter bag from specs.
func DefaultsOf(specs []ParamSpec) Params {
	out := make(Params, len(specs))
	for _, s := range specs {
		out[s.Key] = s.Default
	}
	return out
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func Float(p Params, key string, def float64) float64 {
	if v, ok := number(p[key]); ok {
		return v
	}
	return def
}

func Int(p Params, key string, def int) int {
	if v, ok := number(p[key]); ok {
		return int(math.Round(v))
	}
	return def
}

func Bool(p Params, key string, def bool) bool {
	if v, ok := p[key].(bool); ok {
		return v
	}
	return def
}

func Enum(p Params, key, def string) string {
	if v, ok := p[key].(string); ok && v != "" {
		return v
	}
	return def
}

// ValidateParams rejects unknown keys, wrong kinds, out-of-range numbers, and
// invalid enum values. Missing keys are allowed and take defaults.
func ValidateParams(specs []ParamSpec, p Params) error {
	index := make(map[string]ParamSpec, len(specs))
	for _, s := range specs {
		index[s.Key] = s
	}
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := p[k]
		spec, ok := index[k]
		if !ok {
			return fmt.Errorf("unknown parameter %q", k)
		}
		if err := validateValue(spec, v); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	return nil
}

func validateValue(spec ParamSpec, v any) error {
	switch spec.Kind {
	case ParamFloat:
		f, ok := number(v)
		if !ok {
			return fmt.Errorf("want number, got %T", v)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("must be finite")
		}
		if f < spec.Min || f > spec.Max {
			return fmt.Errorf("must be within [%g, %g]", spec.Min, spec.Max)
		}
	case ParamInt:
		f, ok := number(v)
		if !ok {
			return fmt.Errorf("want integer, got %T", v)
		}
		if f != math.Trunc(f) {
			return fmt.Errorf("must be an integer")
		}
		if f < spec.Min || f > spec.Max {
			return fmt.Errorf("must be within [%g, %g]", spec.Min, spec.Max)
		}
	case ParamBool:
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("want bool, got %T", v)
		}
	case ParamEnum:
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("want string, got %T", v)
		}
		for _, opt := range spec.Options {
			if s == opt {
				return nil
			}
		}
		return fmt.Errorf("must be one of %v", spec.Options)
	default:
		return fmt.Errorf("unknown parameter kind %q", spec.Kind)
	}
	return nil
}

// ValidateSchedule checks scheduled changes against specs. Restart-only
// parameters may not be scheduled.
func ValidateSchedule(specs []ParamSpec, schedule []ScheduledChange) error {
	index := make(map[string]ParamSpec, len(specs))
	for _, s := range specs {
		index[s.Key] = s
	}
	for i, change := range schedule {
		if change.Day < 0 {
			return fmt.Errorf("schedule[%d]: day must be non-negative", i)
		}
		if change.Label == "" {
			return fmt.Errorf("schedule[%d]: label is required", i)
		}
		for key, value := range change.Params {
			spec, ok := index[key]
			if !ok {
				return fmt.Errorf("schedule[%d]: unknown parameter %q", i, key)
			}
			if spec.Apply == ApplyRestart {
				return fmt.Errorf("schedule[%d]: %q is restart-only", i, key)
			}
			if err := validateValue(spec, value); err != nil {
				return fmt.Errorf("schedule[%d]: %s: %w", i, key, err)
			}
		}
	}
	return nil
}

// SpecIndex maps keys to specs.
func SpecIndex(specs []ParamSpec) map[string]ParamSpec {
	out := make(map[string]ParamSpec, len(specs))
	for _, s := range specs {
		out[s.Key] = s
	}
	return out
}
