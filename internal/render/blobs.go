package render

import (
	"image"
	"image/color"
	"math"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// BlobExpr classifies the facial expression drawn over a blob's sclera.
type BlobExpr uint8

const (
	ExprNeutral BlobExpr = iota
	ExprAngry
	ExprPanic
	ExprHappy
)

type drawAgent struct {
	a                *engine.Agent
	sx, sy           float32
	bobY             float32
	bobFrac          float32
	radius           float32
	squashX, squashY float32
	lungeDX, lungeDY float32
	gazeX, gazeY     float32
	flash            bool
	expr             BlobExpr
	blink            bool
	visual           engine.AgentVisual
}

type screenPt struct {
	x, y float32
}

// Arena renders agent shadows and blobs from a packed sprite atlas, plus
// batching for accessories and status rings.
type Arena struct {
	order []drawAgent

	atlas       *ebiten.Image
	spriteSubs  [atlasSlots]*ebiten.Image
	spriteTheme *Theme
	op          ebiten.DrawImageOptions

	crest vector.Path
	beard vector.Path
	crown vector.Path
	horns vector.Path
	halo  vector.Path
	acc   [6]bool

	rings        [ringSlots]vector.Path
	ringUsed     [ringSlots]bool
	foodPips     vector.Path
	hasPips      bool
	carryTimber  vector.Path
	hasTimber    bool
	carryCoin    vector.Path
	hasCoin      bool
	hungerAlert  vector.Path
	hasHunger    bool
	brows        vector.Path
	hasBrows     bool
	mouths       vector.Path
	hasMouths    bool
	happyEyes    vector.Path
	hasHappyEyes bool
	asympRing    []drawAgent

	smooth        map[int]smoothPos
	smoothFrame   int
	lastCam       Camera
	lastTick      int
	lastEventID   int
	lastDraw      time.Time
	bobActive     bool
	bobIdleFrames int

	sepOrig    []screenPt
	sepHead    [sepBuckets]int
	sepNext    []int
	sepDX      []float32
	sepDY      []float32
	newbornSet map[int]struct{}
}

type smoothPos struct {
	x, y        float32
	frame       int
	spawnAge    float64
	gazeX       float32
	gazeY       float32
	eatTimer    float64
	splitTimer  float64
	impactTimer float64
	lungeX      float32
	lungeY      float32
	flashFrames int
}

const (
	roleSlots     = 9
	pupilSlot     = roleSlots + 1
	atlasSlots    = roleSlots + 2
	ringSlots     = 6
	sepBuckets    = 1024
	spriteSize    = 64
	spriteRadius  = 21
	spriteCenterY = 38
)

// BlobRadius returns the screen-space radius for an agent of the given world size and zoom.
func BlobRadius(size, zoom float64) float64 {
	if size < 0 {
		size = 0
	}
	r := (7.5 + size*7.5) * zoom
	if r < 7.2 {
		r = 7.2
	}
	return r
}

// NewbornPopScale returns an elastic pop scale in [0.25, ~1.10] settling to 1.0
// as progress goes from 0 to 1 during the day-end accounting beat.
func NewbornPopScale(progress float64) float64 {
	if progress <= 0 {
		return 0.25
	}
	if progress >= 1 {
		return 1.0
	}
	return 1.0 - 0.75*math.Exp(-3.5*progress)*math.Cos(progress*math.Pi*1.5)
}

// DrawGhosts renders fading ghosts and small cross marks for blobs that died
// at the end of the completed day.
func (a *Arena) DrawGhosts(dst *ebiten.Image, th *Theme, cam Camera, ghosts []engine.GhostBlob, progress float64) {
	if len(ghosts) == 0 || progress < 0 || progress >= 1 {
		return
	}
	a.ensureSprites(th)
	fade := math.Pow(1-progress, 1.4)
	floatY := progress * 14.0 * math.Max(0.6, cam.Zoom)
	crossClr := WithAlpha(th.Role(engine.RoleAlert), uint8(0xD8*fade))
	for i := range ghosts {
		g := &ghosts[i]
		sx, sy := cam.WorldToScreen(g.X, g.Y)
		r := BlobRadius(g.Size, cam.Zoom) * (1.0 - 0.25*progress)
		scale := r / spriteRadius
		role := int(g.Role)
		if role < 0 || role >= roleSlots {
			role = 0
		}
		a.op.GeoM.Reset()
		a.op.ColorScale.Reset()
		a.op.Filter = ebiten.FilterLinear
		a.op.ColorScale.Scale(0.76, 0.76, 0.80, float32(0.75*fade))
		a.op.GeoM.Scale(scale, scale)
		a.op.GeoM.Translate(float64(sx)-spriteSize/2*scale, float64(sy-floatY)-spriteCenterY*scale)
		dst.DrawImage(a.spriteSubs[role], &a.op)
		arm := float32(math.Max(3.0, r*0.32))
		drawCrossMark(dst, float32(sx), float32(sy-floatY), arm, 1.6, crossClr)
	}
}

// DrawNewbornPops renders expanding split rings and pop highlights on newly
// spawned offspring during the day-end accounting beat.
func (a *Arena) DrawNewbornPops(dst *ebiten.Image, th *Theme, newbornIDs []int, progress float64) {
	if len(newbornIDs) == 0 || progress < 0 || progress >= 1 {
		return
	}
	if a.newbornSet == nil {
		a.newbornSet = make(map[int]struct{}, len(newbornIDs))
	} else {
		clear(a.newbornSet)
	}
	for _, id := range newbornIDs {
		a.newbornSet[id] = struct{}{}
	}
	fade := 1.0 - progress
	outerClr := WithAlpha(th.Role(engine.RoleTertiary), uint8(0xE0*fade))
	hasInner := progress < 0.65
	var innerClr color.RGBA
	if hasInner {
		innerClr = WithAlpha(th.Role(engine.RoleYellow), uint8(0xB0*(1-progress/0.65)))
	}
	popScale := float32(NewbornPopScale(progress))
	for i := range a.order {
		da := &a.order[i]
		if da.a == nil {
			continue
		}
		if _, ok := a.newbornSet[da.a.ID]; !ok {
			continue
		}
		cx := da.sx
		cy := da.sy - da.bobY
		ringR := da.radius * float32(0.85+1.25*progress)
		vector.StrokeCircle(dst, cx, cy, ringR, 2.0, outerClr, true)
		if hasInner {
			innerR := da.radius * popScale
			vector.StrokeCircle(dst, cx, cy, innerR, 1.4, innerClr, true)
		}
	}
}

// DrawSpotlightRing draws a prominent spotlight ring on the focused blob and
// a softer companion ring on its active partner.
func (a *Arena) DrawSpotlightRing(dst *ebiten.Image, th *Theme, primaryID, partnerID int) {
	if primaryID <= 0 {
		return
	}
	primaryClr := WithAlpha(th.Role(engine.RoleYellow), 0xE8)
	partnerClr := WithAlpha(th.Role(engine.RoleYellow), 0xA0)
	for i := range a.order {
		da := &a.order[i]
		if da.a == nil || da.visual.Alpha <= 0.02 {
			continue
		}
		cy := da.sy - da.bobY
		if da.a.ID == primaryID {
			DashedCircle(dst, da.sx, cy, da.radius+6.5, 2.0, primaryClr, 16)
		} else if partnerID > 0 && da.a.ID == partnerID {
			vector.StrokeCircle(dst, da.sx, cy, da.radius+5.0, 1.5, partnerClr, true)
		}
	}
}

func walkBob(tick, id int, vx, vy, radius float64) (lift, frac float64) {
	speed := math.Hypot(vx, vy)
	if speed < 0.35 || radius <= 0 {
		return 0, 0
	}
	amp := clamp((speed-0.35)/1.4, 0, 1)
	phase := float64(tick)*0.11 + float64(id)*1.61803398875
	s := math.Sin(phase)
	wave := s * s
	frac = wave * amp
	lift = radius * 0.10 * frac
	return lift, frac
}

// Hold walk-bob across up to 4 idle frames so 0.5x and 0.25x playback do not flicker at 30Hz.
const bobIdleGraceFrames = 4

func (a *Arena) advanceBobActive(tickDelta int) bool {
	if tickDelta >= 1 && tickDelta <= 2 {
		a.bobActive = true
		a.bobIdleFrames = 0
		return true
	}
	if tickDelta == 0 && a.bobActive {
		a.bobIdleFrames++
		if a.bobIdleFrames <= bobIdleGraceFrames {
			return true
		}
	}
	a.bobActive = false
	a.bobIdleFrames = 0
	return false
}

func gazeVector(w *engine.World, a *engine.Agent) (gx, gy float64) {
	if a == nil {
		return 0, 0
	}
	var wx, wy, strength float64
	if math.Hypot(a.VX, a.VY) > 0.15 {
		wx, wy = a.VX, a.VY
		strength = 1.0
	} else if w != nil && a.Partner > 0 {
		if idx, ok := w.Find(a.Partner); ok && w.Agents[idx].Alive {
			p := &w.Agents[idx]
			wx, wy = p.X-a.X, p.Y-a.Y
			strength = 0.9
		}
	}
	if strength == 0 && w != nil && a.Target > 0 {
		if fi, ok := w.FindFood(a.Target); ok && w.Foods[fi].Amount > 0 {
			f := &w.Foods[fi]
			wx, wy = f.X-a.X, f.Y-a.Y
			strength = 0.9
		} else if ai, ok := w.Find(a.Target); ok && w.Agents[ai].Alive {
			t := &w.Agents[ai]
			wx, wy = t.X-a.X, t.Y-a.Y
			strength = 0.9
		}
	}
	if strength == 0 && a.Heading != 0 {
		wx, wy = math.Cos(a.Heading), math.Sin(a.Heading)
		strength = 0.55
	}
	if strength == 0 {
		return 0, 0
	}
	sx := (wx - wy) * isoCos
	sy := (wx + wy) * isoSin
	d := math.Hypot(sx, sy)
	if d < 1e-6 {
		return 0, 0
	}
	return (sx / d) * strength, (sy / d) * strength
}

func blobSquashStretch(bobFrac, eatT, splitT, impactT float64) (sx, sy float64) {
	sx = 1 - 0.08*bobFrac
	sy = 1 + 0.10*bobFrac
	if eatT > 0 {
		t := clamp(eatT, 0, 1)
		pulse := math.Sin(t*math.Pi*2) * t * 0.16
		sx *= 1 + pulse
		sy *= 1 - pulse*0.85
	}
	if splitT > 0 {
		t := clamp(splitT, 0, 1)
		wobble := math.Sin(t*math.Pi*2.5) * t * 0.22
		sx *= 1 + wobble
		sy *= 1 - wobble*0.85
	}
	if impactT > 0 {
		t := clamp(impactT, 0, 1)
		imp := t * 0.18
		sx *= 1 + imp
		sy *= 1 - imp*0.8
	}
	return clamp(sx, 0.72, 1.35), clamp(sy, 0.72, 1.35)
}

func lungeOffset(lungeX, lungeY, impactT, radius float64) (ox, oy float64) {
	if impactT <= 0 {
		return 0, 0
	}
	mag := math.Sin(clamp(impactT, 0, 1)*math.Pi) * radius * 0.42
	return lungeX * mag, lungeY * mag
}

func isImpactEvent(ev engine.Event) bool {
	switch ev.Outcome {
	case engine.OutcomeFight, engine.OutcomeSteal, engine.OutcomePredation,
		engine.OutcomeDominated, engine.OutcomeCoopBetrayed, engine.OutcomeDefectMutual:
		return true
	default:
		return false
	}
}

func blobExpression(modID engine.ModuleID, w *engine.World, a *engine.Agent, eatT, splitT, impactT float64) BlobExpr {
	if a == nil {
		return ExprNeutral
	}
	if eatT > 0.15 || splitT > 0.15 {
		return ExprHappy
	}
	if a.Energy < 20 || (w != nil && a.WarnedUntil > w.Tick) {
		return ExprPanic
	}
	if impactT > 0.1 {
		return ExprAngry
	}
	switch modID {
	case engine.ModuleHawkDove:
		if a.Strategy == 0 {
			return ExprAngry
		}
	case engine.ModulePD:
		if a.Strategy == 1 {
			return ExprAngry
		}
	case engine.ModuleAltruism:
		if a.Kind == 1 {
			return ExprAngry
		}
	case engine.ModuleNatural, engine.ModuleSandbox:
		if a.Size >= 1.45 {
			return ExprAngry
		}
	case engine.ModuleSociety:
		if a.Kind == 3 {
			return ExprAngry
		}
	}
	return ExprNeutral
}

func isBlinking(frame, agentID int) bool {
	if frame < 0 {
		frame = -frame
	}
	if agentID < 0 {
		agentID = -agentID
	}
	return (frame+agentID*37)%210 < 5
}

func (a *Arena) ingestEvents(w *engine.World, tickJump bool) {
	if a.smooth == nil {
		a.smooth = make(map[int]smoothPos, len(w.Agents))
	}
	if tickJump || w.Tick == 0 {
		maxID := 0
		for i := range w.Events {
			if w.Events[i].ID > maxID {
				maxID = w.Events[i].ID
			}
		}
		a.lastEventID = maxID
		for id, sp := range a.smooth {
			sp.eatTimer = 0
			sp.splitTimer = 0
			sp.impactTimer = 0
			sp.lungeX = 0
			sp.lungeY = 0
			sp.flashFrames = 0
			a.smooth[id] = sp
		}
		return
	}
	for i := range w.Events {
		ev := &w.Events[i]
		if ev.ID <= a.lastEventID {
			continue
		}
		a.lastEventID = ev.ID
		if w.Tick-ev.StartTick > 15 {
			continue
		}
		switch ev.Kind {
		case engine.EventFood:
			if ev.TargetID > 0 {
				sp := a.smooth[ev.TargetID]
				sp.eatTimer = 0.22
				a.smooth[ev.TargetID] = sp
			}
		case engine.EventReproduced, engine.EventMutated:
			if ev.TargetID > 0 {
				sp := a.smooth[ev.TargetID]
				sp.splitTimer = 0.30
				a.smooth[ev.TargetID] = sp
			}
		}
		if isImpactEvent(*ev) {
			dx := ev.X2 - ev.X
			dy := ev.Y2 - ev.Y
			sx := (dx - dy) * isoCos
			sy := (dx + dy) * isoSin
			d := math.Hypot(sx, sy)
			lx, ly := float32(1), float32(0)
			if d > 1e-4 {
				lx = float32(sx / d)
				ly = float32(sy / d)
			}
			if ev.TargetID > 0 {
				sp := a.smooth[ev.TargetID]
				sp.impactTimer = 0.20
				sp.lungeX = lx
				sp.lungeY = ly
				sp.flashFrames = 3
				a.smooth[ev.TargetID] = sp
			}
			if ev.HasLink {
				bestID := 0
				bestD2 := 32.0 * 32.0
				for j := range w.Agents {
					ag := &w.Agents[j]
					if !ag.Alive || ag.ID == ev.TargetID {
						continue
					}
					ddx := ag.X - ev.X2
					ddy := ag.Y - ev.Y2
					d2 := ddx*ddx + ddy*ddy
					if d2 <= bestD2 {
						bestD2 = d2
						bestID = ag.ID
					}
				}
				if bestID > 0 {
					sp := a.smooth[bestID]
					sp.impactTimer = 0.20
					sp.lungeX = -lx
					sp.lungeY = -ly
					sp.flashFrames = 3
					a.smooth[bestID] = sp
				}
			}
		}
	}
}

func sepBucket(gx, gy int) int {
	return (gx*73856093 ^ gy*19349663) & (sepBuckets - 1)
}

func (a *Arena) separateDrawAgents(order []drawAgent, zoom float64) {
	n := len(order)
	if n < 2 {
		return
	}
	if cap(a.sepOrig) < n {
		a.sepOrig = make([]screenPt, n)
	} else {
		a.sepOrig = a.sepOrig[:n]
	}
	if cap(a.sepNext) < n {
		a.sepNext = make([]int, n)
	} else {
		a.sepNext = a.sepNext[:n]
	}
	if cap(a.sepDX) < n {
		a.sepDX = make([]float32, n)
	} else {
		a.sepDX = a.sepDX[:n]
	}
	if cap(a.sepDY) < n {
		a.sepDY = make([]float32, n)
	} else {
		a.sepDY = a.sepDY[:n]
	}
	maxR := float32(0)
	for i := 0; i < n; i++ {
		a.sepOrig[i] = screenPt{x: order[i].sx, y: order[i].sy}
		if order[i].radius > maxR {
			maxR = order[i].radius
		}
	}
	cell := float32(math.Max(16, float64(maxR)*2.1))
	for iter := 0; iter < 3; iter++ {
		for b := range a.sepHead {
			a.sepHead[b] = -1
		}
		for i := 0; i < n; i++ {
			a.sepDX[i] = 0
			a.sepDY[i] = 0
			gx := int(math.Floor(float64(order[i].sx / cell)))
			gy := int(math.Floor(float64(order[i].sy / cell)))
			b := sepBucket(gx, gy)
			a.sepNext[i] = a.sepHead[b]
			a.sepHead[b] = i
		}
		for i := 0; i < n; i++ {
			gx := int(math.Floor(float64(order[i].sx / cell)))
			gy := int(math.Floor(float64(order[i].sy / cell)))
			var seen [9]int
			seenCount := 0
			for oy := -1; oy <= 1; oy++ {
				for ox := -1; ox <= 1; ox++ {
					b := sepBucket(gx+ox, gy+oy)
					dup := false
					for s := 0; s < seenCount; s++ {
						if seen[s] == b {
							dup = true
							break
						}
					}
					if dup {
						continue
					}
					seen[seenCount] = b
					seenCount++
					for j := a.sepHead[b]; j >= 0; j = a.sepNext[j] {
						if j <= i {
							continue
						}
						minDist := (order[i].radius + order[j].radius) * 0.88
						dx := order[j].sx - order[i].sx
						dy := order[j].sy - order[i].sy
						d2 := dx*dx + dy*dy
						if d2 >= minDist*minDist {
							continue
						}
						var nx, ny, dist float32
						if d2 < 1e-4 {
							idA, idB := i+1, j+1
							if order[i].a != nil {
								idA = order[i].a.ID
							}
							if order[j].a != nil {
								idB = order[j].a.ID
							}
							lo, hi := idA, idB
							sign := float32(1)
							if lo > hi {
								lo, hi = hi, lo
								sign = -1
							}
							h := (lo*73856093 ^ hi*19349663) & 0xFFFF
							ang := float64(h) * (2 * math.Pi / 65536.0)
							nx = sign * float32(math.Cos(ang))
							ny = sign * float32(math.Sin(ang)*0.72)
							dist = 0
						} else {
							dist = float32(math.Sqrt(float64(d2)))
							nx = dx / dist
							ny = dy / dist
						}
						push := (minDist - dist) * 0.30
						px := nx * push
						py := ny * push * 0.82
						a.sepDX[i] -= px
						a.sepDY[i] -= py
						a.sepDX[j] += px
						a.sepDY[j] += py
					}
				}
			}
		}
		for i := 0; i < n; i++ {
			maxStep := order[i].radius * 0.85
			dx := float32(clamp(float64(a.sepDX[i]), -float64(maxStep), float64(maxStep)))
			dy := float32(clamp(float64(a.sepDY[i]), -float64(maxStep), float64(maxStep)))
			order[i].sx += dx
			order[i].sy += dy
			maxDisp := float32(math.Max(float64(order[i].radius)*2.6, 20.0*zoom))
			ox := order[i].sx - a.sepOrig[i].x
			oy := order[i].sy - a.sepOrig[i].y
			if d := float32(math.Hypot(float64(ox), float64(oy))); d > maxDisp && d > 0 {
				s := maxDisp / d
				order[i].sx = a.sepOrig[i].x + ox*s
				order[i].sy = a.sepOrig[i].y + oy*s
			}
		}
	}
}

// PickAgent returns the frontmost live drawn agent hit at screen coordinates
// (mx, my), or 0 if none is within pad pixels of its visual radius.
func (a *Arena) PickAgent(mx, my, pad float64) int {
	for i := len(a.order) - 1; i >= 0; i-- {
		da := &a.order[i]
		if da.a == nil || da.visual.Alpha <= 0.02 {
			continue
		}
		hitR := math.Max(float64(da.radius)+pad, 10+pad*0.5)
		if math.Hypot(float64(da.sx)-mx, float64(da.sy-da.bobY)-my) <= hitR {
			return da.a.ID
		}
	}
	return 0
}

// DrawAgents renders every live agent sorted by isometric depth (X+Y) then ID.
func (a *Arena) DrawAgents(dst *ebiten.Image, th *Theme, txt *Text, cam Camera, w *engine.World, m engine.Module, selectedID, hoverID int, showSense bool) {
	a.ensureSprites(th)
	now := time.Now()
	dt := 0.0
	alpha := 1.0
	if !a.lastDraw.IsZero() {
		dt = now.Sub(a.lastDraw).Seconds()
		if dt > 0.25 {
			dt = 0.25
		}
		if dt > 0 {
			alpha = 1 - math.Exp(-9*dt)
			if alpha < 0.16 {
				alpha = 0.16
			}
			if alpha > 0.85 {
				alpha = 0.85
			}
		}
	}
	tickDelta := w.Tick - a.lastTick
	tickJump := a.lastTick != 0 && (tickDelta < 0 || tickDelta > 10)
	if cam != a.lastCam || tickJump {
		alpha = 1
	}
	a.lastCam = cam
	a.lastTick = w.Tick
	a.lastDraw = now
	if a.smooth == nil {
		a.smooth = make(map[int]smoothPos, len(w.Agents))
	}
	a.smoothFrame++
	if a.smoothFrame%600 == 0 {
		for id, p := range a.smooth {
			if a.smoothFrame-p.frame > 600 {
				delete(a.smooth, id)
			}
		}
	}
	a.ingestEvents(w, tickJump)

	order := a.order[:0]
	for i := range w.Agents {
		agent := &w.Agents[i]
		if !agent.Alive {
			continue
		}
		sx, sy := cam.WorldToScreen(agent.X, agent.Y)
		order = append(order, drawAgent{
			a:      agent,
			sx:     float32(sx),
			sy:     float32(sy),
			radius: float32(BlobRadius(agent.Size, cam.Zoom)),
			visual: m.Visual(w, agent),
		})
	}
	sort.Slice(order, func(i, j int) bool { return order[i].a.ID < order[j].a.ID })
	a.separateDrawAgents(order, cam.Zoom)
	allowBob := a.advanceBobActive(tickDelta)
	modID := m.ID()
	gazeAlpha := clamp(dt*12, 0.2, 1.0)
	if alpha == 1 {
		gazeAlpha = 1.0
	}
	for i := range order {
		da := &order[i]
		agent := da.a
		px, py := da.sx, da.sy
		spawnAge := 0.0
		gx64, gy64 := gazeVector(w, agent)
		gx, gy := float32(gx64), float32(gy64)
		var eatTimer, splitTimer, impactTimer float64
		var lungeX, lungeY float32
		var flashFrames int
		if prev, ok := a.smooth[agent.ID]; ok {
			eatTimer = math.Max(0, prev.eatTimer-dt)
			splitTimer = math.Max(0, prev.splitTimer-dt)
			impactTimer = math.Max(0, prev.impactTimer-dt)
			lungeX, lungeY = prev.lungeX, prev.lungeY
			flashFrames = prev.flashFrames
			if prev.frame > 0 {
				spawnAge = prev.spawnAge + dt
				if spawnAge > 0.6 {
					spawnAge = 0.6
				}
				if alpha < 1 && math.Hypot(float64(px-prev.x), float64(py-prev.y)) <= 80 {
					px = prev.x + (px-prev.x)*float32(alpha)
					py = prev.y + (py-prev.y)*float32(alpha)
				}
				if gazeAlpha < 1 {
					gx = prev.gazeX + (gx-prev.gazeX)*float32(gazeAlpha)
					gy = prev.gazeY + (gy-prev.gazeY)*float32(gazeAlpha)
				}
			}
		}
		flash := flashFrames > 0
		if flashFrames > 0 {
			flashFrames--
		}
		a.smooth[agent.ID] = smoothPos{
			x:           px,
			y:           py,
			frame:       a.smoothFrame,
			spawnAge:    spawnAge,
			gazeX:       gx,
			gazeY:       gy,
			eatTimer:    eatTimer,
			splitTimer:  splitTimer,
			impactTimer: impactTimer,
			lungeX:      lungeX,
			lungeY:      lungeY,
			flashFrames: flashFrames,
		}
		if spawnAge < 0.5 {
			da.radius *= float32(0.45 + 1.1*spawnAge)
		}
		var lift, frac float64
		if allowBob {
			lift, frac = walkBob(w.Tick, agent.ID, agent.VX, agent.VY, float64(da.radius))
		}
		eatT := clamp(eatTimer/0.22, 0, 1)
		splitT := clamp(splitTimer/0.30, 0, 1)
		impactT := clamp(impactTimer/0.20, 0, 1)
		sqX, sqY := blobSquashStretch(frac, eatT, splitT, impactT)
		lox, loy := lungeOffset(float64(lungeX), float64(lungeY), impactT, float64(da.radius))
		da.sx = px
		da.sy = py
		da.bobY = float32(lift)
		da.bobFrac = float32(frac)
		da.squashX = float32(sqX)
		da.squashY = float32(sqY)
		da.lungeDX = float32(lox)
		da.lungeDY = float32(loy)
		da.gazeX = gx
		da.gazeY = gy
		da.flash = flash
		da.expr = blobExpression(modID, w, agent, eatT, splitT, impactT)
		da.blink = isBlinking(a.smoothFrame, agent.ID)
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].sy != order[j].sy {
			return order[i].sy < order[j].sy
		}
		return order[i].a.ID < order[j].a.ID
	})
	a.order = order

	// Pass 1: ground contact shadows (same atlas, batched cleanly).
	for i := range order {
		da := &order[i]
		if da.visual.Alpha <= 0.02 {
			continue
		}
		scale := float64(da.radius) / spriteRadius
		shadowScale := scale * (1 - 0.18*float64(da.bobFrac))
		shadowAlpha := da.visual.Alpha * (1 - 0.22*da.bobFrac)
		a.op.GeoM.Reset()
		a.op.ColorScale.Reset()
		a.op.Filter = ebiten.FilterLinear
		if shadowAlpha < 0.99 {
			a.op.ColorScale.ScaleAlpha(shadowAlpha)
		}
		a.op.GeoM.Scale(shadowScale, shadowScale)
		a.op.GeoM.Translate(float64(da.sx)-spriteSize/2*shadowScale, float64(da.sy)-spriteCenterY*shadowScale+float64(da.radius)*0.34)
		dst.DrawImage(a.spriteSubs[roleSlots], &a.op)
	}

	// Pass 2: blob bodies + accumulate accessories and status rings.
	isNatural := modID == engine.ModuleNatural
	isEpidemic := modID == engine.ModuleEpidemic
	a.resetEffects()
	for i := range order {
		da := &order[i]
		if da.visual.Alpha <= 0.02 {
			continue
		}
		cx := da.sx + da.lungeDX
		cy := da.sy - da.bobY + da.lungeDY
		r := da.radius

		role := int(da.visual.Role)
		if role < 0 || role >= roleSlots {
			role = 0
		}
		scale := float64(r) / spriteRadius
		sqX := float64(da.squashX)
		sqY := float64(da.squashY)
		if sqX <= 0 {
			sqX = 1
		}
		if sqY <= 0 {
			sqY = 1
		}
		scaleX := scale * sqX
		scaleY := scale * sqY
		a.op.GeoM.Reset()
		a.op.ColorScale.Reset()
		a.op.Filter = ebiten.FilterLinear
		if isNatural {
			speedNorm := clamp((da.a.Speed-0.5)/1.8, 0, 1)
			rTint := float32(0.88 + 0.24*speedNorm)
			gTint := float32(0.96 + 0.04*speedNorm)
			bTint := float32(1.12 - 0.24*speedNorm)
			a.op.ColorScale.Scale(rTint, gTint, bTint, 1)
		}
		if da.flash {
			a.op.ColorScale.Scale(4.5, 4.5, 4.5, 1)
		}
		if da.visual.Alpha < 0.99 {
			a.op.ColorScale.ScaleAlpha(da.visual.Alpha)
		}
		a.op.GeoM.Scale(scaleX, scaleY)
		a.op.GeoM.Translate(float64(cx)-spriteSize/2*scaleX, float64(cy)-spriteCenterY*scaleY)
		dst.DrawImage(a.spriteSubs[role], &a.op)

		eyeR := r * 0.24
		eyeDX := r * 0.35 * float32(sqX)
		eyeY := cy - r*0.14*float32(sqY)
		maxShift := eyeR * 0.42
		if da.blink || da.expr == ExprHappy {
			for _, sign := range []float32{-1, 1} {
				ex := cx + sign*eyeDX
				if da.expr == ExprHappy {
					a.happyEyes.MoveTo(ex-eyeR*0.65, eyeY+eyeR*0.10)
					a.happyEyes.QuadTo(ex, eyeY-eyeR*0.55, ex+eyeR*0.65, eyeY+eyeR*0.10)
				} else {
					a.happyEyes.MoveTo(ex-eyeR*0.60, eyeY)
					a.happyEyes.LineTo(ex+eyeR*0.60, eyeY)
				}
			}
			a.hasHappyEyes = true
		} else {
			px := cx + da.gazeX*maxShift
			py := eyeY + da.gazeY*maxShift
			a.op.GeoM.Reset()
			a.op.ColorScale.Reset()
			a.op.Filter = ebiten.FilterLinear
			if da.visual.Alpha < 0.99 {
				a.op.ColorScale.ScaleAlpha(da.visual.Alpha)
			}
			a.op.GeoM.Scale(scaleX, scaleY)
			a.op.GeoM.Translate(float64(px)-spriteSize/2*scaleX, float64(py)-spriteSize/2*scaleY)
			dst.DrawImage(a.spriteSubs[pupilSlot], &a.op)
		}
		switch da.expr {
		case ExprAngry:
			for _, sign := range []float32{-1, 1} {
				ex := cx + sign*eyeDX
				a.brows.MoveTo(ex-sign*eyeR*0.75, eyeY-eyeR*0.62)
				a.brows.LineTo(ex+sign*eyeR*0.65, eyeY-eyeR*1.05)
			}
			a.hasBrows = true
		case ExprPanic:
			appendCircle(&a.mouths, cx, cy+r*0.16*float32(sqY), float32(math.Max(1.6, float64(r)*0.16)))
			a.hasMouths = true
		}

		a.appendAccessory(da, cx, cy, r)
		foodPips, hasLog, hasCoin, isHungry := blobDiegeticCues(modID, da.a)
		if foodPips > 0 {
			pipR := float32(clamp(float64(r)*0.24, 1.8, 4.8))
			py := cy + r*0.56
			if foodPips >= 2 {
				appendCircle(&a.foodPips, cx-pipR*1.25, py, pipR)
				appendCircle(&a.foodPips, cx+pipR*1.25, py, pipR)
			} else {
				appendCircle(&a.foodPips, cx, py, pipR)
			}
			a.hasPips = true
		}
		if hasLog {
			lw := float32(clamp(float64(r)*0.55, 4, 9))
			lh := lw * 0.45
			lx, ly := cx+r*0.55, cy+r*0.12
			a.carryTimber.MoveTo(lx, ly)
			a.carryTimber.LineTo(lx+lw, ly)
			a.carryTimber.LineTo(lx+lw, ly+lh)
			a.carryTimber.LineTo(lx, ly+lh)
			a.carryTimber.Close()
			a.hasTimber = true
		}
		if hasCoin {
			cr := float32(clamp(float64(r)*0.22, 1.8, 4.2))
			appendCircle(&a.carryCoin, cx+r*0.72, cy+r*0.18, cr)
			a.hasCoin = true
		}
		if isHungry {
			hr := float32(clamp(float64(r)*0.19, 1.6, 3.6))
			appendCircle(&a.hungerAlert, cx-r*0.62, cy-r*0.88, hr)
			a.hasHunger = true
		}

		ring := da.visual.Ring
		if da.a.ID == selectedID {
			ring = engine.RingSelected
		}
		if ring != engine.RingNone && ring != engine.RingSelected {
			if isEpidemic && da.a.InfectionState == 2 && !da.a.Symptomatic && !da.a.Quarantined {
				a.asympRing = append(a.asympRing, *da)
			} else {
				idx := int(ring)
				if idx > 0 && idx < ringSlots {
					appendCircle(&a.rings[idx], cx, cy, r+2.6)
					a.ringUsed[idx] = true
				}
			}
		}
	}

	// Pass 3: batched accessories, food pips, and status rings.
	if a.acc[engine.AccessoryCrest] {
		vector.FillPath(dst, &a.crest, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleAlert))})
	}
	if a.acc[engine.AccessoryBeard] {
		vector.FillPath(dst, &a.beard, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleTertiary))})
	}
	if a.acc[engine.AccessoryCrown] {
		vector.FillPath(dst, &a.crown, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
	}
	if a.acc[engine.AccessoryHorns] {
		vector.StrokePath(dst, &a.horns, &vector.StrokeOptions{Width: 2, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleAlert))})
	}
	if a.acc[engine.AccessoryHalo] {
		vector.StrokePath(dst, &a.halo, &vector.StrokeOptions{Width: 2}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
	}
	if a.hasPips {
		pipClr := th.Role(engine.RoleTertiary)
		vector.FillPath(dst, &a.foodPips, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(pipClr)})
		vector.StrokePath(dst, &a.foodPips, &vector.StrokeOptions{Width: 0.8}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(pipClr, 0.55))})
	}
	if a.hasTimber {
		woodClr := color.RGBA{0x9C, 0x66, 0x3A, 0xFF}
		vector.FillPath(dst, &a.carryTimber, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(woodClr)})
		vector.StrokePath(dst, &a.carryTimber, &vector.StrokeOptions{Width: 0.8}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(woodClr, 0.55))})
	}
	if a.hasCoin {
		coinClr := th.Role(engine.RoleYellow)
		vector.FillPath(dst, &a.carryCoin, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(coinClr)})
		vector.StrokePath(dst, &a.carryCoin, &vector.StrokeOptions{Width: 0.8}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(coinClr, 0.65))})
	}
	if a.hasHunger {
		alertClr := th.Role(engine.RoleAlert)
		vector.FillPath(dst, &a.hungerAlert, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(alertClr)})
	}
	if a.hasHappyEyes {
		vector.StrokePath(dst, &a.happyEyes, &vector.StrokeOptions{Width: 1.5, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleCharcoal))})
	}
	if a.hasBrows {
		vector.StrokePath(dst, &a.brows, &vector.StrokeOptions{Width: 1.8, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleCharcoal))})
	}
	if a.hasMouths {
		vector.StrokePath(dst, &a.mouths, &vector.StrokeOptions{Width: 1.4}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleCharcoal))})
	}
	for idx := 1; idx < ringSlots; idx++ {
		if !a.ringUsed[idx] {
			continue
		}
		vector.StrokePath(dst, &a.rings[idx], &vector.StrokeOptions{Width: 1.8, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(ringColor(th, engine.StatusRing(idx)))})
	}
	for i := range a.asympRing {
		da := &a.asympRing[i]
		DashedCircle(dst, da.sx, da.sy-da.bobY, da.radius+2.6, 1.8, th.Role(engine.RoleAlert), 10)
	}

	// Pass 4: selection/hover rings, isometric sense ellipse, and floating label.
	for i := range order {
		da := &order[i]
		isSelected := da.a.ID == selectedID
		isHover := da.a.ID == hoverID
		if !isSelected && !isHover {
			continue
		}
		if showSense {
			rx, ry := cam.WorldCircleRadii(da.a.Sense)
			StrokeEllipse(dst, da.sx, da.sy, float32(rx), float32(ry), 1, WithAlpha(th.Role(engine.RoleSky), 0x80))
		}
		cy := da.sy - da.bobY
		if isSelected {
			DashedCircle(dst, da.sx, cy, da.radius+4.9, 1.8, th.Accent, 14)
		} else if isHover {
			vector.StrokeCircle(dst, da.sx, cy, da.radius+3.4, 1.2, WithAlpha(th.Accent, 0xB0), true)
		}
		label := ""
		if st, ok := m.(engine.Storyteller); ok {
			label = st.BriefLabel(w, da.a)
		}
		if label == "" {
			label = da.visual.Label
		}
		if label == "" {
			label = "#" + itoa(int64(da.a.ID))
		}
		wpx, _ := txt.Measure(label, 12, true, false)
		px := da.sx - float32(wpx)/2 - 6
		py := cy - da.radius - 26
		FillRoundRect(dst, px, py, float32(wpx)+12, 20, 6, WithAlpha(th.Panel, 0xE8))
		StrokeRoundRect(dst, px, py, float32(wpx)+12, 20, 6, 1, WithAlpha(th.Border, 0xD0))
		txt.DrawCentered(dst, label, float64(da.sx), float64(py)+4, 12, th.Text, true, false)
	}
}

