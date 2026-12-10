package modules

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

var hawkDoveSpecs = []engine.ParamSpec{
	floatSpec("v", "Resource value V", "Rules", "Payoffs", 2, 0.1, 10, 0.1, engine.ApplyLive),
	floatSpec("c", "Injury cost C", "Rules", "Payoffs", 3, 0.1, 10, 0.1, engine.ApplyLive),
	floatSpec("steal_share", "Steal share S", "Rules", "Payoffs", 0.5, 0, 2, 0.05, engine.ApplyLive),
	floatSpec("initial_hawk_share", "Initial hawk share", "Presets", "World", 0.5, 0, 1, 0.05, engine.ApplyRestart),
	floatSpec("mutation_hawk", "Hawk/dove mutation", "Mutations", "Strategy", 0.01, 0, 0.5, 0.005, engine.ApplyLive),
	intSpec("starting_population", "Starting population", "Presets", "World", 60, 1, 300, engine.ApplyRestart),
	intSpec("food_pairs", "Food pairs per day", "Environment", "Food", 40, 0, 200, engine.ApplyLive),
	floatSpec("contest_radius", "Contest radius", "Rules", "Contest", 14, 5, 40, 1, engine.ApplyLive),
	floatSpec("lone_wait", "Lone wait fraction", "Rules", "Contest", 0.65, 0, 1, 0.05, engine.ApplyLive),
	floatSpec("starting_energy", "Starting energy", "Rules", "Contest", 100, 10, 500, 5, engine.ApplyRestart),
	intSpec("max_agents", "Maximum agents", "Rules", "Limits", 1000, 10, 2000, engine.ApplyLive),
}

// HawkDove implements the classic contest model with exact matrix ESS.
type HawkDove struct {
	params   engine.Params
	births   []int
	contests int
}

func NewHawkDove() *HawkDove {
	return &HawkDove{params: engine.DefaultsOf(hawkDoveSpecs)}
}

func (m *HawkDove) ID() engine.ModuleID { return engine.ModuleHawkDove }
func (m *HawkDove) Info() engine.ModuleInfo {
	return engine.ModuleInfo{ID: engine.ModuleHawkDove, Name: "Hawk-Dove", Short: "Hawk-Dove", Description: "Aggression contests with a mixed evolutionary equilibrium."}
}
func (m *HawkDove) ParamSpecs() []engine.ParamSpec { return hawkDoveSpecs }
func (m *HawkDove) DefaultParams() engine.Params   { return engine.DefaultsOf(hawkDoveSpecs) }
func (m *HawkDove) Params() engine.Params {
	if m.params == nil {
		return m.DefaultParams()
	}
	return engine.CloneParams(m.params)
}
func (m *HawkDove) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(hawkDoveSpecs, p); err != nil {
		return err
	}
	m.params = engine.Merge(engine.DefaultsOf(hawkDoveSpecs), p)
	return nil
}
func (m *HawkDove) Clone() engine.Module {
	return &HawkDove{params: m.Params(), births: append([]int(nil), m.births...), contests: m.contests}
}

func (m *HawkDove) Init(w *engine.World) {
	m.births = m.births[:0]
	m.contests = 0
	p := m.params
	w.MaxAgents = engine.Int(p, "max_agents", w.MaxAgents)
	n := engine.Int(p, "starting_population", 60)
	share := engine.Float(p, "initial_hawk_share", 0.5)
	energy := engine.Float(p, "starting_energy", 100)
	for i := 0; i < n; i++ {
		x, y := PerimeterPoint(w.Bounds, 22, i, n, w.RNG)
		strategy := 1
		if w.RNG.Float64() < share {
			strategy = 0
		}
		a := engine.Agent{
			X: x, Y: y, HomeX: x, HomeY: y,
			Size: 1, Speed: 1, Sense: 120, Energy: energy,
			Strategy: strategy, Generation: 1,
		}
		idx := w.AddAgent(a)
		w.Agents[idx].Lineage = w.Agents[idx].ID
	}
}

