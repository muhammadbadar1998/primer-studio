package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var sandboxExtraSpecs = []engine.ParamSpec{
	enumSpec("social_layer", "Social layer", "Presets", "Composition", "none", []string{"none", "hawk_dove", "repeated_pd", "green_beard_kin"}, engine.ApplyRestart),
	floatSpec("social_mutation", "Social mutation", "Mutations", "Social", 0.02, 0, 0.5, 0.005, engine.ApplyLive),
	boolSpec("sir", "SIR overlay", "Presets", "Composition", false, engine.ApplyLive),
	floatSpec("sir_beta", "SIR β", "Interventions", "SIR", 0.2, 0, 1, 0.01, engine.ApplyLive),
	intSpec("sir_incubation_days", "SIR incubation days", "Interventions", "SIR", 0, 0, 30, engine.ApplyLive),
	intSpec("sir_infectious_days", "SIR infectious days", "Interventions", "SIR", 7, 1, 60, engine.ApplyLive),
	floatSpec("sir_cfr", "SIR case fatality", "Interventions", "SIR", 0.02, 0, 1, 0.005, engine.ApplyLive),
	intSpec("sir_immunity_days", "SIR immunity days", "Interventions", "SIR", 90, 0, 365, engine.ApplyLive),
	intSpec("initial_infected", "Initial infected", "Presets", "SIR", 3, 0, 100, engine.ApplyRestart),
	floatSpec("hd_v", "Hawk-Dove V", "Rules", "Social", 2, 0.1, 10, 0.1, engine.ApplyLive),
	floatSpec("hd_c", "Hawk-Dove C", "Rules", "Social", 3, 0.1, 10, 0.1, engine.ApplyLive),
	floatSpec("hd_steal", "Hawk steal share", "Rules", "Social", 0.5, 0, 2, 0.05, engine.ApplyLive),
	floatSpec("pd_reward", "PD reward", "Rules", "Social", 1.5, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("pd_temptation", "PD temptation", "Rules", "Social", 2, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("pd_sucker", "PD sucker", "Rules", "Social", 0, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("pd_punishment", "PD punishment", "Rules", "Social", 0.5, 0, 5, 0.1, engine.ApplyLive),
	intSpec("pd_rounds", "PD rounds", "Rules", "Social", 4, 1, 20, engine.ApplyLive),
	floatSpec("pd_noise", "PD noise", "Rules", "Social", 0.02, 0, 0.15, 0.005, engine.ApplyLive),
	floatSpec("tag_benefit", "Tag benefit", "Rules", "Social", 1.5, 0, 10, 0.1, engine.ApplyLive),
	floatSpec("tag_cost", "Tag cost", "Rules", "Social", 0.6, 0, 10, 0.1, engine.ApplyLive),
	floatSpec("tag_radius", "Tag radius", "Rules", "Social", 80, 10, 300, 5, engine.ApplyLive),
	floatSpec("tag_mutation", "Tag mutation", "Mutations", "Social", 0.05, 0, 0.5, 0.005, engine.ApplyLive),
	floatSpec("altruism_mutation", "Altruism mutation", "Mutations", "Social", 0.02, 0, 0.5, 0.005, engine.ApplyLive),
}

var sandboxSpecs = append(append([]engine.ParamSpec(nil), naturalSpecs...), sandboxExtraSpecs...)

var naturalKeySet = func() map[string]bool {
	out := make(map[string]bool, len(naturalSpecs))
	for _, s := range naturalSpecs {
		out[s.Key] = true
	}
	return out
}()

// Sandbox composes trait evolution with an optional social layer, predation,
// and an SIR overlay on the same agents.
type Sandbox struct {
	params        engine.Params
	natural       *Natural
	layer         string
	sir           bool
	calls         int
	beneficiaries int
	coopActions   int
	totalActions  int
	sirCumulative int
	sirDeaths     int
	sirPeak       float64
}

func NewSandbox() *Sandbox {
	return &Sandbox{params: engine.DefaultsOf(sandboxSpecs), natural: NewNatural()}
}

func (m *Sandbox) ID() engine.ModuleID { return engine.ModuleSandbox }
func (m *Sandbox) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleSandbox, Name: "Custom Sandbox", Short: "Sandbox", Description: "Trait evolution plus one social layer, predation, and an optional SIR overlay."}
}
func (m *Sandbox) ParamSpecs() []engine.ParamSpec { return sandboxSpecs }
func (m *Sandbox) DefaultParams() engine.Params   { return engine.DefaultsOf(sandboxSpecs) }
func (m *Sandbox) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *Sandbox) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(sandboxSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(sandboxSpecs), p)
	m.layer = engine.Enum(m.params, "social_layer", "none")
	m.sir = engine.Bool(m.params, "sir", false)
	m.syncNatural()
	return nil
}
func (m *Sandbox) syncNatural() {
	if m.natural == nil {
		m.natural = NewNatural()
	}
	sub := make(engine.Params, len(naturalSpecs))
	for _, s := range naturalSpecs {
		sub[s.Key] = m.params[s.Key]
	}
	m.natural.params = engine.Merge(engine.DefaultsOf(naturalSpecs), sub)
}

