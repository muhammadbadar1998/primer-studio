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

func inRadius(ax, ay, x, y, r2 float64) bool {
	dx := ax - x
	dy := ay - y
	return dx*dx+dy*dy <= r2
}

func (m *Natural) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.Speed = clamp(a.Speed+w.RNG.Range(-0.25, 0.40), 0.4, 2.5)
		a.Size = clamp(a.Size+w.RNG.Range(-0.20, 0.25), 0.5, 2.0)
		a.Sense = clamp(a.Sense+w.RNG.Range(-15, 25), 20, 200)
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogMutated, Other: int32(a.ID)})
		w.AddEvent(engine.EventMutated, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Mutagen"
}

func (m *Sandbox) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.Speed = clamp(a.Speed+w.RNG.Range(-0.25, 0.40), 0.4, 2.5)
		a.Size = clamp(a.Size+w.RNG.Range(-0.20, 0.25), 0.5, 2.0)
		a.Sense = clamp(a.Sense+w.RNG.Range(-15, 25), 20, 200)
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogMutated, Other: int32(a.ID)})
		w.AddEvent(engine.EventMutated, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Mutagen"
}

func (m *HawkDove) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Strategy == 1 || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.Strategy = 1
		w.AddEvent(engine.EventReproduced, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Peacemaker"
}

func (m *PD) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Strategy != StrategyAD || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.Strategy = StrategyTFT
		a.Grudge = false
		w.AddEvent(engine.EventReproduced, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Reciprocity"
}

func (m *Altruism) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Kind != 0 || a.AltruismGene == 1 || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.AltruismGene = 1
		a.TagGene = 1
		w.AddEvent(engine.EventWarned, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Altruism"
}

func (m *RPS) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.Morph = (a.Morph + 1) % 3
		w.AddEvent(engine.EventMutated, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Morph Shift"
}

func (m *Market) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		if a.Kind == 0 {
			a.WTP += 6
			a.Bid += 4
		} else {
			a.MC = math.Max(2, a.MC-4)
			a.Ask = math.Max(2, a.Ask-3)
		}
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(a.ID), Value: 4})
		w.AddRichEvent(engine.Event{Kind: engine.EventTrade, Outcome: engine.OutcomeTradeDeal, X: a.X, Y: a.Y, TargetID: a.ID, Value: 4, Role: engine.RoleYellow})
		affected++
	}
	return affected, "Stimulus"
}

func (m *Epidemic) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	r2 := radius * radius
	affected := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || (a.InfectionState != StateS && a.InfectionState != StateE) || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		a.InfectionState = StateR
		a.Incubating = false
		a.Symptomatic = false
		a.RecoveredTick = w.Tick
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogRecovered, Other: int32(a.ID)})
		w.AddEvent(engine.EventRecovered, a.X, a.Y, 0, a.ID)
		affected++
	}
	return affected, "Vaccinated"
}

func (m *Society) ApplySpecial(w *engine.World, x, y, radius float64) (int, string) {
	capK := max(1, engine.Int(m.params, "carrying_capacity", 90))
	const goldenAngle = 2.399963229728653
	spawned := 0
	for i := 0; i < 6; i++ {
		if len(w.Foods) >= capK+12 {
			break
		}
		r := radius * 0.72 * math.Sqrt(float64(i+1)/6.0)
		ang := float64(i) * goldenAngle
		fx := clamp(x+math.Cos(ang)*r, 24, w.Bounds-24)
		fy := clamp(y+math.Sin(ang)*r, 24, w.Bounds-24)
		bestPlot := 0
		bestD2 := math.Inf(1)
		for pIdx, c := range m.plotCenters {
			if d2 := dist2(fx, fy, c[0], c[1]); d2 < bestD2 {
				bestD2 = d2
				bestPlot = pIdx
			}
		}
		w.AddFood(engine.FoodItem{X: fx, Y: fy, Amount: 1, Kind: engine.FoodPellet, Group: bestPlot})
		w.AddEvent(engine.EventFood, fx, fy, 1, 0)
		spawned++
	}
	r2 := radius * radius
	healed := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || !inRadius(a.X, a.Y, x, y, r2) {
			continue
		}
		if a.Kind == SocietyBuilder {
			a.Surplus = math.Min(16, a.Surplus+1.5)
			spawned++
		}
		if a.InfectionState == StateI {
			a.InfectionState = StateR
			a.RecoveredTick = w.Tick
			a.InfectiousUntil = w.Tick + 20*max(1, w.TicksPerDay)
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogRecovered, Other: int32(a.ID)})
			w.AddEvent(engine.EventRecovered, a.X, a.Y, 0, a.ID)
			healed++
			spawned++
		}
	}
	if healed > 0 {
		return spawned, "Rain & Healing"
	}
	return spawned, "Rain Blessing"
}