func (m *HawkDove) BeginDay(w *engine.World) {
	p := m.params
	for _, parentID := range m.births {
		idx, ok := w.Find(parentID)
		if !ok || !w.Agents[idx].Alive {
			continue
		}
		SpawnOffspring(w, &w.Agents[idx], m.mutate)
	}
	m.births = m.births[:0]
	m.contests = 0
	PruneEmptyFood(w)
	for i := range w.Agents {
		if w.Agents[i].Alive {
			ResetDaily(&w.Agents[i], w.Day)
		}
	}
	pairs := engine.Int(p, "food_pairs", 40)
	inset := clamp(45, 20, w.Bounds*0.2)
	lo := inset
	hi := math.Max(lo, w.Bounds-inset)
	for i := 0; i < pairs; i++ {
		bestX := w.RNG.Range(lo, hi)
		bestY := w.RNG.Range(lo, hi)
		if len(w.Foods) > 0 {
			bestMinD2 := -1.0
			for k := 0; k < 6; k++ {
				cx := bestX
				cy := bestY
				if k > 0 {
					cx = w.RNG.Range(lo, hi)
					cy = w.RNG.Range(lo, hi)
				}
				minD2 := math.MaxFloat64
				for j := range w.Foods {
					d2 := dist2(cx, cy, w.Foods[j].X, w.Foods[j].Y)
					if d2 < minD2 {
						minD2 = d2
					}
				}
				if minD2 > bestMinD2 {
					bestMinD2 = minD2
					bestX, bestY = cx, cy
				}
			}
		}
		w.AddFood(engine.FoodItem{
			X:      bestX,
			Y:      bestY,
			Amount: 2,
			Kind:   engine.FoodPair,
		})
	}
}

func (m *HawkDove) mutate(a *engine.Agent, rng *engine.RNG) {
	if rng.Float64() < engine.Float(m.params, "mutation_hawk", 0.01) {
		a.Strategy = 1 - a.Strategy
		a.PushLog(engine.LogEntry{Kind: engine.LogMutated, Other: int32(a.ID)})
	}
}

// Payoffs returns the food payoff for both agents given their strategies
// (0 = hawk, 1 = dove).
func (m *HawkDove) Payoffs(aHawk, bHawk bool) (float64, float64) {
	p := m.params
	v := engine.Float(p, "v", 2)
	c := engine.Float(p, "c", 3)
	s := engine.Float(p, "steal_share", 0.5)
	halfV := v / 2
	if aHawk && bHawk {
		return (v - c) / 2, (v - c) / 2
	}
	if aHawk && !bHawk {
		return halfV + s, halfV - s
	}
	if !aHawk && bHawk {
		return halfV - s, halfV + s
	}
	return halfV, halfV
}

// MatrixESS is the exact mixed equilibrium of the actual payoff matrix.
func (m *HawkDove) MatrixESS() float64 {
	hd, _ := m.Payoffs(true, false)
	dd, _ := m.Payoffs(false, false)
	dh, _ := m.Payoffs(false, true)
	hh, _ := m.Payoffs(true, true)
	den := (hd - dd) + (dh - hh)
	if math.Abs(den) < 1e-12 {
		return 0
	}
	return clamp01((hd - dd) / den)
}

// ClassicESS is the textbook V/C reference, displayed separately.
func (m *HawkDove) ClassicESS() float64 {
	v := engine.Float(m.params, "v", 2)
	c := engine.Float(m.params, "c", 3)
	if c <= 0 {
		return 1
	}
	return clamp01(v / c)
}