func (m *Sandbox) Clone() engine.Module {
	out := &Sandbox{
		params: m.Params(), layer: m.layer, sir: m.sir,
		natural: m.natural.Clone().(*Natural),
		calls:   m.calls, beneficiaries: m.beneficiaries, coopActions: m.coopActions,
		totalActions: m.totalActions, sirCumulative: m.sirCumulative,
		sirDeaths: m.sirDeaths, sirPeak: m.sirPeak,
	}
	out.natural.mutateHook = out.mutateSocial
	return out
}

func (m *Sandbox) Init(w *engine.World) {
	m.layer = engine.Enum(m.params, "social_layer", "none")
	m.sir = engine.Bool(m.params, "sir", false)
	m.syncNatural()
	m.natural.mutateHook = m.mutateSocial
	m.calls, m.beneficiaries, m.coopActions, m.totalActions = 0, 0, 0, 0
	m.sirCumulative, m.sirDeaths, m.sirPeak = 0, 0, 0
	m.natural.Init(w)
	for i := range w.Agents {
		a := &w.Agents[i]
		switch m.layer {
		case "hawk_dove", "repeated_pd":
			a.Strategy = w.RNG.Intn(2)
		case "green_beard_kin":
			a.AltruismGene = w.RNG.Intn(2)
			a.TagGene = w.RNG.Intn(2)
		}
		if m.sir {
			a.InfectionState = StateS
		}
	}
	if m.sir {
		initial := engine.Int(m.params, "initial_infected", 3)
		for i := 0; i < initial && i < len(w.Agents); i++ {
			m.infectSIR(w, &w.Agents[i], w.Tick)
		}
	}
}

func (m *Sandbox) BeginDay(w *engine.World) {
	m.natural.BeginDay(w)
	m.calls, m.beneficiaries = 0, 0
	m.coopActions, m.totalActions = 0, 0
	switch m.layer {
	case "hawk_dove":
		m.hawkDoveDay(w)
	case "repeated_pd":
		m.pdDay(w)
	case "green_beard_kin":
		m.greenBeardDay(w)
	}
}

func (m *Sandbox) aliveIDs(w *engine.World) []int {
	ids := make([]int, 0, w.AliveCount())
	for i := range w.Agents {
		if w.Agents[i].Alive {
			ids = append(ids, w.Agents[i].ID)
		}
	}
	return ids
}

func (m *Sandbox) hawkDoveDay(w *engine.World) {
	ids := m.aliveIDs(w)
	w.RNG.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	v := engine.Float(m.params, "hd_v", 2)
	c := engine.Float(m.params, "hd_c", 3)
	steal := engine.Float(m.params, "hd_steal", 0.5)
	for i := 0; i+1 < len(ids); i += 2 {
		ai, _ := w.Find(ids[i])
		bi, _ := w.Find(ids[i+1])
		a, b := &w.Agents[ai], &w.Agents[bi]
		var pa, pb float64
		ah, bh := a.Strategy == 0, b.Strategy == 0
		switch {
		case ah && bh:
			pa, pb = (v-c)/2, (v-c)/2
		case ah && !bh:
			pa, pb = v/2+steal, v/2-steal
		case !ah && bh:
			pa, pb = v/2-steal, v/2+steal
		default:
			pa, pb = v/2, v/2
		}
		ApplyPayoff(a, pa)
		ApplyPayoff(b, pb)
		a.LastOpponent, b.LastOpponent = b.ID, a.ID
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(b.ID), Value: float32(pa)})
		b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(a.ID), Value: float32(pb)})
	}
}

