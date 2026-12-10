package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const (
	StateS = iota
	StateE
	StateI
	StateR
	StateD
)

var epidemicSpecs = []engine.ParamSpec{
	intSpec("population", "Population", "Presets", "World", 200, 10, 800, engine.ApplyRestart),
	intSpec("communities", "Communities", "Presets", "World", 2, 2, 4, engine.ApplyRestart),
	floatSpec("bridge_rate", "Daily travel rate", "Rules", "Communities", 0.01, 0, 1, 0.005, engine.ApplyLive),
	floatSpec("transmission_radius", "Transmission radius", "Rules", "Transmission", 28, 4, 120, 1, engine.ApplyLive),
	floatSpec("beta", "Daily transmission β", "Rules", "Transmission", 0.35, 0, 1, 0.01, engine.ApplyLive),
	intSpec("incubation_days", "Incubation days", "Rules", "Disease", 3, 0, 40, engine.ApplyLive),
	intSpec("infectious_days", "Infectious days", "Rules", "Disease", 7, 1, 60, engine.ApplyLive),
	floatSpec("cfr", "Case fatality rate", "Rules", "Disease", 0.02, 0, 1, 0.005, engine.ApplyLive),
	floatSpec("asymptomatic_rate", "Asymptomatic rate", "Rules", "Disease", 0.3, 0, 1, 0.01, engine.ApplyLive),
	floatSpec("asymptomatic_factor", "Asymptomatic transmission factor", "Rules", "Disease", 0.5, 0, 1, 0.05, engine.ApplyLive),
	intSpec("immunity_days", "Immunity days", "Rules", "Disease", 90, 0, 365, engine.ApplyLive),
	floatSpec("distancing", "Social distancing", "Interventions", "Policy", 0, 0, 0.95, 0.01, engine.ApplyLive),
	boolSpec("quarantine", "Quarantine enabled", "Interventions", "Policy", false, engine.ApplyLive),
	intSpec("quarantine_delay", "Quarantine detection delay", "Interventions", "Policy", 3, 0, 30, engine.ApplyLive),
	floatSpec("vaccination_rate", "Vaccination per day", "Interventions", "Policy", 0.005, 0, 1, 0.001, engine.ApplyLive),
	intSpec("initial_infected", "Initial infected", "Presets", "Outbreak", 5, 0, 200, engine.ApplyRestart),
	boolSpec("births", "Births enabled", "Rules", "Life", false, engine.ApplyLive),
	floatSpec("birth_rate", "Birth rate per day", "Rules", "Life", 0.005, 0, 0.1, 0.001, engine.ApplyLive),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

// Epidemic implements an SEIR model with interventions and communities.
type Epidemic struct {
	params     engine.Params
	centers    [][2]float64
	commRadius float64
	cumulative int
	peak       float64
	rt         float64
	vaccinated int
	travelers  int
	dead       int
}

func NewEpidemic() *Epidemic { return &Epidemic{params: engine.DefaultsOf(epidemicSpecs)} }

func (m *Epidemic) ID() engine.ModuleID { return engine.ModuleEpidemic }
func (m *Epidemic) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleEpidemic, Name: "Epidemic", Short: "Epidemic", Description: "SEIR dynamics, interventions, and multi-community spread."}
}
func (m *Epidemic) ParamSpecs() []engine.ParamSpec { return epidemicSpecs }
func (m *Epidemic) DefaultParams() engine.Params   { return engine.DefaultsOf(epidemicSpecs) }
func (m *Epidemic) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *Epidemic) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(epidemicSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(epidemicSpecs), p)
	return nil
}
func (m *Epidemic) Clone() engine.Module {
	out := *m
	out.params = m.Params()
	out.centers = append([][2]float64(nil), m.centers...)
	return &out
}

// communityLayout returns the ring radius for community centers and the
// radius of each community disc so communities fill the board without overlapping.
func communityLayout(bounds float64, n int) (ring, radius float64) {
	switch {
	case n <= 1:
		return 0, bounds * 0.3
	case n == 2:
		return bounds * 0.26, bounds * 0.24
	default:
		ring = bounds * 0.28
		radius = math.Min(bounds*0.2, ring*math.Sin(math.Pi/float64(n))*0.92)
		return ring, radius
	}
}