func (a *Arena) ensureSprites(th *Theme) {
	if a.spriteTheme == th && a.atlas != nil {
		return
	}
	if a.atlas != nil {
		a.atlas.Deallocate()
	}
	a.spriteTheme = th
	a.atlas = ebiten.NewImage(atlasSlots*spriteSize, spriteSize)
	for role := 0; role < roleSlots; role++ {
		rect := image.Rect(role*spriteSize, 0, (role+1)*spriteSize, spriteSize)
		sub := a.atlas.SubImage(rect).(*ebiten.Image)
		drawBlobSprite(sub, th, engine.Role(role), float32(role*spriteSize))
		a.spriteSubs[role] = sub
	}
	shadowRect := image.Rect(roleSlots*spriteSize, 0, (roleSlots+1)*spriteSize, spriteSize)
	shadowSub := a.atlas.SubImage(shadowRect).(*ebiten.Image)
	drawShadowSprite(shadowSub, th, float32(roleSlots*spriteSize))
	a.spriteSubs[roleSlots] = shadowSub

	pupilRect := image.Rect(pupilSlot*spriteSize, 0, (pupilSlot+1)*spriteSize, spriteSize)
	pupilSub := a.atlas.SubImage(pupilRect).(*ebiten.Image)
	drawPupilSprite(pupilSub, th, float32(pupilSlot*spriteSize))
	a.spriteSubs[pupilSlot] = pupilSub
}

