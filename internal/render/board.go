package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Board draws the isometric arena slab, its shadow, and its grid.
type Board struct {
	path     vector.Path
	gridPath vector.Path
}

func boardSlabMetrics(zoom float64) (thickness, shadowDrop float64) {
	return clamp(16.0*zoom, 4.0, 28.0), clamp(14.0*zoom, 4.0, 24.0)
}

// DayLight describes the tabletop surface and overhead lamp shift across a day.
type DayLight struct {
	BoardTop   color.RGBA
	BoardSide  color.RGBA
	Sheen      color.RGBA
	SheenShift float64
	DuskWash   color.RGBA
}

// DayAtmosphere computes the morning -> afternoon -> golden-dusk lighting shift
// for dayProgress in [0, 1] while preserving board/agent contrast.
func DayAtmosphere(th *Theme, dayProgress float64) DayLight {
	p := clamp(dayProgress, 0, 1)
	dl := DayLight{
		BoardTop:  th.BoardTop,
		BoardSide: th.BoardSide,
		Sheen:     shade(th.BoardTop, 1.12),
	}
	if p < 0.35 {
		t := (0.35 - p) / 0.35
		s := t * t * (3 - 2*t)
		dl.SheenShift = -0.12 * s
		morningTop := color.RGBA{0xFB, 0xF3, 0xE2, 0xFF}
		morningSide := color.RGBA{0xDC, 0xD2, 0xC0, 0xFF}
		if th.Dark {
			morningTop = color.RGBA{0x63, 0x5A, 0x4D, 0xFF}
			morningSide = color.RGBA{0x3C, 0x36, 0x2E, 0xFF}
		}
		dl.BoardTop = LerpColor(th.BoardTop, morningTop, 0.25*s)
		dl.BoardSide = LerpColor(th.BoardSide, morningSide, 0.20*s)
		dl.Sheen = LerpColor(dl.Sheen, morningTop, 0.30*s)
		return dl
	}
	if p <= 0.72 {
		return dl
	}
	t := (p - 0.72) / 0.28
	s := t * t * (3 - 2*t)
	dl.SheenShift = 0.14 * s
	amberTop := color.RGBA{0xF0, 0xC8, 0x8C, 0xFF}
	amberSide := color.RGBA{0xC8, 0xA2, 0x70, 0xFF}
	duskTint := color.RGBA{0xE8, 0x98, 0x38, 0xFF}
	washMax := 0x1C
	if th.Dark {
		amberTop = color.RGBA{0x6E, 0x52, 0x38, 0xFF}
		amberSide = color.RGBA{0x44, 0x34, 0x24, 0xFF}
		duskTint = color.RGBA{0xD4, 0x80, 0x2C, 0xFF}
		washMax = 0x18
	}
	dl.BoardTop = LerpColor(th.BoardTop, amberTop, 0.36*s)
	dl.BoardSide = LerpColor(th.BoardSide, amberSide, 0.34*s)
	dl.Sheen = LerpColor(dl.Sheen, duskTint, 0.45*s)
	dl.DuskWash = WithAlpha(duskTint, uint8(float64(washMax)*s))
	return dl
}

func (b *Board) Draw(dst *ebiten.Image, th *Theme, cam Camera, bounds, dayProgress float64) {
	if bounds <= 0 {
		bounds = 800
	}
	dl := DayAtmosphere(th, dayProgress)
	x00, y00 := cam.WorldToScreen(0, 0)
	x10, y10 := cam.WorldToScreen(bounds, 0)
	x11, y11 := cam.WorldToScreen(bounds, bounds)
	x01, y01 := cam.WorldToScreen(0, bounds)

	thickness, shadowDrop := boardSlabMetrics(cam.Zoom)

	b.path.Reset()
	b.path.MoveTo(float32(x00), float32(y00+thickness+shadowDrop))
	b.path.LineTo(float32(x10), float32(y10+thickness+shadowDrop))
	b.path.LineTo(float32(x11), float32(y11+thickness+shadowDrop))
	b.path.LineTo(float32(x01), float32(y01+thickness+shadowDrop))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.Shadow)})

	b.path.Reset()
	b.path.MoveTo(float32(x10), float32(y10))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x11), float32(y11+thickness))
	b.path.LineTo(float32(x10), float32(y10+thickness))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(dl.BoardSide)})

	b.path.Reset()
	b.path.MoveTo(float32(x01), float32(y01))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x11), float32(y11+thickness))
	b.path.LineTo(float32(x01), float32(y01+thickness))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(dl.BoardSide, 0.84))})

	b.path.Reset()
	b.path.MoveTo(float32(x00), float32(y00))
	b.path.LineTo(float32(x10), float32(y10))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x01), float32(y01))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(dl.BoardTop)})

	// Subtle overhead lamp sheen across the tabletop, drifting from morning to dusk.
	cx, cy := cam.WorldToScreen(bounds*(0.5+dl.SheenShift), bounds*0.5)
	rx, ry := cam.WorldCircleRadii(bounds * 0.42)
	FillEllipse(dst, float32(cx), float32(cy), float32(rx), float32(ry), WithAlpha(dl.Sheen, 0x34))

	step := bounds / 12
	if step < 20 {
		step = 20
	}
	grid := WithAlpha(th.Grid, 0x78)
	b.gridPath.Reset()
	for x := step; x < bounds; x += step {
		sx0, sy0 := cam.WorldToScreen(x, 0)
		sx1, sy1 := cam.WorldToScreen(x, bounds)
		b.gridPath.MoveTo(float32(sx0), float32(sy0))
		b.gridPath.LineTo(float32(sx1), float32(sy1))
	}
	for y := step; y < bounds; y += step {
		sx0, sy0 := cam.WorldToScreen(0, y)
		sx1, sy1 := cam.WorldToScreen(bounds, y)
		b.gridPath.MoveTo(float32(sx0), float32(sy0))
		b.gridPath.LineTo(float32(sx1), float32(sy1))
	}
	vector.StrokePath(dst, &b.gridPath, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(grid)})

	if dl.DuskWash.A > 0 {
		vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(dl.DuskWash)})
	}

	// Crisp perimeter border and top-back bevel highlight.
	vector.StrokePath(dst, &b.path, &vector.StrokeOptions{Width: 1.5, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(dl.BoardSide, 0.78))})
	bevel := WithAlpha(shade(dl.BoardTop, 1.28), 0xA8)
	vector.StrokeLine(dst, float32(x00), float32(y00), float32(x10), float32(y10), 1.4, bevel, true)
	vector.StrokeLine(dst, float32(x00), float32(y00), float32(x01), float32(y01), 1.4, bevel, true)
}

func colorScale(c color.RGBA) ebiten.ColorScale {
	var s ebiten.ColorScale
	s.ScaleWithColor(c)
	return s
}

func shade(c color.RGBA, f float64) color.RGBA {
	mix := func(v uint8) uint8 {
		out := float64(v) * f
		if out < 0 {
			out = 0
		}
		if out > 255 {
			out = 255
		}
		return uint8(out)
	}
	return color.RGBA{mix(c.R), mix(c.G), mix(c.B), c.A}
}
