package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var altruismSpecs = []engine.ParamSpec{
	enumSpec("recognition", "Recognition mode", "Rules", "Recognition", "green_beard", []string{"unconditional", "green_beard", "kin"}, engine.ApplyRestart),
	intSpec("starting_population", "Foragers", "Presets", "World", 70, 1, 400, engine.ApplyRestart),
	intSpec("predators", "Predators", "Presets", "World", 12, 0, 100, engine.ApplyRestart),
	floatSpec("starting_altruist_share", "Initial altruist share", "Presets", "World", 0.5, 0, 1, 0.05, engine.ApplyRestart),
	floatSpec("starting_beard_share", "Initial beard share", "Presets", "World", 0.5, 0, 1, 0.05, engine.ApplyRestart),
	intSpec("trees", "Food trees", "Environment", "Trees", 10, 1, 100, engine.ApplyLive),
	floatSpec("tree_amount", "Tree amount", "Environment", "Trees", 4, 1, 20, 1, engine.ApplyLive),
	floatSpec("detection_radius", "Detection radius", "Rules", "Predation", 90, 10, 300, 5, engine.ApplyLive),
	floatSpec("escape_chance", "Group escape chance", "Rules", "Alarm", 0.9, 0, 1, 0.05, engine.ApplyLive),
	floatSpec("baseline_escape", "Baseline escape chance", "Rules", "Alarm", 0.25, 0, 1, 0.05, engine.ApplyLive),
	floatSpec("caller_risk", "Caller risk", "Rules", "Alarm", 0.5, 0, 1, 0.05, engine.ApplyLive),
	floatSpec("benefit", "Benefit B", "Rules", "Hamilton", 1.5, 0, 10, 0.1, engine.ApplyLive),
	floatSpec("cost", "Cost C", "Rules", "Hamilton", 0.6, 0, 10, 0.1, engine.ApplyLive),
	floatSpec("kin_call_strength", "Kin call strength k", "Rules", "Hamilton", 6, 0, 20, 0.5, engine.ApplyLive),
	intSpec("kin_depth", "Pedigree depth", "Rules", "Hamilton", 6, 1, 10, engine.ApplyLive),
	floatSpec("tag_mutation", "Tag mutation", "Mutations", "Genes", 0.05, 0, 0.5, 0.005, engine.ApplyLive),
	floatSpec("altruism_mutation", "Altruism mutation", "Mutations", "Genes", 0.02, 0, 0.5, 0.005, engine.ApplyLive),
	floatSpec("starting_energy", "Starting energy", "Rules", "Life", 100, 10, 500, 5, engine.ApplyRestart),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

// Altruism implements alarm calls with unconditional, green-beard, and kin
// recognition, plus predator patrols.
type Altruism struct {
	params           engine.Params
	births           []int
	parents          map[int]int
	calls            int
	predDeaths       int
	relSum           float64
	beneficiaryCount int
}

func NewAltruism() *Altruism {
	return &Altruism{params: engine.DefaultsOf(altruismSpecs), parents: make(map[int]int)}
}

func (m *Altruism) ID() engine.ModuleID { return engine.ModuleAltruism }
func (m *Altruism) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleAltruism, Name: "Altruism & Kin", Short: "Altruism", Description: "Alarm calls, green beards, and Hamiltonian kin selection."}
}
func (m *Altruism) ParamSpecs() []engine.ParamSpec { return altruismSpecs }
func (m *Altruism) DefaultParams() engine.Params   { return engine.DefaultsOf(altruismSpecs) }
func (m *Altruism) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *Altruism) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(altruismSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(altruismSpecs), p)
	return nil
}
func (m *Altruism) Clone() engine.Module {
	out := &Altruism{
		params: m.Params(), births: append([]int(nil), m.births...),
		parents: make(map[int]int, len(m.parents)), calls: m.calls, predDeaths: m.predDeaths,
		relSum: m.relSum, beneficiaryCount: m.beneficiaryCount,
	}
	for k, v := range m.parents {
		out.parents[k] = v
	}
	return out
}

