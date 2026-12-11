package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// DrawOverlays renders module-supplied static geometry in world coordinates
// beneath food and agents. Labels are drawn separately via DrawOverlayLabels.
func DrawOverlays(dst *ebiten.Image, th *Theme, txt *Text, cam Camera, overlays []engine.Overlay) {
	_ = txt
	for _, o := range overlays {
		clr := th.Role(o.Color)
		switch o.Kind {
		case engine.OverlayCircle:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			rx64, ry64 := cam.WorldCircleRadii(o.Radius)
			rx := float32(math.Max(1, rx64))
			ry := float32(math.Max(1, ry64))
			FillEllipse(dst, float32(sx), float32(sy), rx, ry, WithAlpha(clr, 0x24))
			StrokeEllipse(dst, float32(sx), float32(sy), rx, ry, 1.5, WithAlpha(clr, 0x90))
		case engine.OverlayLine:
			sx0, sy0 := cam.WorldToScreen(o.X, o.Y)
			sx1, sy1 := cam.WorldToScreen(o.X2, o.Y2)
			vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 2, WithAlpha(clr, 0xC0), true)
		case engine.OverlayRect:
			drawWorldRect(dst, th, cam, o, WithAlpha(clr, 0x14), WithAlpha(clr, 0x88), 1.3)
		case engine.OverlayTree:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			cx, cy := float32(sx), float32(sy)
			scale := float32(cam.Zoom)
			FillEllipse(dst, cx, cy, 6.5*scale, 2.8*scale, WithAlpha(th.Shadow, 0x58))
			vector.StrokeLine(dst, cx, cy, cx, cy-10*scale, 2*scale, shade(clr, 0.55), true)
			vector.FillCircle(dst, cx, cy-13*scale, 5.5*scale, WithAlpha(clr, 0xE8), true)
			vector.FillCircle(dst, cx-3*scale, cy-11*scale, 3.4*scale, WithAlpha(shade(clr, 1.18), 0xC8), true)
			vector.FillCircle(dst, cx+3*scale, cy-12*scale, 3.8*scale, WithAlpha(clr, 0xC8), true)
		case engine.OverlayPlaza:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			rx64, ry64 := cam.WorldCircleRadii(o.Radius)
			rx := float32(math.Max(1, rx64))
			ry := float32(math.Max(1, ry64))
			FillEllipse(dst, float32(sx), float32(sy), rx, ry, WithAlpha(clr, 0x26))
			StrokeEllipse(dst, float32(sx), float32(sy), rx, ry, 1.5, WithAlpha(clr, 0x90))
			StrokeEllipse(dst, float32(sx), float32(sy), rx*0.65, ry*0.65, 1, WithAlpha(clr, 0x55))
			awnW := float32(clamp(12*cam.Zoom, 6, 16))
			awnH := float32(clamp(6*cam.Zoom, 3, 8))
			stallColors := [4]color.RGBA{
				th.Role(engine.RoleSecondary),
				th.Role(engine.RolePrimary),
				th.Role(engine.RoleTertiary),
				th.Role(engine.RoleAlert),
			}
			offs := [4][2]float32{{0, -ry * 0.92}, {rx * 0.92, 0}, {0, ry * 0.92}, {-rx * 0.92, 0}}
			for idx, off := range offs {
				ax := float32(sx) + off[0]
				ay := float32(sy) + off[1]
				FillEllipse(dst, ax, ay+awnH*0.6, awnW*0.62, awnH*0.42, WithAlpha(th.Shadow, 0x50))
				FillRoundRect(dst, ax-awnW/2, ay-awnH/2, awnW, awnH, 2.5, WithAlpha(stallColors[idx], 0xD8))
			}
		case engine.OverlayBridge:
			sx0, sy0 := cam.WorldToScreen(o.X, o.Y)
			sx1, sy1 := cam.WorldToScreen(o.X2, o.Y2)
			vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 8, WithAlpha(clr, 0x70), true)
			vector.StrokeLine(dst, float32(sx0), float32(sy0), float32(sx1), float32(sy1), 2, WithAlpha(clr, 0xC0), true)
		case engine.OverlayQuarantine:
			drawWorldRect(dst, th, cam, o, WithAlpha(clr, 0x18), WithAlpha(clr, 0xC0), 2)
		case engine.OverlayShelter:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			cx, cy := float32(sx), float32(sy)
			scale := float32(clamp(cam.Zoom, 0.55, 1.8))
			FillEllipse(dst, cx+1*scale, cy+3*scale, 13*scale, 6*scale, WithAlpha(th.Shadow, 0x62))
			wall := color.RGBA{0xC6, 0x9C, 0x6D, 0xFF}
			roof := clr
			if th.Dark {
				wall = color.RGBA{0x8A, 0x6D, 0x4E, 0xFF}
			}
			FillRoundRect(dst, cx-9*scale, cy-8*scale, 18*scale, 10*scale, 2*scale, wall)
			StrokeRoundRect(dst, cx-9*scale, cy-8*scale, 18*scale, 10*scale, 2*scale, 1, shade(wall, 0.7))
			var rp vector.Path
			rp.MoveTo(cx-12*scale, cy-7*scale)
			rp.LineTo(cx, cy-18*scale)
			rp.LineTo(cx+12*scale, cy-7*scale)
			rp.Close()
			vector.FillPath(dst, &rp, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(roof)})
			vector.StrokePath(dst, &rp, &vector.StrokeOptions{Width: 1.2, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(roof, 0.7))})
			vector.FillRect(dst, cx-2.5*scale, cy-4*scale, 5*scale, 6*scale, shade(wall, 0.52), true)
		case engine.OverlayGranary:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			cx, cy := float32(sx), float32(sy)
			scale := float32(clamp(cam.Zoom, 0.55, 1.8))
			FillEllipse(dst, cx+1*scale, cy+3*scale, 12*scale, 5.5*scale, WithAlpha(th.Shadow, 0x62))
			silo := color.RGBA{0xD6, 0xB8, 0x88, 0xFF}
			if th.Dark {
				silo = color.RGBA{0x96, 0x7E, 0x5A, 0xFF}
			}
			FillRoundRect(dst, cx-8*scale, cy-12*scale, 16*scale, 14*scale, 4*scale, silo)
			if o.X2 > 0 {
				fillRatio := float32(clamp(o.Radius/o.X2, 0, 1))
				barH := 10 * scale * fillRatio
				if barH > 0.5 {
					FillRoundRect(dst, cx-6*scale, cy-barH, 12*scale, barH, 2*scale, WithAlpha(clr, 0xE8))
				}
			}
			StrokeRoundRect(dst, cx-8*scale, cy-12*scale, 16*scale, 14*scale, 4*scale, 1.2, shade(silo, 0.65))
			var capPath vector.Path
			capPath.MoveTo(cx-10.5*scale, cy-11*scale)
			capPath.LineTo(cx, cy-21*scale)
			capPath.LineTo(cx+10.5*scale, cy-11*scale)
			capPath.Close()
			vector.FillPath(dst, &capPath, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(clr, 0.88))})
		}
	}
}

