package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const (
	StrategyAC = iota
	StrategyAD
	StrategyTFT
	StrategyGTFT
	StrategyGrudger
	StrategyPavlov
	StrategyRandom
)

const (
	ActionDefect    = 0
	ActionCooperate = 1
)

var pdSpecs = []engine.ParamSpec{
	intSpec("rounds", "Rounds per day", "Rules", "Game", 6, 1, 20, engine.ApplyLive),
	floatSpec("reward", "Reward R", "Rules", "Payoffs", 1.5, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("temptation", "Temptation T", "Rules", "Payoffs", 2.0, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("sucker", "Sucker S", "Rules", "Payoffs", 0, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("punishment", "Punishment P", "Rules", "Payoffs", 0.5, 0, 5, 0.1, engine.ApplyLive),
	floatSpec("noise", "Noise", "Rules", "Game", 0.02, 0, 0.15, 0.005, engine.ApplyLive),
	boolSpec("memory_retention", "Retain partner across days", "Rules", "Memory", true, engine.ApplyLive),
	intSpec("starting_population", "Starting population", "Presets", "World", 60, 2, 400, engine.ApplyRestart),
	intSpec("trees", "Meeting trees", "Environment", "Meeting", 6, 1, 40, engine.ApplyLive),
	intSpec("count_ac", "Always Cooperate", "Presets", "Initial counts", 10, 0, 200, engine.ApplyRestart),
	intSpec("count_ad", "Always Defect", "Presets", "Initial counts", 10, 0, 200, engine.ApplyRestart),
	intSpec("count_tft", "Tit-for-Tat", "Presets", "Initial counts", 20, 0, 200, engine.ApplyRestart),
	intSpec("count_gtft", "Generous Tit-for-Tat", "Presets", "Initial counts", 8, 0, 200, engine.ApplyRestart),
	intSpec("count_grudger", "Grudger", "Presets", "Initial counts", 6, 0, 200, engine.ApplyRestart),
	intSpec("count_pavlov", "Pavlov", "Presets", "Initial counts", 4, 0, 200, engine.ApplyRestart),
	intSpec("count_random", "Random", "Presets", "Initial counts", 2, 0, 200, engine.ApplyRestart),
	boolSpec("enable_ac", "Enable Always Cooperate", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_ad", "Enable Always Defect", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_tft", "Enable Tit-for-Tat", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_gtft", "Enable Generous Tit-for-Tat", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_grudger", "Enable Grudger", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_pavlov", "Enable Pavlov", "Rules", "Strategies", true, engine.ApplyLive),
	boolSpec("enable_random", "Enable Random", "Rules", "Strategies", true, engine.ApplyLive),
	floatSpec("forgiveness", "Generous forgiveness", "Rules", "Strategies", 0.3, 0, 1, 0.05, engine.ApplyLive),
	floatSpec("strategy_mutation", "Strategy mutation", "Mutations", "Strategy", 0.02, 0, 0.5, 0.005, engine.ApplyLive),
	floatSpec("starting_energy", "Starting energy", "Rules", "Life", 100, 10, 500, 5, engine.ApplyRestart),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

type treeSpot struct{ X, Y float64 }

// PD implements the repeated prisoner's dilemma with seven strategies.
type PD struct {
	params       engine.Params
	births       []int
	pairs        map[int]int
	trees        []treeSpot
	coopActions  int
	totalActions int
}

func NewPD() *PD {
	return &PD{params: engine.DefaultsOf(pdSpecs), pairs: make(map[int]int)}
}

func (m *PD) ID() engine.ModuleID { return engine.ModulePD }
func (m *PD) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModulePD, Name: "Repeated Prisoner's Dilemma", Short: "Teamwork", Description: "Reciprocity, forgiveness, and defection in repeated games."}
}
func (m *PD) ParamSpecs() []engine.ParamSpec { return pdSpecs }
func (m *PD) DefaultParams() engine.Params   { return engine.DefaultsOf(pdSpecs) }
func (m *PD) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *PD) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(pdSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(pdSpecs), p)
	return nil
}
func (m *PD) Clone() engine.Module {
	out := &PD{
		params: m.Params(), births: append([]int(nil), m.births...),
		pairs:       make(map[int]int, len(m.pairs)),
		trees:       append([]treeSpot(nil), m.trees...),
		coopActions: m.coopActions, totalActions: m.totalActions,
	}
	for k, v := range m.pairs {
		out.pairs[k] = v
	}
	return out
}

func (m *PD) Init(w *engine.World) {
	m.births = m.births[:0]
	m.pairs = make(map[int]int)
	m.coopActions, m.totalActions = 0, 0
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	trees := max(1, engine.Int(p, "trees", 6))
	m.trees = m.trees[:0]
	cx, cy := w.Bounds/2, w.Bounds/2
	ring := w.Bounds * 0.3
	jitter := w.Bounds * 0.04
	for i := 0; i < trees; i++ {
		if trees == 1 {
			m.trees = append(m.trees, treeSpot{X: cx, Y: cy})
			continue
		}
		ang := 2 * math.Pi * float64(i) / float64(trees)
		tx := clamp(cx+math.Cos(ang)*ring+w.RNG.Range(-jitter, jitter), 70, w.Bounds-70)
		ty := clamp(cy+math.Sin(ang)*ring+w.RNG.Range(-jitter, jitter), 70, w.Bounds-70)
		m.trees = append(m.trees, treeSpot{X: tx, Y: ty})
	}
	energy := engine.Float(p, "starting_energy", 100)
	counts := []int{
		engine.Int(p, "count_ac", 0), engine.Int(p, "count_ad", 0), engine.Int(p, "count_tft", 0),
		engine.Int(p, "count_gtft", 0), engine.Int(p, "count_grudger", 0), engine.Int(p, "count_pavlov", 0),
		engine.Int(p, "count_random", 0),
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total == 0 {
		counts = m.randomCounts(engine.Int(p, "starting_population", 60))
	}
	for strategy, count := range counts {
		for i := 0; i < count; i++ {
			x := w.RNG.Range(40, w.Bounds-40)
			y := w.RNG.Range(40, w.Bounds-40)
			a := engine.Agent{
				X: x, Y: y, HomeX: x, HomeY: y, Size: 1, Speed: 1, Sense: 200,
				Energy: energy, Strategy: strategy, Generation: 1,
			}
			idx := w.AddAgent(a)
			w.Agents[idx].Lineage = w.Agents[idx].ID
		}
	}
}

func (m *PD) randomCounts(n int) []int {
	enabled := m.enabledStrategies()
	out := make([]int, 7)
	for i := 0; i < n; i++ {
		out[enabled[i%len(enabled)]]++
	}
	return out
}

func (m *PD) enabledStrategies() []int {
	p := m.params
	out := make([]int, 0, 7)
	flags := []bool{
		engine.Bool(p, "enable_ac", true), engine.Bool(p, "enable_ad", true),
		engine.Bool(p, "enable_tft", true), engine.Bool(p, "enable_gtft", true),
		engine.Bool(p, "enable_grudger", true), engine.Bool(p, "enable_pavlov", true),
		engine.Bool(p, "enable_random", true),
	}
	for i, ok := range flags {
		if ok {
			out = append(out, i)
		}
	}
	if len(out) == 0 {
		out = append(out, StrategyAC)
	}
	return out
}

func (m *PD) BeginDay(w *engine.World) {
	p := m.params
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		SpawnOffspring(w, &w.Agents[idx], m.mutate)
	}
	m.births = m.births[:0]
	m.coopActions, m.totalActions = 0, 0
	memory := engine.Bool(p, "memory_retention", true)
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		ResetDaily(a, w.Day)
		a.Partner = 0
		if !memory {
			a.MemoryPartner = 0
			a.LastOwnAction = 0
			a.LastOppAction = 0
			a.Grudge = false
			a.LastPayoff = 0
			a.LastOpponent = 0
		}
	}
	m.pairAgents(w)
}

