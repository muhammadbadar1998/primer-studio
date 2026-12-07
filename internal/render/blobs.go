package render

import (
	"image/color"
	"math"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

type drawAgent struct {
	a      *engine.Agent
	sx, sy float32
	radius float32
	visual engine.AgentVisual
}

// Arena renders agent blobs from a small sprite set, plus batching for
// accessories and status rings. Sprites keep per-agent vertex counts tiny.
type Arena struct {
	order []drawAgent

	sprites     [roleSlots]*ebiten.Image
	spriteTheme *Theme

	crest vector.Path
	beard vector.Path
	crown vector.Path
	horns vector.Path
	halo  vector.Path
	acc   [6]bool

	rings    [ringSlots]vector.Path
	ringUsed [ringSlots]bool

	smooth      map[int]smoothPos
	smoothFrame int
	lastCam     Camera
	lastTick    int
	lastDraw    time.Time
}

type smoothPos struct {
	x, y     float32
	frame    int
	spawnAge float64
}

const (
	roleSlots     = 9
	ringSlots     = 6
	spriteSize    = 64
	spriteRadius  = 24
	spriteCenterY = 34
)

// DrawAgents renders every live agent sorted by world Y then ID.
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
	tickJump := a.lastTick != 0 && (w.Tick < a.lastTick || w.Tick-a.lastTick > 10)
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

	order := a.order[:0]
	for i := range w.Agents {
		agent := &w.Agents[i]
		if !agent.Alive {
			continue
		}
		sx, sy := cam.WorldToScreen(agent.X, agent.Y)
		px, py := float32(sx), float32(sy)
		spawnAge := 0.0
		if prev, ok := a.smooth[agent.ID]; ok {
			spawnAge = prev.spawnAge + dt
			if spawnAge > 0.6 {
				spawnAge = 0.6
			}
			if alpha < 1 && math.Hypot(float64(px-prev.x), float64(py-prev.y)) <= 80 {
				px = prev.x + (px-prev.x)*float32(alpha)
				py = prev.y + (py-prev.y)*float32(alpha)
			}
		}
		a.smooth[agent.ID] = smoothPos{x: px, y: py, frame: a.smoothFrame, spawnAge: spawnAge}
		radius := float32((5.2 + agent.Size*5.2) * cam.Zoom)
		if radius < 5.0 {
			radius = 5.0
		}
		if spawnAge < 0.5 {
			radius *= float32(0.45 + 1.1*spawnAge)
		}
		order = append(order, drawAgent{
			a:      agent,
			sx:     px,
			sy:     py,
			radius: radius,
			visual: m.Visual(w, agent),
		})
	}
	sort.Slice(order, func(i, j int) bool { return lessAgent(order[i], order[j]) })
	a.order = order

	a.resetEffects()
	for i := range order {
		da := &order[i]
		if da.visual.Alpha <= 0.02 {
			continue
		}
		cx := da.sx
		cy := da.sy
		r := da.radius

		role := int(da.visual.Role)
		if role < 0 || role >= roleSlots {
			role = 0
		}
		scale := float64(r) / spriteRadius
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		if da.visual.Alpha < 0.99 {
			op.ColorScale.ScaleAlpha(da.visual.Alpha)
		}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(cx)-spriteSize/2*scale, float64(cy)-spriteCenterY*scale)
		dst.DrawImage(a.sprites[role], op)

		a.appendAccessory(da, cx, cy, r)

		ring := da.visual.Ring
		if da.a.ID == selectedID {
			ring = engine.RingSelected
		}
		if ring != engine.RingNone && ring != engine.RingSelected {
			idx := int(ring)
			if idx > 0 && idx < ringSlots {
				appendCircle(&a.rings[idx], da.sx, da.sy, r+2.4)
				a.ringUsed[idx] = true
			}
		}
	}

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
	for idx := 1; idx < ringSlots; idx++ {
		if !a.ringUsed[idx] {
			continue
		}
		vector.StrokePath(dst, &a.rings[idx], &vector.StrokeOptions{Width: 1.6, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(ringColor(th, engine.StatusRing(idx)))})
	}

	for i := range order {
		da := &order[i]
		isSelected := da.a.ID == selectedID
		isHover := da.a.ID == hoverID
		if isSelected {
			DashedCircle(dst, da.sx, da.sy, da.radius+4.9, 1.8, th.Accent, 14)
		} else if isHover {
			vector.StrokeCircle(dst, da.sx, da.sy, da.radius+3.4, 1.2, WithAlpha(th.Accent, 0xB0), true)
		}
		if showSense && (isSelected || isHover) {
			r := float32(da.a.Sense * cam.Zoom)
			vector.StrokeCircle(dst, da.sx, da.sy-da.radius*0.2, r, 1, WithAlpha(th.Role(engine.RoleSky), 0x70), true)
		}
		if isSelected || isHover {
			label := da.visual.Label
			if label == "" {
				label = "#" + itoa(int64(da.a.ID))
			}
			wpx, _ := txt.Measure(label, 12, true, false)
			px := da.sx - float32(wpx)/2 - 6
			py := da.sy - da.radius - 26
			FillRoundRect(dst, px, py, float32(wpx)+12, 20, 6, WithAlpha(th.Panel, 0xE8))
			StrokeRoundRect(dst, px, py, float32(wpx)+12, 20, 6, 1, WithAlpha(th.Border, 0xD0))
			txt.DrawCentered(dst, label, float64(da.sx), float64(py)+4, 12, th.Text, true, false)
		}
	}
}

