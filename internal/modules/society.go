package modules

import (
	"fmt"
	"math"
	"sort"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const (
	SocietyForager = 0
	SocietyBuilder = 1
	SocietyTrader  = 2
	SocietyRaider  = 3
)

const (
	societyStructShelter = 0
	societyStructGranary = 1
)

const (
	societyShelterRadius = 85.0
	societyGranaryCap    = 25.0
)

type societyStructure struct {
	ID         int
	Kind       int
	X, Y       float64
	StoredFood float64
	Capacity   float64
	OwnerID    int
	Plot       int
}

var societySpecs = []engine.ParamSpec{
	intSpec("starting_population", "Starting population", "Presets", "World", 48, 12, 200, engine.ApplyRestart),
	enumSpec("property_regime", "Property regime", "Rules", "Governance", "commons", []string{"commons", "private"}, engine.ApplyLive),
	intSpec("carrying_capacity", "Carrying capacity", "Environment", "Resources", 90, 20, 240, engine.ApplyLive),
	floatSpec("regrowth_rate", "Regrowth rate", "Environment", "Resources", 0.35, 0.05, 0.80, 0.05, engine.ApplyLive),
	floatSpec("drought_severity", "Drought severity", "Interventions", "Climate", 0.0, 0.0, 0.95, 0.05, engine.ApplyLive),
	floatSpec("tax_rate", "Tax rate", "Interventions", "Fiscal", 0.12, 0.0, 0.50, 0.02, engine.ApplyLive),
	floatSpec("shelter_cost", "Shelter material cost", "Rules", "Building", 4.0, 2.0, 12.0, 0.5, engine.ApplyLive),
	floatSpec("granary_cost", "Granary material cost", "Rules", "Building", 6.0, 3.0, 16.0, 0.5, engine.ApplyLive),
	floatSpec("raider_share", "Initial raider share", "Presets", "Roles", 0.15, 0.0, 0.50, 0.05, engine.ApplyRestart),
	boolSpec("role_switching", "Emergent role switching", "Rules", "Adaptation", true, engine.ApplyLive),
	floatSpec("energy_burn", "Base energy burn", "Rules", "Metabolism", 0.08, 0.02, 0.25, 0.01, engine.ApplyLive),
	boolSpec("evolve_traits", "Heritable trait evolution", "Mutations", "Evolution", false, engine.ApplyLive),
	floatSpec("trait_mutation", "Trait mutation rate", "Mutations", "Evolution", 0.12, 0.0, 0.50, 0.02, engine.ApplyLive),
	boolSpec("plague_enabled", "Contagious plague", "Interventions", "Plague", false, engine.ApplyLive),
	floatSpec("plague_beta", "Plague transmission β", "Interventions", "Plague", 0.18, 0.02, 0.60, 0.02, engine.ApplyLive),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

// Society models a resource-constrained village with finite logistic food
// groves, timber/stone nodes, buildable shelters & granaries, taxes, droughts,
// and emergent Forager/Builder/Trader/Raider roles under Commons vs Private
// stewardship.
type Society struct {
	params        engine.Params
	structures    []societyStructure
	nextStructID  int
	treasury      float64
	plaza         [2]float64
	plotCenters   [3][2]float64
	materialNodes [3][2]float64
	births        []int
}

func NewSociety() *Society {
	return &Society{params: engine.DefaultsOf(societySpecs)}
}

func (m *Society) ID() engine.ModuleID { return engine.ModuleSociety }

func (m *Society) Info() engine.ModuleInfo {
	return engine.ModuleInfo{
		ID:          engine.ModuleSociety,
		Name:        "Society & Commons",
		Short:       "Society",
		Description: "Finite regenerating commons, buildable shelters & granaries, taxes, droughts, and emergent roles.",
	}
}

func (m *Society) ParamSpecs() []engine.ParamSpec { return societySpecs }
func (m *Society) DefaultParams() engine.Params   { return engine.DefaultsOf(societySpecs) }

func (m *Society) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}

func (m *Society) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(societySpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(societySpecs), p)
	return nil
}

func (m *Society) Clone() engine.Module {
	out := &Society{
		params:        m.Params(),
		structures:    append([]societyStructure(nil), m.structures...),
		nextStructID:  m.nextStructID,
		treasury:      m.treasury,
		plaza:         m.plaza,
		plotCenters:   m.plotCenters,
		materialNodes: m.materialNodes,
		births:        append([]int(nil), m.births...),
	}
	return out
}

func (m *Society) Init(w *engine.World) {
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	m.structures = m.structures[:0]
	m.nextStructID = 0
	m.treasury = 0
	m.births = m.births[:0]

	b := w.Bounds
	c := b * 0.5
	m.plaza = [2]float64{c, c}

	plotR := b * 0.24
	matR := b * 0.35
	for k := 0; k < 3; k++ {
		pa := -math.Pi/2 + float64(k)*2*math.Pi/3
		m.plotCenters[k] = [2]float64{
			clamp(c+math.Cos(pa)*plotR, 75, b-75),
			clamp(c+math.Sin(pa)*plotR, 75, b-75),
		}
		ma := pa + math.Pi/3
		m.materialNodes[k] = [2]float64{
			clamp(c+math.Cos(ma)*matR, 55, b-55),
			clamp(c+math.Sin(ma)*matR, 55, b-55),
		}
	}

	// Starter diorama Shelter and Granary near the plaza.
	m.addStructure(societyStructure{
		Kind: societyStructShelter,
		X:    clamp(c-58, 50, b-50),
		Y:    clamp(c+42, 50, b-50),
		Plot: 0,
	})
	m.addStructure(societyStructure{
		Kind:       societyStructGranary,
		X:          clamp(c+58, 50, b-50),
		Y:          clamp(c-42, 50, b-50),
		StoredFood: 8,
		Capacity:   societyGranaryCap,
		Plot:       1,
	})

	pop := engine.Int(p, "starting_population", 48)
	raiderShare := clamp(engine.Float(p, "raider_share", 0.15), 0, 0.5)
	raiders := int(math.Round(float64(pop) * raiderShare))
	builders := max(1, pop/5)
	traders := max(1, pop*15/100)
	if raiders+builders+traders > pop {
		scale := float64(pop) / float64(raiders+builders+traders)
		raiders = int(float64(raiders) * scale)
		builders = int(float64(builders) * scale)
		traders = pop - raiders - builders
		if traders < 0 {
			traders = 0
		}
	}

	for i := 0; i < pop; i++ {
		kind := SocietyForager
		switch {
		case i < raiders:
			kind = SocietyRaider
		case i < raiders+builders:
			kind = SocietyBuilder
		case i < raiders+builders+traders:
			kind = SocietyTrader
		}
		plot := i % 3
		hx, hy := m.plotCenters[plot][0], m.plotCenters[plot][1]
		x, y := BoardGridPoint(b, 65, i, pop, w.RNG)
		idx := w.AddAgent(engine.Agent{
			X: x, Y: y, HomeX: hx, HomeY: hy,
			Kind:       kind,
			Community:  plot,
			Size:       1.0,
			Speed:      1.05,
			Sense:      115,
			Energy:     100,
			Wealth:     6,
			Generation: 1,
		})
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}

	capK := max(1, engine.Int(p, "carrying_capacity", 90))
	initFood := min(capK, int(math.Round(0.70*float64(capK))))
	for i := 0; i < initFood; i++ {
		m.spawnFoodPellet(w, i%3)
	}
}