func (m *PD) pairAgents(w *engine.World) {
	if len(m.trees) == 0 {
		m.trees = append(m.trees, treeSpot{X: w.Bounds / 2, Y: w.Bounds / 2})
	}
	m.pairs = make(map[int]int)
	alive := make([]int, 0, w.AliveCount())
	for i := range w.Agents {
		if w.Agents[i].Alive {
			alive = append(alive, w.Agents[i].ID)
		}
	}
	used := make(map[int]bool, len(alive))
	memory := engine.Bool(m.params, "memory_retention", true)
	if memory {
		for _, id := range alive {
			if used[id] {
				continue
			}
			i, _ := w.Find(id)
			partner := w.Agents[i].MemoryPartner
			if partner == 0 || used[partner] {
				continue
			}
			pi, ok := w.Find(partner)
			if !ok || !w.Agents[pi].Alive {
				continue
			}
			m.pairs[id] = partner
			m.pairs[partner] = id
			used[id] = true
			used[partner] = true
		}
	}
	rest := make([]int, 0, len(alive))
	for _, id := range alive {
		if !used[id] {
			rest = append(rest, id)
		}
	}
	w.RNG.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	for i := 0; i+1 < len(rest); i += 2 {
		a, b := rest[i], rest[i+1]
		m.pairs[a] = b
		m.pairs[b] = a
		ai, _ := w.Find(a)
		bi, _ := w.Find(b)
		w.Agents[ai].MemoryPartner = b
		w.Agents[bi].MemoryPartner = a
	}
	pairSlots := make([][2]int, 0, len(alive)/2)
	perTree := make([]int, len(m.trees))
	for _, id := range alive {
		i, _ := w.Find(id)
		a := &w.Agents[i]
		a.Partner = m.pairs[id]
		a.Target = 0
		if a.Partner == 0 || id > a.Partner {
			continue
		}
		ti := len(pairSlots) % len(m.trees)
		perTree[ti]++
		pairSlots = append(pairSlots, [2]int{id, a.Partner})
	}
	slotAtTree := make([]int, len(m.trees))
	for idxPair, pair := range pairSlots {
		ti := idxPair % len(m.trees)
		spot := m.trees[ti]
		slot := slotAtTree[ti]
		slotAtTree[ti]++
		nAt := max(1, perTree[ti])
		const perRing = 6
		ringIdx := slot / perRing
		inRing := slot % perRing
		countInRing := min(perRing, nAt-ringIdx*perRing)
		if countInRing < 1 {
			countInRing = 1
		}
		ang := 2*math.Pi*float64(inRing)/float64(countInRing) + float64(ringIdx)*0.52
		ringR := 58.0 + 42.0*float64(ringIdx)
		bx := clamp(spot.X+math.Cos(ang)*ringR, 20, w.Bounds-20)
		by := clamp(spot.Y+math.Sin(ang)*ringR, 20, w.Bounds-20)
		tx, ty := -math.Sin(ang), math.Cos(ang)
		ai, _ := w.Find(pair[0])
		bi, _ := w.Find(pair[1])
		w.Agents[ai].HomeX = clamp(bx-tx*16, 12, w.Bounds-12)
		w.Agents[ai].HomeY = clamp(by-ty*16, 12, w.Bounds-12)
		w.Agents[bi].HomeX = clamp(bx+tx*16, 12, w.Bounds-12)
		w.Agents[bi].HomeY = clamp(by+ty*16, 12, w.Bounds-12)
	}
}

