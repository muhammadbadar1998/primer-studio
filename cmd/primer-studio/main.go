// Command primer-studio runs the Primer Studio desktop and browser app.
package main

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/ui"
)

func main() {
	width, height := initialWindowSize()
	ebiten.SetWindowTitle("Primer Studio")
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(1100, 700, -1, -1)
	ebiten.SetTPS(60)
	ebiten.SetWindowIcon([]image.Image{icon()})
	if err := ebiten.RunGame(ui.NewApp()); err != nil {
		log.Fatal(err)
	}
}

func initialWindowSize() (int, int) {
	width, height := 1440, 900
	if monitor := ebiten.Monitor(); monitor != nil {
		if mw, mh := monitor.Size(); mw > 0 && mh > 0 {
			scale := monitor.DeviceScaleFactor()
			if scale <= 0 {
				scale = 1
			}
			lw := int(float64(mw) / scale)
			lh := int(float64(mh) / scale)
			if lw >= 1100 && width > lw-80 {
				width = lw - 80
			}
			if lh >= 700 && height > lh-100 {
				height = lh - 100
			}
		}
	}
	if width < 1100 {
		width = 1100
	}
	if height < 700 {
		height = 700
	}
	return width, height
}

func icon() image.Image {
	const size = 128
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	bg := color.RGBA{0x1F, 0x4E, 0x79, 0xFF}
	accent := color.RGBA{0x3D, 0x9E, 0xC9, 0xFF}
	body := color.RGBA{0x3D, 0xA8, 0x8C, 0xFF}
	white := color.RGBA{0xF7, 0xFA, 0xFC, 0xFF}
	dark := color.RGBA{0x1B, 0x2A, 0x38, 0xFF}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - 63.5
			dy := float64(y) - 63.5
			if dx*dx+dy*dy <= 62*62 {
				t := (float64(x+y) / (2 * size))
				img.SetRGBA(x, y, mix(bg, accent, t))
			}
		}
	}
	cx, cy := 64.0, 70.0
	for y := 34; y < 108; y++ {
		for x := 22; x < 106; x++ {
			nx := (float64(x) - cx) / 30
			ny := (float64(y) - cy) / 34
			if nx*nx+ny*ny <= 1 {
				img.SetRGBA(x, y, body)
			}
		}
	}
	for x := 42; x < 86; x++ {
		for y := 38; y < 62; y++ {
			nx := (float64(x) - cx) / 26
			ny := (float64(y) - 56) / 16
			if nx*nx+ny*ny <= 1 {
				img.SetRGBA(x, y, white)
			}
		}
	}
	for _, ex := range []int{53, 73} {
		for y := 46; y < 56; y++ {
			for x := ex - 3; x <= ex+3; x++ {
				if math.Abs(float64(x-ex)) < 2.5 && math.Abs(float64(y-51)) < 3 {
					img.SetRGBA(x, y, dark)
				}
			}
		}
	}
	return img
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 0xFF,
	}
}