func (m *Society) addStructure(st societyStructure) int {
	m.nextStructID++
	st.ID = m.nextStructID
	m.structures = append(m.structures, st)
	return len(m.structures) - 1
}

func (m *Society) spawnFoodPellet(w *engine.World, plot int) {
	pIdx := ((plot % 3) + 3) % 3
	cx, cy := m.plotCenters[pIdx][0], m.plotCenters[pIdx][1]
	r := math.Sqrt(w.RNG.Float64()) * clamp(w.Bounds*0.14, 24, 115)
	ang := w.RNG.Float64() * 2 * math.Pi
	x := clamp(cx+math.Cos(ang)*r, 32, w.Bounds-32)
	y := clamp(cy+math.Sin(ang)*r, 32, w.Bounds-32)
	w.AddFood(engine.FoodItem{
		X:      x,
		Y:      y,
		Amount: 1,
		Kind:   engine.FoodPellet,
		Group:  pIdx,
	})
}

func mutateSocietyTraits(mutRate float64, tick int) func(*engine.Agent, *engine.RNG) {
	return func(c *engine.Agent, rng *engine.RNG) {
		mutated := false
		if rng.Float64() < mutRate {
			c.Speed = clamp(c.Speed+rng.NormFloat64()*0.18, 0.65, 2.20)
			mutated = true
		}
		if rng.Float64() < mutRate {
			c.Size = clamp(c.Size+rng.NormFloat64()*0.14, 0.70, 1.65)
			mutated = true
		}
		if rng.Float64() < mutRate {
			c.Sense = clamp(c.Sense+rng.NormFloat64()*14, 65, 190)
			mutated = true
		}
		if mutated {
			c.PushLog(engine.LogEntry{Tick: int32(tick), Kind: engine.LogMutated, Other: int32(c.ID)})
		}
	}
}

func (m *Society) BeginDay(w *engine.World) {
	p := m.params
	var mutateFn func(*engine.Agent, *engine.RNG)
	if engine.Bool(p, "evolve_traits", false) {
		mutRate := clamp(engine.Float(p, "trait_mutation", 0.12), 0, 0.50)
		mutateFn = mutateSocietyTraits(mutRate, w.Tick)
	}
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		childIdx, spawned := SpawnOffspring(w, &w.Agents[idx], mutateFn)
		if spawned {
			w.Agents[childIdx].Wealth = 3
		}
	}
	m.births = m.births[:0]

	if engine.Bool(p, "plague_enabled", false) && w.Day > 0 {
		infected, recovered := 0, 0
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive {
				continue
			}
			if a.InfectionState == StateI {
				infected++
			} else if a.InfectionState == StateR {
				recovered++
			}
		}
		if infected == 0 && recovered == 0 {
			dur := 4 * max(1, w.TicksPerDay)
			seeded := 0
			// Prefer settled village citizens (Foragers/Builders/Traders) before Raiders.
			for pass := 0; pass < 2 && seeded < 2; pass++ {
				for i := range w.Agents {
					a := &w.Agents[i]
					if !a.Alive || a.InfectionState != StateS {
						continue
					}
					if pass == 0 && a.Kind == SocietyRaider {
						continue
					}
					a.InfectionState = StateI
					a.InfectedTick = w.Tick
					a.InfectiousUntil = w.Tick + dur
					a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogInfected, Other: int32(a.ID)})
					w.AddEvent(engine.EventInfected, a.X, a.Y, 1, a.ID)
					seeded++
					if seeded >= 2 {
						break
					}
				}
			}
		}
	}

	PruneEmptyFood(w)
	for i := range w.Agents {
		if w.Agents[i].Alive {
			ResetDaily(&w.Agents[i], w.Day)
			w.Agents[i].LastPayoff = 0
		}
	}

	// Finite logistic regrowth strictly bounded by carrying_capacity.
	capK := max(1, engine.Int(p, "carrying_capacity", 90))
	current := len(w.Foods)
	if current > capK {
		for i := capK; i < len(w.Foods); i++ {
			w.Foods[i].Amount = 0
		}
		PruneEmptyFood(w)
		current = len(w.Foods)
	}
	drought := clamp(engine.Float(p, "drought_severity", 0), 0, 0.95)
	regrowth := clamp(engine.Float(p, "regrowth_rate", 0.35), 0.01, 1.0)
	effRate := regrowth * (1.0 - drought)
	room := capK - current
	if room > 0 && effRate > 0 {
		baseStock := math.Max(float64(current), math.Max(6.0, float64(capK)*0.22))
		sprout := (1.0 - drought) * math.Max(4.0, float64(capK)*0.10)
		if engine.Enum(p, "property_regime", "commons") == "private" {
			effRate *= 1.25
		}
		raw := effRate*baseStock*(1.0-float64(current)/float64(capK)) + sprout
		added := int(math.Round(raw))
		if added < 1 && drought < 0.85 {
			added = 1
		}
		if added > room {
			added = room
		}
		var plotCounts [3]int
		for i := range w.Foods {
			g := ((w.Foods[i].Group % 3) + 3) % 3
			plotCounts[g]++
		}
		for k := 0; k < added; k++ {
			bestPlot := 0
			if plotCounts[1] < plotCounts[bestPlot] {
				bestPlot = 1
			}
			if plotCounts[2] < plotCounts[bestPlot] {
				bestPlot = 2
			}
			m.spawnFoodPellet(w, bestPlot)
			plotCounts[bestPlot]++
		}
	}

	// Treasury emergency grain purchase when healthy and storage has room.
	if m.treasury >= 6 && drought < 0.5 {
		for i := range m.structures {
			st := &m.structures[i]
			if st.Kind == societyStructGranary && st.StoredFood+2 <= st.Capacity {
				m.treasury -= 4
				st.StoredFood += 2
				w.AddRichEvent(engine.Event{
					Kind:    engine.EventTrade,
					Outcome: engine.OutcomeTradeDeal,
					X:       st.X,
					Y:       st.Y,
					Value:   2,
					Role:    engine.RoleYellow,
				})
				break
			}
		}
	}
}