func drawShadowSprite(img *ebiten.Image, th *Theme, ox float32) {
	cx := ox + 32
	cy := float32(spriteCenterY)
	FillEllipse(img, cx, cy, spriteRadius*0.98, spriteRadius*0.44, WithAlpha(th.Shadow, 0x42))
	FillEllipse(img, cx, cy, spriteRadius*0.66, spriteRadius*0.29, WithAlpha(th.Shadow, 0x64))
}

func drawBlobSprite(img *ebiten.Image, th *Theme, role engine.Role, ox float32) {
	body := th.Role(role)
	cx := ox + 32
	cy := float32(spriteCenterY)
	drawRoleSilhouette(img, th, role, ox)
	var p vector.Path
	appendBody(&p, cx, cy, spriteRadius)
	vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(body)})
	vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 1.8, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(body, 0.56))})
	vector.FillCircle(img, cx-spriteRadius*0.30, cy-spriteRadius*0.42, spriteRadius*0.30, WithAlpha(shade(body, 1.35), 0x94), true)
	eyeR := float32(spriteRadius) * 0.24
	eyeY := cy - spriteRadius*0.14
	eyeDX := float32(spriteRadius) * 0.35
	white := color.RGBA{0xFA, 0xFB, 0xFC, 0xFF}
	for _, sign := range []float32{-1, 1} {
		ex := cx + sign*eyeDX
		vector.FillCircle(img, ex, eyeY, eyeR, white, true)
	}
}