func (a *Arena) ensureSprites(th *Theme) {
	if a.spriteTheme == th && a.sprites[0] != nil {
		return
	}
	a.spriteTheme = th
	for role := 0; role < roleSlots; role++ {
		a.sprites[role] = buildBlobSprite(th, engine.Role(role))
	}
}

func buildBlobSprite(th *Theme, role engine.Role) *ebiten.Image {
	img := ebiten.NewImage(spriteSize, spriteSize)
	body := th.Role(role)
	drawRoleSilhouette(img, th, role)
	var p vector.Path
	appendBody(&p, 32, spriteCenterY, spriteRadius)
	vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(body)})
	vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 1, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(body, 0.72))})
	vector.FillCircle(img, 32-spriteRadius*0.32, spriteCenterY-spriteRadius*0.42, spriteRadius*0.34, WithAlpha(shade(body, 1.28), 0x9A), true)
	eyeR := float32(spriteRadius) * 0.24
	eyeY := float32(spriteCenterY) - spriteRadius*0.12
	eyeDX := float32(spriteRadius) * 0.36
	white := color.RGBA{0xFA, 0xFB, 0xFC, 0xFF}
	pupil := th.Role(engine.RoleCharcoal)
	for _, sign := range []float32{-1, 1} {
		ex := 32 + sign*eyeDX
		vector.FillCircle(img, ex, eyeY, eyeR, white, true)
		vector.FillCircle(img, ex, eyeY, eyeR*0.5, pupil, true)
	}
	drawRoleMarker(img, role, 32, float32(spriteCenterY)-spriteRadius*0.60, spriteRadius*0.30)
	return img
}

// drawRoleSilhouette adds a protruding shape behind the body so different
// agent roles read differently even for color-blind players.
func drawRoleSilhouette(img *ebiten.Image, th *Theme, role engine.Role) {
	var p vector.Path
	switch role {
	case engine.RoleSecondary:
		vector.FillCircle(img, 21, 9, 5, th.Role(engine.RoleSecondary), true)
		vector.FillCircle(img, 43, 9, 5, th.Role(engine.RoleSecondary), true)
	case engine.RoleTertiary:
		p.MoveTo(28, 10)
		p.QuadTo(19, 3, 24, -1)
		p.QuadTo(31, 2, 30, 10)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.Role(engine.RoleTertiary), 1.18))})
		p.Reset()
		p.MoveTo(36, 10)
		p.QuadTo(45, 3, 40, -1)
		p.QuadTo(33, 2, 34, 10)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.Role(engine.RoleTertiary), 0.92))})
	case engine.RoleSky:
		vector.FillCircle(img, 13, 35, 8, WithAlpha(th.Role(engine.RoleSky), 0xD0), true)
		vector.FillCircle(img, 51, 35, 8, WithAlpha(shade(th.Role(engine.RoleSky), 0.9), 0xD0), true)
	case engine.RoleYellow:
		for i := -1; i <= 1; i++ {
			x := float32(32 + i*8)
			p.MoveTo(x-4, 10)
			p.LineTo(x, -2)
			p.LineTo(x+4, 10)
			p.Close()
			vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
		}
	case engine.RolePurple:
		vector.StrokeLine(img, 25, 12, 20, -1, 3, th.Role(engine.RolePurple), true)
		vector.StrokeLine(img, 39, 12, 44, -1, 3, th.Role(engine.RolePurple), true)
	case engine.RoleNeutral:
		vector.FillRect(img, 15, 27, 5, 12, th.Role(engine.RoleNeutral), true)
		vector.FillRect(img, 44, 27, 5, 12, th.Role(engine.RoleNeutral), true)
	case engine.RoleCharcoal:
		vector.FillCircle(img, 32, 8, 9, th.Role(engine.RoleCharcoal), true)
	}
}