func (m *Society) inShelter(x, y float64) bool {
	r2 := societyShelterRadius * societyShelterRadius
	for i := range m.structures {
		st := &m.structures[i]
		if st.Kind == societyStructShelter && dist2(x, y, st.X, st.Y) <= r2 {
			return true
		}
	}
	return false
}

func (m *Society) structureCounts() (shelters, granaries int) {
	for i := range m.structures {
		if m.structures[i].Kind == societyStructShelter {
			shelters++
		} else {
			granaries++
		}
	}
	return shelters, granaries
}

func (m *Society) nearestGranary(x, y float64, filter func(*societyStructure) bool) (int, bool) {
	bestIdx := -1
	bestD2 := math.Inf(1)
	bestID := math.MaxInt
	for i := range m.structures {
		st := &m.structures[i]
		if st.Kind != societyStructGranary {
			continue
		}
		if filter != nil && !filter(st) {
			continue
		}
		d2 := dist2(x, y, st.X, st.Y)
		if d2 < bestD2 || (d2 == bestD2 && st.ID < bestID) {
			bestD2 = d2
			bestID = st.ID
			bestIdx = i
		}
	}
	return bestIdx, bestIdx >= 0
}

func (m *Society) Step(w *engine.World) {
	p := m.params
	w.RebuildGrids()
	regime := engine.Enum(p, "property_regime", "commons")
	baseBurn := clamp(engine.Float(p, "energy_burn", 0.08), 0.005, 0.5)
	shelterCost := clamp(engine.Float(p, "shelter_cost", 4.0), 1, 20)
	granaryCost := clamp(engine.Float(p, "granary_cost", 6.0), 1, 25)
	capK := max(1, engine.Int(p, "carrying_capacity", 90))
	evolveTraits := engine.Bool(p, "evolve_traits", false)
	plagueOn := engine.Bool(p, "plague_enabled", false)
	plagueBeta := clamp(engine.Float(p, "plague_beta", 0.18), 0, 0.9)
	shelters, granaries := m.structureCounts()
	alive := w.AliveCount()

	var plotFood [3]int
	if regime == "private" {
		for i := range w.Foods {
			f := &w.Foods[i]
			if f.Amount > 0 {
				plotFood[((f.Group%3)+3)%3]++
			}
		}
	}

	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		burn := baseBurn
		if evolveTraits {
			burn *= 0.60 + 0.25*a.Speed*a.Speed + 0.15*a.Size*a.Size
		}
		if plagueOn && a.InfectionState == StateI {
			burn *= 1.35
		}
		if m.inShelter(a.X, a.Y) {
			burn *= 0.55
		}
		a.Energy -= burn
		if a.Energy <= 0 {
			Kill(w, a, engine.EventDied)
			continue
		}

		if a.InfectionState == StateI && w.Tick >= a.InfectiousUntil {
			if a.Energy < 22 && w.RNG.Float64() < 0.25 {
				Kill(w, a, engine.EventDied)
				continue
			}
			a.InfectionState = StateR
			a.RecoveredTick = w.Tick
			a.InfectiousUntil = w.Tick + 20*max(1, w.TicksPerDay)
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogRecovered, Other: int32(a.ID)})
			w.AddEvent(engine.EventRecovered, a.X, a.Y, 0, a.ID)
		} else if a.InfectionState == StateR && a.InfectiousUntil > 0 && w.Tick >= a.InfectiousUntil {
			a.InfectionState = StateS
		}

		switch a.Kind {
		case SocietyForager:
			m.stepForager(w, a, regime, capK, &plotFood)
		case SocietyBuilder:
			m.stepBuilder(w, a, regime, alive, capK, shelterCost, granaryCost, &shelters, &granaries, &plotFood)
		case SocietyTrader:
			m.stepTrader(w, a, regime, capK, &plotFood)
		case SocietyRaider:
			m.stepRaider(w, a, regime, capK, &plotFood)
		}
		Bound(a, w)
	}

	if plagueOn && plagueBeta > 0 {
		const plagueRadius = 34.0
		const r2 = plagueRadius * plagueRadius
		perTick := 1 - math.Pow(1-plagueBeta, 8.0/float64(max(1, w.TicksPerDay)))
		dur := 4 * max(1, w.TicksPerDay)
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive || a.InfectionState != StateI {
				continue
			}
			candidates := w.AgentGrid.QueryCircle(a.X, a.Y, plagueRadius, nil)
			for _, id := range candidates {
				j, ok := w.Find(id)
				if !ok || j == i {
					continue
				}
				b := &w.Agents[j]
				if !b.Alive || b.InfectionState != StateS || dist2(a.X, a.Y, b.X, b.Y) > r2 {
					continue
				}
				prob := perTick
				if m.inShelter(b.X, b.Y) {
					prob *= 0.5
				}
				if w.RNG.Float64() < prob {
					b.InfectionState = StateI
					b.InfectedTick = w.Tick
					b.InfectiousUntil = w.Tick + dur
					b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogInfected, Other: int32(b.ID)})
					w.AddRichEvent(engine.Event{
						Kind:     engine.EventInfected,
						Outcome:  engine.OutcomeInfect,
						X:        a.X,
						Y:        a.Y,
						X2:       b.X,
						Y2:       b.Y,
						HasLink:  true,
						Value:    1,
						TargetID: b.ID,
						Role:     engine.RoleAlert,
					})
				}
			}
		}
	}
}

