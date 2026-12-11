package modules

import (
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func addSpawnedAgent(w *engine.World, a engine.Agent) int {
	idx := w.AddAgent(a)
	w.Agents[idx].Lineage = w.Agents[idx].ID
	return w.Agents[idx].ID
}

func defaultZap(w *engine.World, agentID int) (bool, string) {
	idx, ok := w.Find(agentID)
	if !ok || !w.Agents[idx].Alive {
		return false, ""
	}
	ag := &w.Agents[idx]
	ag.Alive = false
	w.DiedToday++
	w.AddRichEvent(engine.Event{
		Kind:     engine.EventContest,
		Outcome:  engine.OutcomeFight,
		X:        ag.X,
		Y:        ag.Y,
		TargetID: ag.ID,
		Role:     engine.RoleAlert,
	})
	return true, "Zapped"
}

func (m *Natural) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	p := m.params
	energy := engine.Float(p, "starting_energy", 100)
	if variant%2 == 0 {
		id := addSpawnedAgent(w, engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y,
			Size: 1.0, Speed: 2.0, Sense: 90, Energy: energy, Generation: 1,
		})
		return id, "Fast Mutant"
	}
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1.8, Speed: 1.15, Sense: 95, Energy: energy * 1.4, Generation: 1,
	})
	return id, "Giant Predator"
}

func (m *Natural) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *HawkDove) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	strategy := 0
	label := "Hawk"
	if variant%2 != 0 {
		strategy = 1
		label = "Dove"
	}
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1, Speed: 1, Sense: 80, Energy: 100, Strategy: strategy, Generation: 1,
	})
	return id, label
}

func (m *HawkDove) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *Altruism) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	if variant%2 == 0 {
		id := addSpawnedAgent(w, engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y,
			Size: 1, Speed: 1, Sense: 60, Energy: engine.Float(m.params, "starting_energy", 100),
			Kind: 0, AltruismGene: 1, TagGene: 1, Generation: 1,
		})
		return id, "Altruist"
	}
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1.5, Speed: 1.45, Sense: engine.Float(m.params, "detection_radius", 90),
		Energy: 1000, Kind: 1, Generation: 1,
	})
	return id, "Predator"
}

func (m *Altruism) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *PD) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	strategy := StrategyTFT
	label := "Tit-for-Tat"
	if variant%2 != 0 {
		strategy = StrategyAD
		label = "Defector"
	}
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1, Speed: 1, Sense: 90, Energy: 100, Strategy: strategy, Generation: 1,
	})
	return id, label
}

func (m *PD) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *RPS) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	morphs := []struct {
		morph int
		label string
	}{
		{MorphRock, "Rock"},
		{MorphPaper, "Paper"},
		{MorphScissors, "Scissors"},
	}
	pick := morphs[(variant%3+3)%3]
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1, Speed: 1, Sense: 60, Energy: 100, Morph: pick.morph, Generation: 1,
	})
	return id, pick.label
}

func (m *RPS) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *Market) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	margin := engine.Float(m.params, "initial_margin", 0.12)
	if variant%2 == 0 {
		wtp := m.sample(w, "demand")
		id := addSpawnedAgent(w, engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y,
			Size: 1, Speed: 1, Sense: 150, Energy: 100, Kind: 0,
			WTP: wtp, Bid: wtp * (1 - margin), Generation: 1,
		})
		return id, "Buyer"
	}
	mc := m.sample(w, "supply")
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1, Speed: 1, Sense: 150, Energy: 100, Kind: 1,
		MC: mc, Ask: mc * (1 + margin), Generation: 1,
	})
	return id, "Seller"
}

func (m *Market) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *Epidemic) SpawnEntity(w *engine.World, x, y float64, _ int) (int, string) {
	comm := 0
	bestD := math.Inf(1)
	for i, c := range m.centers {
		d := math.Hypot(x-c[0], y-c[1])
		if d < bestD {
			bestD = d
			comm = i
		}
	}
	idx := w.AddAgent(engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1, Speed: 1, Sense: 40, Energy: 100,
		Community: comm, Generation: 1, InfectionState: StateS,
	})
	w.Agents[idx].Lineage = w.Agents[idx].ID
	m.infect(w, &w.Agents[idx], w.Tick)
	return w.Agents[idx].ID, "Patient Zero"
}

func (m *Epidemic) ZapAgent(w *engine.World, agentID int) (bool, string) {
	idx, ok := w.Find(agentID)
	if !ok || !w.Agents[idx].Alive {
		return false, ""
	}
	ag := &w.Agents[idx]
	if !ag.Quarantined {
		ag.Quarantined = true
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventWarned,
			Outcome:  engine.OutcomeAlarmCall,
			X:        ag.X,
			Y:        ag.Y,
			TargetID: ag.ID,
			Role:     engine.RoleYellow,
		})
		return true, "Quarantined"
	}
	ok, _ = defaultZap(w, agentID)
	return ok, "Removed"
}

func (m *Sandbox) SpawnEntity(w *engine.World, x, y float64, _ int) (int, string) {
	energy := engine.Float(m.params, "starting_energy", 100)
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: x, HomeY: y,
		Size: 1.0, Speed: 1.9, Sense: 90, Energy: energy, Generation: 1,
	})
	return id, "Fast Mutant"
}

func (m *Sandbox) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}

func (m *Society) SpawnEntity(w *engine.World, x, y float64, variant int) (int, string) {
	roles := []struct {
		kind  int
		label string
	}{
		{SocietyForager, "Forager"},
		{SocietyBuilder, "Builder"},
		{SocietyTrader, "Trader"},
		{SocietyRaider, "Raider"},
	}
	pick := roles[(variant%4+4)%4]
	plot := ((variant % 3) + 3) % 3
	id := addSpawnedAgent(w, engine.Agent{
		X: x, Y: y, HomeX: m.plotCenters[plot][0], HomeY: m.plotCenters[plot][1],
		Kind: pick.kind, Community: plot, Size: 1.0, Speed: 1.05, Sense: 115,
		Energy: 100, Wealth: 6, Generation: 1,
	})
	return id, pick.label
}

func (m *Society) ZapAgent(w *engine.World, agentID int) (bool, string) {
	return defaultZap(w, agentID)
}
