// Package modules implements the simulation modules that run on the engine.
package modules

import (
	"math"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float64) float64 { return clamp(v, 0, 1) }

func dist2(ax, ay, bx, by float64) float64 {
	dx := ax - bx
	dy := ay - by
	return dx*dx + dy*dy
}

// Contact reports whether two positions are within radius.
func Contact(ax, ay, bx, by, radius float64) bool {
	return dist2(ax, ay, bx, by) <= radius*radius
}

// PerimeterPoint distributes total agents evenly along the four edges of the
// arena at margin inset from the border, with small seeded jitter.
func PerimeterPoint(bounds, inset float64, idx, total int, rng *engine.RNG) (float64, float64) {
	if bounds <= 16 {
		return bounds / 2, bounds / 2
	}
	inset = clamp(inset, 8, bounds*0.25)
	if total <= 0 {
		total = 1
	}
	span := math.Max(1, bounds-2*inset)
	pos := ((float64(idx) + 0.5) / float64(total)) * 4.0
	if rng != nil {
		pos += rng.Range(-0.15, 0.15) / float64(max(1, total/4))
	}
	pos = math.Mod(pos+4.0, 4.0)
	side := int(pos)
	frac := pos - float64(side)
	jitter := 0.0
	if rng != nil {
		jitter = rng.Range(-4, 4)
	}
	var x, y float64
	switch side {
	case 0: // top
		x = inset + frac*span
		y = inset + jitter
	case 1: // right
		x = bounds - inset + jitter
		y = inset + frac*span
	case 2: // bottom
		x = bounds - inset - frac*span
		y = bounds - inset + jitter
	default: // left
		x = inset + jitter
		y = bounds - inset - frac*span
	}
	return clamp(x, 4, bounds-4), clamp(y, 4, bounds-4)
}

// BoardGridPoint distributes total agents across an inset grid covering the
// board interior with seeded per-cell jitter.
func BoardGridPoint(bounds, margin float64, idx, total int, rng *engine.RNG) (float64, float64) {
	if bounds <= 32 {
		return bounds / 2, bounds / 2
	}
	margin = clamp(margin, 16, bounds*0.25)
	if total <= 1 {
		return bounds / 2, bounds / 2
	}
	span := math.Max(1, bounds-2*margin)
	cols := max(1, int(math.Ceil(math.Sqrt(float64(total)))))
	rows := max(1, (total+cols-1)/cols)
	col := idx % cols
	row := idx / cols
	cellW := span / float64(cols)
	cellH := span / float64(rows)
	x := margin + (float64(col)+0.5)*cellW
	y := margin + (float64(row)+0.5)*cellH
	if rng != nil {
		x += rng.Range(-0.28, 0.28) * cellW
		y += rng.Range(-0.28, 0.28) * cellH
	}
	return clamp(x, margin*0.5, bounds-margin*0.5), clamp(y, margin*0.5, bounds-margin*0.5)
}

// Bound clamps an agent into the world and reflects its velocity.
func Bound(a *engine.Agent, w *engine.World) {
	if a.X < 0 {
		a.X = 0
		a.VX = math.Abs(a.VX) * 0.5
	}
	if a.X > w.Bounds {
		a.X = w.Bounds
		a.VX = -math.Abs(a.VX) * 0.5
	}
	if a.Y < 0 {
		a.Y = 0
		a.VY = math.Abs(a.VY) * 0.5
	}
	if a.Y > w.Bounds {
		a.Y = w.Bounds
		a.VY = -math.Abs(a.VY) * 0.5
	}
}