func (m *HawkDove) Step(w *engine.World) {
	p := m.params
	w.RebuildGrids()
	radius := engine.Float(p, "contest_radius", 14)
	loneWait := engine.Float(p, "lone_wait", 0.65)
	pos := func(id int) (float64, float64) {
		if i, ok := w.FindFood(id); ok {
			return w.Foods[i].X, w.Foods[i].Y
		}
		return -1e9, -1e9
	}
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		fi, ok := m.claimPair(w, a, pos)
		if !ok {
			if a.Food >= 1 || w.DayProgress() > 0.78 {
				Steer(a, a.HomeX, a.HomeY, 1.6)
			} else {
				Wander(a, w.RNG, 1.4)
			}
			Bound(a, w)
			continue
		}
		f := &w.Foods[fi]
		if f.Resolved || f.Amount <= 0 {
			a.ClaimFood = 0
			continue
		}
		seatX := f.X - 7
		if f.ClaimB == a.ID {
			seatX = f.X + 7
		}
		seatX = clamp(seatX, 4, w.Bounds-4)
		otherID := f.ClaimA
		if otherID == a.ID {
			otherID = f.ClaimB
		}
		if otherID != 0 {
			oi, exists := w.Find(otherID)
			if exists && w.Agents[oi].Alive {
				o := &w.Agents[oi]
				if Contact(a.X, a.Y, f.X, f.Y, radius) && Contact(o.X, o.Y, f.X, f.Y, radius) {
					m.resolve(w, a, o, f)
					continue
				}
				Steer(a, seatX, f.Y, 1.8)
				Bound(a, w)
				continue
			}
			f.ClaimB = 0
			f.ClaimA = 0
			a.ClaimFood = 0
			continue
		}
		if w.DayProgress() >= loneWait {
			half := engine.Float(p, "v", 2) / 2
			ApplyPayoff(a, half)
			a.FoodEatenToday += half
			w.AddRichEvent(engine.Event{
				Kind:     engine.EventContest,
				Outcome:  engine.OutcomeShare,
				X:        f.X,
				Y:        f.Y,
				Value:    half,
				TargetID: a.ID,
			})
			a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(f.ID), Value: float32(half)})
			f.Amount -= half
			if f.Amount <= 0.001 {
				f.Resolved = true
				f.Amount = 0
			}
			f.ClaimA = 0
			f.ClaimB = 0
			a.ClaimFood = 0
			continue
		}
		Steer(a, seatX, f.Y, 1.8)
		Bound(a, w)
	}
}

func (m *HawkDove) claimPair(w *engine.World, a *engine.Agent, pos func(int) (float64, float64)) (int, bool) {
	if a.ClaimFood != 0 {
		if i, ok := w.FindFood(a.ClaimFood); ok {
			f := &w.Foods[i]
			if !f.Resolved && f.Amount > 0 && (f.ClaimA == a.ID || f.ClaimB == a.ID) {
				return i, true
			}
		}
		a.ClaimFood = 0
	}
	id, ok := w.FoodGrid.QueryNearest(a.X, a.Y, a.Sense, pos, func(id int) bool {
		i, ok := w.FindFood(id)
		if !ok {
			return false
		}
		f := &w.Foods[i]
		if f.Resolved || f.Amount <= 0 {
			return false
		}
		if f.ClaimA != 0 {
			if oi, found := w.Find(f.ClaimA); !found || !w.Agents[oi].Alive {
				f.ClaimA = 0
			}
		}
		if f.ClaimB != 0 {
			if oi, found := w.Find(f.ClaimB); !found || !w.Agents[oi].Alive {
				f.ClaimB = 0
			}
		}
		return f.ClaimA == 0 || f.ClaimB == 0
	})
	if !ok {
		return 0, false
	}
	i, _ := w.FindFood(id)
	f := &w.Foods[i]
	if f.ClaimA == 0 || f.ClaimA == a.ID {
		f.ClaimA = a.ID
		f.ClaimTickA = w.Tick
	} else {
		f.ClaimB = a.ID
		f.ClaimTickB = w.Tick
	}
	a.ClaimFood = f.ID
	return i, true
}