// DrawBarriers renders user-placed stone wall posts in isometric depth order using
// GPU-cached ellipses beneath agents and food.
func DrawBarriers(dst *ebiten.Image, th *Theme, cam Camera, barriers []engine.Barrier) {
	if len(barriers) == 0 {
		return
	}
	stone := color.RGBA{0x8E, 0x88, 0x7E, 0xFF}
	capClr := color.RGBA{0xB8, 0xB0, 0xA4, 0xFF}
	rimClr := color.RGBA{0x5A, 0x54, 0x4C, 0xFF}
	if th != nil && th.Dark {
		stone = color.RGBA{0x76, 0x72, 0x6C, 0xFF}
		capClr = color.RGBA{0x9E, 0x98, 0x90, 0xFF}
		rimClr = color.RGBA{0x3E, 0x3A, 0x34, 0xFF}
	}
	shadowClr := WithAlpha(color.RGBA{0x18, 0x16, 0x12, 0xFF}, 0x56)
	if th != nil {
		shadowClr = WithAlpha(th.Shadow, 0x60)
	}
	for _, b := range barriers {
		sx, sy := cam.WorldToScreen(b.X, b.Y)
		rx64, ry64 := cam.WorldCircleRadii(b.Radius)
		rx := float32(math.Max(4, rx64))
		ry := float32(math.Max(2.5, ry64))
		lift := float32(clamp(float64(rx)*0.42, 3, 12))
		FillEllipse(dst, float32(sx)+1.5, float32(sy)+3, rx*1.06, ry*1.06, shadowClr)
		FillEllipse(dst, float32(sx), float32(sy), rx, ry, shade(stone, 0.78))
		FillEllipse(dst, float32(sx), float32(sy)-lift, rx*0.94, ry*0.94, stone)
		StrokeEllipse(dst, float32(sx), float32(sy)-lift, rx*0.94, ry*0.94, 1.2, rimClr)
		FillEllipse(dst, float32(sx)-rx*0.18, float32(sy)-lift*1.15, rx*0.42, ry*0.38, WithAlpha(capClr, 0xC8))
	}
}