func (m *Epidemic) homeInCommunity(w *engine.World, c int) (float64, float64) {
	center := m.centers[c]
	radius := m.commRadius
	if radius <= 0 {
		_, radius = communityLayout(w.Bounds, len(m.centers))
	}
	ang := w.RNG.Float64() * 2 * math.Pi
	rr := radius * 0.9 * math.Sqrt(w.RNG.Float64())
	x := clamp(center[0]+math.Cos(ang)*rr, 12, w.Bounds-12)
	y := clamp(center[1]+math.Sin(ang)*rr, 12, w.Bounds-12)
	return x, y
}

func (m *Epidemic) Init(w *engine.World) {
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	n := engine.Int(p, "communities", 2)
	m.centers = m.centers[:0]
	cx, cy := w.Bounds/2, w.Bounds/2
	ring, radius := communityLayout(w.Bounds, n)
	m.commRadius = radius
	for i := 0; i < n; i++ {
		angle := 2 * math.Pi * float64(i) / float64(n)
		m.centers = append(m.centers, [2]float64{cx + math.Cos(angle)*ring, cy + math.Sin(angle)*ring})
	}
	m.cumulative, m.peak, m.rt, m.vaccinated, m.travelers, m.dead = 0, 0, 0, 0, 0, 0
	pop := engine.Int(p, "population", 200)
	infected := engine.Int(p, "initial_infected", 5)
	for i := 0; i < pop; i++ {
		community := i % n
		x, y := m.homeInCommunity(w, community)
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 40,
			Energy: 100, Community: community, Generation: 1, InfectionState: StateS,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
		if i < infected {
			m.infect(w, &w.Agents[idx], w.Tick)
		}
	}
}

func (m *Epidemic) BeginDay(w *engine.World) {
	p := m.params
	vaccRate := engine.Float(p, "vaccination_rate", 0)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.InfectionState == StateS && w.RNG.Float64() < vaccRate {
			a.InfectionState = StateR
			a.InfectedTick = w.Tick
			a.RecoveredTick = w.Tick
			a.InfectiousUntil = w.Tick + engine.Int(p, "immunity_days", 90)*w.TicksPerDay
			m.vaccinated++
		}
	}
	if engine.Bool(p, "births", false) {
		rate := engine.Float(p, "birth_rate", 0)
		existing := w.AliveCount()
		for i := 0; i < existing; i++ {
			if w.RNG.Float64() >= rate {
				continue
			}
			if w.AliveCount() >= w.MaxAgents {
				break
			}
			n := max(1, len(m.centers))
			c := w.RNG.Intn(n)
			x, y := m.homeInCommunity(w, c)
			w.AddAgent(engine.Agent{X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 40, Energy: 100, Community: c, Generation: 1})
		}
	}
	bridge := engine.Float(p, "bridge_rate", 0)
	if bridge > 0 && len(m.centers) > 1 {
		for i := range w.Agents {
			a := &w.Agents[i]
			if !a.Alive || a.Quarantined || w.RNG.Float64() >= bridge {
				continue
			}
			a.Community = (a.Community + 1) % len(m.centers)
			a.HomeX, a.HomeY = m.homeInCommunity(w, a.Community)
			m.travelers++
		}
	}
}

func (m *Epidemic) infect(w *engine.World, a *engine.Agent, tick int) {
	m.infectFrom(w, nil, a, tick)
}

func (m *Epidemic) infectFrom(w *engine.World, from, a *engine.Agent, tick int) {
	p := m.params
	if a.InfectionState != StateS || !a.Alive {
		return
	}
	asymp := w.RNG.Float64() < engine.Float(p, "asymptomatic_rate", 0)
	a.Symptomatic = !asymp
	a.InfectedTick = tick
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
	m.cumulative++
	incubation := engine.Int(p, "incubation_days", 0)
	if incubation > 0 {
		a.InfectionState = StateE
		a.InfectiousUntil = tick + incubation*w.TicksPerDay
	} else {
		a.InfectionState = StateI
		a.InfectiousUntil = tick + engine.Int(p, "infectious_days", 7)*w.TicksPerDay
	}
}