func (m *Society) seekAndEatFood(w *engine.World, a *engine.Agent, regime string, capK int, plotFood *[3]int) bool {
	ownPlot := ((a.Community % 3) + 3) % 3
	// Conservation floor in private regime: leave minimal brood stock once fed.
	if regime == "private" && a.Food >= 1.2 && plotFood[ownPlot] <= max(2, capK/12) {
		return false
	}
	fIdx, ok := w.FoodGrid.QueryNearest(a.X, a.Y, a.Sense*1.6, func(id int) (float64, float64) {
		i, found := w.FindFood(id)
		if !found {
			return 0, 0
		}
		return w.Foods[i].X, w.Foods[i].Y
	}, func(id int) bool {
		i, found := w.FindFood(id)
		if !found || w.Foods[i].Amount <= 0 {
			return false
		}
		if regime == "private" && a.Food >= 0.45 && ((w.Foods[i].Group%3)+3)%3 != ownPlot {
			return false
		}
		return true
	})
	if !ok {
		return false
	}
	fi, found := w.FindFood(fIdx)
	if !found || w.Foods[fi].Amount <= 0 {
		return false
	}
	f := &w.Foods[fi]
	if Contact(a.X, a.Y, f.X, f.Y, 16) {
		f.Amount = 0
		g := ((f.Group % 3) + 3) % 3
		if plotFood[g] > 0 {
			plotFood[g]--
		}
		a.Food += 1.0
		a.FoodEatenToday += 1.0
		a.Energy = math.Min(130, a.Energy+14)
		a.Wealth += 1.0
		a.DailyPayoff += 1.0
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogFood, Other: int32(f.ID), Value: 1})
		w.AddEvent(engine.EventFood, f.X, f.Y, 1, a.ID)
	} else {
		Steer(a, f.X, f.Y, a.Speed*1.75)
	}
	return true
}

func (m *Society) depositToGranary(w *engine.World, a *engine.Agent) bool {
	if a.Food <= 1.6 {
		return false
	}
	gIdx, ok := m.nearestGranary(a.X, a.Y, func(st *societyStructure) bool {
		return st.StoredFood+1 <= st.Capacity
	})
	if !ok {
		return false
	}
	st := &m.structures[gIdx]
	if Contact(a.X, a.Y, st.X, st.Y, 24) {
		st.StoredFood = math.Min(st.Capacity, st.StoredFood+1)
		a.Food -= 1.0
		a.Wealth += 2.0
		a.DailyPayoff += 1.0
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(st.ID), Value: 2})
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventTrade,
			Outcome:  engine.OutcomeTradeDeal,
			X:        st.X,
			Y:        st.Y,
			TargetID: a.ID,
			Value:    2,
			Role:     engine.RoleYellow,
		})
	} else {
		Steer(a, st.X, st.Y, a.Speed*1.65)
	}
	return true
}

func (m *Society) stepForager(w *engine.World, a *engine.Agent, regime string, capK int, plotFood *[3]int) {
	if m.depositToGranary(w, a) {
		return
	}
	if m.seekAndEatFood(w, a, regime, capK, plotFood) {
		return
	}
	if a.Food >= 1.0 {
		Steer(a, a.HomeX, a.HomeY, a.Speed*1.2)
	} else {
		Wander(a, w.RNG, a.Speed*1.35)
	}
}

func (m *Society) stepBuilder(
	w *engine.World,
	a *engine.Agent,
	regime string,
	alive, capK int,
	shelterCost, granaryCost float64,
	shelters, granaries *int,
	plotFood *[3]int,
) {
	// If hungry, eat first so Builders sustain themselves.
	if a.Food < 0.8 && m.seekAndEatFood(w, a, regime, capK, plotFood) {
		return
	}
	wantGranary := *granaries < max(2, alive/18)
	wantShelter := *shelters < max(3, alive/12)
	if !wantGranary && !wantShelter {
		if !m.seekAndEatFood(w, a, regime, capK, plotFood) {
			Wander(a, w.RNG, a.Speed*1.2)
		}
		return
	}

	buildKind := -1
	needCost := 0.0
	switch {
	case wantGranary && a.Surplus >= granaryCost:
		buildKind = societyStructGranary
		needCost = granaryCost
	case wantShelter && a.Surplus >= shelterCost:
		buildKind = societyStructShelter
		needCost = shelterCost
	}

	if buildKind >= 0 {
		plot := ((a.Community % 3) + 3) % 3
		ang := float64(m.nextStructID%6)*math.Pi/3 + 0.4
		bx := clamp(m.plotCenters[plot][0]+math.Cos(ang)*42, 55, w.Bounds-55)
		by := clamp(m.plotCenters[plot][1]+math.Sin(ang)*42, 55, w.Bounds-55)
		if Contact(a.X, a.Y, bx, by, 24) {
			a.Surplus = math.Max(0, a.Surplus-needCost)
			st := societyStructure{
				Kind:    buildKind,
				X:       bx,
				Y:       by,
				OwnerID: a.ID,
				Plot:    plot,
			}
			if buildKind == societyStructGranary {
				st.Capacity = societyGranaryCap
				*granaries++
			} else {
				*shelters++
			}
			m.addStructure(st)
			a.Wealth += 3.5
			a.DailyPayoff += 2.0
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(st.ID), Value: 3.5})
			w.AddRichEvent(engine.Event{
				Kind:     engine.EventReproduced,
				Outcome:  engine.OutcomeShare,
				X:        bx,
				Y:        by,
				TargetID: a.ID,
				Value:    1,
				Role:     engine.RolePrimary,
			})
		} else {
			Steer(a, bx, by, a.Speed*1.55)
		}
		return
	}

	// Gather timber/stone at nearest material node.
	node := m.materialNodes[((a.Community%3)+3)%3]
	if Contact(a.X, a.Y, node[0], node[1], 28) {
		a.Surplus = math.Min(granaryCost+shelterCost, a.Surplus+0.05)
	} else {
		Steer(a, node[0], node[1], a.Speed*1.55)
	}
}