func (m *Sandbox) pdDay(w *engine.World) {
	ids := m.aliveIDs(w)
	w.RNG.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	rounds := engine.Int(m.params, "pd_rounds", 4)
	noise := engine.Float(m.params, "pd_noise", 0.02)
	for i := 0; i+1 < len(ids); i += 2 {
		ai, _ := w.Find(ids[i])
		bi, _ := w.Find(ids[i+1])
		a, b := &w.Agents[ai], &w.Agents[bi]
		for r := 0; r < rounds; r++ {
			actA := a.Strategy
			actB := b.Strategy
			if w.RNG.Float64() < noise {
				actA = 1 - actA
			}
			if w.RNG.Float64() < noise {
				actB = 1 - actB
			}
			pa := m.pdPayoff(actA, actB)
			pb := m.pdPayoff(actB, actA)
			ApplyPayoff(a, pa)
			ApplyPayoff(b, pb)
			m.totalActions += 2
			if actA == 1 {
				m.coopActions++
			}
			if actB == 1 {
				m.coopActions++
			}
		}
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(b.ID), Value: float32(a.DailyPayoff)})
	}
}

func (m *Sandbox) pdPayoff(own, opp int) float64 {
	switch {
	case own == 1 && opp == 1:
		return engine.Float(m.params, "pd_reward", 1.5)
	case own == 1 && opp == 0:
		return engine.Float(m.params, "pd_sucker", 0)
	case own == 0 && opp == 1:
		return engine.Float(m.params, "pd_temptation", 2)
	default:
		return engine.Float(m.params, "pd_punishment", 0.5)
	}
}

func (m *Sandbox) greenBeardDay(w *engine.World) {
	w.RebuildGrids()
	radius := engine.Float(m.params, "tag_radius", 80)
	benefit := engine.Float(m.params, "tag_benefit", 1.5)
	cost := engine.Float(m.params, "tag_cost", 0.6)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.AltruismGene != 1 {
			continue
		}
		id, ok := NearestInGrid(w, a.X, a.Y, radius, func(b *engine.Agent) bool {
			return b.ID != a.ID && b.TagGene == a.TagGene
		})
		if !ok {
			continue
		}
		bi, _ := w.Find(id)
		b := &w.Agents[bi]
		ApplyPayoff(a, -cost)
		ApplyPayoff(b, benefit)
		a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogCall, Other: int32(b.ID), Value: float32(benefit)})
		b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogWarned, Other: int32(a.ID)})
		m.calls++
		m.beneficiaries++
	}
}

func (m *Sandbox) mutateSocial(a *engine.Agent, rng *engine.RNG) {
	switch m.layer {
	case "hawk_dove", "repeated_pd":
		if rng.Float64() < engine.Float(m.params, "social_mutation", 0.02) {
			a.Strategy = 1 - a.Strategy
		}
	case "green_beard_kin":
		if rng.Float64() < engine.Float(m.params, "tag_mutation", 0.05) {
			a.TagGene = 1 - a.TagGene
		}
		if rng.Float64() < engine.Float(m.params, "altruism_mutation", 0.02) {
			a.AltruismGene = 1 - a.AltruismGene
		}
	}
}

func (m *Sandbox) infectSIR(w *engine.World, a *engine.Agent, tick int) {
	m.infectSIRFrom(w, nil, a, tick)
}