func drawPupilSprite(img *ebiten.Image, th *Theme, ox float32) {
	cx := ox + spriteSize/2
	cy := float32(spriteSize) / 2
	eyeR := float32(spriteRadius) * 0.24
	eyeDX := float32(spriteRadius) * 0.35
	white := color.RGBA{0xFA, 0xFB, 0xFC, 0xFF}
	pupil := th.Role(engine.RoleCharcoal)
	for _, sign := range []float32{-1, 1} {
		px := cx + sign*eyeDX
		vector.FillCircle(img, px, cy, eyeR*0.52, pupil, true)
		vector.FillCircle(img, px-eyeR*0.20, cy-eyeR*0.20, eyeR*0.18, white, true)
	}
}

// drawRoleSilhouette adds a protruding shape behind the body so different
// agent roles read distinctly without cluttering the face.
func drawRoleSilhouette(img *ebiten.Image, th *Theme, role engine.Role, ox float32) {
	var p vector.Path
	switch role {
	case engine.RoleSecondary:
		vector.FillCircle(img, ox+21, 16, 4.5, th.Role(engine.RoleSecondary), true)
		vector.FillCircle(img, ox+43, 16, 4.5, th.Role(engine.RoleSecondary), true)
	case engine.RoleTertiary:
		p.MoveTo(ox+28, 17)
		p.QuadTo(ox+21, 10, ox+25, 6)
		p.QuadTo(ox+31, 9, ox+30, 17)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.Role(engine.RoleTertiary), 1.18))})
		p.Reset()
		p.MoveTo(ox+36, 17)
		p.QuadTo(ox+43, 10, ox+39, 6)
		p.QuadTo(ox+33, 9, ox+34, 17)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.Role(engine.RoleTertiary), 0.92))})
	case engine.RoleSky:
		vector.FillCircle(img, ox+13, 38, 6.5, WithAlpha(th.Role(engine.RoleSky), 0xD0), true)
		vector.FillCircle(img, ox+51, 38, 6.5, WithAlpha(shade(th.Role(engine.RoleSky), 0.9), 0xD0), true)
	case engine.RoleYellow:
		for i := -1; i <= 1; i++ {
			x := ox + float32(32+i*8)
			p.Reset()
			p.MoveTo(x-3.5, 17)
			p.LineTo(x, 6)
			p.LineTo(x+3.5, 17)
			p.Close()
			vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
		}
	case engine.RolePurple:
		vector.StrokeLine(img, ox+25, 18, ox+21, 6, 2.5, th.Role(engine.RolePurple), true)
		vector.StrokeLine(img, ox+39, 18, ox+43, 6, 2.5, th.Role(engine.RolePurple), true)
	case engine.RoleNeutral:
		vector.FillRect(img, ox+14, 30, 4.5, 11, th.Role(engine.RoleNeutral), true)
		vector.FillRect(img, ox+45.5, 30, 4.5, 11, th.Role(engine.RoleNeutral), true)
	case engine.RoleCharcoal:
		vector.FillCircle(img, ox+32, 15, 7.5, th.Role(engine.RoleCharcoal), true)
	}
}