func (m *Altruism) Init(w *engine.World) {
	m.births = m.births[:0]
	m.parents = make(map[int]int)
	m.calls, m.predDeaths, m.relSum, m.beneficiaryCount = 0, 0, 0, 0
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	foragers := engine.Int(p, "starting_population", 70)
	altruistShare := engine.Float(p, "starting_altruist_share", 0.5)
	beardShare := engine.Float(p, "starting_beard_share", 0.5)
	energy := engine.Float(p, "starting_energy", 100)
	for i := 0; i < foragers; i++ {
		x := w.RNG.Range(40, w.Bounds-40)
		y := w.RNG.Range(40, w.Bounds-40)
		altruist, tag := 0, 0
		if w.RNG.Float64() < altruistShare {
			altruist = 1
		}
		if w.RNG.Float64() < beardShare {
			tag = 1
		}
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: engine.Float(p, "detection_radius", 90),
			Energy: energy, AltruismGene: altruist, TagGene: tag, Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
	predators := engine.Int(p, "predators", 12)
	for i := 0; i < predators; i++ {
		x := w.RNG.Range(40, w.Bounds-40)
		y := w.RNG.Range(40, w.Bounds-40)
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1.6, Speed: 1.3,
			Sense: engine.Float(p, "detection_radius", 90), Energy: 1000, Kind: 1, Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
	m.rebuildParents(w)
}

func (m *Altruism) BeginDay(w *engine.World) {
	p := m.params
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		SpawnOffspring(w, &w.Agents[idx], m.mutate)
	}
	m.births = m.births[:0]
	m.calls, m.predDeaths, m.relSum, m.beneficiaryCount = 0, 0, 0, 0
	PruneEmptyFood(w)
	for i := range w.Agents {
		if w.Agents[i].Alive {
			ResetDaily(&w.Agents[i], w.Day)
		}
	}
	trees := engine.Int(p, "trees", 10)
	amount := engine.Float(p, "tree_amount", 4)
	for i := 0; i < trees; i++ {
		w.AddFood(engine.FoodItem{
			X:      w.RNG.Range(30, w.Bounds-30),
			Y:      w.RNG.Range(30, w.Bounds-30),
			Amount: amount,
			Kind:   engine.FoodTree,
		})
	}
	m.rebuildParents(w)
}

func (m *Altruism) rebuildParents(w *engine.World) {
	if m.parents == nil {
		m.parents = make(map[int]int, len(w.Agents))
	}
	for i := range w.Agents {
		m.parents[w.Agents[i].ID] = w.Agents[i].ParentID
	}
	if len(m.parents) > 4096 {
		m.pruneParents(w)
	}
}

func (m *Altruism) pruneParents(w *engine.World) {
	depth := engine.Int(m.params, "kin_depth", 6)
	keep := make(map[int]int, len(w.Agents)*2)
	for i := range w.Agents {
		if !w.Agents[i].Alive {
			continue
		}
		cur := w.Agents[i].ID
		for hop := 0; hop <= depth && cur != 0; hop++ {
			if _, ok := keep[cur]; ok {
				break
			}
			parent, ok := m.parents[cur]
			if !ok {
				break
			}
			keep[cur] = parent
			cur = parent
		}
	}
	m.parents = keep
}

func (m *Altruism) mutate(a *engine.Agent, rng *engine.RNG) {
	p := m.params
	changed := false
	if rng.Float64() < engine.Float(p, "tag_mutation", 0) {
		a.TagGene = 1 - a.TagGene
		changed = true
	}
	if rng.Float64() < engine.Float(p, "altruism_mutation", 0) {
		a.AltruismGene = 1 - a.AltruismGene
		changed = true
	}
	if changed {
		a.PushLog(engine.LogEntry{Kind: engine.LogMutated, Other: int32(a.ID)})
	}
}

func (m *Altruism) Step(w *engine.World) {
	w.RebuildGrids()
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 1 {
			m.predatorStep(w, a)
		} else {
			m.foragerStep(w, a)
		}
		Bound(a, w)
	}
}