// DrawOverlayLabels draws overlay text pills above agents so community and zone
// callouts remain readable during dense activity.
func DrawOverlayLabels(dst *ebiten.Image, th *Theme, txt *Text, cam Camera, overlays []engine.Overlay) {
	for _, o := range overlays {
		if o.Kind == engine.OverlayRoundDots {
			total := o.Total
			if total <= 0 {
				continue
			}
			spacing := float32(math.Min(7, 56/float64(total)))
			const dotR = float32(2.4)
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			cx := float32(sx)
			cy := float32(sy - BlobRadius(1, cam.Zoom)*2.3 - 6)
			w := spacing*float32(total-1) + 2*dotR + 6
			FillRoundRect(dst, cx-w/2, cy-5.5, w, 11, 5, WithAlpha(th.Panel, 0xB8))
			startX := cx - spacing*float32(total-1)/2
			for k := 0; k < total; k++ {
				x := startX + spacing*float32(k)
				if k < o.Count {
					vector.FillCircle(dst, x, cy, dotR, WithAlpha(th.Role(o.Color), 0xF0), true)
				} else {
					vector.StrokeCircle(dst, x, cy, dotR, 1, WithAlpha(th.Muted, 0xA0), true)
				}
			}
			continue
		}
		if o.Label == "" {
			continue
		}
		clr := th.Role(o.Color)
		switch o.Kind {
		case engine.OverlayCircle:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			_, ry64 := cam.WorldCircleRadii(o.Radius)
			ry := math.Max(1, ry64)
			drawOverlayPill(dst, th, txt, o.Label, sx, sy-ry-18, clr, true)
		case engine.OverlayRect, engine.OverlayQuarantine:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			drawOverlayPill(dst, th, txt, o.Label, sx+6, sy+6, clr, false)
		case engine.OverlayLabel:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			drawOverlayPill(dst, th, txt, o.Label, sx, sy, clr, true)
		case engine.OverlayShelter, engine.OverlayGranary:
			sx, sy := cam.WorldToScreen(o.X, o.Y)
			drawOverlayPill(dst, th, txt, o.Label, sx, sy-34*clamp(cam.Zoom, 0.6, 1.5), clr, true)
		}
	}
}

func drawOverlayPill(dst *ebiten.Image, th *Theme, txt *Text, label string, x, y float64, clr color.RGBA, centered bool) {
	tw, _ := txt.Measure(label, 11, true, false)
	pw := float32(tw) + 10
	ph := float32(17)
	px := float32(x)
	if centered {
		px -= pw / 2
	}
	py := float32(y)
	FillRoundRect(dst, px, py, pw, ph, 5, WithAlpha(th.Panel, 0xCC))
	StrokeRoundRect(dst, px, py, pw, ph, 5, 1, WithAlpha(clr, 0x70))
	txt.Draw(dst, label, float64(px)+5, float64(py)+2, 11, clr, true, false)
}

