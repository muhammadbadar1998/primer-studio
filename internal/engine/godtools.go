package engine

import "math"

// GodTool identifies an interactive tabletop cursor tool.
type GodTool uint8

const (
	ToolInspect GodTool = iota
	ToolDropFood
	ToolSpawn
	ToolZap
	ToolHerd
	ToolSpecial
	ToolWall
)

func (t GodTool) String() string {
	switch t {
	case ToolDropFood:
		return "Food"
	case ToolSpawn:
		return "Spawn"
	case ToolZap:
		return "Zap"
	case ToolHerd:
		return "Herd"
	case ToolSpecial:
		return "Special"
	case ToolWall:
		return "Wall"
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

// SpecialToolHandler is an optional module capability for a contextual power
// tailored to each world (e.g. Rain Blessing, Mutagen, Vaccine Pulse, Coin Stimulus).
type SpecialToolHandler interface {
	ApplySpecial(w *World, x, y, radius float64) (affected int, label string)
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

func (e *Engine) dropFoodLocked(x, y float64) (foodID int, ok bool) {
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
	return id, true
}

// DropFoodAt places a food item at world coordinates (x, y) under the engine
// write lock, rejecting overcrowded spots or cap overflow.
func (e *Engine) DropFoodAt(x, y float64) (foodID int, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id, ok := e.dropFoodLocked(x, y)
	if ok {
		e.world.RebuildGrids()
	}
	return id, ok
}

// DropFoodBrush scatters up to count food pellets around (x, y) within radius
// along a deterministic golden-angle spiral, respecting spacing and world caps.
func (e *Engine) DropFoodBrush(x, y, radius float64, count int) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	if count < 1 {
		count = 1
	}
	if count > 12 {
		count = 12
	}
	if radius < 0 {
		radius = 0
	}
	if radius > 120 {
		radius = 120
	}
	dropped := 0
	if _, ok := e.dropFoodLocked(x, y); ok {
		dropped++
	}
	const goldenAngle = 2.399963229728653
	for k := 1; k < count; k++ {
		ang := float64(k) * goldenAngle
		r := radius * math.Sqrt(float64(k)/float64(count))
		if _, ok := e.dropFoodLocked(x+math.Cos(ang)*r, y+math.Sin(ang)*r); ok {
			dropped++
		}
	}
	if dropped > 0 {
		e.world.RebuildGrids()
	}
	return dropped
}

// ApplyForceAt attracts (force > 0) or repels (force < 0) live agents within
// radius of (x, y) under the engine write lock.
func (e *Engine) ApplyForceAt(x, y, radius, force float64) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	if radius < 20 {
		radius = 20
	}
	if force > 4.0 {
		force = 4.0
	} else if force < -4.0 {
		force = -4.0
	}
	if force == 0 {
		return 0
	}
	w := e.world
	moved := 0
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		dx := x - ag.X
		dy := y - ag.Y
		d := math.Hypot(dx, dy)
		if d > radius {
			continue
		}
		ux, uy := 0.0, 0.0
		if d > 1e-4 {
			ux, uy = dx/d, dy/d
		} else if force < 0 {
			ux = 1.0
		}
		falloff := 1.0 - d/radius
		push := force * (0.35 + 0.65*falloff)
		ag.VX += ux * push
		ag.VY += uy * push
		if spd := math.Hypot(ag.VX, ag.VY); spd > 3.5 {
			s := 3.5 / spd
			ag.VX *= s
			ag.VY *= s
		}
		ag.X = clampCoord(ag.X+ux*push*1.8, 16, w.Bounds)
		ag.Y = clampCoord(ag.Y+uy*push*1.8, 16, w.Bounds)
		moved++
	}
	if moved > 0 {
		w.RebuildGrids()
	}
	return moved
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
	bestID := e.nearestAgentLocked(x, y, radius)
	if bestID <= 0 {
		return 0, "", false
	}
	label, ok = e.zapAgentLocked(bestID)
	if !ok {
		return 0, "", false
	}
	return bestID, label, true
}

