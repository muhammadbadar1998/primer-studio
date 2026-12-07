package render

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestCameraRoundTrip(t *testing.T) {
	cams := []Camera{
		{OriginX: 120, OriginY: 80, Zoom: 0.7},
		{OriginX: 0, OriginY: 0, Zoom: 0.12},
		{OriginX: -40, OriginY: 300, Zoom: 3.2},
	}
	points := [][2]float64{{0, 0}, {800, 0}, {400, 400}, {0, 800}, {123.5, 678.25}}
	for _, c := range cams {
		for _, pt := range points {
			sx, sy := c.WorldToScreen(pt[0], pt[1])
			x, y := c.ScreenToWorld(sx, sy)
			if math.Abs(x-pt[0]) > 1e-9 || math.Abs(y-pt[1]) > 1e-9 {
				t.Fatalf("round trip with %+v at %v = (%v, %v)", c, pt, x, y)
			}
		}
	}
}

func TestCameraFitContainsBoard(t *testing.T) {
	rect := image.Rect(12, 24, 812, 624)
	cam := NewCamera()
	cam.Fit(800, rect)
	if cam.Zoom <= 0 || math.IsInf(cam.Zoom, 0) || math.IsNaN(cam.Zoom) {
		t.Fatalf("Fit produced invalid zoom %v", cam.Zoom)
	}
	corners := [][2]float64{{0, 0}, {800, 0}, {800, 800}, {0, 800}}
	for _, pt := range corners {
		sx, sy := cam.WorldToScreen(pt[0], pt[1])
		if sx < float64(rect.Min.X)-1e-9 || sx > float64(rect.Max.X)+1e-9 ||
			sy < float64(rect.Min.Y)-1e-9 || sy > float64(rect.Max.Y)+1e-9 {
			t.Fatalf("board corner %v projected to (%v, %v) outside %v", pt, sx, sy, rect)
		}
	}
}

func TestZoomAtKeepsCursorAnchor(t *testing.T) {
	cam := Camera{OriginX: 100, OriginY: 50, Zoom: 0.8}
	const sx, sy = 420.0, 260.0
	wx, wy := cam.ScreenToWorld(sx, sy)
	cam.ZoomAt(1.6, sx, sy)
	nx, ny := cam.ScreenToWorld(sx, sy)
	if math.Abs(nx-wx) > 1e-9 || math.Abs(ny-wy) > 1e-9 {
		t.Fatalf("cursor world point moved from (%v, %v) to (%v, %v)", wx, wy, nx, ny)
	}
	cam.ZoomAt(1000, sx, sy)
	if cam.Zoom > 4 {
		t.Fatalf("zoom not clamped: %v", cam.Zoom)
	}
}

func TestWithAlphaPremultiplies(t *testing.T) {
	src := color.RGBA{200, 100, 50, 255}
	c := WithAlpha(src, 128)
	if c.A != 128 {
		t.Fatalf("alpha = %d, want 128", c.A)
	}
	wantR := uint8(float64(src.R) * 128 / 255)
	wantG := uint8(float64(src.G) * 128 / 255)
	wantB := uint8(float64(src.B) * 128 / 255)
	if c.R != wantR || c.G != wantG || c.B != wantB {
		t.Fatalf("WithAlpha = %#v, want premultiplied %d,%d,%d", c, wantR, wantG, wantB)
	}
	if c.R > c.A || c.G > c.A || c.B > c.A {
		t.Fatalf("WithAlpha produced an invalid premultiplied colour: %#v", c)
	}
}