// Steer applies momentum-smoothed movement toward a target with smooth arrival braking.
func Steer(a *engine.Agent, tx, ty, maxStep float64) {
	dx := tx - a.X
	dy := ty - a.Y
	d := math.Hypot(dx, dy)
	if d <= 0.35 || maxStep <= 0 {
		a.X = tx
		a.Y = ty
		a.VX = 0
		a.VY = 0
		return
	}
	ux, uy := dx/d, dy/d
	desired := maxStep
	if arrive := maxStep * 4.5; d < arrive && arrive > 0 {
		desired = maxStep * (d / arrive)
	}
	a.VX = a.VX*0.72 + ux*desired*0.36
	a.VY = a.VY*0.72 + uy*desired*0.36
	if sp := math.Hypot(a.VX, a.VY); sp > maxStep && sp > 0 {
		a.VX = a.VX / sp * maxStep
		a.VY = a.VY / sp * maxStep
	}
	if d < maxStep && math.Hypot(a.VX, a.VY) > d {
		a.VX = dx * 0.5
		a.VY = dy * 0.5
	}
	a.X += a.VX
	a.Y += a.VY
	if math.Hypot(a.VX, a.VY) > 1e-4 {
		a.Heading = math.Atan2(a.VY, a.VX)
	}
}

// Wander applies a seeded random walk with momentum.
func Wander(a *engine.Agent, rng *engine.RNG, maxStep float64) {
	a.VX = a.VX*0.9 + rng.Range(-1, 1)*maxStep*0.3
	a.VY = a.VY*0.9 + rng.Range(-1, 1)*maxStep*0.3
	if sp := math.Hypot(a.VX, a.VY); sp > maxStep && sp > 0 {
		a.VX = a.VX / sp * maxStep
		a.VY = a.VY / sp * maxStep
	}
	a.X += a.VX
	a.Y += a.VY
	a.Heading = math.Atan2(a.VY, a.VX)
}

// SurvivalRoll applies the shared daily food-score convention.
func SurvivalRoll(rng *engine.RNG, score float64) bool {
	if score >= 1 {
		return true
	}
	if score <= 0 {
		return false
	}
	return rng.Float64() < score
}

// ReproductionRoll returns true with probability clamp(score-1, 0, 1).
func ReproductionRoll(rng *engine.RNG, score float64) bool {
	if score <= 1 {
		return false
	}
	if score >= 2 {
		return true
	}
	return rng.Float64() < score-1
}

// SpawnOffspring clones a parent into a new agent at the parent home, applies
// the mutation callback, and emits a Reproduced event. It enforces MaxAgents.
func SpawnOffspring(w *engine.World, parent *engine.Agent, mutate func(*engine.Agent, *engine.RNG)) (int, bool) {
	if w.AliveCount() >= w.MaxAgents {
		return 0, false
	}
	child := *parent
	child.ID = 0
	child.ParentID = parent.ID
	child.Generation = parent.Generation + 1
	if child.Lineage == 0 {
		child.Lineage = parent.ID
	}
	child.Alive = true
	child.Energy = parent.Energy * 0.5
	child.Food = 0
	child.FoodEatenToday = 0
	child.DailyPayoff = 0
	child.AgeDays = 0
	child.Offspring = 0
	child.LastOpponent = 0
	child.LastOwnAction = 0
	child.LastOppAction = 0
	child.MemoryPartner = 0
	child.Grudge = false
	child.Target = 0
	child.Partner = 0
	child.PlayedDay = -1
	child.ClaimFood = 0
	child.Log = [8]engine.LogEntry{}
	child.LogCount = 0
	child.WTP = 0
	child.MC = 0
	child.Ask = 0
	child.Bid = 0
	child.Surplus = 0
	child.Traded = false
	child.Wealth = 0
	child.InfectionState = 0
	child.Quarantined = false
	child.Incubating = false
	child.Symptomatic = false
	child.WarnedUntil = 0
	child.TravelTarget = 0
	child.LastInteractionTick = 0
	child.CallTick = 0
	if mutate != nil {
		mutate(&child, w.RNG)
	}
	angle := w.RNG.Float64() * 2 * math.Pi
	radius := w.RNG.Range(4, 18)
	child.X = clamp(parent.HomeX+math.Cos(angle)*radius, 0, w.Bounds)
	child.Y = clamp(parent.HomeY+math.Sin(angle)*radius, 0, w.Bounds)
	child.VX = 0
	child.VY = 0
	parent.Offspring++
	w.BornToday++
	w.AddEvent(engine.EventReproduced, parent.X, parent.Y, 0, parent.ID)
	idx := w.AddAgent(child)
	if child.LogCount > 0 && child.Log[child.LogCount-1].Kind == engine.LogMutated {
		w.AddEvent(engine.EventMutated, child.X, child.Y, 0, w.Agents[idx].ID)
	}
	return idx, true
}

