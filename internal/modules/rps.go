package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var rpsSpecs = []engine.ParamSpec{
	enumSpec("mode", "Interaction mode", "Rules", "Structure", "spatial", []string{"well_mixed", "spatial"}, engine.ApplyRestart),
	floatSpec("interaction_radius", "Interaction radius", "Rules", "Structure", 55, 5, 300, 5, engine.ApplyLive),
	intSpec("interactions_per_day", "Interactions per day", "Rules", "Structure", 4, 1, 20, engine.ApplyLive),
	floatSpec("reproduction_scale", "Reproduction scale", "Rules", "Life", 0.5, 0, 5, 0.05, engine.ApplyLive),
	floatSpec("death_scale", "Death scale", "Rules", "Life", 0.5, 0, 5, 0.05, engine.ApplyLive),
	floatSpec("mutation_rate", "Morph mutation", "Mutations", "Morphs", 0, 0, 1, 0.01, engine.ApplyLive),
	intSpec("starting_population", "Starting population", "Presets", "World", 100, 3, 500, engine.ApplyRestart),
	floatSpec("rock_share", "Rock share", "Presets", "Shares", 0.34, 0, 1, 0.01, engine.ApplyRestart),
	floatSpec("paper_share", "Paper share", "Presets", "Shares", 0.33, 0, 1, 0.01, engine.ApplyRestart),
	floatSpec("scissors_share", "Scissors share", "Presets", "Shares", 0.33, 0, 1, 0.01, engine.ApplyRestart),
	floatSpec("rr", "Rock vs Rock", "Rules", "Payoff matrix", 0, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("rp", "Rock vs Paper", "Rules", "Payoff matrix", -1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("rs", "Rock vs Scissors", "Rules", "Payoff matrix", 1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("pr", "Paper vs Rock", "Rules", "Payoff matrix", 1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("pp", "Paper vs Paper", "Rules", "Payoff matrix", 0, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("ps", "Paper vs Scissors", "Rules", "Payoff matrix", -1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("sr", "Scissors vs Rock", "Rules", "Payoff matrix", -1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("sp", "Scissors vs Paper", "Rules", "Payoff matrix", 1, -5, 5, 0.1, engine.ApplyLive),
	floatSpec("ss", "Scissors vs Scissors", "Rules", "Payoff matrix", 0, -5, 5, 0.1, engine.ApplyLive),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

const (
	MorphRock = iota
	MorphPaper
	MorphScissors
)

// RPS implements cyclic dominance in well-mixed and spatial modes.
type RPS struct {
	params       engine.Params
	births       []int
	interactions int
}

func NewRPS() *RPS { return &RPS{params: engine.DefaultsOf(rpsSpecs)} }

func (m *RPS) ID() engine.ModuleID { return engine.ModuleRPS }
func (m *RPS) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleRPS, Name: "Cyclic Dominance", Short: "RPS", Description: "Rock-paper-scissors spirals and oscillations."}
}
func (m *RPS) ParamSpecs() []engine.ParamSpec { return rpsSpecs }
func (m *RPS) DefaultParams() engine.Params   { return engine.DefaultsOf(rpsSpecs) }
func (m *RPS) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *RPS) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(rpsSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(rpsSpecs), p)
	return nil
}
func (m *RPS) Clone() engine.Module {
	return &RPS{params: m.Params(), births: append([]int(nil), m.births...), interactions: m.interactions}
}

func (m *RPS) Init(w *engine.World) {
	m.births = m.births[:0]
	m.interactions = 0
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	n := engine.Int(p, "starting_population", 100)
	total := engine.Float(p, "rock_share", 0.34) + engine.Float(p, "paper_share", 0.33) + engine.Float(p, "scissors_share", 0.33)
	if total <= 0 {
		total = 1
	}
	rShare := engine.Float(p, "rock_share", 0.34) / total
	pShare := engine.Float(p, "paper_share", 0.33) / total
	for i := 0; i < n; i++ {
		x := w.RNG.Range(40, w.Bounds-40)
		y := w.RNG.Range(40, w.Bounds-40)
		r := w.RNG.Float64()
		morph := MorphRock
		if r > rShare && r <= rShare+pShare {
			morph = MorphPaper
		} else if r > rShare+pShare {
			morph = MorphScissors
		}
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 60,
			Energy: 100, Morph: morph, Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
}

func (m *RPS) BeginDay(w *engine.World) {
	p := m.params
	mode := engine.Enum(p, "mode", "spatial")
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		childIdx, spawned := SpawnOffspring(w, &w.Agents[idx], m.mutate)
		if spawned && mode == "well_mixed" {
			w.Agents[childIdx].X = w.RNG.Range(0, w.Bounds)
			w.Agents[childIdx].Y = w.RNG.Range(0, w.Bounds)
			w.Agents[childIdx].HomeX = w.Agents[childIdx].X
			w.Agents[childIdx].HomeY = w.Agents[childIdx].Y
		}
	}
	m.births = m.births[:0]
	m.interactions = 0
	interval := max(1, w.TicksPerDay/max(1, engine.Int(p, "interactions_per_day", 4)))
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		ResetDaily(a, w.Day)
		a.LastInteractionTick = w.Tick - interval
	}
}

func (m *RPS) mutate(a *engine.Agent, rng *engine.RNG) {
	if rng.Float64() < engine.Float(m.params, "mutation_rate", 0) {
		a.Morph = rng.Intn(3)
		a.PushLog(engine.LogEntry{Kind: engine.LogMutated, Other: int32(a.ID)})
	}
}

func (m *RPS) Step(w *engine.World) {
	p := m.params
	w.RebuildGrids()
	mode := engine.Enum(p, "mode", "spatial")
	perDay := max(1, engine.Int(p, "interactions_per_day", 4))
	interval := max(1, w.TicksPerDay/perDay)
	radius := engine.Float(p, "interaction_radius", 55)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if w.Tick-a.LastInteractionTick >= interval {
			partner, ok := m.choosePartner(w, a, mode, radius)
			if ok {
				pi, _ := w.Find(partner)
				b := &w.Agents[pi]
				pa := m.payoff(a.Morph, b.Morph)
				pb := m.payoff(b.Morph, a.Morph)
				ApplyPayoff(a, pa)
				ApplyPayoff(b, pb)
				a.LastInteractionTick = w.Tick
				b.LastInteractionTick = w.Tick
				a.LastOpponent, b.LastOpponent = b.ID, a.ID
				a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(b.ID), Value: float32(pa)})
				b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(a.ID), Value: float32(pb)})
				if pa != pb {
					win, lose := a, b
					if pb > pa {
						win, lose = b, a
					}
					w.AddRichEvent(engine.Event{
						Kind:     engine.EventContest,
						Outcome:  engine.OutcomeDominated,
						Role:     m.Visual(w, win).Role,
						X:        win.X,
						Y:        win.Y,
						X2:       lose.X,
						Y2:       lose.Y,
						HasLink:  true,
						Value:    math.Max(pa, pb),
						TargetID: win.ID,
						TTL:      42,
					})
				}
				m.interactions++
			}
		}
		Wander(a, w.RNG, 1.4)
		Bound(a, w)
	}
}