func (m *Epidemic) progress(w *engine.World, a *engine.Agent) {
	p := m.params
	switch a.InfectionState {
	case StateE:
		if w.Tick >= a.InfectiousUntil {
			a.InfectionState = StateI
			a.InfectedTick = w.Tick
			a.InfectiousUntil = w.Tick + engine.Int(p, "infectious_days", 7)*w.TicksPerDay
		}
	case StateI:
		if engine.Bool(p, "quarantine", false) && !a.Quarantined {
			delay := engine.Int(p, "quarantine_delay", 3) * w.TicksPerDay
			if w.Tick-a.InfectedTick >= delay {
				a.Quarantined = true
				a.X, a.Y = quarantineSpot(w.Bounds, a.ID)
			}
		}
		if w.Tick >= a.InfectiousUntil {
			if w.RNG.Float64() < engine.Float(p, "cfr", 0) {
				a.InfectionState = StateD
				a.Alive = false
				m.dead++
				w.DiedToday++
				a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogDied, Other: int32(a.ID)})
				w.AddEvent(engine.EventDied, a.X, a.Y, 0, a.ID)
			} else {
				a.InfectionState = StateR
				a.RecoveredTick = w.Tick
				a.InfectiousUntil = w.Tick + engine.Int(p, "immunity_days", 90)*w.TicksPerDay
				a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogRecovered, Other: int32(a.ID)})
				w.AddEvent(engine.EventRecovered, a.X, a.Y, 0, a.ID)
			}
		}
	case StateR:
		if w.Tick >= a.InfectiousUntil {
			a.InfectionState = StateS
		}
	}
}

func (m *Epidemic) Step(w *engine.World) {
	p := m.params
	w.RebuildGrids()
	for i := range w.Agents {
		if w.Agents[i].Alive {
			m.progress(w, &w.Agents[i])
		}
	}
	beta := engine.Float(p, "beta", 0)
	radius := engine.Float(p, "transmission_radius", 28)
	distancing := engine.Float(p, "distancing", 0)
	asympFactor := engine.Float(p, "asymptomatic_factor", 0.5)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.InfectionState != StateI || a.Quarantined {
			continue
		}
		eff := beta * (1 - distancing)
		if !a.Symptomatic {
			eff *= asympFactor
		}
		if eff <= 0 {
			continue
		}
		perTick := 1 - math.Pow(1-eff, 1/float64(w.TicksPerDay))
		candidates := w.AgentGrid.QueryCircle(a.X, a.Y, radius, nil)
		for _, id := range candidates {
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
				m.infectFrom(w, a, b, w.Tick)
			}
		}
	}
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Quarantined {
			a.X, a.Y = quarantineSpot(w.Bounds, a.ID)
			continue
		}
		if dist2(a.X, a.Y, a.HomeX, a.HomeY) > 14*14 {
			Steer(a, a.HomeX, a.HomeY, 1.4)
		} else {
			Wander(a, w.RNG, 1.1)
		}
		Bound(a, w)
	}
}

func quarantineSpot(bounds float64, id int) (float64, float64) {
	slot := id % 36
	if slot < 0 {
		slot = -slot
	}
	col := slot % 6
	row := slot / 6
	return bounds - 86 + float64(col)*12.4, 24 + float64(row)*12.4
}

func (m *Epidemic) EndDay(w *engine.World) {
	for i := range w.Agents {
		if w.Agents[i].Alive {
			w.Agents[i].AgeDays++
		}
	}
	m.updateMetrics(w)
}

func (m *Epidemic) updateMetrics(w *engine.World) {
	p := m.params
	alive, susceptible, infectious := 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		alive++
		if a.InfectionState == StateS {
			susceptible++
		}
		if a.InfectionState == StateI {
			infectious++
		}
	}
	effBeta := engine.Float(p, "beta", 0) * (1 - engine.Float(p, "distancing", 0))
	radius := engine.Float(p, "transmission_radius", 28)
	density := float64(alive) / (w.Bounds * w.Bounds)
	contacts := density * math.Pi * radius * radius
	r0 := effBeta * contacts * float64(engine.Int(p, "infectious_days", 7))
	if r0 < 0 {
		r0 = 0
	}
	rt := r0 * float64(susceptible) / float64(max(1, alive))
	if m.rt == 0 {
		m.rt = rt
	} else {
		m.rt = 0.85*m.rt + 0.15*rt
	}
	peak := 100 * float64(infectious) / float64(max(1, alive))
	if peak > m.peak {
		m.peak = peak
	}
}

func R0(beta, contacts, infectiousDays float64) float64 {
	if beta < 0 || contacts < 0 || infectiousDays < 0 {
		return 0
	}
	return beta * contacts * infectiousDays
}

func StateName(state int) string {
	switch state {
	case StateS:
		return "Susceptible"
	case StateE:
		return "Exposed"
	case StateI:
		return "Infectious"
	case StateR:
		return "Recovered"
	default:
		return "Dead"
	}
}