func (m *PD) mutate(a *engine.Agent, rng *engine.RNG) {
	if rng.Float64() >= engine.Float(m.params, "strategy_mutation", 0.02) {
		return
	}
	enabled := m.enabledStrategies()
	a.Strategy = enabled[rng.Intn(len(enabled))]
	a.PushLog(engine.LogEntry{Kind: engine.LogMutated, Other: int32(a.ID)})
}

// Action returns the intended action (1 = cooperate, 0 = defect) for a
// strategy given round-start history.
func (m *PD) Action(strategy int, lastOwn, lastOpp int, grudge bool, lastPayoff float64, round int, rng *engine.RNG) int {
	switch strategy {
	case StrategyAC:
		return ActionCooperate
	case StrategyAD:
		return ActionDefect
	case StrategyTFT:
		if round == 0 {
			return ActionCooperate
		}
		return lastOpp
	case StrategyGTFT:
		if round == 0 {
			return ActionCooperate
		}
		if lastOpp == ActionDefect && rng.Float64() < engine.Float(m.params, "forgiveness", 0.3) {
			return ActionCooperate
		}
		return lastOpp
	case StrategyGrudger:
		if grudge {
			return ActionDefect
		}
		return ActionCooperate
	case StrategyPavlov:
		if round == 0 {
			return ActionCooperate
		}
		if lastPayoff >= engine.Float(m.params, "punishment", 0.5) {
			return lastOwn
		}
		return 1 - lastOwn
	default:
		return rng.Intn(2)
	}
}