func (m *Society) stepTrader(w *engine.World, a *engine.Agent, regime string, capK int, plotFood *[3]int) {
	if a.Food < 0.85 {
		// Try buying wholesale food from a surplus granary or foraging.
		gIdx, ok := m.nearestGranary(a.X, a.Y, func(st *societyStructure) bool {
			return st.StoredFood >= 1.5
		})
		if ok && a.Wealth >= 2 {
			st := &m.structures[gIdx]
			if Contact(a.X, a.Y, st.X, st.Y, 24) {
				st.StoredFood -= 1.0
				a.Food += 1.0
				a.FoodEatenToday += 1.0
				a.Wealth -= 1.5
				m.treasury += 0.5
				return
			}
			Steer(a, st.X, st.Y, a.Speed*1.6)
			return
		}
		if m.seekAndEatFood(w, a, regime, capK, plotFood) {
			return
		}
	}

	// Look for hungry neighbor to trade granary/surplus food for coins.
	gIdx, hasGranaryStock := m.nearestGranary(a.X, a.Y, func(st *societyStructure) bool {
		return st.StoredFood >= 1.0
	})
	if a.Food > 1.2 || hasGranaryStock {
		hungryID, found := NearestInGrid(w, a.X, a.Y, a.Sense*1.6, func(other *engine.Agent) bool {
			return other.ID != a.ID && other.Kind != SocietyRaider && other.Food < 0.8 && w.Tick-other.LastInteractionTick >= 25
		})
		if found {
			oi, _ := w.Find(hungryID)
			q := &w.Agents[oi]
			if Contact(a.X, a.Y, q.X, q.Y, 22) {
				if a.Food > 1.2 {
					a.Food -= 0.75
				} else if hasGranaryStock {
					m.structures[gIdx].StoredFood = math.Max(0, m.structures[gIdx].StoredFood-0.9)
				}
				q.Food += 0.9
				q.FoodEatenToday += 0.9
				q.LastInteractionTick = w.Tick
				a.LastInteractionTick = w.Tick
				a.Food += 0.2
				a.Wealth += 2.0
				q.Wealth = math.Max(0, q.Wealth-1.5)
				a.DailyPayoff += 1.5
				a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(q.ID), Value: 2})
				q.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogTrade, Other: int32(a.ID), Value: 0.9})
				w.AddRichEvent(engine.Event{
					Kind:     engine.EventTrade,
					Outcome:  engine.OutcomeTradeDeal,
					X:        a.X,
					Y:        a.Y,
					X2:       q.X,
					Y2:       q.Y,
					HasLink:  true,
					TargetID: a.ID,
					Value:    2,
					Role:     engine.RoleYellow,
				})
			} else {
				Steer(a, q.X, q.Y, a.Speed*1.65)
			}
			return
		}
	}

	// Patrol trade routes between central plaza and village plots.
	if (w.Tick/90+a.ID)%2 == 0 {
		plot := m.plotCenters[(a.Community+w.Day+w.Tick/120)%3]
		ang := float64(w.Tick)*0.02 + float64(a.ID)*0.7
		tx := clamp(plot[0]+math.Cos(ang)*32, 40, w.Bounds-40)
		ty := clamp(plot[1]+math.Sin(ang)*32, 40, w.Bounds-40)
		Steer(a, tx, ty, a.Speed*1.3)
	} else {
		ang := float64(w.Tick)*0.025 + float64(a.ID)*0.9
		tx := m.plaza[0] + math.Cos(ang)*58
		ty := m.plaza[1] + math.Sin(ang)*58
		Steer(a, tx, ty, a.Speed*1.25)
	}
}

