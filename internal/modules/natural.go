package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var naturalSpecs = []engine.ParamSpec{
	intSpec("starting_population", "Starting population", "Presets", "World", 80, 1, 500, engine.ApplyRestart),
	floatSpec("starting_energy", "Starting energy", "Presets", "World", 100, 10, 500, 5, engine.ApplyRestart),
	intSpec("food_count", "Food per day", "Environment", "Food", 250, 0, 2000, engine.ApplyLive),
	enumSpec("food_distribution", "Food distribution", "Environment", "Food", "uniform", []string{"uniform", "clusters", "seasonal"}, engine.ApplyRestart),
	intSpec("cluster_count", "Cluster count", "Environment", "Food", 6, 1, 40, engine.ApplyLive),
	floatSpec("cluster_radius", "Cluster radius", "Environment", "Food", 60, 10, 300, 5, engine.ApplyLive),
	intSpec("season_period", "Season period (days)", "Environment", "Food", 40, 5, 400, engine.ApplyLive),
	floatSpec("food_energy", "Food energy", "Environment", "Food", 40, 1, 200, 1, engine.ApplyLive),
	floatSpec("c_v", "Speed cost c_v", "Rules", "Energy", 0.005, 0, 0.1, 0.0005, engine.ApplyLive),
	floatSpec("c_r", "Sense cost c_r", "Rules", "Energy", 0.0002, 0, 0.1, 0.0001, engine.ApplyLive),
	floatSpec("c_basal", "Basal cost c_basal", "Rules", "Energy", 0.002, 0, 0.1, 0.0005, engine.ApplyLive),
	floatSpec("home_band", "Home band", "Rules", "Survival", 45, 5, 300, 5, engine.ApplyLive),
	floatSpec("reproduction_threshold", "Reproduction food", "Rules", "Survival", 2, 1, 6, 0.5, engine.ApplyLive),
	floatSpec("mutation_prob", "Trait mutation probability", "Mutations", "Traits", 0.05, 0, 1, 0.01, engine.ApplyLive),
	floatSpec("mutation_speed", "Speed mutation sigma", "Mutations", "Traits", 0.04, 0, 0.5, 0.01, engine.ApplyLive),
	floatSpec("mutation_size", "Size mutation sigma", "Mutations", "Traits", 0.04, 0, 0.5, 0.01, engine.ApplyLive),
	floatSpec("mutation_sense", "Sense mutation sigma", "Mutations", "Traits", 3, 0, 40, 1, engine.ApplyLive),
	floatSpec("min_speed", "Minimum speed", "Rules", "Traits", 0.4, 0.1, 2, 0.05, engine.ApplyRestart),
	floatSpec("max_speed", "Maximum speed", "Rules", "Traits", 2.5, 0.5, 4, 0.05, engine.ApplyRestart),
	floatSpec("min_size", "Minimum size", "Rules", "Traits", 0.5, 0.1, 2, 0.05, engine.ApplyRestart),
	floatSpec("max_size", "Maximum size", "Rules", "Traits", 2.0, 0.5, 3, 0.05, engine.ApplyRestart),
	floatSpec("min_sense", "Minimum sense", "Rules", "Traits", 20, 5, 100, 1, engine.ApplyRestart),
	floatSpec("max_sense", "Maximum sense", "Rules", "Traits", 140, 40, 300, 5, engine.ApplyRestart),
	boolSpec("predation", "Predation enabled", "Rules", "Predation", false, engine.ApplyLive),
	floatSpec("predation_ratio", "Predation size ratio", "Rules", "Predation", 1.2, 1, 3, 0.05, engine.ApplyLive),
	floatSpec("predation_gain", "Predation gain", "Rules", "Predation", 1.5, 0, 10, 0.1, engine.ApplyLive),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

var sineTable [64]float64

func init() {
	for i := range sineTable {
		sineTable[i] = math.Sin(2 * math.Pi * float64(i) / float64(len(sineTable)))
	}
}

// Natural implements natural selection with evolvable speed, size, and sense.
type Natural struct {
	params     engine.Params
	births     []int
	clusters   [][2]float64
	mutateHook func(*engine.Agent, *engine.RNG)
}

func NewNatural() *Natural {
	return &Natural{params: engine.DefaultsOf(naturalSpecs)}
}

func (m *Natural) ID() engine.ModuleID { return engine.ModuleNatural }
func (m *Natural) Info() engine.ModuleInfo {
	return engine.ModuleInfo{
		ID:          engine.ModuleNatural,
		Name:        "Natural Selection",
		Short:       "Traits",
		Description: "Evolving speed, size, and sense trade off against food and survival.",
	}
}
func (m *Natural) ParamSpecs() []engine.ParamSpec { return naturalSpecs }
func (m *Natural) DefaultParams() engine.Params   { return engine.DefaultsOf(naturalSpecs) }
func (m *Natural) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *Natural) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(naturalSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(naturalSpecs), p)
	return nil
}
func (m *Natural) Clone() engine.Module {
	return &Natural{
		params:   m.Params(),
		births:   append([]int(nil), m.births...),
		clusters: append([][2]float64(nil), m.clusters...),
	}
}

