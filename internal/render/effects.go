package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const effectRingSize = 48

// Effects draws short, batched rings for eating, reproduction, contests,
// infection, death, and other actions so state changes do not pop abruptly.
type Effects struct {
	ring   *ebiten.Image
	op     ebiten.DrawImageOptions
	chosen []int
}

func (e *Effects) Draw(dst *ebiten.Image, th *Theme, cam Camera, w *engine.World) {
	if e.ring == nil {
		e.ring = ebiten.NewImage(effectRingSize, effectRingSize)
		vector.StrokeCircle(e.ring, effectRingSize/2, effectRingSize/2, 16, 3, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, true)
	}
	const limit = 16
	chosen := e.chosen[:0]
	for i := len(w.Events) - 1; i >= 0 && len(chosen) < limit; i-- {
		ev := &w.Events[i]
		if effectStyle(ev.Kind, th) == nil {
			continue
		}
		chosen = append(chosen, i)
	}
	e.chosen = chosen
	for j := len(chosen) - 1; j >= 0; j-- {
		ev := &w.Events[chosen[j]]
		style := effectStyle(ev.Kind, th)
		if style == nil {
			continue
		}
		age := w.Tick - ev.StartTick
		if age < 0 || age >= ev.TTL {
			continue
		}
		t := float64(age) / float64(ev.TTL)
		sx, sy := cam.WorldToScreen(ev.X, ev.Y)
		alpha := uint8((1 - t) * 155 * style.fade)
		radius := style.base + style.grow*t
		e.drawRing(dst, sx, sy, radius, WithAlpha(style.clr, alpha))
		if ev.Kind == engine.EventReproduced {
			t2 := t - 0.28
			if t2 > 0 {
				alpha2 := uint8((1 - t2) * 150)
				e.drawRing(dst, sx, sy, style.base*0.7+style.grow*t2, WithAlpha(style.clr, alpha2))
			}
		}
	}
}

type effectStyleData struct {
	clr        color.RGBA
	base, grow float64
	fade       float64
}

func effectStyle(kind engine.EventKind, th *Theme) *effectStyleData {
	switch kind {
	case engine.EventFood:
		return &effectStyleData{th.Role(engine.RoleTertiary), 2, 6, 0.8}
	case engine.EventReproduced:
		return &effectStyleData{th.Role(engine.RolePrimary), 5, 14, 1.0}
	case engine.EventWarned, engine.EventCall:
		return &effectStyleData{th.Role(engine.RoleYellow), 4, 10, 0.8}
	case engine.EventInfected:
		return &effectStyleData{th.Role(engine.RoleAlert), 4, 12, 0.9}
	case engine.EventRecovered:
		return &effectStyleData{th.Role(engine.RoleTertiary), 4, 12, 0.9}
	case engine.EventDied:
		return &effectStyleData{th.Role(engine.RoleNeutral), 2, 3, 0.4}
	default:
		return nil
	}
}

func (e *Effects) drawRing(dst *ebiten.Image, sx, sy, radius float64, clr color.RGBA) {
	scale := radius / 16
	e.op.GeoM.Reset()
	e.op.ColorScale.Reset()
	e.op.Filter = ebiten.FilterLinear
	e.op.ColorScale.ScaleWithColor(clr)
	e.op.GeoM.Scale(scale, scale)
	e.op.GeoM.Translate(sx-effectRingSize/2*scale, sy-effectRingSize/2*scale)
	dst.DrawImage(e.ring, &e.op)
}
