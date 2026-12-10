package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// DrawLegendSwatch renders a miniature visual swatch matching an on-stage agent,
// food item, or status ring centered at (cx, cy).
func DrawLegendSwatch(dst *ebiten.Image, th *Theme, cx, cy float32, item engine.LegendItem) {
	switch item.Swatch {
	case engine.SwatchFoodPellet:
		green := th.Role(item.Role)
		vector.FillCircle(dst, cx, cy+1, 4.2, shade(green, 0.65), true)
		vector.FillCircle(dst, cx, cy, 3.6, green, true)
		vector.FillCircle(dst, cx-1.1, cy-1.1, 1.1, WithAlpha(shade(green, 1.45), 0xC8), true)
	case engine.SwatchFoodPair:
		gold := th.Role(item.Role)
		vector.StrokeLine(dst, cx-3.2, cy+0.5, cx+3.2, cy+0.5, 1.5, shade(gold, 0.8), true)
		vector.FillCircle(dst, cx-3.4, cy, 2.7, gold, true)
		vector.FillCircle(dst, cx+3.4, cy, 2.7, gold, true)
	case engine.SwatchFoodTree:
		green := th.Role(item.Role)
		trunk := color.RGBA{0x7A, 0x59, 0x3A, 0xFF}
		vector.FillRect(dst, cx-1, cy, 2, 5.5, trunk, true)
		vector.FillCircle(dst, cx, cy-2, 4.2, shade(green, 0.78), true)
		vector.FillCircle(dst, cx-2.2, cy-0.8, 2.8, shade(green, 0.92), true)
		vector.FillCircle(dst, cx+2.2, cy-0.8, 2.8, shade(green, 0.85), true)
	case engine.SwatchRing:
		clr := th.Role(item.Role)
		if item.Ring != engine.RingNone {
			clr = ringColor(th, item.Ring)
		}
		vector.StrokeCircle(dst, cx, cy, 5.5, 1.8, clr, true)
	default:
		drawMiniBlobSwatch(dst, th, cx, cy, item)
	}
}

func drawMiniBlobSwatch(dst *ebiten.Image, th *Theme, cx, cy float32, item engine.LegendItem) {
	const r = float32(5.4)
	body := th.Role(item.Role)
	if item.Ring != engine.RingNone {
		vector.StrokeCircle(dst, cx, cy, r+2.0, 1.3, ringColor(th, item.Ring), true)
	}
	var p vector.Path
	appendBody(&p, cx, cy+1.0, r)
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(body)})
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 0.8, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(body, 0.7))})

	white := color.RGBA{0xFA, 0xFB, 0xFC, 0xFF}
	pupil := th.Role(engine.RoleCharcoal)
	eyeY := cy + 1.0 - r*0.16
	eyeDX := r * 0.35
	for _, sign := range []float32{-1, 1} {
		ex := cx + sign*eyeDX
		vector.FillCircle(dst, ex, eyeY, 1.35, white, true)
		vector.FillCircle(dst, ex, eyeY, 0.7, pupil, true)
	}

	switch item.Accessory {
	case engine.AccessoryCrest:
		var ap vector.Path
		ap.MoveTo(cx-r*0.5, cy+1.0-r*0.8)
		ap.LineTo(cx, cy+1.0-r*1.5)
		ap.LineTo(cx+r*0.5, cy+1.0-r*0.8)
		ap.Close()
		vector.FillPath(dst, &ap, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleAlert))})
	case engine.AccessoryHalo:
		var ap vector.Path
		appendCircle(&ap, cx, cy+1.0-r*1.18, r*0.6)
		vector.StrokePath(dst, &ap, &vector.StrokeOptions{Width: 1.3}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
	case engine.AccessoryBeard:
		var ap vector.Path
		ap.MoveTo(cx-r*0.62, cy+1.0+r*0.16)
		ap.QuadTo(cx, cy+1.0+r*1.02, cx+r*0.62, cy+1.0+r*0.16)
		ap.QuadTo(cx, cy+1.0+r*0.5, cx-r*0.62, cy+1.0+r*0.16)
		ap.Close()
		vector.FillPath(dst, &ap, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleTertiary))})
	case engine.AccessoryCrown:
		var ap vector.Path
		for i := -1; i <= 1; i++ {
			x := cx + float32(i)*r*0.36
			ap.MoveTo(x-r*0.16, cy+1.0-r*0.88)
			ap.LineTo(x, cy+1.0-r*1.32)
			ap.LineTo(x+r*0.16, cy+1.0-r*0.88)
			ap.Close()
		}
		vector.FillPath(dst, &ap, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleYellow))})
	case engine.AccessoryHorns:
		var ap vector.Path
		ap.MoveTo(cx-r*0.52, cy+1.0-r*0.72)
		ap.LineTo(cx-r*0.82, cy+1.0-r*1.35)
		ap.MoveTo(cx+r*0.52, cy+1.0-r*0.72)
		ap.LineTo(cx+r*0.82, cy+1.0-r*1.35)
		vector.StrokePath(dst, &ap, &vector.StrokeOptions{Width: 1.4, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Role(engine.RoleAlert))})
	}
}