func (m *Natural) Init(w *engine.World) {
	m.births = m.births[:0]
	m.clusters = m.clusters[:0]
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	n := engine.Int(p, "starting_population", 80)
	energy := engine.Float(p, "starting_energy", 100)
	minSpeed := engine.Float(p, "min_speed", 0.4)
	maxSpeed := engine.Float(p, "max_speed", 2.5)
	minSize := engine.Float(p, "min_size", 0.5)
	maxSize := engine.Float(p, "max_size", 2.0)
	minSense := engine.Float(p, "min_sense", 20)
	maxSense := engine.Float(p, "max_sense", 140)
	inset := math.Min(engine.Float(p, "home_band", 45)*0.5, 22)
	cx, cy := w.Bounds/2, w.Bounds/2
	for i := 0; i < n; i++ {
		x, y := PerimeterPoint(w.Bounds, inset, i, n, w.RNG)
		a := engine.Agent{
			X:          x,
			Y:          y,
			HomeX:      x,
			HomeY:      y,
			Size:       w.RNG.Range(minSize*1.3, maxSize*0.75),
			Speed:      w.RNG.Range(minSpeed*1.2, maxSpeed*0.7),
			Sense:      w.RNG.Range(minSense*1.5, maxSense*0.65),
			Energy:     energy,
			Generation: 1,
			Heading:    math.Atan2(cy-y, cx-x),
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
}

func (m *Natural) BeginDay(w *engine.World) {
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		SpawnOffspring(w, &w.Agents[idx], m.mutate)
	}
	m.births = m.births[:0]
	for i := range w.Agents {
		if w.Agents[i].Alive {
			ResetDaily(&w.Agents[i], w.Day)
		}
	}
	w.ClearFood()
	m.spawnFood(w)
}

func (m *Natural) spawnFood(w *engine.World) {
	m.clusters = m.clusters[:0]
	p := m.params
	count := engine.Int(p, "food_count", 250)
	if engine.Enum(p, "food_distribution", "uniform") == "seasonal" {
		period := engine.Int(p, "season_period", 40)
		phase := 0
		if period > 0 {
			phase = (w.Day % period) * len(sineTable) / period
		}
		factor := 0.65 + 0.35*sineTable[phase]
		count = int(float64(count)*factor + 0.5)
	}
	if count <= 0 {
		return
	}
	inset := 4.0
	if w.Bounds > 120 {
		inset = clamp(engine.Float(p, "home_band", 45)*0.95, 24, w.Bounds*0.22)
	}
	energy := engine.Float(p, "food_energy", 40)
	switch engine.Enum(p, "food_distribution", "uniform") {
	case "clusters":
		clusters := engine.Int(p, "cluster_count", 6)
		radius := engine.Float(p, "cluster_radius", 60)
		centerLo := math.Min(w.Bounds/2, inset+20)
		centerHi := math.Max(centerLo, w.Bounds-inset-20)
		for i := 0; i < clusters; i++ {
			m.clusters = append(m.clusters, [2]float64{
				w.RNG.Range(centerLo, centerHi),
				w.RNG.Range(centerLo, centerHi),
			})
		}
		for i := 0; i < count; i++ {
			c := i % clusters
			angle := w.RNG.Range(0, 2*math.Pi)
			r := math.Sqrt(w.RNG.Float64()) * radius
			w.AddFood(engine.FoodItem{
				X:      clamp(m.clusters[c][0]+math.Cos(angle)*r, inset, w.Bounds-inset),
				Y:      clamp(m.clusters[c][1]+math.Sin(angle)*r, inset, w.Bounds-inset),
				Amount: energy,
				Kind:   engine.FoodPellet,
			})
		}
	default:
		for i := 0; i < count; i++ {
			w.AddFood(engine.FoodItem{
				X:      w.RNG.Range(inset, w.Bounds-inset),
				Y:      w.RNG.Range(inset, w.Bounds-inset),
				Amount: energy,
				Kind:   engine.FoodPellet,
			})
		}
	}
}

// EnergyCost is the exact per-tick energy drain formula.
func (m *Natural) EnergyCost(size, speed, sense float64) float64 {
	p := m.params
	cv := engine.Float(p, "c_v", 0.005)
	cr := engine.Float(p, "c_r", 0.0002)
	cb := engine.Float(p, "c_basal", 0.002)
	return cv*size*size*size*speed*speed + cr*(sense/100) + cb*size*size
}

func (m *Natural) mutate(a *engine.Agent, rng *engine.RNG) {
	p := m.params
	prob := engine.Float(p, "mutation_prob", 0.05)
	changed := false
	if rng.Float64() < prob {
		a.Speed = clamp(a.Speed+rng.NormFloat64()*engine.Float(p, "mutation_speed", 0.04), engine.Float(p, "min_speed", 0.4), engine.Float(p, "max_speed", 2.5))
		changed = true
	}
	if rng.Float64() < prob {
		a.Size = clamp(a.Size+rng.NormFloat64()*engine.Float(p, "mutation_size", 0.04), engine.Float(p, "min_size", 0.5), engine.Float(p, "max_size", 2.0))
		changed = true
	}
	if rng.Float64() < prob {
		a.Sense = clamp(a.Sense+rng.NormFloat64()*engine.Float(p, "mutation_sense", 3), engine.Float(p, "min_sense", 20), engine.Float(p, "max_sense", 140))
		changed = true
	}
	if changed {
		a.PushLog(engine.LogEntry{Kind: engine.LogMutated, Other: int32(a.ID)})
	}
	if m.mutateHook != nil {
		m.mutateHook(a, rng)
	}
}

func (m *Natural) Step(w *engine.World) {
	p := m.params
	w.RebuildGrids()
	predation := engine.Bool(p, "predation", false)
	repro := engine.Float(p, "reproduction_threshold", 2)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		returningHome := a.Food >= repro || (w.DayProgress() > 0.7 && a.Food >= 1)
		if returningHome {
			a.ClaimFood = 0
			Steer(a, a.HomeX, a.HomeY, a.Speed*1.85)
		} else {
			foodIdx, hasFood := m.claimedFood(w, a)
			if hasFood {
				f := &w.Foods[foodIdx]
				if Contact(a.X, a.Y, f.X, f.Y, 10+a.Size*5) {
					a.Energy += f.Amount
					a.Food++
					a.FoodEatenToday++
					a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogFood, Other: int32(f.ID), Value: float32(f.Amount)})
					w.AddEvent(engine.EventFood, f.X, f.Y, f.Amount, a.ID)
					f.Amount = 0
					f.ClaimA = 0
					a.ClaimFood = 0
				} else {
					Steer(a, f.X, f.Y, a.Speed*1.9)
				}
			} else if predation {
				prey, ok := m.findPrey(w, a)
				if ok {
					pi, _ := w.Find(prey)
					q := &w.Agents[pi]
					if Contact(a.X, a.Y, q.X, q.Y, 10+a.Size*5) {
						gain := engine.Float(p, "predation_gain", 1.5)
						Kill(w, q, engine.EventDied)
						ApplyPayoff(a, gain)
						w.AddRichEvent(engine.Event{
							Kind:     engine.EventContest,
							Outcome:  engine.OutcomePredation,
							X:        a.X,
							Y:        a.Y,
							X2:       q.X,
							Y2:       q.Y,
							HasLink:  true,
							Value:    gain,
							TargetID: a.ID,
						})
						a.ClaimFood = 0
					} else {
						Steer(a, q.X, q.Y, a.Speed*2.1)
					}
				} else {
					m.wanderOrHome(w, a)
				}
			} else {
				m.wanderOrHome(w, a)
			}
		}
		a.Energy -= m.EnergyCost(a.Size, a.Speed, a.Sense)
		if a.Energy <= 0 {
			Kill(w, a, engine.EventDied)
			continue
		}
		Bound(a, w)
	}
}