// Kill marks an agent dead and emits a death event.
func Kill(w *engine.World, a *engine.Agent, kind engine.EventKind) {
	if !a.Alive {
		return
	}
	a.Alive = false
	w.DiedToday++
	if a.ClaimFood != 0 {
		if i, ok := w.FindFood(a.ClaimFood); ok {
			w.Foods[i].ClaimA = 0
		}
		a.ClaimFood = 0
	}
	a.PushLog(engine.LogEntry{Tick: int32(w.Tick), Kind: engine.LogDied, Other: int32(a.ID)})
	w.AddEvent(kind, a.X, a.Y, 0, a.ID)
}

// ResetDaily clears per-day bookkeeping.
func ResetDaily(a *engine.Agent, day int) {
	a.Food = 0
	a.FoodEatenToday = 0
	a.DailyPayoff = 0
	a.Traded = false
	a.WarnedUntil = 0
	a.Target = 0
	a.ClaimFood = 0
	a.PlayedDay = day
}

// Histogram is a thin alias for engine.HistogramOf.
func Histogram(key, label string, values []float64, bins int) engine.Histogram {
	return engine.HistogramOf(key, label, values, bins)
}

// Mean returns the arithmetic mean.
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// Logistic avoids overflow.
func Logistic(x float64) float64 {
	if x < -40 {
		return 0
	}
	if x > 40 {
		return 1
	}
	return 1 / (1 + math.Exp(-x))
}

// NearestInGrid returns the nearest live agent satisfying valid.
func NearestInGrid(w *engine.World, x, y, radius float64, valid func(*engine.Agent) bool) (int, bool) {
	return w.AgentGrid.QueryNearest(x, y, radius, w.Position, func(id int) bool {
		i, ok := w.Find(id)
		if !ok {
			return false
		}
		a := &w.Agents[i]
		if !a.Alive {
			return false
		}
		if valid == nil {
			return true
		}
		return valid(a)
	})
}

// ApplyPayoff adds a food payoff to an agent, allowing negative values to drain
// energy without immediate death.
func ApplyPayoff(a *engine.Agent, payoff float64) {
	a.Food += payoff
	a.DailyPayoff += payoff
	a.Energy += payoff * 10
	if a.Energy < 0 {
		a.Energy = 0
	}
}

// BaseCharts returns the standard tab set shared by most modules.
func BaseCharts() []engine.ChartSpec {
	return []engine.ChartSpec{
		{Kind: engine.ChartPopulation, Title: "Population", XLabel: "Day", YLabel: "Agents"},
		{Kind: engine.ChartTraits, Title: "Traits", XLabel: "Value", YLabel: "Share"},
		{Kind: engine.ChartScatter, Title: "Scatter", XLabel: "X", YLabel: "Y"},
		{Kind: engine.ChartFormulas, Title: "Formulas"},
	}
}

// PruneEmptyFood removes depleted resources and rebuilds the food index.
func PruneEmptyFood(w *engine.World) {
	oldLen := len(w.Foods)
	dst := w.Foods[:0]
	for _, f := range w.Foods {
		if f.Amount > 0 {
			dst = append(dst, f)
		}
	}
	if len(dst) < oldLen {
		clear(w.Foods[len(dst):oldLen])
	}
	if cap(dst) > 512 && len(dst)*4 < cap(dst) {
		shrunk := make([]engine.FoodItem, len(dst), max(len(dst)*2, 64))
		copy(shrunk, dst)
		dst = shrunk
	}
	w.Foods = dst
	w.RebuildFoodIndex()
}