func (a *Arena) resetEffects() {
	a.crest.Reset()
	a.beard.Reset()
	a.crown.Reset()
	a.horns.Reset()
	a.halo.Reset()
	a.foodPips.Reset()
	a.hasPips = false
	a.carryTimber.Reset()
	a.hasTimber = false
	a.carryCoin.Reset()
	a.hasCoin = false
	a.hungerAlert.Reset()
	a.hasHunger = false
	a.brows.Reset()
	a.hasBrows = false
	a.mouths.Reset()
	a.hasMouths = false
	a.happyEyes.Reset()
	a.hasHappyEyes = false
	a.asympRing = a.asympRing[:0]
	for i := range a.acc {
		a.acc[i] = false
	}
	for i := 0; i < ringSlots; i++ {
		a.rings[i].Reset()
		a.ringUsed[i] = false
	}
}

func (a *Arena) appendAccessory(da *drawAgent, cx, cy, r float32) {
	switch da.visual.Accessory {
	case engine.AccessoryCrest:
		a.crest.MoveTo(cx-r*0.55, cy-r*0.82)
		a.crest.LineTo(cx, cy-r*1.55)
		a.crest.LineTo(cx+r*0.55, cy-r*0.82)
		a.crest.Close()
		a.acc[engine.AccessoryCrest] = true
	case engine.AccessoryHalo:
		appendCircle(&a.halo, cx, cy-r*1.18, r*0.62)
		a.acc[engine.AccessoryHalo] = true
	case engine.AccessoryBeard:
		a.beard.MoveTo(cx-r*0.62, cy+r*0.16)
		a.beard.QuadTo(cx, cy+r*1.02, cx+r*0.62, cy+r*0.16)
		a.beard.QuadTo(cx, cy+r*0.5, cx-r*0.62, cy+r*0.16)
		a.beard.Close()
		a.acc[engine.AccessoryBeard] = true
	case engine.AccessoryCrown:
		for i := -1; i <= 1; i++ {
			x := cx + float32(i)*r*0.38
			a.crown.MoveTo(x-r*0.16, cy-r*0.9)
			a.crown.LineTo(x, cy-r*1.35)
			a.crown.LineTo(x+r*0.16, cy-r*0.9)
			a.crown.Close()
		}
		a.acc[engine.AccessoryCrown] = true
	case engine.AccessoryHorns:
		a.horns.MoveTo(cx-r*0.55, cy-r*0.75)
		a.horns.LineTo(cx-r*0.85, cy-r*1.4)
		a.horns.MoveTo(cx+r*0.55, cy-r*0.75)
		a.horns.LineTo(cx+r*0.85, cy-r*1.4)
		a.acc[engine.AccessoryHorns] = true
	}
}