func (m *Natural) wanderOrHome(w *engine.World, a *engine.Agent) {
	if w.DayProgress() > 0.7 || a.Food >= 1 {
		Steer(a, a.HomeX, a.HomeY, a.Speed*1.7)
	} else {
		Wander(a, w.RNG, a.Speed*1.5)
	}
}

func (m *Natural) claimedFood(w *engine.World, a *engine.Agent) (int, bool) {
	if a.ClaimFood != 0 {
		if i, ok := w.FindFood(a.ClaimFood); ok {
			if w.Foods[i].Amount > 0 && w.Foods[i].ClaimA == a.ID {
				return i, true
			}
		}
		a.ClaimFood = 0
	}
	pos := func(id int) (float64, float64) {
		if i, ok := w.FindFood(id); ok {
			return w.Foods[i].X, w.Foods[i].Y
		}
		return -1e9, -1e9
	}
	id, ok := w.FoodGrid.QueryNearest(a.X, a.Y, a.Sense, pos, func(id int) bool {
		i, ok := w.FindFood(id)
		if !ok {
			return false
		}
		return w.Foods[i].Amount > 0 && w.Foods[i].ClaimA == 0
	})
	if !ok {
		return 0, false
	}
	i, _ := w.FindFood(id)
	w.Foods[i].ClaimA = a.ID
	a.ClaimFood = id
	return i, true
}

