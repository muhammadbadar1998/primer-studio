package engine

import "math"

// GodTool identifies an interactive tabletop cursor tool.
type GodTool uint8

const (
	ToolInspect GodTool = iota
	ToolDropFood
	ToolSpawn
	ToolZap
)

func (t GodTool) String() string {
	switch t {
	case ToolDropFood:
		return "Food"
	case ToolSpawn:
		return "Spawn"
	case ToolZap:
		return "Zap"
	default:
		return "Inspect"
	}
}

// GodToolHandler is an optional module capability for spawning module-appropriate
// entities and customizing zap interactions (e.g. quarantine vs removal).
type GodToolHandler interface {
	SpawnEntity(w *World, x, y float64, variant int) (agentID int, label string)
	ZapAgent(w *World, agentID int) (ok bool, label string)
}

func clampCoord(v, margin, bounds float64) float64 {
	if bounds <= margin*2 {
		return bounds * 0.5
	}
	if v < margin {
		return margin
	}
	if v > bounds-margin {
		return bounds - margin
	}
	return v
}

// DropFoodAt places a food item at world coordinates (x, y) under the engine
// write lock, rejecting overcrowded spots or cap overflow.
func (e *Engine) DropFoodAt(x, y float64) (foodID int, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if len(w.Foods) >= 600 {
		return 0, false
	}
	x = clampCoord(x, 16, w.Bounds)
	y = clampCoord(y, 16, w.Bounds)
	const minSpacing2 = 14.0 * 14.0
	for i := range w.Foods {
		f := &w.Foods[i]
		if f.Amount <= 0 {
			continue
		}
		dx := f.X - x
		dy := f.Y - y
		if dx*dx+dy*dy < minSpacing2 {
			return 0, false
		}
	}
	amount := 1.0
	kind := FoodPellet
	if e.cfg.ModuleID == ModuleHawkDove {
		amount = 2.0
		kind = FoodPair
	}
	idx := w.AddFood(FoodItem{
		X:      x,
		Y:      y,
		Amount: amount,
		Kind:   kind,
	})
	id := w.Foods[idx].ID
	w.AddEvent(EventFood, x, y, amount, 0)
	w.RebuildGrids()
	return id, true
}

// SpawnAt spawns a module-appropriate entity at world coordinates (x, y) under
// the engine write lock.
func (e *Engine) SpawnAt(x, y float64, variant int) (agentID int, label string, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if w.AliveCount() >= w.MaxAgents {
		return 0, "", false
	}
	x = clampCoord(x, 20, w.Bounds)
	y = clampCoord(y, 20, w.Bounds)
	if h, has := e.module.(GodToolHandler); has {
		agentID, label = h.SpawnEntity(w, x, y, variant)
	} else {
		idx := w.AddAgent(Agent{
			X:          x,
			Y:          y,
			HomeX:      x,
			HomeY:      y,
			Size:       1,
			Speed:      1,
			Sense:      60,
			Energy:     100,
			Generation: 1,
		})
		agentID = w.Agents[idx].ID
		w.Agents[idx].Lineage = agentID
		label = "Blob"
	}
	if agentID <= 0 {
		return 0, "", false
	}
	w.AddEvent(EventReproduced, x, y, 0, agentID)
	w.RebuildGrids()
	return agentID, label, true
}

// ZapAgent applies the Zap tool to a specific live agent under the engine
// write lock.
func (e *Engine) ZapAgent(agentID int) (label string, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.zapAgentLocked(agentID)
}

// ZapAt applies the Zap tool to the nearest live agent within radius of (x, y)
// under the engine write lock, tie-breaking deterministically by (distance, ID).
func (e *Engine) ZapAt(x, y, radius float64) (agentID int, label string, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if radius <= 0 {
		radius = 32
	}
	w := e.world
	bestID := 0
	bestD2 := radius * radius
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		dx := ag.X - x
		dy := ag.Y - y
		d2 := dx*dx + dy*dy
		if d2 > bestD2 {
			continue
		}
		if d2 < bestD2 || (math.Abs(d2-bestD2) <= 1e-9 && (bestID == 0 || ag.ID < bestID)) {
			bestD2 = d2
			bestID = ag.ID
		}
	}
	if bestID <= 0 {
		return 0, "", false
	}
	label, ok = e.zapAgentLocked(bestID)
	if !ok {
		return 0, "", false
	}
	return bestID, label, true
}

func (e *Engine) zapAgentLocked(agentID int) (label string, ok bool) {
	w := e.world
	idx, found := w.Find(agentID)
	if !found || !w.Agents[idx].Alive {
		return "", false
	}
	if h, has := e.module.(GodToolHandler); has {
		ok, label = h.ZapAgent(w, agentID)
	} else {
		ag := &w.Agents[idx]
		ag.Alive = false
		w.DiedToday++
		w.AddRichEvent(Event{
			Kind:     EventContest,
			Outcome:  OutcomeFight,
			X:        ag.X,
			Y:        ag.Y,
			TargetID: ag.ID,
			Role:     RoleAlert,
		})
		ok = true
		label = "Zapped"
	}
	if ok {
		w.RebuildGrids()
	}
	return label, ok
}
