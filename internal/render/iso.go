package render

import (
	"image"
	"math"
)

const (
	isoCos = 0.8660254037844386
	isoSin = 0.5
)

// Camera is an isometric pan/zoom state.
type Camera struct {
	OriginX float64
	OriginY float64
	Zoom    float64
}

func NewCamera() Camera { return Camera{Zoom: 0.7} }

func (c Camera) WorldToScreen(x, y float64) (float64, float64) {
	return (x-y)*isoCos*c.Zoom + c.OriginX, (x+y)*isoSin*c.Zoom + c.OriginY
}

func (c Camera) ScreenToWorld(sx, sy float64) (float64, float64) {
	dx := (sx - c.OriginX) / c.Zoom
	dy := (sy - c.OriginY) / c.Zoom
	x := (dx/isoCos + dy/isoSin) / 2
	y := (dy/isoSin - dx/isoCos) / 2
	return x, y
}

// WorldCircleRadii returns the screen-space semi-axes (rx, ry) of a circle
// of world radius r lying flat on the isometric ground plane.
func (c Camera) WorldCircleRadii(r float64) (rx, ry float64) {
	return r * math.Sqrt2 * isoCos * c.Zoom, r * math.Sqrt2 * isoSin * c.Zoom
}

// Fit centers and scales the board inside rect.
func (c *Camera) Fit(bounds float64, rect image.Rectangle) {
	if bounds <= 0 {
		bounds = 800
	}
	w := rect.Dx()
	h := rect.Dy()
	boardW := 2 * bounds * isoCos
	boardH := 2 * bounds * isoSin
	zoom := math.Min(float64(w)/boardW, float64(h)/boardH) * 0.94
	c.Zoom = clamp(zoom, 0.12, 4)
	c.OriginX = float64(rect.Min.X) + float64(w)/2
	c.OriginY = float64(rect.Min.Y) + float64(h)/2 - bounds*isoSin*c.Zoom
}

func (c *Camera) Pan(dx, dy float64) {
	c.OriginX += dx
	c.OriginY += dy
}

func (c *Camera) ZoomAt(factor, sx, sy float64) {
	if factor <= 0 {
		return
	}
	oldX := (sx - c.OriginX) / c.Zoom
	oldY := (sy - c.OriginY) / c.Zoom
	c.Zoom = clamp(c.Zoom*factor, 0.12, 4)
	c.OriginX = sx - oldX*c.Zoom
	c.OriginY = sy - oldY*c.Zoom
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
