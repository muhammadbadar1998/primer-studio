package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	unitRRectSize   = 64
	unitRRectRadius = 16
	unitCircleSize  = 64
	unitCircleRad   = 30.0
	unitRingSize    = 128
	unitRingRad     = 60.0
)

var (
	unitRRectImg       *ebiten.Image
	unitRRectStrokeImg *ebiten.Image
	unitCircleImg      *ebiten.Image
	unitRingImg        *ebiten.Image
	ellipseOp          ebiten.DrawImageOptions
)

var nineSliceIndices = [54]uint16{
	0, 1, 4, 1, 5, 4,
	1, 2, 5, 2, 6, 5,
	2, 3, 6, 3, 7, 6,
	4, 5, 8, 5, 9, 8,
	5, 6, 9, 6, 10, 9,
	6, 7, 10, 7, 11, 10,
	8, 9, 12, 9, 13, 12,
	9, 10, 13, 10, 14, 13,
	10, 11, 14, 11, 15, 14,
}

func ensureUnitRRect() *ebiten.Image {
	if unitRRectImg != nil {
		return unitRRectImg
	}
	img := ebiten.NewImage(unitRRectSize, unitRRectSize)
	const s = float32(unitRRectSize)
	const r = float32(unitRRectRadius)
	var p vector.Path
	p.MoveTo(r, 0)
	p.LineTo(s-r, 0)
	p.QuadTo(s, 0, s, r)
	p.LineTo(s, s-r)
	p.QuadTo(s, s, s-r, s)
	p.LineTo(r, s)
	p.QuadTo(0, s, 0, s-r)
	p.LineTo(0, r)
	p.QuadTo(0, 0, r, 0)
	p.Close()
	vector.FillPath(img, &p, nil, &vector.DrawPathOptions{
		AntiAlias:  true,
		ColorScale: colorScale(color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}),
	})
	unitRRectImg = img
	return img
}

func ensureUnitRRectStroke() *ebiten.Image {
	if unitRRectStrokeImg != nil {
		return unitRRectStrokeImg
	}
	img := ebiten.NewImage(unitRRectSize, unitRRectSize)
	const s = float32(unitRRectSize)
	const r = float32(unitRRectRadius)
	const inset = float32(0.9)
	var p vector.Path
	p.MoveTo(r, inset)
	p.LineTo(s-r, inset)
	p.QuadTo(s-inset, inset, s-inset, r)
	p.LineTo(s-inset, s-r)
	p.QuadTo(s-inset, s-inset, s-r, s-inset)
	p.LineTo(r, s-inset)
	p.QuadTo(inset, s-inset, inset, s-r)
	p.LineTo(inset, r)
	p.QuadTo(inset, inset, r, inset)
	p.Close()
	vector.StrokePath(img, &p, &vector.StrokeOptions{
		Width:    1.4,
		LineJoin: vector.LineJoinRound,
	}, &vector.DrawPathOptions{
		AntiAlias:  true,
		ColorScale: colorScale(color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}),
	})
	unitRRectStrokeImg = img
	return img
}

func ensureUnitCircle() *ebiten.Image {
	if unitCircleImg != nil {
		return unitCircleImg
	}
	img := ebiten.NewImage(unitCircleSize, unitCircleSize)
	const c = float32(unitCircleSize) / 2
	vector.FillCircle(img, c, c, float32(unitCircleRad), color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, true)
	unitCircleImg = img
	return img
}

func ensureUnitRing() *ebiten.Image {
	if unitRingImg != nil {
		return unitRingImg
	}
	img := ebiten.NewImage(unitRingSize, unitRingSize)
	const c = float32(unitRingSize) / 2
	vector.StrokeCircle(img, c, c, float32(unitRingRad), 2.0, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, true)
	unitRingImg = img
	return img
}