func (m *PD) PlayRound(w *engine.World, a, b *engine.Agent, round int) (int, int) {
	p := m.params
	noise := engine.Float(p, "noise", 0.02)
	actA := m.Action(a.Strategy, a.LastOwnAction, a.LastOppAction, a.Grudge, a.LastPayoff, round, w.RNG)
	actB := m.Action(b.Strategy, b.LastOwnAction, b.LastOppAction, b.Grudge, b.LastPayoff, round, w.RNG)
	if w.RNG.Float64() < noise {
		actA = 1 - actA
	}
	if w.RNG.Float64() < noise {
		actB = 1 - actB
	}
	pa := m.payoff(actA, actB)
	pb := m.payoff(actB, actA)
	a.Food += pa
	b.Food += pb
	a.DailyPayoff += pa
	b.DailyPayoff += pb
	a.LastOwnAction, a.LastOppAction = actA, actB
	b.LastOwnAction, b.LastOppAction = actB, actA
	a.LastPayoff, b.LastPayoff = pa, pb
	a.LastOpponent, b.LastOpponent = b.ID, a.ID
	if actB == ActionDefect {
		a.Grudge = true
	}
	if actA == ActionDefect {
		b.Grudge = true
	}
	m.totalActions += 2
	if actA == ActionCooperate {
		m.coopActions++
	}
	if actB == ActionCooperate {
		m.coopActions++
	}
	return actA, actB
}

func (m *PD) payoff(own, opp int) float64 {
	p := m.params
	switch {
	case own == ActionCooperate && opp == ActionCooperate:
		return engine.Float(p, "reward", 1.5)
	case own == ActionCooperate && opp == ActionDefect:
		return engine.Float(p, "sucker", 0)
	case own == ActionDefect && opp == ActionCooperate:
		return engine.Float(p, "temptation", 2)
	default:
		return engine.Float(p, "punishment", 0.5)
	}
}

func (m *PD) Step(w *engine.World) {
	rounds := max(1, engine.Int(m.params, "rounds", 6))
	roundInterval := max(4, w.TicksPerDay/(rounds*3))
	flushDay := w.TicksPerDay > 0 && w.TickInDay >= w.TicksPerDay-2
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Traded {
			continue
		}
		if a.Partner == 0 {
			Wander(a, w.RNG, 1.2)
			Bound(a, w)
			continue
		}
		pi, ok := w.Find(a.Partner)
		if !ok || !w.Agents[pi].Alive {
			a.Partner = 0
			Wander(a, w.RNG, 1.2)
			Bound(a, w)
			continue
		}
		partner := &w.Agents[pi]
		atSpot := Contact(a.X, a.Y, a.HomeX, a.HomeY, 18) && Contact(partner.X, partner.Y, partner.HomeX, partner.HomeY, 18)
		if !atSpot {
			Steer(a, a.HomeX, a.HomeY, 2.2)
			Bound(a, w)
			continue
		}
		if a.ID > partner.ID || partner.Traded || a.Target >= rounds {
			continue
		}
		if a.Target > 0 && !flushDay && w.Tick-a.LastInteractionTick < roundInterval {
			continue
		}
		ttl := roundInterval + 12
		if ttl > 45 {
			ttl = 45
		}
		for a.Target < rounds {
			actA, actB := m.PlayRound(w, a, partner, a.Target)
			a.Target++
			partner.Target = a.Target
			a.LastInteractionTick = w.Tick
			partner.LastInteractionTick = w.Tick

			outcome := engine.OutcomeCoopBetrayed
			if actA == ActionCooperate && actB == ActionCooperate {
				outcome = engine.OutcomeCoopMutual
			} else if actA == ActionDefect && actB == ActionDefect {
				outcome = engine.OutcomeDefectMutual
			}
			w.AddRichEvent(engine.Event{
				Kind:     engine.EventContest,
				Outcome:  outcome,
				X:        a.X,
				Y:        a.Y,
				X2:       partner.X,
				Y2:       partner.Y,
				HasLink:  true,
				Value:    a.LastPayoff,
				TargetID: a.ID,
				TTL:      ttl,
			})
			if !flushDay {
				break
			}
		}
		if a.Target >= rounds {
			a.Traded = true
			partner.Traded = true
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(partner.ID), Value: float32(a.DailyPayoff)})
			partner.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(a.ID), Value: float32(partner.DailyPayoff)})
		}
	}
}

func (m *PD) EndDay(w *engine.World) {
	rounds := float64(max(1, engine.Int(m.params, "rounds", 6)))
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		score := a.Food / rounds
		if !SurvivalRoll(w.RNG, score) {
			Kill(w, a, engine.EventDied)
			continue
		}
		a.AgeDays++
		if ReproductionRoll(w.RNG, score) {
			m.births = append(m.births, a.ID)
		}
	}
}

