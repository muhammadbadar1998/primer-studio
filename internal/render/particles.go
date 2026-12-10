package render

import (
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const (
	maxParticles    = 256
	particleDotSize = 16
	particleDotRad  = 6.0
)

// ParticleKind classifies a pooled visual micro-particle.
type ParticleKind uint8

const (
	ParticleCrumb ParticleKind = iota
	ParticleSpark
	ParticlePuff
	ParticleDust
	ParticleFootprint
)

type particle struct {
	active  bool
	kind    ParticleKind
	wx, wy  float64
	wz      float64
	vx, vy  float64
	vz      float64
	drag    float64
	gravity float64
	age     float64
	life    float64
	radius  float64
	clr     color.RGBA
	alpha   uint8
}

// ParticlePool manages a fixed-capacity pool of visual micro-particles with
// zero per-frame heap allocations.
type ParticlePool struct {
	slots       [maxParticles]particle
	activeCount int
	cursor      int
	lastEventID int
	lastTick    int
	dustTick    int
	lastDraw    time.Time
	rngState    uint64

	dot *ebiten.Image
	op  ebiten.DrawImageOptions
}

// Reset clears all active particles without deallocating storage.
func (p *ParticlePool) Reset() {
	for i := range p.slots {
		p.slots[i].active = false
	}
	p.activeCount = 0
	p.cursor = 0
}

// ActiveCount returns the number of currently live particles in the pool.
func (p *ParticlePool) ActiveCount() int {
	return p.activeCount
}

func (p *ParticlePool) nextRand() float64 {
	if p.rngState == 0 {
		p.rngState = 0x9E3779B97F4A7C15
	}
	x := p.rngState
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	p.rngState = x
	v := (x * 0x2545F4914F6CDD1D) >> 11
	return float64(v) / (1 << 53)
}

func (p *ParticlePool) randRange(lo, hi float64) float64 {
	return lo + (hi-lo)*p.nextRand()
}

func (p *ParticlePool) spawn(pt particle) {
	pt.active = true
	for n := 0; n < maxParticles; n++ {
		idx := (p.cursor + n) % maxParticles
		if !p.slots[idx].active {
			p.slots[idx] = pt
			p.cursor = (idx + 1) % maxParticles
			p.activeCount++
			return
		}
	}
	// Pool full: overwrite the oldest (highest normalized age) slot.
	bestIdx := p.cursor
	bestRatio := -1.0
	for i := 0; i < maxParticles; i++ {
		s := &p.slots[i]
		ratio := s.age / math.Max(s.life, 1e-4)
		if ratio > bestRatio {
			bestRatio = ratio
			bestIdx = i
		}
	}
	p.slots[bestIdx] = pt
	p.cursor = (bestIdx + 1) % maxParticles
}

// Update advances particle physics and optionally emits particles for new
// simulation events and fast-moving agents.
func (p *ParticlePool) Update(w *engine.World, th *Theme, dt float64, emit bool) {
	if w != nil {
		tickDelta := w.Tick - p.lastTick
		tickJump := p.lastTick != 0 && (tickDelta < 0 || tickDelta > 15)
		if tickJump || w.Tick == 0 {
			p.Reset()
			maxID := 0
			for i := range w.Events {
				if w.Events[i].ID > maxID {
					maxID = w.Events[i].ID
				}
			}
			p.lastEventID = maxID
			p.dustTick = w.Tick
		} else if emit && th != nil {
			p.emitFromEvents(w, th)
			if tickDelta > 0 && tickDelta <= 2 && w.Tick-p.dustTick >= 4 {
				p.emitDustMotes(w, th)
				p.dustTick = w.Tick
			}
		}
		p.lastTick = w.Tick
	}

	if dt <= 0 {
		return
	}
	for i := range p.slots {
		pt := &p.slots[i]
		if !pt.active {
			continue
		}
		pt.age += dt
		if pt.age >= pt.life {
			pt.active = false
			p.activeCount--
			continue
		}
		pt.wx += pt.vx * dt
		pt.wy += pt.vy * dt
		pt.wz += pt.vz * dt
		if pt.drag > 0 {
			drag := math.Max(0, 1-pt.drag*dt)
			pt.vx *= drag
			pt.vy *= drag
		}
		if pt.gravity > 0 {
			pt.vz -= pt.gravity * dt
			if pt.wz < 0 {
				pt.wz = 0
				pt.vz = -pt.vz * 0.25
			}
		}
	}
}

func (p *ParticlePool) emitFromEvents(w *engine.World, th *Theme) {
	for i := range w.Events {
		ev := &w.Events[i]
		if ev.ID <= p.lastEventID {
			continue
		}
		p.lastEventID = ev.ID
		if w.Tick-ev.StartTick > 15 {
			continue
		}
		switch ev.Kind {
		case engine.EventFood:
			p.spawnCrumbs(th, ev.X, ev.Y)
		case engine.EventReproduced, engine.EventMutated:
			p.spawnSplitPuffs(th, ev.X, ev.Y)
		}
		if isImpactEvent(*ev) {
			mx, my := ev.X, ev.Y
			if ev.HasLink {
				mx = (ev.X + ev.X2) * 0.5
				my = (ev.Y + ev.Y2) * 0.5
			}
			p.spawnSparks(th, mx, my)
		}
	}
}

func (p *ParticlePool) spawnCrumbs(th *Theme, x, y float64) {
	base := th.Role(engine.RoleTertiary)
	light := shade(base, 1.25)
	for i := 0; i < 5; i++ {
		ang := p.randRange(0, 2*math.Pi)
		spd := p.randRange(18, 46)
		clr := base
		if i%2 == 1 {
			clr = light
		}
		p.spawn(particle{
			kind:    ParticleCrumb,
			wx:      x + math.Cos(ang)*2,
			wy:      y + math.Sin(ang)*2,
			wz:      2,
			vx:      math.Cos(ang) * spd,
			vy:      math.Sin(ang) * spd,
			vz:      p.randRange(36, 70),
			drag:    2.8,
			gravity: 170,
			life:    p.randRange(0.28, 0.42),
			radius:  p.randRange(1.8, 2.7),
			clr:     clr,
			alpha:   0xEA,
		})
	}
}

func (p *ParticlePool) spawnSparks(th *Theme, x, y float64) {
	gold := th.Role(engine.RoleYellow)
	ember := th.Role(engine.RoleAlert)
	for i := 0; i < 7; i++ {
		ang := p.randRange(0, 2*math.Pi)
		spd := p.randRange(38, 86)
		clr := gold
		if i%2 == 1 {
			clr = ember
		}
		p.spawn(particle{
			kind:    ParticleSpark,
			wx:      x,
			wy:      y,
			wz:      4,
			vx:      math.Cos(ang) * spd,
			vy:      math.Sin(ang) * spd,
			vz:      p.randRange(22, 54),
			drag:    4.2,
			gravity: 130,
			life:    p.randRange(0.20, 0.34),
			radius:  p.randRange(1.7, 2.6),
			clr:     clr,
			alpha:   0xF2,
		})
	}
}

func (p *ParticlePool) spawnSplitPuffs(th *Theme, x, y float64) {
	sky := th.Role(engine.RoleSky)
	mint := th.Role(engine.RoleTertiary)
	ang := p.randRange(0, math.Pi)
	for _, sign := range []float64{-1, 1} {
		vx := math.Cos(ang) * 32 * sign
		vy := math.Sin(ang) * 32 * sign
		clr := sky
		if sign > 0 {
			clr = mint
		}
		p.spawn(particle{
			kind:    ParticlePuff,
			wx:      x + math.Cos(ang)*4*sign,
			wy:      y + math.Sin(ang)*4*sign,
			wz:      3,
			vx:      vx,
			vy:      vy,
			vz:      p.randRange(14, 26),
			drag:    3.5,
			gravity: 25,
			life:    p.randRange(0.32, 0.46),
			radius:  p.randRange(2.8, 3.8),
			clr:     clr,
			alpha:   0xCE,
		})
	}
	for i := 0; i < 2; i++ {
		wAng := p.randRange(0, 2*math.Pi)
		p.spawn(particle{
			kind:    ParticlePuff,
			wx:      x,
			wy:      y,
			wz:      5,
			vx:      math.Cos(wAng) * p.randRange(14, 26),
			vy:      math.Sin(wAng) * p.randRange(14, 26),
			vz:      p.randRange(20, 32),
			drag:    3.0,
			gravity: 18,
			life:    p.randRange(0.28, 0.40),
			radius:  p.randRange(1.9, 2.6),
			clr:     sky,
			alpha:   0xB8,
		})
	}
}

func (p *ParticlePool) emitDustMotes(w *engine.World, th *Theme) {
	dustClr := LerpColor(th.Grid, th.BoardTop, 0.35)
	emitted := 0
	for i := range w.Agents {
		if emitted >= 6 {
			break
		}
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		spd := math.Hypot(ag.VX, ag.VY)
		if spd < 1.35 {
			continue
		}
		ux, uy := ag.VX/spd, ag.VY/spd
		p.spawn(particle{
			kind:    ParticleDust,
			wx:      ag.X - ux*8 + p.randRange(-2.5, 2.5),
			wy:      ag.Y - uy*8 + p.randRange(-2.5, 2.5),
			wz:      1,
			vx:      -ux*p.randRange(6, 14) + p.randRange(-4, 4),
			vy:      -uy*p.randRange(6, 14) + p.randRange(-4, 4),
			vz:      p.randRange(6, 14),
			drag:    3.2,
			gravity: 6,
			life:    p.randRange(0.28, 0.44),
			radius:  p.randRange(1.6, 2.3),
			clr:     dustClr,
			alpha:   0x98,
		})
		p.spawn(particle{
			kind:   ParticleFootprint,
			wx:     ag.X - ux*5,
			wy:     ag.Y - uy*5,
			wz:     0,
			life:   0.60,
			radius: 1.5,
			clr:    th.Shadow,
			alpha:  0x54,
		})
		emitted++
	}
}

// Draw renders all active pooled particles in isometric screen space.
func (p *ParticlePool) Draw(dst *ebiten.Image, cam Camera) {
	if p.activeCount <= 0 {
		return
	}
	if p.dot == nil {
		p.dot = ebiten.NewImage(particleDotSize, particleDotSize)
		vector.FillCircle(p.dot, particleDotSize/2, particleDotSize/2, particleDotRad, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, true)
	}
	for i := range p.slots {
		pt := &p.slots[i]
		if !pt.active {
			continue
		}
		fade := clamp(1-pt.age/math.Max(pt.life, 1e-4), 0, 1)
		a := uint8(float64(pt.alpha) * fade)
		if a < 4 {
			continue
		}
		sx, sy := cam.WorldToScreen(pt.wx, pt.wy)
		sy -= pt.wz * cam.Zoom
		scale := clamp((pt.radius*cam.Zoom)/particleDotRad, 0.18, 2.5)
		p.op.GeoM.Reset()
		p.op.ColorScale.Reset()
		p.op.Filter = ebiten.FilterLinear
		p.op.ColorScale.ScaleWithColor(WithAlpha(pt.clr, a))
		p.op.GeoM.Scale(scale, scale)
		p.op.GeoM.Translate(sx-particleDotSize/2*scale, sy-particleDotSize/2*scale)
		dst.DrawImage(p.dot, &p.op)
	}
}

// UpdateAndDraw advances the particle pool using wall-clock frame delta and
// renders active particles when showFX is enabled.
func (p *ParticlePool) UpdateAndDraw(dst *ebiten.Image, th *Theme, cam Camera, w *engine.World, showFX bool) {
	now := time.Now()
	dt := 0.0
	if !p.lastDraw.IsZero() {
		dt = now.Sub(p.lastDraw).Seconds()
		if dt > 0.05 {
			dt = 0.05
		}
		if dt < 0 {
			dt = 0
		}
	}
	p.lastDraw = now
	p.Update(w, th, dt, showFX)
	if showFX {
		p.Draw(dst, cam)
	}
}