func ringColor(th *Theme, ring engine.StatusRing) color.RGBA {
	switch ring {
	case engine.RingInfected:
		return th.Role(engine.RoleAlert)
	case engine.RingQuarantine:
		return th.Role(engine.RoleYellow)
	case engine.RingExposed:
		return th.Role(engine.RoleSecondary)
	case engine.RingRecovered:
		return th.Role(engine.RoleTertiary)
	default:
		return th.Accent
	}
}

func blobDiegeticCues(modID engine.ModuleID, a *engine.Agent) (foodPips int, carryTimber, carryCoin, hungry bool) {
	if a == nil || !a.Alive {
		return 0, false, false, false
	}
	if modID == engine.ModuleNatural || modID == engine.ModuleSandbox || modID == engine.ModuleSociety || modID == engine.ModuleHawkDove {
		if a.Food >= 2 {
			foodPips = 2
		} else if a.Food >= 1 {
			foodPips = 1
		}
	}
	if modID == engine.ModuleSociety {
		carryTimber = a.Kind == 1 && a.Surplus >= 1.0
		carryCoin = a.Kind == 2 && a.Wealth >= 6
	}
	if a.Energy > 0 && a.Energy < 22 && (modID == engine.ModuleNatural || modID == engine.ModuleSociety || modID == engine.ModuleSandbox || modID == engine.ModuleHawkDove) {
		hungry = true
	}
	return foodPips, carryTimber, carryCoin, hungry
}