func (m *Altruism) foragerStep(w *engine.World, a *engine.Agent) {
	pos := func(id int) (float64, float64) {
		if i, ok := w.FindFood(id); ok {
			return w.Foods[i].X, w.Foods[i].Y
		}
		return -1e9, -1e9
	}
	id, ok := w.FoodGrid.QueryNearest(a.X, a.Y, a.Sense, pos, func(id int) bool {
		i, ok := w.FindFood(id)
		return ok && w.Foods[i].Amount > 0
	})
	if !ok {
		Wander(a, w.RNG, 1.4)
		return
	}
	fi, _ := w.FindFood(id)
	f := &w.Foods[fi]
	if Contact(a.X, a.Y, f.X, f.Y, 10+a.Size*5) {
		take := math.Min(1, f.Amount)
		f.Amount -= take
		a.Food += take
		a.FoodEatenToday += take
		a.Energy += take * 20
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogFood, Other: int32(f.ID), Value: float32(take)})
		w.AddEvent(engine.EventFood, f.X, f.Y, take, a.ID)
	} else {
		Steer(a, f.X, f.Y, 1.6)
	}
}

func (m *Altruism) predatorStep(w *engine.World, p *engine.Agent) {
	p.Sense = engine.Float(m.params, "detection_radius", 90)
	if w.Tick-p.LastInteractionTick < 30 {
		Wander(p, w.RNG, 1.2)
		return
	}
	targetID, ok := NearestInGrid(w, p.X, p.Y, p.Sense, func(a *engine.Agent) bool {
		return a.Kind == 0
	})
	if !ok {
		Wander(p, w.RNG, 1.3)
		return
	}
	ti, _ := w.Find(targetID)
	t := &w.Agents[ti]
	if Contact(p.X, p.Y, t.X, t.Y, 10+p.Size*6) {
		m.attack(w, p, t)
		p.LastInteractionTick = w.Tick
		return
	}
	Steer(p, t.X, t.Y, 1.9)
}

func (m *Altruism) attack(w *engine.World, predator, target *engine.Agent) {
	p := m.params
	mode := engine.Enum(p, "recognition", "green_beard")
	callerID, hasCaller := NearestInGrid(w, target.X, target.Y, engine.Float(p, "detection_radius", 90), func(a *engine.Agent) bool {
		return a.Kind == 0 && a.AltruismGene == 1 && a.ID != target.ID
	})
	called := false
	var caller *engine.Agent
	if hasCaller {
		ci, _ := w.Find(callerID)
		caller = &w.Agents[ci]
		called = m.willCall(w, caller, target, mode)
	}
	beneficiaries := m.warnBeneficiaries(w, caller, target, mode, called)
	if called {
		m.calls++
		ApplyPayoff(caller, -engine.Float(p, "cost", 0.6))
		caller.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogCall, Other: int32(target.ID)})
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventCall,
			Outcome:  engine.OutcomeAlarmCall,
			X:        caller.X,
			Y:        caller.Y,
			Radius:   engine.Float(p, "detection_radius", 90),
			Value:    engine.Float(p, "benefit", 1.5),
			TargetID: caller.ID,
		})
		warnedLinks := 0
		for _, id := range beneficiaries {
			bi, ok := w.Find(id)
			if !ok || !w.Agents[bi].Alive {
				continue
			}
			b := &w.Agents[bi]
			b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogWarned, Other: int32(caller.ID)})
			b.WarnedUntil = w.Tick + 30
			if warnedLinks < 3 && b.ID != caller.ID {
				w.AddRichEvent(engine.Event{
					Kind:     engine.EventWarned,
					X:        caller.X,
					Y:        caller.Y,
					X2:       b.X,
					Y2:       b.Y,
					HasLink:  true,
					TargetID: b.ID,
					TTL:      45,
				})
				warnedLinks++
			}
			m.relSum += m.relatedness(caller.ID, b.ID)
			m.beneficiaryCount++
		}
		if w.RNG.Float64() < engine.Float(p, "caller_risk", 0.5) {
			Kill(w, caller, engine.EventDied)
			m.predDeaths++
		}
	}
	chance := engine.Float(p, "baseline_escape", 0.25)
	if called {
		chance = engine.Float(p, "escape_chance", 0.9)
	}
	if w.RNG.Float64() < chance {
		target.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogFled, Other: int32(predator.ID)})
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventFled,
			X:        target.X,
			Y:        target.Y,
			X2:       predator.X,
			Y2:       predator.Y,
			HasLink:  true,
			Value:    1,
			TargetID: target.ID,
		})
		return
	}
	w.AddRichEvent(engine.Event{
		Kind:     engine.EventContest,
		Outcome:  engine.OutcomePredation,
		X:        predator.X,
		Y:        predator.Y,
		X2:       target.X,
		Y2:       target.Y,
		HasLink:  true,
		TargetID: predator.ID,
	})
	Kill(w, target, engine.EventDied)
	m.predDeaths++
}

