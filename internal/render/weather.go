package render

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// WeatherFX renders diegetic drought dust motes and celebratory rain streaks
// across the stage without heap allocations or simulation side effects.
type WeatherFX struct {
	lastDrought float64
	rainTimer   float64
	phase       float64
	path        vector.Path
}

// Reset clears weather state cleanly when switching scenarios or resetting.
func (w *WeatherFX) Reset() {
	w.lastDrought = 0
	w.rainTimer = 0
	w.phase = 0
	w.path.Reset()
}

// TriggerRain immediately starts a visible rain shower across the board.
func (w *WeatherFX) TriggerRain(seconds float64) {
	if seconds > w.rainTimer {
		w.rainTimer = seconds
	}
}

// Update advances weather animation and triggers rain when severe drought breaks.
func (w *WeatherFX) Update(dt, drought float64) {
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	w.phase += dt
	if w.lastDrought >= 0.45 && drought <= 0.25 {
		w.rainTimer = 7.0
	}
	if w.rainTimer > 0 {
		w.rainTimer -= dt
		if w.rainTimer < 0 {
			w.rainTimer = 0
		}
	}
	w.lastDrought = drought
}

// Draw renders golden drought dust motes (drought >= 0.40) and post-drought rain streaks.
func (w *WeatherFX) Draw(dst *ebiten.Image, th *Theme, board image.Rectangle, drought float64) {
	if board.Empty() {
		return
	}
	bw := float64(board.Dx())
	bh := float64(board.Dy())
	if bw < 20 || bh < 20 {
		return
	}

	if drought >= 0.40 {
		intensity := clamp((drought-0.40)/0.55, 0.2, 1.0)
		alpha := uint8(0x2A + 0x3E*intensity)
		dustClr := WithAlpha(color.RGBA{0xEC, 0xBE, 0x6C, 0xFF}, alpha)
		if !th.Dark {
			dustClr = WithAlpha(color.RGBA{0xB8, 0x84, 0x34, 0xFF}, alpha)
		}
		w.path.Reset()
		for k := 0; k < 18; k++ {
			seed := float64(k) * 0.61803398875
			u := math.Mod(seed+w.phase*(0.06+float64(k%3)*0.025), 1.0)
			v := math.Mod(seed*1.73+math.Sin(w.phase*0.8+float64(k))*0.015+1.0, 1.0)
			x := float32(float64(board.Min.X) + u*bw)
			y := float32(float64(board.Min.Y) + v*bh)
			streak := float32(6 + (k%4)*3)
			w.path.MoveTo(x, y)
			w.path.LineTo(x+streak, y+1.5)
		}
		vector.StrokePath(dst, &w.path, &vector.StrokeOptions{Width: 1.5, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(dustClr)})
	}

	if w.rainTimer > 0 {
		fade := clamp(w.rainTimer/1.5, 0, 1)
		alpha := uint8(0x5A * fade)
		rainClr := WithAlpha(color.RGBA{0x96, 0xD2, 0xFA, 0xFF}, alpha)
		if !th.Dark {
			rainClr = WithAlpha(color.RGBA{0x2C, 0x7A, 0xB8, 0xFF}, alpha)
		}
		w.path.Reset()
		for k := 0; k < 24; k++ {
			seed := float64(k) * 0.38196601125
			u := math.Mod(seed+w.phase*0.18, 1.0)
			v := math.Mod(seed*2.17+w.phase*(0.65+float64(k%4)*0.12), 1.0)
			x := float32(float64(board.Min.X) + u*bw)
			y := float32(float64(board.Min.Y) + v*bh)
			w.path.MoveTo(x, y)
			w.path.LineTo(x-5.5, y+15)
		}
		vector.StrokePath(dst, &w.path, &vector.StrokeOptions{Width: 1.3, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(rainClr)})
	}
}