func appendCircle(p *vector.Path, cx, cy, r float32) {
	const k = 0.5522847498307936
	p.MoveTo(cx+r, cy)
	p.CubicTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubicTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubicTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	p.CubicTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.Close()
}

func appendBody(p *vector.Path, cx, cy, r float32) {
	p.MoveTo(cx-r, cy)
	p.CubicTo(cx-r, cy-r*1.25, cx+r, cy-r*1.25, cx+r, cy)
	p.CubicTo(cx+r, cy+r*0.52, cx-r, cy+r*0.52, cx-r, cy)
	p.Close()
}

func lessAgent(a, b drawAgent) bool {
	da := a.a.X + a.a.Y
	db := b.a.X + b.a.Y
	if da != db {
		return da < db
	}
	return a.a.ID < b.a.ID
}

// WorldBadgeLimit returns the maximum number of ambient world event badges to
// render at the given simulation speed multiplier.
func WorldBadgeLimit(speed float64) int {
	switch {
	case speed <= 1.0:
		return 6
	case speed <= 2.0:
		return 3
	default:
		return 0
	}
}

// IsAmbientEvent reports whether an event is informative enough to display as an
// ambient floating badge when not hovered or selected.
func IsAmbientEvent(e engine.Event) bool {
	switch e.Kind {
	case engine.EventContest, engine.EventTrade, engine.EventCall, engine.EventFled,
		engine.EventMutated, engine.EventReproduced, engine.EventInfected, engine.EventRecovered:
		return true
	default:
		return false
	}
}