func (m *Sandbox) infectSIRFrom(w *engine.World, from, a *engine.Agent, tick int) {
	if !a.Alive || a.InfectionState != StateS {
		return
	}
	a.InfectedTick = tick
	a.Symptomatic = true
	if engine.Int(m.params, "sir_incubation_days", 0) > 0 {
		a.InfectionState = StateE
		a.InfectiousUntil = tick + engine.Int(m.params, "sir_incubation_days", 0)*w.TicksPerDay
	} else {
		a.InfectionState = StateI
		a.InfectiousUntil = tick + engine.Int(m.params, "sir_infectious_days", 7)*w.TicksPerDay
	}
	a.PushLog(engine.LogEntry{Tick: int32(tick), Kind: engine.LogInfected, Other: int32(a.ID)})
	if from != nil {
		w.AddRichEvent(engine.Event{
			Kind:     engine.EventInfected,
			Outcome:  engine.OutcomeInfect,
			X:        from.X,
			Y:        from.Y,
			X2:       a.X,
			Y2:       a.Y,
			HasLink:  true,
			Value:    1,
			TargetID: a.ID,
		})
	} else {
		w.AddEvent(engine.EventInfected, a.X, a.Y, 1, a.ID)
	}
	m.sirCumulative++
}

func (m *Sandbox) sirStep(w *engine.World) {
	w.RebuildGrids()
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		switch a.InfectionState {
		case StateE:
			if w.Tick >= a.InfectiousUntil {
				a.InfectionState = StateI
				a.InfectedTick = w.Tick
				a.InfectiousUntil = w.Tick + engine.Int(m.params, "sir_infectious_days", 7)*w.TicksPerDay
			}
		case StateI:
			if w.Tick >= a.InfectiousUntil {
				if w.RNG.Float64() < engine.Float(m.params, "sir_cfr", 0) {
					a.InfectionState = StateD
					a.Alive = false
					w.DiedToday++
					m.sirDeaths++
					a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogDied, Other: int32(a.ID)})
				} else {
					a.InfectionState = StateR
					a.RecoveredTick = w.Tick
					a.InfectiousUntil = w.Tick + engine.Int(m.params, "sir_immunity_days", 90)*w.TicksPerDay
				}
			}
		case StateR:
			if w.Tick >= a.InfectiousUntil {
				a.InfectionState = StateS
			}
		}
	}
	beta := engine.Float(m.params, "sir_beta", 0)
	if beta <= 0 {
		return
	}
	radius := 18.0
	perTick := 1 - math.Pow(1-beta, 1/float64(w.TicksPerDay))
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.InfectionState != StateI {
			continue
		}
		ids := w.AgentGrid.QueryCircle(a.X, a.Y, radius, nil)
		for _, id := range ids {
			j, ok := w.Find(id)
			if !ok || j == i {
				continue
			}
			b := &w.Agents[j]
			if !b.Alive || b.InfectionState != StateS {
				continue
			}
			if dist2(a.X, a.Y, b.X, b.Y) > radius*radius {
				continue
			}
			if w.RNG.Float64() < perTick {
				m.infectSIRFrom(w, a, b, w.Tick)
			}
		}
	}
}

func (m *Sandbox) Step(w *engine.World) {
	m.natural.Step(w)
	if m.sir {
		m.sirStep(w)
	}
}

func (m *Sandbox) EndDay(w *engine.World) {
	m.natural.EndDay(w)
	if m.sir {
		m.updateSIRMetrics(w)
	}
}

func (m *Sandbox) updateSIRMetrics(w *engine.World) {
	alive, infectious := 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		alive++
		if a.InfectionState == StateI {
			infectious++
		}
	}
	peak := 100 * float64(infectious) / float64(max(1, alive))
	if peak > m.sirPeak {
		m.sirPeak = peak
	}
}