func (m *Natural) findPrey(w *engine.World, a *engine.Agent) (int, bool) {
	ratio := engine.Float(m.params, "predation_ratio", 1.2)
	return NearestInGrid(w, a.X, a.Y, a.Sense, func(other *engine.Agent) bool {
		return other.ID != a.ID && a.Size >= ratio*other.Size
	})
}

func (m *Natural) EndDay(w *engine.World) {
	p := m.params
	band := engine.Float(p, "home_band", 45)
	threshold := engine.Float(p, "reproduction_threshold", 2)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if dist2(a.X, a.Y, a.HomeX, a.HomeY) > band*band {
			Kill(w, a, engine.EventDied)
			continue
		}
		if !SurvivalRoll(w.RNG, a.Food) {
			Kill(w, a, engine.EventDied)
			continue
		}
		a.AgeDays++
		if a.Food >= threshold {
			m.births = append(m.births, a.ID)
		}
	}
}

func (m *Natural) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	t.AddGroup("alive", "Alive", t.Population)
	speeds := make([]float64, 0, t.Population)
	sizes := make([]float64, 0, t.Population)
	senses := make([]float64, 0, t.Population)
	var energy, food float64
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		speeds = append(speeds, a.Speed)
		sizes = append(sizes, a.Size)
		senses = append(senses, a.Sense)
		energy += a.Energy
		food += a.FoodEatenToday
	}
	n := float64(max(1, t.Population))
	t.AddTrait("speed", "Speed", Mean(speeds))
	t.AddTrait("size", "Size", Mean(sizes))
	t.AddTrait("sense", "Sense", Mean(senses))
	t.AddMetric("mean_energy", "Mean energy", energy/n)
	t.AddMetric("mean_food", "Food eaten", food/n)
	t.AddMetric("births", "Births", float64(w.BornToday))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.Histograms = append(t.Histograms,
		Histogram("speed", "Speed", speeds, 20),
		Histogram("size", "Size", sizes, 20),
		Histogram("sense", "Sense", senses, 20),
	)
	return t
}

func (m *Natural) Charts() []engine.ChartSpec { return BaseCharts() }