func (m *Society) stepRaider(w *engine.World, a *engine.Agent, regime string, capK int, plotFood *[3]int) {
	if w.Tick-a.LastInteractionTick >= 20 {
		victimID, ok := NearestInGrid(w, a.X, a.Y, a.Sense*1.5, func(other *engine.Agent) bool {
			return other.ID != a.ID && other.Kind != SocietyRaider && (other.Food > 0.5 || other.Wealth > 3)
		})
		if ok {
			vi, _ := w.Find(victimID)
			q := &w.Agents[vi]
			if Contact(a.X, a.Y, q.X, q.Y, 18) {
				a.LastInteractionTick = w.Tick
				protected := regime == "private" || m.inShelter(q.X, q.Y)
				if protected && w.RNG.Float64() < 0.60 {
					a.Energy = math.Max(1, a.Energy-14)
					q.Energy = math.Max(1, q.Energy-2)
					a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(q.ID), Value: 0})
					w.AddRichEvent(engine.Event{
						Kind:     engine.EventContest,
						Outcome:  engine.OutcomeFight,
						X:        a.X,
						Y:        a.Y,
						X2:       q.X,
						Y2:       q.Y,
						HasLink:  true,
						TargetID: a.ID,
						Role:     engine.RoleAlert,
					})
				} else {
					stolenFood := math.Min(0.85, math.Max(0, q.Food*0.65))
					stolenCoins := math.Min(2.0, q.Wealth*0.5)
					q.Food -= stolenFood
					q.Wealth -= stolenCoins
					a.Food += stolenFood
					a.FoodEatenToday += stolenFood
					a.Wealth += stolenCoins
					a.DailyPayoff += stolenFood + 0.5
					a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(q.ID), Value: float32(stolenCoins)})
					w.AddRichEvent(engine.Event{
						Kind:     engine.EventContest,
						Outcome:  engine.OutcomeSteal,
						X:        a.X,
						Y:        a.Y,
						X2:       q.X,
						Y2:       q.Y,
						HasLink:  true,
						TargetID: a.ID,
						Value:    stolenCoins,
						Role:     engine.RoleAlert,
					})
				}
			} else {
				Steer(a, q.X, q.Y, a.Speed*1.85)
			}
			return
		}
	}

	if a.Food < 0.9 {
		// Raid unguarded granary if available, otherwise forage.
		gIdx, ok := m.nearestGranary(a.X, a.Y, func(st *societyStructure) bool {
			return st.StoredFood >= 1.5
		})
		if ok && regime == "commons" {
			st := &m.structures[gIdx]
			if Contact(a.X, a.Y, st.X, st.Y, 22) {
				st.StoredFood = math.Max(0, st.StoredFood-0.8)
				a.Food += 0.8
				a.FoodEatenToday += 0.8
				a.LastInteractionTick = w.Tick
				w.AddRichEvent(engine.Event{
					Kind:     engine.EventContest,
					Outcome:  engine.OutcomeSteal,
					X:        a.X,
					Y:        a.Y,
					X2:       st.X,
					Y2:       st.Y,
					HasLink:  true,
					TargetID: a.ID,
					Role:     engine.RoleAlert,
				})
			} else {
				Steer(a, st.X, st.Y, a.Speed*1.7)
			}
			return
		}
		if m.seekAndEatFood(w, a, regime, capK, plotFood) {
			return
		}
	}
	Wander(a, w.RNG, a.Speed*1.4)
}

func (m *Society) EndDay(w *engine.World) {
	p := m.params
	taxRate := clamp(engine.Float(p, "tax_rate", 0.12), 0, 0.5)
	regime := engine.Enum(p, "property_regime", "commons")
	allowSwitch := engine.Bool(p, "role_switching", true)
	shelters, granaries := m.structureCounts()

	// 1. Granary rationing saves hungry citizens during droughts/shortages.
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Food >= 1.0 {
			continue
		}
		gIdx, ok := m.nearestGranary(a.X, a.Y, func(st *societyStructure) bool {
			return st.StoredFood >= 1.0
		})
		if ok {
			st := &m.structures[gIdx]
			need := math.Min(st.StoredFood, 1.0-a.Food)
			st.StoredFood -= need
			a.Food += need
			a.Energy = math.Min(120, a.Energy+12)
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogFood, Other: int32(st.ID), Value: float32(need)})
		}
	}

	// 2. Taxes -> Treasury -> Builder public-works stipend.
	var builderIndices []int
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if taxRate > 0 && a.Wealth > 2 {
			tax := (a.Wealth - 2) * taxRate
			a.Wealth -= tax
			m.treasury += tax
		}
		if a.Kind == SocietyBuilder {
			builderIndices = append(builderIndices, i)
		}
	}
	if len(builderIndices) > 0 && m.treasury >= float64(len(builderIndices))*0.5 {
		stipend := math.Min(1.5, m.treasury/float64(len(builderIndices)))
		for _, idx := range builderIndices {
			w.Agents[idx].Wealth += stipend
			m.treasury -= stipend
		}
	}

	// 3. Survival & Reproduction.
	hungryCount := 0
	aliveCount := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Energy <= 5 || !SurvivalRoll(w.RNG, a.Food) {
			Kill(w, a, engine.EventDied)
			continue
		}
		aliveCount++
		a.AgeDays++
		a.Energy = clamp(a.Energy+a.Food*8-6, 10, 130)
		if a.Food < 1.0 {
			hungryCount++
		}
		if a.Food >= 1.8 && a.Energy >= 45 && aliveCount < w.MaxAgents {
			if w.RNG.Float64() < clamp(a.Food-1.35, 0.15, 0.75) {
				m.births = append(m.births, a.ID)
			}
		}
	}

	// 4. Emergent Role Switching driven by food, infrastructure & inequality.
	if allowSwitch && aliveCount > 0 {
		gini := m.computeGini(w)
		needShelters := shelters < max(3, aliveCount/12) || granaries < max(2, aliveCount/18)
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive || w.RNG.Float64() >= 0.12 {
				continue
			}
			switch {
			case hungryCount > aliveCount/3 && a.Kind != SocietyForager:
				a.Kind = SocietyForager
			case needShelters && a.Kind == SocietyForager && a.Food >= 1.2:
				a.Kind = SocietyBuilder
			case regime == "commons" && gini > 0.30 && a.Wealth < 5 && a.Kind == SocietyForager:
				a.Kind = SocietyRaider
			case regime == "private" && a.Kind == SocietyRaider && a.Wealth >= 6:
				a.Kind = SocietyTrader
			case a.Food >= 1.6 && a.Wealth >= 10 && a.Kind == SocietyForager && granaries > 0:
				a.Kind = SocietyTrader
			}
		}
	}

	w.CompactDeadAgents()
	PruneEmptyFood(w)
}

func (m *Society) computeGini(w *engine.World) float64 {
	var vals []float64
	for i := range w.Agents {
		if w.Agents[i].Alive {
			vals = append(vals, math.Max(0, w.Agents[i].Wealth))
		}
	}
	n := len(vals)
	if n < 2 {
		return 0
	}
	sort.Float64s(vals)
	sum := 0.0
	weighted := 0.0
	for i, v := range vals {
		sum += v
		weighted += float64(2*(i+1)-n-1) * v
	}
	if sum <= 0 {
		return 0
	}
	return clamp(weighted/(float64(n)*sum), 0, 1)
}