func (m *Sandbox) Telemetry(w *engine.World) engine.Telemetry {
	t := m.natural.Telemetry(w)
	switch m.layer {
	case "hawk_dove":
		hawks, doves := 0, 0
		for i := range w.Agents {
			if !w.Agents[i].Alive {
				continue
			}
			if w.Agents[i].Strategy == 0 {
				hawks++
			} else {
				doves++
			}
		}
		t.AddGroup("hawk", "Hawks", hawks)
		t.AddGroup("dove", "Doves", doves)
		t.AddMetric("hawk_share", "Hawk share", float64(hawks)/float64(max(1, hawks+doves)))
	case "repeated_pd":
		coop := 0.0
		if m.totalActions > 0 {
			coop = float64(m.coopActions) / float64(m.totalActions)
		}
		t.AddMetric("cooperation", "Cooperation", coop)
		t.AddTrait("cooperation", "Cooperation", coop)
	case "green_beard_kin":
		altruists, selfish, beards, fakes := 0, 0, 0, 0
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive {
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
		b := engine.Float(m.params, "tag_benefit", 0)
		c := engine.Float(m.params, "tag_cost", 0)
		t.AddGroup("altruist", "Altruists", altruists)
		t.AddGroup("selfish", "Selfish", selfish)
		t.AddMetric("calls", "Calls", float64(m.calls))
		t.AddMetric("hamilton", "B − C", b-c)
		t.Altruism = &engine.AltruismTelemetry{
			Altruists: altruists, Selfish: selfish, Beards: beards, Fakes: fakes,
			Calls: m.calls, Benefit: b, Cost: c, Hamilton: b - c, AvgRelatedness: 1,
		}
	}
	if m.sir {
		counts := [5]int{}
		counts[StateD] = m.sirDeaths
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive {
				continue
			}
			if a.InfectionState >= 0 && a.InfectionState < StateD {
				counts[a.InfectionState]++
			}
		}
		radius := 18.0
		density := float64(t.Population) / (w.Bounds * w.Bounds)
		r0 := R0(engine.Float(m.params, "sir_beta", 0), density*math.Pi*radius*radius, float64(engine.Int(m.params, "sir_infectious_days", 7)))
		rt := r0 * float64(counts[StateS]) / float64(max(1, t.Population))
		t.AddGroup("s", "Susceptible", counts[StateS])
		t.AddGroup("i", "Infectious", counts[StateI])
		t.AddGroup("r", "Recovered", counts[StateR])
		t.AddMetric("sir_r0", "SIR R0", r0)
		t.AddMetric("sir_rt", "SIR Rt", rt)
		t.AddMetric("sir_cumulative", "SIR cumulative", float64(m.sirCumulative))
		t.Epidemic = &engine.EpidemicTelemetry{
			S: counts[StateS], E: counts[StateE], I: counts[StateI], R: counts[StateR], D: counts[StateD],
			R0: r0, Rt: rt, PeakInfected: m.sirPeak, Cumulative: m.sirCumulative,
		}
	}
	return t
}

func (m *Sandbox) Charts() []engine.ChartSpec {
	out := m.natural.Charts()
	if m.layer == "green_beard_kin" {
		out = append(out, engine.ChartSpec{Kind: engine.ChartAltruism, Title: "Altruism"})
	}
	if m.sir {
		out = append(out, engine.ChartSpec{Kind: engine.ChartEpidemic, Title: "SIR"})
	}
	return out
}

func (m *Sandbox) Formulas() []engine.FormulaLine {
	out := m.natural.Formulas()
	switch m.layer {
	case "hawk_dove":
		v := engine.Float(m.params, "hd_v", 2)
		c := engine.Float(m.params, "hd_c", 3)
		s := engine.Float(m.params, "hd_steal", 0.5)
		out = append(out, engine.FormulaLine{Label: "Sandbox Hawk-Dove", Expression: fmt.Sprintf("HD=%.2f DH=%.2f HH=%.2f DD=%.2f", v/2+s, v/2-s, (v-c)/2, v/2)})
	case "repeated_pd":
		out = append(out, engine.FormulaLine{Label: "Sandbox PD", Expression: fmt.Sprintf("CC=%.2f CD=%.2f DC=%.2f DD=%.2f", engine.Float(m.params, "pd_reward", 0), engine.Float(m.params, "pd_sucker", 0), engine.Float(m.params, "pd_temptation", 0), engine.Float(m.params, "pd_punishment", 0))})
	case "green_beard_kin":
		out = append(out, engine.FormulaLine{Label: "Sandbox Tag", Expression: fmt.Sprintf("transfer B=%.2f at cost C=%.2f between equal tags", engine.Float(m.params, "tag_benefit", 0), engine.Float(m.params, "tag_cost", 0))})
	}
	if m.sir {
		out = append(out, engine.FormulaLine{Label: "Sandbox SIR", Expression: fmt.Sprintf("R0 = β·c·D, β=%.3g, D=%d", engine.Float(m.params, "sir_beta", 0), engine.Int(m.params, "sir_infectious_days", 0))})
	}
	return out
}