func (m *Natural) Formulas() []engine.FormulaLine {
	p := m.params
	return []engine.FormulaLine{
		{Label: "Energy drain", Expression: fmt.Sprintf("dE/dt = −(c_v·s³·v² + c_r·r + c_basal·s²), c_v=%.4g, c_r=%.4g, c_basal=%.4g", engine.Float(p, "c_v", 0), engine.Float(p, "c_r", 0), engine.Float(p, "c_basal", 0))},
		{Label: "Survival", Expression: "survive if food ≥ 1, otherwise with probability food; must be inside the home band"},
		{Label: "Reproduction", Expression: fmt.Sprintf("queue one offspring when food ≥ %.2g, capped by MaxAgents", engine.Float(p, "reproduction_threshold", 2))},
		{Label: "Seasonal food", Expression: "N(t) = N₀ · (0.65 + 0.35 · sin(2πt/T))"},
		{Label: "Mutation", Expression: fmt.Sprintf("each trait mutates independently with p=%.2g and Gaussian σ", engine.Float(p, "mutation_prob", 0))},
	}
}

func (m *Natural) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	role := "Steady"
	if engine.Bool(m.params, "predation", false) && a.Size > 1.15 {
		role = "Predator"
	} else if a.Speed > 1.15 {
		role = "Fast"
	}
	parent := "Founder"
	if a.ParentID != 0 {
		parent = fmt.Sprintf("#%d", a.ParentID)
	}
	status := "Foraging"
	if a.Food >= engine.Float(m.params, "reproduction_threshold", 2) {
		status = "Ready to reproduce"
	} else if a.Food >= 1 {
		status = "Sated (returning)"
	}
	info := engine.AgentInfo{Title: fmt.Sprintf("%s #%d", role, a.ID)}
	info.Fields = append(info.Fields,
		engine.InfoField{Label: "Status", Value: status},
		engine.InfoField{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
		engine.InfoField{Label: "Parent", Value: parent},
		engine.InfoField{Label: "Lineage", Value: fmt.Sprintf("#%d", a.Lineage)},
		engine.InfoField{Label: "Age", Value: fmt.Sprintf("%d days", a.AgeDays)},
		engine.InfoField{Label: "Energy", Value: fmt.Sprintf("%.1f", a.Energy)},
		engine.InfoField{Label: "Food today", Value: fmt.Sprintf("%.0f", a.FoodEatenToday)},
		engine.InfoField{Label: "Offspring", Value: fmt.Sprintf("%d", a.Offspring)},
		engine.InfoField{Label: "Speed", Value: fmt.Sprintf("%.3f", a.Speed)},
		engine.InfoField{Label: "Size", Value: fmt.Sprintf("%.3f", a.Size)},
		engine.InfoField{Label: "Sense", Value: fmt.Sprintf("%.1f", a.Sense)},
	)
	info.Log = describeLog(a)
	return info
}

func (m *Natural) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	role := engine.RolePrimary
	if a.Speed > 1.15 {
		role = engine.RoleSky
	}
	accessory := engine.AccessoryNone
	if engine.Bool(m.params, "predation", false) && a.Size > 1.15 {
		accessory = engine.AccessoryCrest
	}
	ring := engine.RingNone
	if a.Energy < 15 {
		ring = engine.RingExposed
	}
	return engine.AgentVisual{Role: role, Accessory: accessory, Ring: ring, Alpha: 1}
}

func (m *Natural) Overlays(w *engine.World) []engine.Overlay {
	band := clamp(engine.Float(m.params, "home_band", 45), 16, w.Bounds*0.25)
	out := []engine.Overlay{
		{
			Kind:  engine.OverlayRect,
			X:     band,
			Y:     band,
			X2:    w.Bounds - band,
			Y2:    w.Bounds - band,
			Color: engine.RoleNeutral,
			Label: "Foraging field",
		},
	}
	if engine.Enum(m.params, "food_distribution", "uniform") == "clusters" {
		r := engine.Float(m.params, "cluster_radius", 60)
		for _, c := range m.clusters {
			out = append(out, engine.Overlay{
				Kind:   engine.OverlayCircle,
				X:      c[0],
				Y:      c[1],
				Radius: r,
				Color:  engine.RoleTertiary,
			})
		}
	}
	return out
}