func (m *Altruism) willCall(w *engine.World, caller, target *engine.Agent, mode string) bool {
	p := m.params
	switch mode {
	case "unconditional":
		return true
	case "green_beard":
		return caller.TagGene == target.TagGene
	default:
		r := m.relatedness(caller.ID, target.ID)
		score := r*engine.Float(p, "benefit", 1.5) - engine.Float(p, "cost", 0.6)
		return w.RNG.Float64() < Logistic(engine.Float(p, "kin_call_strength", 6)*score)
	}
}

func (m *Altruism) warnBeneficiaries(w *engine.World, caller, target *engine.Agent, mode string, called bool) []int {
	if !called {
		return nil
	}
	radius := engine.Float(m.params, "detection_radius", 90)
	out := make([]int, 0, 8)
	seen := make(map[int]bool)
	ids := w.AgentGrid.QueryCircle(target.X, target.Y, radius, nil)
	for _, id := range ids {
		i, ok := w.Find(id)
		if !ok {
			continue
		}
		a := &w.Agents[i]
		if !a.Alive || a.Kind != 0 || seen[id] {
			continue
		}
		if dist2(a.X, a.Y, target.X, target.Y) > radius*radius {
			continue
		}
		okWarn := false
		switch mode {
		case "unconditional":
			okWarn = true
		case "green_beard":
			okWarn = a.TagGene == caller.TagGene
		default:
			okWarn = m.relatedness(caller.ID, a.ID) > 0
		}
		if okWarn {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (m *Altruism) relatedness(a, b int) float64 {
	if a == b {
		return 1
	}
	depth := engine.Int(m.params, "kin_depth", 6)
	for sum := 1; sum <= depth*2; sum++ {
		for da := 0; da <= depth && da <= sum; da++ {
			db := sum - da
			if db > depth {
				continue
			}
			aa, okA := m.ancestorAtDepth(a, da)
			bb, okB := m.ancestorAtDepth(b, db)
			if okA && okB && aa == bb && aa != 0 {
				return math.Pow(0.5, float64(max(1, sum-1)))
			}
		}
	}
	return 0
}

func (m *Altruism) ancestorAtDepth(id, depth int) (int, bool) {
	cur := id
	for i := 0; i < depth; i++ {
		next, ok := m.parents[cur]
		if !ok || next == 0 {
			return 0, false
		}
		cur = next
	}
	if cur == 0 {
		return 0, false
	}
	return cur, true
}

func (m *Altruism) EndDay(w *engine.World) {
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 1 {
			a.AgeDays++
			continue
		}
		if !SurvivalRoll(w.RNG, a.Food) {
			Kill(w, a, engine.EventDied)
			continue
		}
		a.AgeDays++
		if ReproductionRoll(w.RNG, a.Food) {
			m.births = append(m.births, a.ID)
		}
	}
	m.rebuildParents(w)
}

func (m *Altruism) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	altruists, selfish, beards, fakes := 0, 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Kind != 0 {
			continue
		}
		if a.AltruismGene == 1 {
			altruists++
		} else {
			selfish++
		}
		if a.TagGene == 1 {
			beards++
			if a.AltruismGene == 0 {
				fakes++
			}
		}
	}
	t.AddGroup("altruist", "Altruists", altruists)
	t.AddGroup("selfish", "Selfish", selfish)
	t.AddGroup("beards", "Beards", beards)
	t.AddGroup("fake", "Fake beards", fakes)
	b := engine.Float(m.params, "benefit", 0)
	c := engine.Float(m.params, "cost", 0)
	avgR := 0.0
	if m.beneficiaryCount > 0 {
		avgR = m.relSum / float64(m.beneficiaryCount)
	}
	t.AddMetric("avg_relatedness", "Mean relatedness", avgR)
	t.AddMetric("hamilton", "rB − C", avgR*b-c)
	t.AddMetric("calls", "Alarm calls", float64(m.calls))
	t.AddMetric("predation_deaths", "Predation deaths", float64(m.predDeaths))
	t.AddMetric("births", "Births", float64(w.BornToday))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.Altruism = &engine.AltruismTelemetry{
		Altruists: altruists, Selfish: selfish, Beards: beards, Fakes: fakes,
		Calls: m.calls, PredationDeaths: m.predDeaths, AvgRelatedness: avgR,
		Benefit: b, Cost: c, Hamilton: avgR*b - c,
	}
	return t
}

