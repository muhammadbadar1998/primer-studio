package modules

import "github.com/muhammadbadar1998/primer-studio/internal/engine"

type registration struct {
	info engine.ModuleInfo
	new  func() engine.Module
}

var registry = []registration{
	{engine.ModuleInfo{ID: engine.ModuleNatural, Name: "Natural Selection", Short: "Traits", Description: "Evolving speed, size, and sense trade off against food and survival."}, func() engine.Module { return NewNatural() }},
	{engine.ModuleInfo{ID: engine.ModuleHawkDove, Name: "Hawk-Dove", Short: "Hawk-Dove", Description: "Aggression contests with a mixed evolutionary equilibrium."}, func() engine.Module { return NewHawkDove() }},
	{engine.ModuleInfo{ID: engine.ModuleAltruism, Name: "Altruism & Kin", Short: "Altruism", Description: "Alarm calls, green beards, and Hamiltonian kin selection."}, func() engine.Module { return NewAltruism() }},
	{engine.ModuleInfo{ID: engine.ModulePD, Name: "Repeated Prisoner's Dilemma", Short: "Teamwork", Description: "Reciprocity, forgiveness, and defection in repeated games."}, func() engine.Module { return NewPD() }},
	{engine.ModuleInfo{ID: engine.ModuleRPS, Name: "Cyclic Dominance", Short: "RPS", Description: "Rock-paper-scissors spirals and oscillations."}, func() engine.Module { return NewRPS() }},
	{engine.ModuleInfo{ID: engine.ModuleMarket, Name: "Supply & Demand", Short: "Market", Description: "Buyers and sellers meet in a plaza; policies distort trade."}, func() engine.Module { return NewMarket() }},
	{engine.ModuleInfo{ID: engine.ModuleEpidemic, Name: "Epidemic", Short: "Epidemic", Description: "SEIR dynamics, interventions, and multi-community spread."}, func() engine.Module { return NewEpidemic() }},
	{engine.ModuleInfo{ID: engine.ModuleSociety, Name: "Society & Commons", Short: "Society", Description: "Finite regenerating commons, buildable shelters & granaries, taxes, droughts, and emergent roles."}, func() engine.Module { return NewSociety() }},
	{engine.ModuleInfo{ID: engine.ModuleSandbox, Name: "Custom Sandbox", Short: "Sandbox", Description: "Trait evolution plus one social layer, predation, and an optional SIR overlay."}, func() engine.Module { return NewSandbox() }},
}

// AllInfos returns module metadata in display order.
func AllInfos() []engine.ModuleInfo {
	out := make([]engine.ModuleInfo, len(registry))
	for i, r := range registry {
		out[i] = r.info
	}
	return out
}

// NewModule constructs a module by ID.
func NewModule(id engine.ModuleID) (engine.Module, bool) {
	for _, r := range registry {
		if r.info.ID == id {
			return r.new(), true
		}
	}
	return nil, false
}

func IDs() []engine.ModuleID {
	out := make([]engine.ModuleID, len(registry))
	for i, r := range registry {
		out[i] = r.info.ID
	}
	return out
}

func Name(id engine.ModuleID) string {
	for _, r := range registry {
		if r.info.ID == id {
			return r.info.Name
		}
	}
	return string(id)
}