func (m *Sandbox) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	info := m.natural.DescribeAgent(w, a)
	info.Fields = append(info.Fields, engine.InfoField{Label: "Social layer", Value: m.layer})
	switch m.layer {
	case "hawk_dove":
		name := "Dove"
		if a.Strategy == 0 {
			name = "Hawk"
		}
		info.Fields = append(info.Fields, engine.InfoField{Label: "Strategy", Value: name})
	case "repeated_pd":
		name := "Defect"
		if a.Strategy == 1 {
			name = "Cooperate"
		}
		info.Fields = append(info.Fields, engine.InfoField{Label: "Strategy", Value: name})
	case "green_beard_kin":
		altruistVal := "No"
		if a.AltruismGene == 1 {
			altruistVal = "Yes"
		}
		beardVal := "None"
		if a.TagGene == 1 {
			beardVal = "Green beard"
		}
		info.Fields = append(info.Fields,
			engine.InfoField{Label: "Altruist", Value: altruistVal},
			engine.InfoField{Label: "Beard tag", Value: beardVal},
		)
	}
	if m.sir {
		info.Fields = append(info.Fields, engine.InfoField{Label: "Infection", Value: StateName(a.InfectionState)})
	}
	return info
}

func (m *Sandbox) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	v := m.natural.Visual(w, a)
	switch m.layer {
	case "hawk_dove":
		if a.Strategy == 0 {
			v.Role = engine.RoleAlert
			v.Accessory = engine.AccessoryCrest
		} else {
			v.Role = engine.RoleSky
		}
	case "repeated_pd":
		if a.Strategy == 1 {
			v.Role = engine.RoleTertiary
		} else {
			v.Role = engine.RoleAlert
		}
	case "green_beard_kin":
		if a.AltruismGene == 1 {
			v.Role = engine.RoleTertiary
			v.Accessory = engine.AccessoryHalo
		}
		if a.TagGene == 1 {
			v.Accessory = engine.AccessoryBeard
		}
	}
	if m.sir && a.Alive {
		switch a.InfectionState {
		case StateE:
			v.Ring = engine.RingExposed
		case StateI:
			v.Role = engine.RoleAlert
			v.Ring = engine.RingInfected
		case StateR:
			v.Ring = engine.RingRecovered
		}
	}
	return v
}

func (m *Sandbox) Overlays(w *engine.World) []engine.Overlay { return m.natural.Overlays(w) }