func (m *Altruism) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartAltruism, Title: "Altruism", XLabel: "Day", YLabel: "Agents"})
	return out
}

func (m *Altruism) Formulas() []engine.FormulaLine {
	p := m.params
	return []engine.FormulaLine{
		{Label: "Hamilton's rule", Expression: fmt.Sprintf("call when r·B > C; B=%.3g, C=%.3g", engine.Float(p, "benefit", 0), engine.Float(p, "cost", 0))},
		{Label: "Call probability", Expression: "P(call) = logistic(k · (r·B − C)), k = " + fmt.Sprintf("%.3g", engine.Float(p, "kin_call_strength", 0))},
		{Label: "Relatedness", Expression: "r = 0.5^(d−1) for the nearest common ancestor at combined depth d"},
		{Label: "Green beard", Expression: "warn only carriers of the same tag; fake beards carry the tag without altruism"},
		{Label: "Escape", Expression: fmt.Sprintf("group escape %.2f vs baseline %.2f; caller risk %.2f", engine.Float(p, "escape_chance", 0), engine.Float(p, "baseline_escape", 0), engine.Float(p, "caller_risk", 0))},
	}
}

func (m *Altruism) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	if a.Kind == 1 {
		return engine.AgentInfo{
			Title: fmt.Sprintf("Predator #%d", a.ID),
			Fields: []engine.InfoField{
				{Label: "Kind", Value: "Predator"},
				{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
				{Label: "Age", Value: fmt.Sprintf("%d days", a.AgeDays)},
			},
			Log: describeLog(a),
		}
	}
	role := "Selfish"
	switch {
	case a.AltruismGene == 1 && a.TagGene == 1:
		role = "True Beard"
	case a.AltruismGene == 0 && a.TagGene == 1:
		role = "Fake Beard"
	case a.AltruismGene == 1:
		role = "Altruist"
	}
	altruistVal := "No"
	if a.AltruismGene == 1 {
		altruistVal = "Yes"
	}
	beardVal := "None"
	if a.TagGene == 1 {
		beardVal = "Green beard"
	}
	info := engine.AgentInfo{Title: fmt.Sprintf("%s #%d", role, a.ID)}
	info.Fields = append(info.Fields,
		engine.InfoField{Label: "Kind", Value: "Forager"},
		engine.InfoField{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
		engine.InfoField{Label: "Altruist", Value: altruistVal},
		engine.InfoField{Label: "Beard tag", Value: beardVal},
		engine.InfoField{Label: "Energy", Value: fmt.Sprintf("%.1f", a.Energy)},
		engine.InfoField{Label: "Food today", Value: fmt.Sprintf("%.2f", a.Food)},
		engine.InfoField{Label: "Offspring", Value: fmt.Sprintf("%d", a.Offspring)},
	)
	if a.WarnedUntil > w.Tick {
		info.Fields = append(info.Fields, engine.InfoField{Label: "Status", Value: "Warned!"})
	}
	info.Log = describeLog(a)
	return info
}

func (m *Altruism) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	if a.Kind == 1 {
		return engine.AgentVisual{Role: engine.RoleCharcoal, Accessory: engine.AccessoryCrest, Alpha: 1}
	}
	v := engine.AgentVisual{Role: engine.RoleNeutral, Alpha: 1}
	if a.AltruismGene == 1 {
		v.Role = engine.RoleTertiary
		v.Accessory = engine.AccessoryHalo
	}
	if a.TagGene == 1 {
		v.Accessory = engine.AccessoryBeard
	}
	if a.WarnedUntil > w.Tick {
		v.Ring = engine.RingQuarantine
	}
	return v
}