// StrategyName returns a display name.
func StrategyName(s int) string {
	switch s {
	case StrategyAC:
		return "Always Cooperate"
	case StrategyAD:
		return "Always Defect"
	case StrategyTFT:
		return "Tit-for-Tat"
	case StrategyGTFT:
		return "Generous Tit-for-Tat"
	case StrategyGrudger:
		return "Grudger"
	case StrategyPavlov:
		return "Pavlov"
	default:
		return "Random"
	}
}

func (m *PD) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	counts := make([]int, 7)
	var payoff float64
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		counts[a.Strategy]++
		payoff += a.DailyPayoff
	}
	keys := []string{"ac", "ad", "tft", "gtft", "grudger", "pavlov", "random"}
	for i, c := range counts {
		t.AddGroup(keys[i], StrategyName(i), c)
	}
	coop := 0.0
	if m.totalActions > 0 {
		coop = float64(m.coopActions) / float64(m.totalActions)
	}
	t.AddMetric("cooperation", "Cooperation rate", coop)
	t.AddMetric("mean_payoff", "Mean payoff", payoff/float64(max(1, t.Population)))
	t.AddMetric("births", "Births", float64(w.BornToday))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.AddTrait("cooperation", "Cooperation", coop)
	return t
}

func (m *PD) Charts() []engine.ChartSpec { return BaseCharts() }

func (m *PD) Formulas() []engine.FormulaLine {
	p := m.params
	r, tt, s, pp := engine.Float(p, "reward", 0), engine.Float(p, "temptation", 0), engine.Float(p, "sucker", 0), engine.Float(p, "punishment", 0)
	return []engine.FormulaLine{
		{Label: "Payoff matrix", Expression: fmt.Sprintf("CC=%.2f  CD=%.2f  DC=%.2f  DD=%.2f", r, s, tt, pp)},
		{Label: "Noise", Expression: fmt.Sprintf("each intended action flips with p=%.3f", engine.Float(p, "noise", 0))},
		{Label: "Rounds", Expression: fmt.Sprintf("%d rounds per day", engine.Int(p, "rounds", 0))},
		{Label: "Memory", Expression: fmt.Sprintf("partner retention = %v", engine.Bool(p, "memory_retention", false))},
	}
}

func pdActionName(act int, played bool) string {
	if !played {
		return "—"
	}
	if act == ActionCooperate {
		return "Cooperated"
	}
	return "Defected"
}

func pdAgentRef(id int) string {
	if id == 0 {
		return "None"
	}
	return fmt.Sprintf("#%d", id)
}

func (m *PD) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	grudge := "None"
	if a.Grudge {
		grudge = "Holding grudge"
	}
	played := a.LastOpponent != 0
	info := engine.AgentInfo{Title: fmt.Sprintf("%s #%d", StrategyName(a.Strategy), a.ID)}
	info.Fields = append(info.Fields,
		engine.InfoField{Label: "Strategy", Value: StrategyName(a.Strategy)},
		engine.InfoField{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
		engine.InfoField{Label: "Partner", Value: pdAgentRef(a.Partner)},
		engine.InfoField{Label: "Payoff today", Value: fmt.Sprintf("%.2f", a.DailyPayoff)},
		engine.InfoField{Label: "Memory partner", Value: pdAgentRef(a.MemoryPartner)},
		engine.InfoField{Label: "Last action", Value: pdActionName(a.LastOwnAction, played)},
		engine.InfoField{Label: "Opponent action", Value: pdActionName(a.LastOppAction, played)},
		engine.InfoField{Label: "Grudge", Value: grudge},
	)
	info.Log = describeLog(a)
	return info
}

func (m *PD) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	roles := []engine.Role{engine.RoleTertiary, engine.RoleAlert, engine.RolePrimary, engine.RoleSky, engine.RolePurple, engine.RoleYellow, engine.RoleNeutral}
	role := engine.RoleNeutral
	if a.Strategy >= 0 && a.Strategy < len(roles) {
		role = roles[a.Strategy]
	}
	accessory := engine.AccessoryNone
	switch a.Strategy {
	case StrategyAC, StrategyGTFT:
		accessory = engine.AccessoryHalo
	case StrategyAD:
		accessory = engine.AccessoryHorns
	}
	ring := engine.RingNone
	if a.Strategy == StrategyGrudger && a.Grudge {
		ring = engine.RingInfected
	}
	return engine.AgentVisual{Role: role, Accessory: accessory, Ring: ring, Alpha: 1}
}