func (m *Natural) Story(w *engine.World) engine.StageStory {
	p := m.params
	predation := engine.Bool(p, "predation", false)
	repro := engine.Float(p, "reproduction_threshold", 2)
	phase := "Foraging"
	if w.DayProgress() > 0.7 {
		phase = "Returning Home"
	}
	fast, steady, predators, lowEnergy, sated, ready := 0, 0, 0, 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Speed > 1.15 {
			fast++
		} else {
			steady++
		}
		if predation && a.Size > 1.15 {
			predators++
		}
		if a.Energy < 15 {
			lowEnergy++
		}
		if a.Food >= 1 {
			sated++
		}
		if a.Food >= repro {
			ready++
		}
	}
	foodLeft := 0
	for i := range w.Foods {
		if w.Foods[i].Amount > 0 {
			foodLeft++
		}
	}
	legend := []engine.LegendItem{
		{Label: "Fast (>1.15)", Detail: "higher speed, higher energy cost", Role: engine.RoleSky, Swatch: engine.SwatchBlob, Count: fast, HasCount: true},
		{Label: "Steady", Detail: "body radius scales with size", Role: engine.RolePrimary, Swatch: engine.SwatchBlob, Count: steady, HasCount: true},
	}
	if predation {
		legend = append(legend, engine.LegendItem{Label: "Predator", Detail: "large enough to hunt smaller blobs", Role: engine.RolePrimary, Accessory: engine.AccessoryCrest, Swatch: engine.SwatchBlob, Count: predators, HasCount: true})
	}
	legend = append(legend, engine.LegendItem{Label: "Food pellet", Detail: "1 survives · 2 reproduces", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodPellet, Count: foodLeft, HasCount: true})
	if lowEnergy > 0 {
		legend = append(legend, engine.LegendItem{Label: "Low energy", Detail: "energy below 15", Role: engine.RoleSecondary, Ring: engine.RingExposed, Swatch: engine.SwatchRing, Count: lowEnergy, HasCount: true})
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: fmt.Sprintf("%d food left · %d sated · %d ready to split", foodLeft, sated, ready),
		Legend:  legend,
	}
}

func (m *Natural) BriefLabel(w *engine.World, a *engine.Agent) string {
	role := "Steady"
	if engine.Bool(m.params, "predation", false) && a.Size > 1.15 {
		role = "Predator"
	} else if a.Speed > 1.15 {
		role = "Fast"
	}
	return fmt.Sprintf("%s #%d · %.0f food · E %.0f", role, a.ID, a.Food, a.Energy)
}

func describeLog(a *engine.Agent) []string {
	out := make([]string, 0, a.LogCount)
	for i := 0; i < a.LogCount; i++ {
		e := a.Log[i]
		switch e.Kind {
		case engine.LogFood:
			out = append(out, fmt.Sprintf("t%d ate food #%d", e.Tick, e.Other))
		case engine.LogMutated:
			out = append(out, fmt.Sprintf("t%d mutated", e.Tick))
		case engine.LogDied:
			out = append(out, fmt.Sprintf("t%d died", e.Tick))
		case engine.LogReproduced:
			out = append(out, fmt.Sprintf("t%d reproduced", e.Tick))
		case engine.LogWarned:
			out = append(out, fmt.Sprintf("t%d warned", e.Tick))
		case engine.LogFled:
			out = append(out, fmt.Sprintf("t%d fled", e.Tick))
		case engine.LogTrade:
			out = append(out, fmt.Sprintf("t%d traded %.1f", e.Tick, e.Value))
		case engine.LogContest:
			out = append(out, fmt.Sprintf("t%d contest", e.Tick))
		case engine.LogCall:
			out = append(out, fmt.Sprintf("t%d called", e.Tick))
		case engine.LogInfected:
			out = append(out, fmt.Sprintf("t%d infected", e.Tick))
		case engine.LogRecovered:
			out = append(out, fmt.Sprintf("t%d recovered", e.Tick))
		}
	}
	return out
}