func (m *Altruism) Overlays(w *engine.World) []engine.Overlay { return nil }

func (m *Altruism) Story(w *engine.World) engine.StageStory {
	mode := engine.Enum(m.params, "recognition", "green_beard")
	phase := "Kin Selection"
	switch mode {
	case "green_beard":
		phase = "Green-Beard Patrol"
	case "unconditional":
		phase = "Unconditional Calls"
	}
	if m.calls > 0 {
		phase = "Alarm Calls Active"
	}
	trueBeard, fakeBeard, altruistNoBeard, selfishNoBeard, predators := 0, 0, 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Kind == 1 {
			predators++
			continue
		}
		switch {
		case a.AltruismGene == 1 && a.TagGene == 1:
			trueBeard++
		case a.AltruismGene == 0 && a.TagGene == 1:
			fakeBeard++
		case a.AltruismGene == 1 && a.TagGene == 0:
			altruistNoBeard++
		default:
			selfishNoBeard++
		}
	}
	treesLeft := 0
	for i := range w.Foods {
		if w.Foods[i].Amount > 0 {
			treesLeft++
		}
	}
	var legend []engine.LegendItem
	if mode == "green_beard" {
		legend = []engine.LegendItem{
			{Label: "True Beard", Detail: "warns same-tag neighbors", Role: engine.RoleTertiary, Accessory: engine.AccessoryBeard, Swatch: engine.SwatchBlob, Count: trueBeard, HasCount: true},
			{Label: "Fake Beard", Detail: "wears beard, never calls", Role: engine.RoleNeutral, Accessory: engine.AccessoryBeard, Swatch: engine.SwatchBlob, Count: fakeBeard, HasCount: true},
		}
		if altruistNoBeard > 0 {
			legend = append(legend, engine.LegendItem{Label: "Altruist", Detail: "calls without beard", Role: engine.RoleTertiary, Accessory: engine.AccessoryHalo, Swatch: engine.SwatchBlob, Count: altruistNoBeard, HasCount: true})
		}
		legend = append(legend, engine.LegendItem{Label: "Selfish", Detail: "forages, never calls", Role: engine.RoleNeutral, Swatch: engine.SwatchBlob, Count: selfishNoBeard, HasCount: true})
	} else {
		legend = []engine.LegendItem{
			{Label: "Altruist", Detail: "emits risky alarm calls", Role: engine.RoleTertiary, Accessory: engine.AccessoryHalo, Swatch: engine.SwatchBlob, Count: altruistNoBeard + trueBeard, HasCount: true},
			{Label: "Selfish", Detail: "never calls", Role: engine.RoleNeutral, Swatch: engine.SwatchBlob, Count: selfishNoBeard + fakeBeard, HasCount: true},
		}
	}
	legend = append(legend,
		engine.LegendItem{Label: "Predator", Detail: "hunts foragers", Role: engine.RoleCharcoal, Accessory: engine.AccessoryCrest, Swatch: engine.SwatchBlob, Count: predators, HasCount: true},
		engine.LegendItem{Label: "Food tree", Detail: "shared foraging site", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodTree, Count: treesLeft, HasCount: true},
	)
	return engine.StageStory{
		Phase:   phase,
		Summary: fmt.Sprintf("%d calls · %d pred. deaths · %d trees", m.calls, m.predDeaths, treesLeft),
		Legend:  legend,
	}
}

func (m *Altruism) BriefLabel(w *engine.World, a *engine.Agent) string {
	if a.Kind == 1 {
		return fmt.Sprintf("Predator #%d", a.ID)
	}
	role := "Selfish"
	switch {
	case a.AltruismGene == 1 && a.TagGene == 1:
		role = "True Beard"
	case a.AltruismGene == 0 && a.TagGene == 1:
		role = "Fake Beard"
	case a.AltruismGene == 1:
		role = "Altruist"
	}
	return fmt.Sprintf("%s #%d · food %.1f", role, a.ID, a.Food)
}
