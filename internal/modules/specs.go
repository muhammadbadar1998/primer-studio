package modules

import "github.com/muhammadbadar1998/primer-studio/internal/engine"

func floatSpec(key, label, group, section string, def, min, max, step float64, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{Key: key, Label: label, Group: group, Section: section, Kind: engine.ParamFloat, Default: def, Min: min, Max: max, Step: step, Apply: apply}
}

func intSpec(key, label, group, section string, def, min, max float64, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{Key: key, Label: label, Group: group, Section: section, Kind: engine.ParamInt, Default: def, Min: min, Max: max, Step: 1, Apply: apply}
}

func boolSpec(key, label, group, section string, def bool, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{Key: key, Label: label, Group: group, Section: section, Kind: engine.ParamBool, Default: def, Apply: apply}
}

func enumSpec(key, label, group, section string, def string, options []string, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{Key: key, Label: label, Group: group, Section: section, Kind: engine.ParamEnum, Default: def, Options: options, Apply: apply}
}

func chartPopulation() engine.ChartSpec {
	return engine.ChartSpec{Kind: engine.ChartPopulation, Title: "Population", XLabel: "Day", YLabel: "Agents"}
}