func (m *HawkDove) resolve(w *engine.World, a, b *engine.Agent, f *engine.FoodItem) {
	pa, pb := m.Payoffs(a.Strategy == 0, b.Strategy == 0)
	ApplyPayoff(a, pa)
	ApplyPayoff(b, pb)
	if pa > 0 {
		a.FoodEatenToday += pa
	}
	if pb > 0 {
		b.FoodEatenToday += pb
	}
	a.LastOpponent = b.ID
	b.LastOpponent = a.ID
	a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(b.ID), Value: float32(pa)})
	b.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogContest, Other: int32(a.ID), Value: float32(pb)})
	aHawk, bHawk := a.Strategy == 0, b.Strategy == 0
	ev := engine.Event{
		Kind:     engine.EventContest,
		X:        a.X,
		Y:        a.Y,
		X2:       b.X,
		Y2:       b.Y,
		HasLink:  true,
		Value:    pa,
		TargetID: a.ID,
	}
	switch {
	case aHawk && bHawk:
		ev.Outcome = engine.OutcomeFight
	case aHawk && !bHawk:
		ev.Outcome = engine.OutcomeSteal
		ev.Value = pa
	case !aHawk && bHawk:
		ev.Outcome = engine.OutcomeSteal
		ev.X, ev.Y = b.X, b.Y
		ev.X2, ev.Y2 = a.X, a.Y
		ev.Value = pb
		ev.TargetID = b.ID
	default:
		ev.Outcome = engine.OutcomeShare
	}
	w.AddRichEvent(ev)
	f.Resolved = true
	f.Amount = 0
	f.ClaimA = 0
	f.ClaimB = 0
	a.ClaimFood = 0
	b.ClaimFood = 0
	m.contests++
}

func (m *HawkDove) EndDay(w *engine.World) {
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Energy <= 0 || !SurvivalRoll(w.RNG, a.Food) {
			Kill(w, a, engine.EventDied)
			continue
		}
		a.AgeDays++
		if ReproductionRoll(w.RNG, a.Food) {
			m.births = append(m.births, a.ID)
		}
	}
}

func (m *HawkDove) Telemetry(w *engine.World) engine.Telemetry {
	t := engine.Telemetry{Population: w.AliveCount()}
	hawks, doves := 0, 0
	food := 0.0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Strategy == 0 {
			hawks++
		} else {
			doves++
		}
		food += a.FoodEatenToday
	}
	t.AddGroup("hawk", "Hawks", hawks)
	t.AddGroup("dove", "Doves", doves)
	t.AddMetric("hawk_share", "Hawk share", float64(hawks)/float64(max(1, hawks+doves)))
	t.AddMetric("ess", "Matrix ESS", m.MatrixESS())
	t.AddMetric("vc", "V/C reference", m.ClassicESS())
	t.AddMetric("contests", "Contests", float64(m.contests))
	t.AddMetric("mean_food", "Mean food", food/float64(max(1, w.AliveCount())))
	t.AddMetric("births", "Births", float64(w.BornToday))
	t.AddMetric("deaths", "Deaths", float64(w.DiedToday))
	t.AddTrait("hawk_share", "Hawk share", float64(hawks)/float64(max(1, hawks+doves)))
	return t
}

func (m *HawkDove) Charts() []engine.ChartSpec {
	out := BaseCharts()
	out = append(out, engine.ChartSpec{Kind: engine.ChartHawkDove, Title: "Hawk-Dove", XLabel: "Day", YLabel: "Share"})
	return out
}

func (m *HawkDove) Formulas() []engine.FormulaLine {
	p := m.params
	v := engine.Float(p, "v", 2)
	c := engine.Float(p, "c", 3)
	s := engine.Float(p, "steal_share", 0.5)
	return []engine.FormulaLine{
		{Label: "Hawk vs Dove", Expression: fmt.Sprintf("H←D = V/2 + S = %.3g", v/2+s)},
		{Label: "Dove vs Hawk", Expression: fmt.Sprintf("D←H = V/2 − S = %.3g", v/2-s)},
		{Label: "Hawk vs Hawk", Expression: fmt.Sprintf("H←H = (V − C)/2 = %.3g", (v-c)/2)},
		{Label: "Dove vs Dove", Expression: fmt.Sprintf("D←D = V/2 = %.3g", v/2)},
		{Label: "Exact matrix ESS", Expression: fmt.Sprintf("p* = (HD − DD) / ((HD − DD) + (DH − HH)) = %.4f", m.MatrixESS())},
		{Label: "Classic reference", Expression: fmt.Sprintf("min(1, V/C) = %.4f — NOT the same equilibrium at these payoffs", m.ClassicESS())},
	}
}