// ZapWithKnockback strikes the targeted or nearest agent and pushes nearby
// blobs radially outward under the engine write lock.
func (e *Engine) ZapWithKnockback(x, y, radius, knockback float64, agentID int) (zappedID int, label string, knocked int, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if radius <= 0 {
		radius = 32
	}
	if knockback < 0 {
		knockback = 0
	}
	w := e.world
	sx := clampCoord(x, 16, w.Bounds)
	sy := clampCoord(y, 16, w.Bounds)
	zapped := false
	if agentID > 0 {
		if idx, found := w.Find(agentID); found && w.Agents[idx].Alive {
			sx, sy = w.Agents[idx].X, w.Agents[idx].Y
			label, zapped = e.zapAgentLocked(agentID)
			if zapped {
				zappedID = agentID
			}
		}
	} else if bestID := e.nearestAgentLocked(sx, sy, radius); bestID > 0 {
		if idx, found := w.Find(bestID); found {
			sx, sy = w.Agents[idx].X, w.Agents[idx].Y
		}
		label, zapped = e.zapAgentLocked(bestID)
		if zapped {
			zappedID = bestID
		}
	}

	if knockback > 0 {
		blastR := math.Max(radius*1.5, 48.0)
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive || ag.ID == zappedID {
				continue
			}
			dx := ag.X - sx
			dy := ag.Y - sy
			d := math.Hypot(dx, dy)
			if d > blastR {
				continue
			}
			ux, uy := 1.0, 0.0
			if d > 1e-4 {
				ux, uy = dx/d, dy/d
			}
			mag := knockback * (0.4 + 0.6*(1.0-d/blastR))
			ag.VX += ux * mag
			ag.VY += uy * mag
			if spd := math.Hypot(ag.VX, ag.VY); spd > 4.0 {
				s := 4.0 / spd
				ag.VX *= s
				ag.VY *= s
			}
			ag.X = clampCoord(ag.X+ux*mag*2.2, 16, w.Bounds)
			ag.Y = clampCoord(ag.Y+uy*mag*2.2, 16, w.Bounds)
			knocked++
		}
	}
	if zapped || knocked > 0 {
		w.RebuildGrids()
	}
	return zappedID, label, knocked, zapped || knocked > 0
}

func (e *Engine) nearestAgentLocked(x, y, radius float64) int {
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
	return bestID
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

// ApplySpecialAt triggers the active module's signature power centered at (x, y)
// within radius under the engine write lock.
func (e *Engine) ApplySpecialAt(x, y, radius float64) (affected int, label string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if w == nil {
		return 0, ""
	}
	h, ok := e.module.(SpecialToolHandler)
	if !ok {
		return 0, ""
	}
	sx := clampCoord(x, 16, w.Bounds)
	sy := clampCoord(y, 16, w.Bounds)
	if radius < 12 {
		radius = 12
	}
	if radius > 160 {
		radius = 160
	}
	affected, label = h.ApplySpecial(w, sx, sy, radius)
	if affected > 0 {
		w.RebuildGrids()
	}
	return affected, label
}

// AddBarrierAt places a circular stone barrier post under the write lock,
// rejecting dense overlap and enforcing a 220-post cap.
func (e *Engine) AddBarrierAt(x, y, radius float64) (int, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if w == nil || len(w.Barriers) >= 220 {
		return 0, false
	}
	if radius <= 0 {
		radius = 16
	} else if radius < 10 {
		radius = 10
	} else if radius > 28 {
		radius = 28
	}
	bx := clampCoord(x, radius+4, w.Bounds)
	by := clampCoord(y, radius+4, w.Bounds)
	minGap2 := (radius * 0.85) * (radius * 0.85)
	for i := range w.Barriers {
		dx := w.Barriers[i].X - bx
		dy := w.Barriers[i].Y - by
		if dx*dx+dy*dy < minGap2 {
			return 0, false
		}
	}
	w.NextBarrierID++
	b := Barrier{ID: w.NextBarrierID, X: bx, Y: by, Radius: radius}
	w.Barriers = append(w.Barriers, b)
	return b.ID, true
}

// EraseBarriersAt removes any barrier overlapping (x, y, radius) in slice order.
func (e *Engine) EraseBarriersAt(x, y, radius float64) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if w == nil || len(w.Barriers) == 0 {
		return 0
	}
	if radius < 8 {
		radius = 8
	}
	dst := w.Barriers[:0]
	removed := 0
	for _, b := range w.Barriers {
		reach := radius + b.Radius
		dx := b.X - x
		dy := b.Y - y
		if dx*dx+dy*dy <= reach*reach {
			removed++
			continue
		}
		dst = append(dst, b)
	}
	w.Barriers = dst
	return removed
}

// ClearBarriers removes all user-placed stone barriers from the world.
func (e *Engine) ClearBarriers() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.world
	if w == nil || len(w.Barriers) == 0 {
		return 0
	}
	n := len(w.Barriers)
	w.Barriers = w.Barriers[:0]
	return n
}
