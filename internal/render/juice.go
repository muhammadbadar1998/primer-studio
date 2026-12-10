package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// ScreenShake produces decaying camera offset kicks from trauma bursts.
type ScreenShake struct {
	Intensity float64
	trauma    float64
	phase     float64
}

// Add injects trauma in [0, 1] for camera kick.
func (s *ScreenShake) Add(amount float64) {
	if amount <= 0 {
		return
	}
	s.trauma += amount
	if s.trauma > 1 {
		s.trauma = 1
	}
}

// Update advances trauma decay and returns the current screen-space shake offset.
func (s *ScreenShake) Update(dt float64) (ox, oy float64) {
	if s.trauma <= 0.001 || s.Intensity <= 0 {
		if dt > 0 {
			s.trauma = 0
		}
		return 0, 0
	}
	amp := s.trauma * s.trauma * 7.5 * s.Intensity
	ox = math.Sin(s.phase*47.0) * amp
	oy = math.Cos(s.phase*61.0) * amp * 0.72
	if dt > 0 {
		s.phase += dt
		s.trauma = math.Max(0, s.trauma-dt*2.8)
	}
	return ox, oy
}

type lightningStrike struct {
	active bool
	wx, wy float64
	age    float64
	life   float64
	seed   uint32
}

type scorchMark struct {
	active bool
	wx, wy float64
	age    float64
	life   float64
}

// ZapVisuals manages pooled sky-to-ground lightning bolts and board scorch decals
// with zero per-frame heap allocations.
type ZapVisuals struct {
	bolts       [8]lightningStrike
	boltCursor  int
	scorches    [16]scorchMark
	scorchCur   int
	strikeCount uint32
}

// AddStrike records a new sky-to-ground bolt and scorch mark at world (wx, wy).
func (z *ZapVisuals) AddStrike(wx, wy float64) {
	z.strikeCount++
	b := &z.bolts[z.boltCursor]
	*b = lightningStrike{
		active: true,
		wx:     wx,
		wy:     wy,
		life:   0.28,
		seed:   z.strikeCount*0x9E3779B1 + 17,
	}
	z.boltCursor = (z.boltCursor + 1) % len(z.bolts)

	s := &z.scorches[z.scorchCur]
	*s = scorchMark{
		active: true,
		wx:     wx,
		wy:     wy,
		life:   5.5,
	}
	z.scorchCur = (z.scorchCur + 1) % len(z.scorches)
}

// Update advances and expires lightning bolts and scorch decals.
func (z *ZapVisuals) Update(dt float64) {
	if dt <= 0 {
		return
	}
	for i := range z.bolts {
		b := &z.bolts[i]
		if !b.active {
			continue
		}
		b.age += dt
		if b.age >= b.life {
			b.active = false
		}
	}
	for i := range z.scorches {
		s := &z.scorches[i]
		if !s.active {
			continue
		}
		s.age += dt
		if s.age >= s.life {
			s.active = false
		}
	}
}

// DrawScorches renders fading isometric scorch ellipses directly onto the tabletop.
func (z *ZapVisuals) DrawScorches(dst *ebiten.Image, th *Theme, cam Camera) {
	if th == nil {
		return
	}
	base := th.Role(engine.RoleCharcoal)
	rx, ry := cam.WorldCircleRadii(18)
	if rx < 5 {
		rx, ry = 5, 3
	}
	for i := range z.scorches {
		s := &z.scorches[i]
		if !s.active {
			continue
		}
		fade := clamp(1.0-s.age/math.Max(s.life, 1e-4), 0, 1)
		a := uint8(0x6C * fade)
		if a < 4 {
			continue
		}
		sx, sy := cam.WorldToScreen(s.wx, s.wy)
		FillEllipse(dst, float32(sx), float32(sy), float32(rx), float32(ry), WithAlpha(base, a))
		FillEllipse(dst, float32(sx), float32(sy), float32(rx*0.52), float32(ry*0.52), WithAlpha(th.Role(engine.RoleAlert), uint8(0x30*fade)))
	}
}

// DrawBolts renders active jagged sky-to-ground lightning bolts and impact flashes.
func (z *ZapVisuals) DrawBolts(dst *ebiten.Image, th *Theme, cam Camera) {
	if th == nil {
		return
	}
	gold := th.Role(engine.RoleYellow)
	white := color.RGBA{0xFF, 0xFF, 0xF4, 0xFF}
	for i := range z.bolts {
		b := &z.bolts[i]
		if !b.active {
			continue
		}
		t := clamp(b.age/math.Max(b.life, 1e-4), 0, 1)
		fade := 1.0 - t
		gx, gy := cam.WorldToScreen(b.wx, b.wy)
		skyH := 170.0 * math.Max(0.65, cam.Zoom)

		var pts [6][2]float32
		pts[0] = [2]float32{float32(gx), float32(gy - skyH)}
		pts[5] = [2]float32{float32(gx), float32(gy)}
		h := b.seed
		for k := 1; k < 5; k++ {
			h = h*1664525 + 1013904223
			frac := float64(k) / 5.0
			jitter := (float64((h>>16)&0xFF)/127.5 - 1.0) * 18.0 * math.Max(0.6, cam.Zoom)
			pts[k] = [2]float32{float32(gx + jitter), float32(gy - skyH*(1.0-frac))}
		}

		outerClr := WithAlpha(gold, uint8(0xD8*fade))
		innerClr := WithAlpha(white, uint8(0xFF*fade))
		for k := 0; k < 5; k++ {
			vector.StrokeLine(dst, pts[k][0], pts[k][1], pts[k+1][0], pts[k+1][1], float32(5.0*fade+1.5), outerClr, true)
			vector.StrokeLine(dst, pts[k][0], pts[k][1], pts[k+1][0], pts[k+1][1], float32(2.2*fade+0.6), innerClr, true)
		}
		rx, ry := cam.WorldCircleRadii(12.0 + 22.0*t)
		StrokeEllipse(dst, float32(gx), float32(gy), float32(rx), float32(ry), 2.0, outerClr)
	}
}