func (m *RPS) choosePartner(w *engine.World, a *engine.Agent, mode string, radius float64) (int, bool) {
	if mode == "well_mixed" {
		n := len(w.Agents)
		for tries := 0; tries < 8 && n > 1; tries++ {
			idx := w.RNG.Intn(n)
			b := &w.Agents[idx]
			if b.Alive && b.ID != a.ID {
				return b.ID, true
			}
		}
		return 0, false
	}
	return NearestInGrid(w, a.X, a.Y, radius, func(b *engine.Agent) bool {
		return b.ID != a.ID
	})
}

func (m *RPS) payoff(own, opp int) float64 {
	keys := [3][3]string{
		{"rr", "rp", "rs"},
		{"pr", "pp", "ps"},
		{"sr", "sp", "ss"},
	}
	if own < 0 || own > 2 || opp < 0 || opp > 2 {
		return 0
	}
	return engine.Float(m.params, keys[own][opp], 0)
}

func (m *RPS) EndDay(w *engine.World) {
	p := m.params
	repScale := engine.Float(p, "reproduction_scale", 0.5)
	deathScale := engine.Float(p, "death_scale", 0.5)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Food < 0 && w.RNG.Float64() < clamp01(-a.Food*deathScale) {
			Kill(w, a, engine.EventDied)
			continue
		}
		a.AgeDays++
		if a.Food > 0 && w.RNG.Float64() < clamp01(a.Food*repScale) {
			m.births = append(m.births, a.ID)
		}
	}
}

// SimplexPoint projects morph shares (pR,pP,pS) into an equilateral triangle.
func SimplexPoint(pR, pP, pS float64) (float64, float64) {
	h := math.Sqrt(3) / 2
	x := 0.5*pR + 0.0*pP + 1.0*pS
	y := 0.0*pR + h*pP + h*pS
	return x, y
}