func (m *PD) Overlays(w *engine.World) []engine.Overlay {
	out := make([]engine.Overlay, 0, len(m.trees)+len(w.Agents)/2)
	for _, t := range m.trees {
		out = append(out, engine.Overlay{Kind: engine.OverlayTree, X: t.X, Y: t.Y, Radius: 14, Color: engine.RoleTertiary, Label: "Meeting tree"})
	}
	rounds := max(1, engine.Int(m.params, "rounds", 6))
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || a.Partner == 0 || a.ID >= a.Partner {
			continue
		}
		pi, ok := w.Find(a.Partner)
		if !ok || !w.Agents[pi].Alive {
			continue
		}
		partner := &w.Agents[pi]
		clr := engine.RoleNeutral
		if a.Target > 0 {
			switch {
			case a.LastOwnAction == ActionCooperate && a.LastOppAction == ActionCooperate:
				clr = engine.RoleTertiary
			case a.LastOwnAction == ActionDefect && a.LastOppAction == ActionDefect:
				clr = engine.RoleAlert
			default:
				clr = engine.RoleSecondary
			}
		}
		count := a.Target
		if count > rounds {
			count = rounds
		}
		out = append(out, engine.Overlay{
			Kind:  engine.OverlayRoundDots,
			X:     (a.HomeX + partner.HomeX) / 2,
			Y:     (a.HomeY + partner.HomeY) / 2,
			Color: clr,
			Count: count,
			Total: rounds,
		})
	}
	return out
}

func (m *PD) Story(w *engine.World) engine.StageStory {
	var counts [7]int
	paired, played, inProgress := 0, 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Strategy >= 0 && a.Strategy < len(counts) {
			counts[a.Strategy]++
		}
		if a.Partner != 0 {
			paired++
			if a.Traded {
				played++
			} else if a.Target > 0 {
				inProgress++
			}
		}
	}
	phase := "Heading to Trees"
	if inProgress > 0 || (played > 0 && played < paired) {
		phase = "Playing Rounds"
	} else if paired > 0 && played >= paired {
		phase = "Rounds Complete"
	}
	summary := fmt.Sprintf("%d pairs heading to %d trees", paired/2, len(m.trees))
	if m.totalActions > 0 {
		coop := 100 * float64(m.coopActions) / float64(m.totalActions)
		summary = fmt.Sprintf("%.0f%% coop · %d/%d pairs played", coop, played/2, paired/2)
	}
	roles := [7]engine.Role{engine.RoleTertiary, engine.RoleAlert, engine.RolePrimary, engine.RoleSky, engine.RolePurple, engine.RoleYellow, engine.RoleNeutral}
	accs := [7]engine.Accessory{engine.AccessoryHalo, engine.AccessoryHorns, engine.AccessoryNone, engine.AccessoryHalo, engine.AccessoryNone, engine.AccessoryNone, engine.AccessoryNone}
	details := [7]string{
		"always cooperates",
		"always defects",
		"mirrors partner's last move",
		"forgives some defections",
		"defects forever after betrayal",
		"win-stay, lose-shift",
		"50/50 random move",
	}
	legend := make([]engine.LegendItem, 0, 7)
	for s := 0; s < 7; s++ {
		if counts[s] == 0 {
			continue
		}
		legend = append(legend, engine.LegendItem{
			Label:     StrategyName(s),
			Detail:    details[s],
			Role:      roles[s],
			Accessory: accs[s],
			Swatch:    engine.SwatchBlob,
			Count:     counts[s],
			HasCount:  true,
		})
	}
	if len(m.trees) > 0 {
		legend = append(legend, engine.LegendItem{
			Label:    "Meeting tree",
			Detail:   "pairs gather here to play",
			Role:     engine.RoleTertiary,
			Swatch:   engine.SwatchFoodTree,
			Count:    len(m.trees),
			HasCount: true,
		})
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: summary,
		Legend:  legend,
	}
}

func (m *PD) BriefLabel(w *engine.World, a *engine.Agent) string {
	if a.Traded {
		act := "D"
		if a.LastOwnAction == ActionCooperate {
			act = "C"
		}
		return fmt.Sprintf("%s #%d · pay %.1f · %s", StrategyName(a.Strategy), a.ID, a.DailyPayoff, act)
	}
	return fmt.Sprintf("%s #%d · pay %.1f", StrategyName(a.Strategy), a.ID, a.DailyPayoff)
}
