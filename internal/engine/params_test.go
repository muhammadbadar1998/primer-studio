package engine

import (
	"math"
	"testing"
)

func TestValidateParams(t *testing.T) {
	specs := []ParamSpec{
		{Key: "f", Kind: ParamFloat, Min: 0, Max: 1, Default: 0.5, Apply: ApplyLive},
		{Key: "i", Kind: ParamInt, Min: 0, Max: 10, Default: 1, Apply: ApplyLive},
		{Key: "b", Kind: ParamBool, Default: false, Apply: ApplyLive},
		{Key: "e", Kind: ParamEnum, Options: []string{"a", "b"}, Default: "a", Apply: ApplyLive},
		{Key: "r", Kind: ParamFloat, Min: 0, Max: 1, Default: 0.1, Apply: ApplyRestart},
	}
	valid := Params{"f": 0.2, "i": 3, "b": true, "e": "b"}
	if err := ValidateParams(specs, valid); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]Params{
		"unknown":  {"zzz": 1},
		"kind":     {"f": "x"},
		"range":    {"f": 2.0},
		"int":      {"i": 1.5},
		"enum":     {"e": "c"},
		"bool":     {"b": 1},
		"infinity": {"f": math.Inf(1)},
	} {
		if err := ValidateParams(specs, p); err == nil {
			t.Fatalf("%s: expected error", name)
		}
	}
	if err := ValidateSchedule(specs, []ScheduledChange{{Day: 3, Label: "x", Params: Params{"r": 0.2}}}); err == nil {
		t.Fatal("restart-only parameter accepted in a schedule")
	}
	if err := ValidateSchedule(specs, []ScheduledChange{{Day: 3, Label: "x", Params: Params{"f": 0.2}}}); err != nil {
		t.Fatal(err)
	}
}

func TestParamHelpers(t *testing.T) {
	p := Params{"f": 2, "i": 3.0, "b": true, "e": "x"}
	if Float(p, "f", 0) != 2 || Int(p, "i", 0) != 3 || !Bool(p, "b", false) || Enum(p, "e", "") != "x" {
		t.Fatal("param helpers failed")
	}
	if Float(p, "missing", 9) != 9 {
		t.Fatal("missing default failed")
	}
	clone := CloneParams(p)
	clone["f"] = 7
	if Float(p, "f", 0) != 2 {
		t.Fatal("clone aliased the source")
	}
}
