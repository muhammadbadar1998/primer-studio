package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// FillRoundRect fills a rounded rectangle; radius is clamped to half the size.
func FillRoundRect(dst *ebiten.Image, x, y, w, h, radius float32, clr color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	r := radius
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	var p vector.Path
	p.MoveTo(x+r, y)
	p.LineTo(x+w-r, y)
	p.QuadTo(x+w, y, x+w, y+r)
	p.LineTo(x+w, y+h-r)
	p.QuadTo(x+w, y+h, x+w-r, y+h)
	p.LineTo(x+r, y+h)
	p.QuadTo(x, y+h, x, y+h-r)
	p.LineTo(x, y+r)
	p.QuadTo(x, y, x+r, y)
	p.Close()
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}

// StrokeRoundRect strokes a rounded rectangle.
func StrokeRoundRect(dst *ebiten.Image, x, y, w, h, radius, width float32, clr color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	r := radius
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	var p vector.Path
	p.MoveTo(x+r, y)
	p.LineTo(x+w-r, y)
	p.QuadTo(x+w, y, x+w, y+r)
	p.LineTo(x+w, y+h-r)
	p.QuadTo(x+w, y+h, x+w-r, y+h)
	p.LineTo(x+r, y+h)
	p.QuadTo(x, y+h, x, y+h-r)
	p.LineTo(x, y+r)
	p.QuadTo(x, y, x+r, y)
	p.Close()
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}

// DashedCircle draws a dashed ring used for quarantine and selection hints.
func DashedCircle(dst *ebiten.Image, cx, cy, radius, width float32, clr color.RGBA, segments int) {
	if segments < 4 {
		segments = 12
	}
	for i := 0; i < segments; i += 2 {
		start := float64(i) * 6.283185307179586 / float64(segments)
		end := float64(i+1) * 6.283185307179586 / float64(segments)
		x0 := cx + radius*float32(math.Cos(start))
		y0 := cy + radius*float32(math.Sin(start))
		x1 := cx + radius*float32(math.Cos(end))
		y1 := cy + radius*float32(math.Sin(end))
		vector.StrokeLine(dst, x0, y0, x1, y1, width, clr, true)
	}
}

// StrokeLine draws a straight line segment.
func StrokeLine(dst *ebiten.Image, x0, y0, x1, y1, width float32, clr color.RGBA, antialias bool) {
	vector.StrokeLine(dst, x0, y0, x1, y1, width, clr, antialias)
}

// FillCircle draws a filled circle.
func FillCircle(dst *ebiten.Image, cx, cy, radius float32, clr color.RGBA, antialias bool) {
	vector.FillCircle(dst, cx, cy, radius, clr, antialias)
}

// StrokeCircle draws a circle outline.
func StrokeCircle(dst *ebiten.Image, cx, cy, radius, width float32, clr color.RGBA, antialias bool) {
	vector.StrokeCircle(dst, cx, cy, radius, width, clr, antialias)
}

func appendEllipse(p *vector.Path, cx, cy, rx, ry float32) {
	const k = 0.5522847498307936
	kx := rx * k
	ky := ry * k
	p.MoveTo(cx+rx, cy)
	p.CubicTo(cx+rx, cy+ky, cx+kx, cy+ry, cx, cy+ry)
	p.CubicTo(cx-kx, cy+ry, cx-rx, cy+ky, cx-rx, cy)
	p.CubicTo(cx-rx, cy-ky, cx-kx, cy-ry, cx, cy-ry)
	p.CubicTo(cx+kx, cy-ry, cx+rx, cy-ky, cx+rx, cy)
	p.Close()
}

// FillEllipse fills an axis-aligned ellipse.
func FillEllipse(dst *ebiten.Image, cx, cy, rx, ry float32, clr color.RGBA) {
	if rx <= 0 || ry <= 0 {
		return
	}
	var p vector.Path
	appendEllipse(&p, cx, cy, rx, ry)
	vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}

// StrokeEllipse strokes an axis-aligned ellipse outline.
func StrokeEllipse(dst *ebiten.Image, cx, cy, rx, ry, width float32, clr color.RGBA) {
	if rx <= 0 || ry <= 0 {
		return
	}
	var p vector.Path
	appendEllipse(&p, cx, cy, rx, ry)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}