func (m *Epidemic) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	counts := [5]int{}
	counts[StateD] = m.dead
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.InfectionState >= 0 && a.InfectionState < StateD {
			counts[a.InfectionState]++
		}
	}
	keys := []string{"s", "e", "i", "r", "d"}
	labels := []string{"Susceptible", "Exposed", "Infectious", "Recovered", "Dead"}
	for i, c := range counts {
		t.AddGroup(keys[i], labels[i], c)
	}
	p := m.params
	effBeta := engine.Float(p, "beta", 0) * (1 - engine.Float(p, "distancing", 0))
	radius := engine.Float(p, "transmission_radius", 28)
	density := float64(t.Population) / (w.Bounds * w.Bounds)
	contacts := density * math.Pi * radius * radius
	r0 := R0(effBeta, contacts, float64(engine.Int(p, "infectious_days", 7)))
	t.AddMetric("r0", "R0", r0)
	t.AddMetric("rt", "Rt", m.rt)
	t.AddMetric("peak", "Peak infectious %", m.peak)
	t.AddMetric("cumulative", "Cumulative cases", float64(m.cumulative))
	t.AddMetric("vaccinated", "Vaccinated", float64(m.vaccinated))
	t.AddMetric("travelers", "Travelers", float64(m.travelers))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.Epidemic = &engine.EpidemicTelemetry{
		S: counts[StateS], E: counts[StateE], I: counts[StateI], R: counts[StateR], D: counts[StateD],
		R0: r0, Rt: m.rt, PeakInfected: m.peak, Cumulative: m.cumulative,
	}
	return t
}

func (m *Epidemic) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartEpidemic, Title: "Epidemic", XLabel: "Day", YLabel: "Agents"})
	return out
}

func (m *Epidemic) Formulas() []engine.FormulaLine {
	p := m.params
	return []engine.FormulaLine{
		{Label: "R0", Expression: fmt.Sprintf("R0 = β · c · D = %.3g · c · %d", engine.Float(p, "beta", 0), engine.Int(p, "infectious_days", 0))},
		{Label: "Contacts", Expression: "c = (N / area) · π · radius²"},
		{Label: "Rt", Expression: "Rt = R0 · S/N, smoothed over days"},
		{Label: "Per-tick infection", Expression: "p = 1 − (1 − β_eff)^(1/ticksPerDay)"},
		{Label: "Interventions", Expression: fmt.Sprintf("distancing %.2f, quarantine %v, vaccination %.3f/day", engine.Float(p, "distancing", 0), engine.Bool(p, "quarantine", false), engine.Float(p, "vaccination_rate", 0))},
	}
}

func (m *Epidemic) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	state := StateName(a.InfectionState)
	symptoms := "—"
	if a.InfectionState == StateE || a.InfectionState == StateI {
		if a.Symptomatic {
			symptoms = "Symptomatic"
		} else {
			symptoms = "Asymptomatic"
		}
	}
	quar := "No"
	if a.Quarantined {
		quar = "Yes"
	}
	nextTrans := "—"
	if a.InfectionState != StateS && a.InfectiousUntil > w.Tick {
		days := float64(a.InfectiousUntil-w.Tick) / float64(max(1, w.TicksPerDay))
		nextTrans = fmt.Sprintf("in %.1f days", days)
	}
	return engine.AgentInfo{
		Title: fmt.Sprintf("%s #%d", state, a.ID),
		Fields: []engine.InfoField{
			{Label: "State", Value: state},
			{Label: "Community", Value: fmt.Sprintf("Community %c", 'A'+a.Community)},
			{Label: "Symptoms", Value: symptoms},
			{Label: "Quarantined", Value: quar},
			{Label: "Next transition", Value: nextTrans},
			{Label: "Age", Value: fmt.Sprintf("%d days", a.AgeDays)},
		},
		Log: describeLog(a),
	}
}

func (m *Epidemic) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	v := engine.AgentVisual{Role: engine.RolePrimary, Alpha: 1}
	switch a.InfectionState {
	case StateE:
		v.Role = engine.RoleYellow
		v.Ring = engine.RingExposed
	case StateI:
		v.Role = engine.RoleAlert
		v.Ring = engine.RingInfected
	case StateR:
		v.Role = engine.RoleTertiary
		v.Ring = engine.RingRecovered
	case StateD:
		v.Role = engine.RoleNeutral
	}
	if a.Quarantined {
		v.Ring = engine.RingQuarantine
	}
	return v
}