func buildNineSliceVertices(x, y, w, h, radius float32, clr color.RGBA, out *[16]ebiten.Vertex) bool {
	if w <= 0 || h <= 0 || clr.A == 0 {
		return false
	}
	r := radius
	if r < 0 {
		r = 0
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	dx := [4]float32{x, x + r, x + w - r, x + w}
	dy := [4]float32{y, y + r, y + h - r, y + h}
	var sx, sy [4]float32
	if r < 0.25 {
		// Square rect: sample interior solid white region cleanly.
		sx = [4]float32{16, 16, 48, 48}
		sy = [4]float32{16, 16, 48, 48}
	} else {
		sx = [4]float32{0, unitRRectRadius, unitRRectSize - unitRRectRadius, unitRRectSize}
		sy = [4]float32{0, unitRRectRadius, unitRRectSize - unitRRectRadius, unitRRectSize}
	}
	cr := float32(clr.R) / 255.0
	cg := float32(clr.G) / 255.0
	cb := float32(clr.B) / 255.0
	ca := float32(clr.A) / 255.0
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			out[row*4+col] = ebiten.Vertex{
				DstX:   dx[col],
				DstY:   dy[row],
				SrcX:   sx[col],
				SrcY:   sy[row],
				ColorR: cr,
				ColorG: cg,
				ColorB: cb,
				ColorA: ca,
			}
		}
	}
	return true
}

// FillRoundRect fills a rounded rectangle using a GPU-accelerated 9-slice sprite;
// radius is clamped to half the size.
func FillRoundRect(dst *ebiten.Image, x, y, w, h, radius float32, clr color.RGBA) {
	var verts [16]ebiten.Vertex
	if !buildNineSliceVertices(x, y, w, h, radius, clr, &verts) {
		return
	}
	dst.DrawTriangles(verts[:], nineSliceIndices[:], ensureUnitRRect(), &ebiten.DrawTrianglesOptions{
		Filter: ebiten.FilterLinear,
	})
}

// StrokeRoundRect strokes a rounded rectangle using a GPU-accelerated 9-slice
// outline sprite for standard UI borders (falling back for sharp/thick strokes).
func StrokeRoundRect(dst *ebiten.Image, x, y, w, h, radius, width float32, clr color.RGBA) {
	if w <= 0 || h <= 0 || width <= 0 || clr.A == 0 {
		return
	}
	if width <= 2.4 && radius >= 0.25 {
		var verts [16]ebiten.Vertex
		if buildNineSliceVertices(x, y, w, h, radius, clr, &verts) {
			dst.DrawTriangles(verts[:], nineSliceIndices[:], ensureUnitRRectStroke(), &ebiten.DrawTrianglesOptions{
				Filter: ebiten.FilterLinear,
			})
			return
		}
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

// FillEllipse fills an axis-aligned ellipse using a cached GPU sprite.
func FillEllipse(dst *ebiten.Image, cx, cy, rx, ry float32, clr color.RGBA) {
	if rx <= 0 || ry <= 0 || clr.A == 0 {
		return
	}
	sx := float64(rx) / unitCircleRad
	sy := float64(ry) / unitCircleRad
	const half = float64(unitCircleSize) / 2
	ellipseOp.GeoM.Reset()
	ellipseOp.ColorScale.Reset()
	ellipseOp.Filter = ebiten.FilterLinear
	ellipseOp.GeoM.Scale(sx, sy)
	ellipseOp.GeoM.Translate(float64(cx)-half*sx, float64(cy)-half*sy)
	ellipseOp.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(ensureUnitCircle(), &ellipseOp)
}

// StrokeEllipse strokes an axis-aligned ellipse outline using a cached ring sprite.
func StrokeEllipse(dst *ebiten.Image, cx, cy, rx, ry, width float32, clr color.RGBA) {
	if rx <= 0 || ry <= 0 || width <= 0 || clr.A == 0 {
		return
	}
	if width <= 2.6 {
		sx := float64(rx) / unitRingRad
		sy := float64(ry) / unitRingRad
		const half = float64(unitRingSize) / 2
		ellipseOp.GeoM.Reset()
		ellipseOp.ColorScale.Reset()
		ellipseOp.Filter = ebiten.FilterLinear
		ellipseOp.GeoM.Scale(sx, sy)
		ellipseOp.GeoM.Translate(float64(cx)-half*sx, float64(cy)-half*sy)
		ellipseOp.ColorScale.ScaleWithColor(clr)
		dst.DrawImage(ensureUnitRing(), &ellipseOp)
		return
	}
	var p vector.Path
	appendEllipse(&p, cx, cy, rx, ry)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(clr)})
}