func (m *HawkDove) DescribeAgent(w *engine.World, a *engine.Agent) engine.AgentInfo {
	strategy := "Dove"
	if a.Strategy == 0 {
		strategy = "Hawk"
	}
	lastOpp := "None"
	if a.LastOpponent != 0 {
		lastOpp = fmt.Sprintf("#%d", a.LastOpponent)
	}
	return engine.AgentInfo{
		Title: fmt.Sprintf("%s #%d", strategy, a.ID),
		Fields: []engine.InfoField{
			{Label: "Strategy", Value: strategy},
			{Label: "Generation", Value: fmt.Sprintf("%d", a.Generation)},
			{Label: "Energy", Value: fmt.Sprintf("%.1f", a.Energy)},
			{Label: "Food today", Value: fmt.Sprintf("%.2f", a.Food)},
			{Label: "Offspring", Value: fmt.Sprintf("%d", a.Offspring)},
			{Label: "Last opponent", Value: lastOpp},
			{Label: "Last payoff", Value: fmt.Sprintf("%.2f", a.DailyPayoff)},
		},
		Log: describeLog(a),
	}
}

func (m *HawkDove) Visual(w *engine.World, a *engine.Agent) engine.AgentVisual {
	if a.Strategy == 0 {
		return engine.AgentVisual{Role: engine.RoleAlert, Accessory: engine.AccessoryCrest, Alpha: 1}
	}
	return engine.AgentVisual{Role: engine.RoleSky, Alpha: 1}
}

func (m *HawkDove) Overlays(w *engine.World) []engine.Overlay {
	inset := clamp(45, 20, w.Bounds*0.2)
	return []engine.Overlay{
		{
			Kind:  engine.OverlayRect,
			X:     inset,
			Y:     inset,
			X2:    w.Bounds - inset,
			Y2:    w.Bounds - inset,
			Color: engine.RoleNeutral,
			Label: "Contest field",
		},
	}
}

func (m *HawkDove) Story(w *engine.World) engine.StageStory {
	loneWait := engine.Float(m.params, "lone_wait", 0.65)
	phase := "Seeking Food Pairs"
	if w.DayProgress() >= loneWait {
		phase = "Lone Foraging"
	} else if m.contests > 0 {
		phase = "Contests Active"
	}
	hawks, doves := 0, 0
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive {
			continue
		}
		if a.Strategy == 0 {
			hawks++
		} else {
			doves++
		}
	}
	pairsLeft := 0
	for i := range w.Foods {
		f := &w.Foods[i]
		if !f.Resolved && f.Amount > 0 {
			pairsLeft++
		}
	}
	return engine.StageStory{
		Phase:   phase,
		Summary: fmt.Sprintf("%d contests · %d pairs left · ESS %.0f%% H", m.contests, pairsLeft, m.MatrixESS()*100),
		Legend: []engine.LegendItem{
			{Label: "Hawk", Detail: "fights for food; risks injury C", Role: engine.RoleAlert, Accessory: engine.AccessoryCrest, Swatch: engine.SwatchBlob, Count: hawks, HasCount: true},
			{Label: "Dove", Detail: "shares peacefully; yields to hawks", Role: engine.RoleSky, Swatch: engine.SwatchBlob, Count: doves, HasCount: true},
			{Label: "Food pair", Detail: "contested by up to two blobs", Role: engine.RoleYellow, Swatch: engine.SwatchFoodPair, Count: pairsLeft, HasCount: true},
		},
	}
}

func (m *HawkDove) BriefLabel(w *engine.World, a *engine.Agent) string {
	role := "Dove"
	if a.Strategy == 0 {
		role = "Hawk"
	}
	return fmt.Sprintf("%s #%d · food %.1f", role, a.ID, a.Food)
}