func (m *Epidemic) Overlays(w *engine.World) []engine.Overlay {
	active := make([]int, len(m.centers))
	quarantined := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Quarantined {
			quarantined++
			continue
		}
		if (a.InfectionState == StateE || a.InfectionState == StateI) && a.Community >= 0 && a.Community < len(active) {
			active[a.Community]++
		}
	}
	commR := m.commRadius
	if commR <= 0 {
		_, commR = communityLayout(w.Bounds, len(m.centers))
	}
	out := make([]engine.Overlay, 0, len(m.centers)*2+1)
	for idx, c := range m.centers {
		letter := string(rune('A' + idx))
		label := fmt.Sprintf("Community %s · clear", letter)
		clr := engine.RoleNeutral
		if active[idx] > 0 {
			label = fmt.Sprintf("Community %s · %d active", letter, active[idx])
			clr = engine.RoleAlert
		}
		out = append(out, engine.Overlay{Kind: engine.OverlayCircle, X: c[0], Y: c[1], Radius: commR, Color: clr, Label: label})
	}
	for i := 0; i+1 < len(m.centers); i++ {
		out = append(out, engine.Overlay{Kind: engine.OverlayBridge, X: m.centers[i][0], Y: m.centers[i][1], X2: m.centers[i+1][0], Y2: m.centers[i+1][1], Color: engine.RoleNeutral})
	}
	if len(m.centers) > 2 {
		out = append(out, engine.Overlay{Kind: engine.OverlayBridge, X: m.centers[len(m.centers)-1][0], Y: m.centers[len(m.centers)-1][1], X2: m.centers[0][0], Y2: m.centers[0][1], Color: engine.RoleNeutral})
	}
	if engine.Bool(m.params, "quarantine", false) {
		out = append(out, engine.Overlay{Kind: engine.OverlayQuarantine, X: w.Bounds - 95, Y: 15, X2: w.Bounds - 15, Y2: 95, Color: engine.RoleAlert, Label: fmt.Sprintf("Quarantine · %d", quarantined)})
	}
	return out
}

func (m *Epidemic) Story(w *engine.World) engine.StageStory {
	var counts [4]int
	quar := 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.InfectionState >= 0 && a.InfectionState < 4 {
			counts[a.InfectionState]++
		}
		if a.Quarantined {
			quar++
		}
	}
	quarantine := engine.Bool(m.params, "quarantine", false)
	distancing := engine.Float(m.params, "distancing", 0)
	phase := "Active Spread"
	switch {
	case counts[StateI] == 0 && counts[StateE] == 0:
		phase = "Outbreak Ended"
	case quarantine:
		phase = "Quarantine Active"
	case distancing > 0:
		phase = "Social Distancing"
	}
	legend := []engine.LegendItem{
		{Label: "Susceptible", Detail: "can be infected on contact", Role: engine.RolePrimary, Swatch: engine.SwatchBlob, Count: counts[StateS], HasCount: true},
		{Label: "Exposed", Detail: "incubating, not yet infectious", Role: engine.RoleYellow, Ring: engine.RingExposed, Swatch: engine.SwatchBlob, Count: counts[StateE], HasCount: true},
		{Label: "Infectious", Detail: "spreads within contact radius", Role: engine.RoleAlert, Ring: engine.RingInfected, Swatch: engine.SwatchBlob, Count: counts[StateI], HasCount: true},
		{Label: "Recovered", Detail: "temporarily immune", Role: engine.RoleTertiary, Ring: engine.RingRecovered, Swatch: engine.SwatchBlob, Count: counts[StateR], HasCount: true},
	}
	if quarantine || quar > 0 {
		legend = append(legend, engine.LegendItem{Label: "Quarantined", Detail: "isolated from transmission", Role: engine.RoleYellow, Ring: engine.RingQuarantine, Swatch: engine.SwatchRing, Count: quar, HasCount: true})
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: fmt.Sprintf("Rt %.2f · %d active · %d dead", m.rt, counts[StateI]+counts[StateE], m.dead),
		Legend:  legend,
	}
}

func (m *Epidemic) BriefLabel(w *engine.World, a *engine.Agent) string {
	if a.Quarantined {
		return fmt.Sprintf("Quarantined #%d · C%d", a.ID, a.Community)
	}
	if a.InfectionState == StateI && !a.Symptomatic {
		return fmt.Sprintf("Infectious (asymp) #%d · C%d", a.ID, a.Community)
	}
	return fmt.Sprintf("%s #%d · C%d", StateName(a.InfectionState), a.ID, a.Community)
}