func drawWorldRect(dst *ebiten.Image, th *Theme, cam Camera, o engine.Overlay, fill, stroke color.RGBA, width float32) {
	x0, y0 := cam.WorldToScreen(o.X, o.Y)
	x1, y1 := cam.WorldToScreen(o.X2, o.Y)
	x2, y2 := cam.WorldToScreen(o.X2, o.Y2)
	x3, y3 := cam.WorldToScreen(o.X, o.Y2)
	var p vector.Path
	p.MoveTo(float32(x0), float32(y0))
	p.LineTo(float32(x1), float32(y1))
	p.LineTo(float32(x2), float32(y2))
	p.LineTo(float32(x3), float32(y3))
	p.Close()
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(fill)})
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(stroke)})
	_ = th
}

// BadgeRise is the vertical speed of a floating event badge in pixels per tick.
const BadgeRise = 0.45

func eventColor(th *Theme, e engine.Event) color.RGBA {
	switch e.Outcome {
	case engine.OutcomeFight, engine.OutcomeDefectMutual, engine.OutcomePredation, engine.OutcomeInfect:
		return th.Role(engine.RoleAlert)
	case engine.OutcomeSteal, engine.OutcomeCoopBetrayed:
		return th.Role(engine.RoleSecondary)
	case engine.OutcomeShare, engine.OutcomeCoopMutual, engine.OutcomeTradeDeal:
		return th.Role(engine.RoleTertiary)
	case engine.OutcomeNoDeal:
		return th.Role(engine.RoleNeutral)
	case engine.OutcomeDominated:
		return th.Role(e.Role)
	case engine.OutcomeAlarmCall:
		return th.Role(engine.RoleYellow)
	}
	switch e.Kind {
	case engine.EventFood:
		return th.Role(engine.RoleTertiary)
	case engine.EventReproduced:
		return th.Role(engine.RolePrimary)
	case engine.EventFled:
		return th.Role(engine.RoleSky)
	case engine.EventWarned:
		return th.Role(engine.RoleYellow)
	case engine.EventTrade:
		return th.Role(engine.RoleSecondary)
	case engine.EventMutated:
		return th.Role(engine.RolePurple)
	case engine.EventInfected:
		return th.Role(engine.RoleAlert)
	case engine.EventRecovered:
		return th.Role(engine.RoleTertiary)
	case engine.EventDied:
		return th.Role(engine.RoleNeutral)
	case engine.EventContest:
		return th.Role(engine.RoleAlert)
	case engine.EventCall:
		return th.Role(engine.RoleYellow)
	default:
		return th.Text
	}
}

// EventLabel formats a transient event for a floating badge.
func EventLabel(e engine.Event) string {
	switch e.Outcome {
	case engine.OutcomeFight:
		return "H×H Fight"
	case engine.OutcomeSteal:
		return "Hawk Steals"
	case engine.OutcomeShare:
		return "Share +" + formatCompact(e.Value)
	case engine.OutcomeCoopMutual:
		return "C/C Coop"
	case engine.OutcomeCoopBetrayed:
		return "C/D Betray"
	case engine.OutcomeDefectMutual:
		return "D/D Defect"
	case engine.OutcomeDominated:
		return "Win +" + formatCompact(e.Value)
	case engine.OutcomeTradeDeal:
		return "$" + formatCompact(e.Value)
	case engine.OutcomeNoDeal:
		return "No deal"
	case engine.OutcomePredation:
		return "Hunted!"
	case engine.OutcomeAlarmCall:
		return "Alarm!"
	case engine.OutcomeInfect:
		return "Infected"
	}
	switch e.Kind {
	case engine.EventFood:
		return "+1 Food"
	case engine.EventReproduced:
		return "Split"
	case engine.EventFled:
		return "Escaped"
	case engine.EventWarned:
		return "Warned!"
	case engine.EventTrade:
		return "$" + formatCompact(e.Value)
	case engine.EventMutated:
		return "Mutated"
	case engine.EventInfected:
		return "Infected"
	case engine.EventRecovered:
		return "Recovered"
	case engine.EventDied:
		return "Died"
	case engine.EventContest:
		return "Contest"
	case engine.EventCall:
		return "Alarm!"
	default:
		return ""
	}
}

func formatCompact(v float64) string {
	if v == math.Trunc(v) {
		return itoa(int64(v))
	}
	return floatString(v, 1)
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