func (m *RPS) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	counts := [3]int{}
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Morph >= 0 && a.Morph < 3 {
			counts[a.Morph]++
		}
	}
	n := float64(max(1, t.Population))
	pR, pP, pS := float64(counts[MorphRock])/n, float64(counts[MorphPaper])/n, float64(counts[MorphScissors])/n
	t.AddGroup("rock", "Rock", counts[MorphRock])
	t.AddGroup("paper", "Paper", counts[MorphPaper])
	t.AddGroup("scissors", "Scissors", counts[MorphScissors])
	t.AddMetric("p_rock", "Rock share", pR)
	t.AddMetric("p_paper", "Paper share", pP)
	t.AddMetric("p_scissors", "Scissors share", pS)
	t.AddMetric("interactions", "Interactions", float64(m.interactions))
	t.AddMetric("births", "Births", float64(w.BornToday))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.AddTrait("p_rock", "Rock", pR)
	t.AddTrait("p_paper", "Paper", pP)
	t.AddTrait("p_scissors", "Scissors", pS)
	return t
}

func (m *RPS) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartSimplex, Title: "Simplex", XLabel: "R", YLabel: "P"})
	return out
}

func (m *RPS) Formulas() []engine.FormulaLine {
	p := m.params
	return []engine.FormulaLine{
		{Label: "Matrix", Expression: fmt.Sprintf("R/P/S: %.1f %.1f %.1f / %.1f %.1f %.1f / %.1f %.1f %.1f", engine.Float(p, "rr", 0), engine.Float(p, "rp", 0), engine.Float(p, "rs", 0), engine.Float(p, "pr", 0), engine.Float(p, "pp", 0), engine.Float(p, "ps", 0), engine.Float(p, "sr", 0), engine.Float(p, "sp", 0), engine.Float(p, "ss", 0))},
		{Label: "Shares", Expression: "pR + pP + pS = 1; the simplex trace is (pR,pP,pS)"},
		{Label: "Mode", Expression: engine.Enum(p, "mode", "spatial") + ": " + fmt.Sprintf("%d interactions/day within radius %.0f", engine.Int(p, "interactions_per_day", 0), engine.Float(p, "interaction_radius", 0))},
		{Label: "Life", Expression: fmt.Sprintf("reproduce p=%.2g·payoff when positive; die p=%.2g·(−payoff) when negative", engine.Float(p, "reproduction_scale", 0), engine.Float(p, "death_scale", 0))},
	}
}

func MorphName(morph int) string {
	switch morph {
	case MorphRock:
		return "Rock"
	case MorphPaper:
		return "Paper"
	default:
		return "Scissors"
	}
}

func (m *RPS) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	lastOpp := "None"
	if a.LastOpponent != 0 {
		lastOpp = fmt.Sprintf("#%d", a.LastOpponent)
	}
	return engine.AgentInfo{
		Title: fmt.Sprintf("%s #%d", MorphName(a.Morph), a.ID),
		Fields: []engine.InfoField{
			{Label: "Morph", Value: MorphName(a.Morph)},
			{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
			{Label: "Payoff today", Value: fmt.Sprintf("%.2f", a.DailyPayoff)},
			{Label: "Last opponent", Value: lastOpp},
			{Label: "Age", Value: fmt.Sprintf("%d days", a.AgeDays)},
			{Label: "Offspring", Value: fmt.Sprintf("%d", a.Offspring)},
		},
		Log: describeLog(a),
	}
}

func (m *RPS) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	switch a.Morph {
	case MorphRock:
		return engine.AgentVisual{Role: engine.RoleSecondary, Alpha: 1}
	case MorphPaper:
		return engine.AgentVisual{Role: engine.RoleSky, Alpha: 1}
	default:
		return engine.AgentVisual{Role: engine.RoleTertiary, Alpha: 1}
	}
}

func (m *RPS) Overlays(w *engine.World) []engine.Overlay { return nil }

func (m *RPS) Story(w *engine.World) engine.StageStory {
	mode := engine.Enum(m.params, "mode", "spatial")
	phase := "Spatial Contests"
	if mode != "spatial" {
		phase = "Well-Mixed Contests"
	}
	var counts [3]int
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Morph >= 0 && a.Morph < 3 {
			counts[a.Morph]++
		}
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: fmt.Sprintf("R > S > P > R · %d bouts today", m.interactions),
		Legend: []engine.LegendItem{
			{Label: "Rock", Detail: "beats Scissors, loses to Paper", Role: engine.RoleSecondary, Swatch: engine.SwatchBlob, Count: counts[MorphRock], HasCount: true},
			{Label: "Paper", Detail: "beats Rock, loses to Scissors", Role: engine.RoleSky, Swatch: engine.SwatchBlob, Count: counts[MorphPaper], HasCount: true},
			{Label: "Scissors", Detail: "beats Paper, loses to Rock", Role: engine.RoleTertiary, Swatch: engine.SwatchBlob, Count: counts[MorphScissors], HasCount: true},
		},
	}
}

func (m *RPS) BriefLabel(w *engine.World, a *engine.Agent) string {
	return fmt.Sprintf("%s #%d · pay %+.1f", MorphName(a.Morph), a.ID, a.DailyPayoff)
}