func badgesOverlap(a, b image.Rectangle) bool {
	const margin = 4
	padded := image.Rect(a.Min.X-margin, a.Min.Y-margin, a.Max.X+margin, a.Max.Y+margin)
	return padded.Overlaps(b)
}

// DrawEvents renders floating badges for selected/hovered agent events plus
// speed-throttled, non-overlapping ambient world events.
func DrawEvents(dst *ebiten.Image, th *Theme, txt *Text, cam Camera, w *engine.World, selectedID, hoverID int, speed float64, showWorldBadges bool) {
	type badgePick struct {
		idx      int
		priority bool
	}
	var picks [10]badgePick
	chosen := picks[:0]
	var used [10]int
	usedLen := 0

	// Pass A: selected or hovered agent events (up to 2 text pills).
	for i := len(w.Events) - 1; i >= 0 && len(chosen) < 2; i-- {
		e := &w.Events[i]
		selectedMatch := selectedID > 0 && e.TargetID == selectedID
		hoverMatch := hoverID > 0 && e.TargetID == hoverID
		if !selectedMatch && !hoverMatch {
			continue
		}
		if EventLabel(*e) == "" {
			continue
		}
		chosen = append(chosen, badgePick{idx: i, priority: true})
		used[usedLen] = i
		usedLen++
	}

	// Pass B: ambient world events throttled by speed, rendered as iconic cues.
	ambientCap := 0
	if showWorldBadges {
		ambientCap = WorldBadgeLimit(speed)
	}
	ambientAdded := 0
	for i := len(w.Events) - 1; i >= 0 && ambientAdded < ambientCap; i-- {
		e := &w.Events[i]
		if !IsAmbientEvent(*e) || EventCueKind(*e) == CueNone {
			continue
		}
		dup := false
		for k := 0; k < usedLen; k++ {
			if used[k] == i {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		chosen = append(chosen, badgePick{idx: i, priority: false})
		ambientAdded++
	}

	var placedBuf [10]image.Rectangle
	placed := placedBuf[:0]
	for j := 0; j < len(chosen); j++ {
		pick := chosen[j]
		e := &w.Events[pick.idx]
		ttl := e.TTL
		if ttl <= 0 {
			ttl = 60
		}
		age := w.Tick - e.StartTick
		if age < 0 {
			age = 0
		}
		fade := 1 - float64(age)/float64(ttl)
		if fade <= 0 {
			continue
		}
		wx, wy := e.X, e.Y
		if e.HasLink {
			if e.Outcome == engine.OutcomeInfect {
				wx, wy = e.X2, e.Y2
			} else {
				wx, wy = (e.X+e.X2)/2, (e.Y+e.Y2)/2
			}
		}
		sx, sy := cam.WorldToScreen(wx, wy)
		sy -= float64(age) * BadgeRise
		clr := eventColor(th, *e)
		if !pick.priority {
			cue := EventCueKind(*e)
			const cueSize = float32(17)
			cx := float32(sx)
			cy := float32(sy) - 24
			cueRect := image.Rect(int(cx-cueSize/2), int(cy-cueSize/2), int(cx+cueSize/2), int(cy+cueSize/2))
			collides := false
			for k := range placed {
				if badgesOverlap(placed[k], cueRect) {
					collides = true
					break
				}
			}
			if collides {
				continue
			}
			placed = append(placed, cueRect)
			drawEventCue(dst, th, txt, cx, cy, cue, clr, fade)
			continue
		}
		label := EventLabel(*e)
		if label == "" {
			continue
		}
		size := 10.0
		tw, _ := txt.Measure(label, size, true, false)
		pillW := float32(tw) + 12
		pillH := float32(17)
		px := float32(sx) - pillW/2
		py := float32(sy) - 26
		pillRect := image.Rect(int(px), int(py), int(px+pillW), int(py+pillH))
		for adjusted := 0; adjusted < 3; adjusted++ {
			collides := false
			for k := range placed {
				if badgesOverlap(placed[k], pillRect) {
					collides = true
					break
				}
			}
			if !collides {
				break
			}
			py -= pillH + 3
			pillRect = image.Rect(int(px), int(py), int(px+pillW), int(py+pillH))
		}
		placed = append(placed, pillRect)
		bg := WithAlpha(th.Panel, uint8(0xD8*fade))
		fg := WithAlpha(clr, uint8(0xFF*fade))
		FillRoundRect(dst, px, py, pillW, pillH, 7, bg)
		StrokeRoundRect(dst, px, py, pillW, pillH, 7, 1, WithAlpha(clr, uint8(0x98*fade)))
		txt.DrawCentered(dst, label, float64(px)+float64(pillW)/2, float64(py)+3, size, fg, true, false)
	}
}

func floatString(v float64, digits int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	scale := math.Pow10(digits)
	n := int64(math.Round(v * scale))
	whole := n / int64(scale)
	frac := n % int64(scale)
	out := itoa(whole)
	if digits > 0 {
		fracStr := itoa(frac)
		for len(fracStr) < digits {
			fracStr = "0" + fracStr
		}
		out += "." + fracStr
	}
	if neg {
		out = "-" + out
	}
	return out
}