func (m *Society) countsAndStocks(w *engine.World) (foragers, builders, traders, raiders, shelters, granaries int, granaryFood, materials float64) {
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		materials += a.Surplus
		switch a.Kind {
		case SocietyBuilder:
			builders++
		case SocietyTrader:
			traders++
		case SocietyRaider:
			raiders++
		default:
			foragers++
		}
	}
	for i := range m.structures {
		st := &m.structures[i]
		if st.Kind == societyStructShelter {
			shelters++
		} else {
			granaries++
			granaryFood += st.StoredFood
		}
	}
	return
}

func (m *Society) Telemetry(w *engine.World) engine.Telemetry {
	foragers, builders, traders, raiders, shelters, granaries, granaryFood, materials := m.countsAndStocks(w)
	foodStock := 0.0
	for i := range w.Foods {
		if w.Foods[i].Amount > 0 {
			foodStock += w.Foods[i].Amount
		}
	}
	drought := clamp(engine.Float(m.params, "drought_severity", 0), 0, 0.95)
	gini := m.computeGini(w)

	var wealths, energies, speeds, sizes []float64
	infected, recovered := 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Alive {
			wealths = append(wealths, a.Wealth)
			energies = append(energies, a.Energy)
			speeds = append(speeds, a.Speed)
			sizes = append(sizes, a.Size)
			if a.InfectionState == StateI {
				infected++
			} else if a.InfectionState == StateR {
				recovered++
			}
		}
	}

	t := engine.Telemetry{
		Day:        w.Day,
		Population: foragers + builders + traders + raiders,
		Society: &engine.SocietyTelemetry{
			Foragers:    foragers,
			Builders:    builders,
			Traders:     traders,
			Raiders:     raiders,
			Shelters:    shelters,
			Granaries:   granaries,
			FoodStock:   foodStock,
			GranaryFood: granaryFood,
			Materials:   materials,
			Treasury:    m.treasury,
			Gini:        gini,
			Drought:     drought,
		},
	}
	t.AddGroup("forager", "Foragers", foragers)
	t.AddGroup("builder", "Builders", builders)
	t.AddGroup("trader", "Traders", traders)
	t.AddGroup("raider", "Raiders", raiders)
	t.AddMetric("food_stock", "Food stock", foodStock)
	t.AddMetric("granary_food", "Granary reserves", granaryFood)
	t.AddMetric("shelters", "Shelters", float64(shelters))
	t.AddMetric("granaries", "Granaries", float64(granaries))
	t.AddMetric("treasury", "Treasury", m.treasury)
	t.AddMetric("gini", "Gini", gini)
	t.AddMetric("drought", "Drought", drought)
	t.AddTrait("wealth", "Mean wealth", Mean(wealths))
	t.AddTrait("energy", "Mean energy", Mean(energies))
	if engine.Bool(m.params, "evolve_traits", false) {
		t.AddTrait("speed", "Mean speed", Mean(speeds))
		t.AddTrait("size", "Mean size", Mean(sizes))
		t.Histograms = append(t.Histograms, Histogram("speed", "Speed", speeds, 10))
	}
	if engine.Bool(m.params, "plague_enabled", false) || infected > 0 || recovered > 0 {
		t.AddMetric("infected", "Infected", float64(infected))
		t.AddMetric("recovered", "Recovered", float64(recovered))
	}
	t.Histograms = append(t.Histograms, Histogram("wealth", "Wealth", wealths, 10))
	return t
}

func (m *Society) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartSociety, Title: "Commons", XLabel: "Day", YLabel: "Stock"})
	return out
}

func (m *Society) Formulas() []engine.FormulaLine {
	return []engine.FormulaLine{
		{Label: "Regrowth", Expression: "dF = r*(1 - drought)*F*(1 - F/K)"},
		{Label: "Shelter", Expression: "burn_sheltered = 0.55 * base_burn"},
		{Label: "Granary", Expression: "ration = min(stored, max(0, 1 - food))"},
		{Label: "Treasury", Expression: "tax = tax_rate * max(0, wealth - 2)"},
		{Label: "Inequality", Expression: "G = sum((2i - n - 1)*w_i) / (n * sum(w_i))"},
	}
}

func societyRoleName(kind int) string {
	switch kind {
	case SocietyBuilder:
		return "Builder"
	case SocietyTrader:
		return "Trader"
	case SocietyRaider:
		return "Raider"
	default:
		return "Forager"
	}
}

func (m *Society) DescribeAgent(_ *engine.World, a *engine.Agent) engine.AgentInfo {
	plotLabel := fmt.Sprintf("Plot %c", 'A'+((a.Community%3)+3)%3)
	fields := []engine.InfoField{
		{Label: "Role", Value: societyRoleName(a.Kind)},
		{Label: "Home", Value: plotLabel},
		{Label: "Food today", Value: fmt.Sprintf("%.2f", a.Food)},
		{Label: "Energy", Value: fmt.Sprintf("%.1f", a.Energy)},
		{Label: "Materials", Value: fmt.Sprintf("%.1f", a.Surplus)},
		{Label: "Coins", Value: fmt.Sprintf("%.1f", a.Wealth)},
		{Label: "Age / Kids", Value: fmt.Sprintf("%dd · %d", a.AgeDays, a.Offspring)},
	}
	if engine.Bool(m.params, "evolve_traits", false) {
		fields = append(fields, engine.InfoField{Label: "Speed / Size", Value: fmt.Sprintf("%.2f · %.2f", a.Speed, a.Size)})
	}
	switch a.InfectionState {
	case StateI:
		fields = append(fields, engine.InfoField{Label: "Health", Value: "Infected"})
	case StateR:
		fields = append(fields, engine.InfoField{Label: "Health", Value: "Recovered"})
	}
	info := engine.AgentInfo{
		Title:  fmt.Sprintf("%s #%d", societyRoleName(a.Kind), a.ID),
		Fields: fields,
	}
	for i := 0; i < a.LogCount; i++ {
		e := a.Log[i]
		info.Log = append(info.Log, fmt.Sprintf("t%d %s", e.Tick, e.Kind))
	}
	return info
}

