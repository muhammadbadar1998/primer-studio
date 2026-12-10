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

func (b *Board) Draw(dst *ebiten.Image, th *Theme, cam Camera, bounds float64) {
	if bounds <= 0 {
		bounds = 800
	}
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
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.BoardSide)})

	b.path.Reset()
	b.path.MoveTo(float32(x01), float32(y01))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x11), float32(y11+thickness))
	b.path.LineTo(float32(x01), float32(y01+thickness))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.BoardSide, 0.84))})

	b.path.Reset()
	b.path.MoveTo(float32(x00), float32(y00))
	b.path.LineTo(float32(x10), float32(y10))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x01), float32(y01))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(th.BoardTop)})

	// Subtle overhead lamp sheen across the center of the tabletop.
	cx, cy := cam.WorldToScreen(bounds/2, bounds/2)
	rx, ry := cam.WorldCircleRadii(bounds * 0.42)
	FillEllipse(dst, float32(cx), float32(cy), float32(rx), float32(ry), WithAlpha(shade(th.BoardTop, 1.12), 0x30))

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

	// Crisp perimeter border and top-back bevel highlight.
	vector.StrokePath(dst, &b.path, &vector.StrokeOptions{Width: 1.5, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(th.BoardSide, 0.78))})
	bevel := WithAlpha(shade(th.BoardTop, 1.28), 0xA8)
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