func (m *Sandbox) Story(w *engine.World) engine.StageStory {
	story := m.natural.Story(w)
	foodLeft := 0
	for i := range w.Foods {
		if w.Foods[i].Amount > 0 {
			foodLeft++
		}
	}
	switch m.layer {
	case "hawk_dove":
		hawks, doves := 0, 0
		for i := range w.Agents {
			if !w.Agents[i].Alive {
				continue
			}
			if w.Agents[i].Strategy == 0 {
				hawks++
			} else {
				doves++
			}
		}
		story.Legend = []engine.LegendItem{
			{Label: "Hawk", Detail: "fights in social contests", Role: engine.RoleAlert, Accessory: engine.AccessoryCrest, Swatch: engine.SwatchBlob, Count: hawks, HasCount: true},
			{Label: "Dove", Detail: "shares in social contests", Role: engine.RoleSky, Swatch: engine.SwatchBlob, Count: doves, HasCount: true},
			{Label: "Food pellet", Detail: "foraged for survival & growth", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodPellet, Count: foodLeft, HasCount: true},
		}
	case "repeated_pd":
		coop, defect := 0, 0
		for i := range w.Agents {
			if !w.Agents[i].Alive {
				continue
			}
			if w.Agents[i].Strategy == 1 {
				coop++
			} else {
				defect++
			}
		}
		story.Legend = []engine.LegendItem{
			{Label: "Cooperator", Detail: "cooperates in social rounds", Role: engine.RoleTertiary, Swatch: engine.SwatchBlob, Count: coop, HasCount: true},
			{Label: "Defector", Detail: "defects in social rounds", Role: engine.RoleAlert, Swatch: engine.SwatchBlob, Count: defect, HasCount: true},
			{Label: "Food pellet", Detail: "foraged for survival & growth", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodPellet, Count: foodLeft, HasCount: true},
		}
	case "green_beard_kin":
		trueBeard, fakeBeard, altruistNoBeard, selfishNoBeard := 0, 0, 0, 0
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive {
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
		story.Legend = []engine.LegendItem{
			{Label: "True Beard", Detail: "helps same-tag neighbors", Role: engine.RoleTertiary, Accessory: engine.AccessoryBeard, Swatch: engine.SwatchBlob, Count: trueBeard, HasCount: true},
			{Label: "Fake Beard", Detail: "carries tag without helping", Role: engine.RolePrimary, Accessory: engine.AccessoryBeard, Swatch: engine.SwatchBlob, Count: fakeBeard, HasCount: true},
			{Label: "Altruist", Detail: "helps without beard", Role: engine.RoleTertiary, Accessory: engine.AccessoryHalo, Swatch: engine.SwatchBlob, Count: altruistNoBeard, HasCount: true},
			{Label: "Selfish", Detail: "forages independently", Role: engine.RolePrimary, Swatch: engine.SwatchBlob, Count: selfishNoBeard, HasCount: true},
			{Label: "Food pellet", Detail: "foraged for survival & growth", Role: engine.RoleTertiary, Swatch: engine.SwatchFoodPellet, Count: foodLeft, HasCount: true},
		}
	}
	if m.sir {
		inf, rec := 0, 0
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive {
				continue
			}
			if a.InfectionState == StateI {
				inf++
			} else if a.InfectionState == StateR {
				rec++
			}
		}
		story.Summary = fmt.Sprintf("%s · %d infectious", story.Summary, inf)
		story.Legend = append(story.Legend,
			engine.LegendItem{Label: "Infectious", Detail: "SIR overlay active carrier", Role: engine.RoleAlert, Ring: engine.RingInfected, Swatch: engine.SwatchRing, Count: inf, HasCount: true},
			engine.LegendItem{Label: "Recovered", Detail: "SIR overlay immune", Role: engine.RoleTertiary, Ring: engine.RingRecovered, Swatch: engine.SwatchRing, Count: rec, HasCount: true},
		)
	}
	return story
}

func (m *Sandbox) BriefLabel(w *engine.World, a *engine.Agent) string {
	base := m.natural.BriefLabel(w, a)
	switch m.layer {
	case "hawk_dove":
		role := "Dove"
		if a.Strategy == 0 {
			role = "Hawk"
		}
		base = fmt.Sprintf("%s #%d · %.0f food · E %.0f", role, a.ID, a.Food, a.Energy)
	case "repeated_pd":
		role := "Defector"
		if a.Strategy == 1 {
			role = "Cooperator"
		}
		base = fmt.Sprintf("%s #%d · %.0f food · E %.0f", role, a.ID, a.Food, a.Energy)
	case "green_beard_kin":
		role := "Selfish"
		switch {
		case a.AltruismGene == 1 && a.TagGene == 1:
			role = "True Beard"
		case a.AltruismGene == 0 && a.TagGene == 1:
			role = "Fake Beard"
		case a.AltruismGene == 1:
			role = "Altruist"
		}
		base = fmt.Sprintf("%s #%d · %.0f food · E %.0f", role, a.ID, a.Food, a.Energy)
	}
	if m.sir && a.InfectionState != StateS {
		base += " · " + StateName(a.InfectionState)
	}
	return base
}