func (m *Society) Visual(_ *engine.World, a *engine.Agent) engine.AgentVisual {
	v := engine.AgentVisual{Role: engine.RoleTertiary, Accessory: engine.AccessoryNone, Label: "Forager", Alpha: 1}
	switch a.Kind {
	case SocietyBuilder:
		v = engine.AgentVisual{Role: engine.RolePrimary, Accessory: engine.AccessoryCrest, Label: "Builder", Alpha: 1}
	case SocietyTrader:
		v = engine.AgentVisual{Role: engine.RoleYellow, Accessory: engine.AccessoryCrown, Label: "Trader", Alpha: 1}
	case SocietyRaider:
		v = engine.AgentVisual{Role: engine.RoleAlert, Accessory: engine.AccessoryHorns, Label: "Raider", Alpha: 1}
	}
	switch a.InfectionState {
	case StateI:
		v.Ring = engine.RingInfected
	case StateR:
		v.Ring = engine.RingRecovered
	}
	return v
}

func (m *Society) Overlays(w *engine.World) []engine.Overlay {
	regime := engine.Enum(m.params, "property_regime", "commons")
	out := make([]engine.Overlay, 0, 7+len(m.structures))
	out = append(out, engine.Overlay{
		Kind:   engine.OverlayPlaza,
		X:      m.plaza[0],
		Y:      m.plaza[1],
		Radius: 56,
		Color:  engine.RoleYellow,
		Label:  "Market Plaza",
	})
	grovePrefix := "Commons "
	groveColor := engine.RoleTertiary
	if regime == "private" {
		grovePrefix = "Plot "
		groveColor = engine.RolePrimary
	}
	plotR := clamp(w.Bounds*0.14, 24, 115)
	for k := 0; k < 3; k++ {
		out = append(out, engine.Overlay{
			Kind:   engine.OverlayCircle,
			X:      m.plotCenters[k][0],
			Y:      m.plotCenters[k][1],
			Radius: plotR,
			Color:  groveColor,
			Label:  fmt.Sprintf("%s%c", grovePrefix, 'A'+k),
		})
		out = append(out, engine.Overlay{
			Kind:  engine.OverlayTree,
			X:     m.materialNodes[k][0],
			Y:     m.materialNodes[k][1],
			Color: engine.RoleSecondary,
		})
	}
	for i := range m.structures {
		st := &m.structures[i]
		if st.Kind == societyStructShelter {
			out = append(out, engine.Overlay{
				Kind:  engine.OverlayShelter,
				X:     st.X,
				Y:     st.Y,
				Color: engine.RolePrimary,
			})
		} else {
			out = append(out, engine.Overlay{
				Kind:   engine.OverlayGranary,
				X:      st.X,
				Y:      st.Y,
				Radius: st.StoredFood,
				X2:     st.Capacity,
				Color:  engine.RoleYellow,
				Label:  fmt.Sprintf("%.0f/%.0f", st.StoredFood, st.Capacity),
			})
		}
	}
	return out
}

func (m *Society) Story(w *engine.World) engine.StageStory {
	foragers, builders, traders, raiders, shelters, granaries, granaryFood, _ := m.countsAndStocks(w)
	drought := clamp(engine.Float(m.params, "drought_severity", 0), 0, 0.95)
	regime := engine.Enum(m.params, "property_regime", "commons")
	foodCount := len(w.Foods)
	pop := foragers + builders + traders + raiders
	infected := 0
	for i := range w.Agents {
		if w.Agents[i].Alive && w.Agents[i].InfectionState == StateI {
			infected++
		}
	}

	phase := "Open Commons"
	if regime == "private" {
		phase = "Private Plots"
	}
	switch {
	case infected >= 3:
		phase = "Plague Outbreak"
	case drought >= 0.6:
		phase = "Severe Drought"
	case foodCount < max(4, pop/4) && granaryFood < 3:
		phase = "Famine Risk"
	case granaryFood >= 15 && shelters >= 2:
		phase = "Resilient Village"
	}

	shelterWord := fmt.Sprintf("%d shelters", shelters)
	if shelters == 1 {
		shelterWord = "1 shelter"
	}
	granaryWord := fmt.Sprintf("%d granaries", granaries)
	if granaries == 1 {
		granaryWord = "1 granary"
	}
	summary := fmt.Sprintf("Food %d · Granary %.0f · %s · %s · Coins %.0f",
		foodCount, granaryFood, shelterWord, granaryWord, m.treasury)
	if engine.Bool(m.params, "plague_enabled", false) || infected > 0 {
		summary += fmt.Sprintf(" · Infected %d", infected)
	}

	return engine.StageStory{
		Phase:   phase,
		Summary: summary,
		Legend: []engine.LegendItem{
			{Label: "Forager", Detail: "Harvests & stores", Role: engine.RoleTertiary, Swatch: engine.SwatchBlob, Count: foragers, HasCount: true},
			{Label: "Builder", Detail: "Builds shelters/silos", Role: engine.RolePrimary, Accessory: engine.AccessoryCrest, Swatch: engine.SwatchBlob, Count: builders, HasCount: true},
			{Label: "Trader", Detail: "Distributes food", Role: engine.RoleYellow, Accessory: engine.AccessoryCrown, Swatch: engine.SwatchBlob, Count: traders, HasCount: true},
			{Label: "Raider", Detail: "Steals food/coins", Role: engine.RoleAlert, Accessory: engine.AccessoryHorns, Swatch: engine.SwatchBlob, Count: raiders, HasCount: true},
			{Label: "Grove Food", Detail: "Regenerates daily", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodPellet},
		},
	}
}

func (m *Society) BriefLabel(_ *engine.World, a *engine.Agent) string {
	return fmt.Sprintf("%s · %.1f food", societyRoleName(a.Kind), a.Food)
}