// drawRoleMarker stamps a small shape on the forehead so agent roles remain
// distinguishable even for color-blind players or tiny zoom levels.
func drawRoleMarker(img *ebiten.Image, role engine.Role, x, y, s float32) {
	white := color.RGBA{0xF7, 0xFA, 0xFC, 0xF2}
	vector.FillCircle(img, x, y, s*0.86, color.RGBA{0x08, 0x0B, 0x10, 0x90}, true)
	var p vector.Path
	switch role {
	case engine.RolePrimary:
		vector.FillCircle(img, x, y, s*0.42, white, true)
	case engine.RoleSecondary:
		vector.FillRect(img, x-s*0.5, y-s*0.5, s, s, white, true)
	case engine.RoleTertiary:
		p.MoveTo(x, y-s*0.65)
		p.LineTo(x+s*0.6, y+s*0.45)
		p.LineTo(x-s*0.6, y+s*0.45)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(white)})
	case engine.RoleAlert:
		vector.StrokeLine(img, x-s*0.7, y+s*0.3, x, y-s*0.55, 1.6, white, true)
		vector.StrokeLine(img, x, y-s*0.55, x+s*0.7, y+s*0.3, 1.6, white, true)
	case engine.RoleSky:
		p.MoveTo(x-s*0.75, y+s*0.2)
		p.QuadTo(x, y-s*0.9, x+s*0.75, y+s*0.2)
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 1.5}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(white)})
	case engine.RoleYellow:
		p.MoveTo(x, y-s*0.7)
		p.LineTo(x+s*0.55, y)
		p.LineTo(x, y+s*0.7)
		p.LineTo(x-s*0.55, y)
		p.Close()
		vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(white)})
	case engine.RolePurple:
		vector.StrokeCircle(img, x, y, s*0.58, 1.4, white, true)
	case engine.RoleNeutral:
		vector.FillRect(img, x-s*0.7, y-s*0.2, s*1.4, s*0.4, white, true)
	case engine.RoleCharcoal:
		vector.StrokeLine(img, x-s*0.55, y-s*0.55, x+s*0.55, y+s*0.55, 1.5, white, true)
		vector.StrokeLine(img, x+s*0.55, y-s*0.55, x-s*0.55, y+s*0.55, 1.5, white, true)
	}
}

func (a *Arena) resetEffects() {
	a.crest.Reset()
	a.beard.Reset()
	a.crown.Reset()
	a.horns.Reset()
	a.halo.Reset()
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
	if a.a.Y != b.a.Y {
		return a.a.Y < b.a.Y
	}
	return a.a.ID < b.a.ID
}

// DrawEvents renders a small set of floating badges for recent world events.
// Routine food events are only shown for the selected or hovered agent.
func DrawEvents(dst *ebiten.Image, th *Theme, txt *Text, cam Camera, w *engine.World, selectedID, hoverID int) {
	const limit = 6
	chosen := make([]int, 0, limit)
	for i := len(w.Events) - 1; i >= 0 && len(chosen) < limit; i-- {
		e := &w.Events[i]
		selectedMatch := selectedID > 0 && e.TargetID == selectedID
		hoverMatch := hoverID > 0 && e.TargetID == hoverID
		if !selectedMatch && !hoverMatch {
			continue
		}
		if EventLabel(*e) == "" {
			continue
		}
		chosen = append(chosen, i)
	}
	for j := len(chosen) - 1; j >= 0; j-- {
		e := &w.Events[chosen[j]]
		label := EventLabel(*e)
		if label == "" {
			continue
		}
		age := w.Tick - e.StartTick
		if age < 0 {
			age = 0
		}
		fade := 1 - float64(age)/float64(e.TTL)
		if fade <= 0 {
			continue
		}
		sx, sy := cam.WorldToScreen(e.X, e.Y)
		sy -= float64(age) * BadgeRise
		clr := eventColor(th, e.Kind)
		size := 10.0
		tw, _ := txt.Measure(label, size, true, false)
		pillW := float32(tw) + 12
		pillH := float32(17)
		px := float32(sx) - pillW/2
		py := float32(sy) - 26
		bg := WithAlpha(th.Panel, uint8(0xD0*fade))
		fg := WithAlpha(clr, uint8(0xFF*fade))
		FillRoundRect(dst, px, py, pillW, pillH, 7, bg)
		StrokeRoundRect(dst, px, py, pillW, pillH, 7, 1, WithAlpha(clr, uint8(0x90*fade)))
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
