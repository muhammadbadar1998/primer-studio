package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const effectRingSize = 48

// Effects draws short, batched rings, interaction links, clash marks, and sonar
// waves for eating, reproduction, contests, trades, warnings, and infection.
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
	const limit = 32
	chosen := e.chosen[:0]
	for i := len(w.Events) - 1; i >= 0 && len(chosen) < limit; i-- {
		ev := &w.Events[i]
		if effectStyle(*ev, th) == nil && !ev.HasLink && ev.Kind != engine.EventCall {
			continue
		}
		chosen = append(chosen, i)
	}
	e.chosen = chosen
	for j := len(chosen) - 1; j >= 0; j-- {
		ev := &w.Events[chosen[j]]
		ttl := ev.TTL
		if ttl <= 0 {
			ttl = 60
		}
		age := w.Tick - ev.StartTick
		if age < 0 || age >= ttl {
			continue
		}
		t := float64(age) / float64(ttl)
		style := effectStyle(*ev, th)
		if ev.Kind == engine.EventCall && ev.Radius > 0 {
			sx, sy := cam.WorldToScreen(ev.X, ev.Y)
			rx64, ry64 := cam.WorldCircleRadii(ev.Radius * t)
			alpha := uint8((1 - t) * 190)
			clr := th.Role(engine.RoleYellow)
			if rx64 > 1 && ry64 > 1 {
				StrokeEllipse(dst, float32(sx), float32(sy), float32(rx64), float32(ry64), 1.8, WithAlpha(clr, alpha))
			}
		}
		if ev.HasLink {
			e.drawLinkEffect(dst, th, cam, *ev, style, t)
			continue
		}
		if style == nil {
			continue
		}
		sx, sy := cam.WorldToScreen(ev.X, ev.Y)
		alpha := uint8((1 - t) * 155 * style.fade)
		radius := style.base + style.grow*t
		e.drawRing(dst, sx, sy, radius, WithAlpha(style.clr, alpha))
		if ev.Kind == engine.EventReproduced || ev.Kind == engine.EventMutated {
			t2 := t - 0.28
			if t2 > 0 {
				alpha2 := uint8((1 - t2) * 150)
				e.drawRing(dst, sx, sy, style.base*0.7+style.grow*t2, WithAlpha(style.clr, alpha2))
			}
		}
	}
}

func (e *Effects) drawLinkEffect(dst *ebiten.Image, th *Theme, cam Camera, ev engine.Event, style *effectStyleData, t float64) {
	clr := eventColor(th, ev)
	if style != nil {
		clr = style.clr
	}
	fade := 1 - t
	sx0, sy0 := cam.WorldToScreen(ev.X, ev.Y)
	sx1, sy1 := cam.WorldToScreen(ev.X2, ev.Y2)
	mx, my := (sx0+sx1)/2, (sy0+sy1)/2

	switch ev.Outcome {
	case engine.OutcomeFight, engine.OutcomeDefectMutual:
		lineClr := WithAlpha(clr, uint8(190*fade))
		vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 2.2, lineClr, true)
		arm := float32(4.0 + 4.0*t)
		drawCrossMark(dst, float32(mx), float32(my), arm, 2.0, WithAlpha(clr, uint8(230*fade)))
		e.drawRing(dst, mx, my, 4+10*t, WithAlpha(clr, uint8(160*fade)))
	case engine.OutcomeSteal, engine.OutcomeDominated, engine.OutcomeInfect:
		lineClr := WithAlpha(clr, uint8(160*fade))
		vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 1.8, lineClr, true)
		px := sx0 + (sx1-sx0)*t
		py := sy0 + (sy1-sy0)*t
		vector.FillCircle(dst, float32(px), float32(py), 3.4, WithAlpha(clr, uint8(240*fade)), true)
		e.drawRing(dst, sx1, sy1, 3+9*t, WithAlpha(clr, uint8(165*fade)))
	case engine.OutcomeShare, engine.OutcomeCoopMutual, engine.OutcomeTradeDeal:
		lineClr := WithAlpha(clr, uint8(170*fade))
		vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 1.8, lineClr, true)
		vector.FillCircle(dst, float32(mx), float32(my), float32(2.6+1.8*(1-t)), WithAlpha(clr, uint8(220*fade)), true)
		e.drawRing(dst, mx, my, 3+8*t, WithAlpha(clr, uint8(140*fade)))
	case engine.OutcomeCoopBetrayed:
		lineClr := WithAlpha(clr, uint8(175*fade))
		vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 1.8, lineClr, true)
		e.drawRing(dst, mx, my, 4+11*t, WithAlpha(clr, uint8(180*fade)))
	case engine.OutcomeNoDeal:
		drawCrossMark(dst, float32(mx), float32(my), 3.5, 1.6, WithAlpha(th.Role(engine.RoleAlert), uint8(185*fade)))
	case engine.OutcomePredation:
		vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 2.4, WithAlpha(clr, uint8(210*fade)), true)
		e.drawRing(dst, sx1, sy1, 5+13*t, WithAlpha(clr, uint8(190*fade)))
	default:
		if ev.Kind == engine.EventFled {
			dx, dy := sx0-sx1, sy0-sy1
			if dist := math.Hypot(dx, dy); dist > 1 {
				ux, uy := dx/dist, dy/dist
				vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx0+ux*18*t), float32(sy0+uy*18*t), 1.8, WithAlpha(clr, uint8(200*fade)), true)
			}
			e.drawRing(dst, sx0, sy0, 4+11*t, WithAlpha(clr, uint8(175*fade)))
		} else {
			vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 1.4, WithAlpha(clr, uint8(150*fade)), true)
		}
	}
}

func drawCrossMark(dst *ebiten.Image, cx, cy, arm, width float32, clr color.RGBA) {
	vector.StrokeLine(dst, cx-arm, cy-arm, cx+arm, cy+arm, width, clr, true)
	vector.StrokeLine(dst, cx-arm, cy+arm, cx+arm, cy-arm, width, clr, true)
}

type effectStyleData struct {
	clr        color.RGBA
	base, grow float64
	fade       float64
}

func effectStyle(ev engine.Event, th *Theme) *effectStyleData {
	clr := eventColor(th, ev)
	switch ev.Kind {
	case engine.EventFood:
		return &effectStyleData{clr, 2, 6, 0.8}
	case engine.EventReproduced:
		return &effectStyleData{clr, 5, 14, 1.0}
	case engine.EventMutated:
		return &effectStyleData{clr, 4, 13, 0.95}
	case engine.EventWarned, engine.EventCall:
		return &effectStyleData{clr, 4, 10, 0.85}
	case engine.EventFled:
		return &effectStyleData{clr, 4, 11, 0.85}
	case engine.EventContest:
		return &effectStyleData{clr, 4, 10, 0.85}
	case engine.EventTrade:
		return &effectStyleData{clr, 3, 9, 0.85}
	case engine.EventInfected:
		return &effectStyleData{clr, 4, 12, 0.9}
	case engine.EventRecovered:
		return &effectStyleData{clr, 4, 12, 0.9}
	case engine.EventDied:
		return &effectStyleData{clr, 2, 3, 0.4}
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
