package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const trailGridN = 24

// TrailMap tracks smoothed pedestrian traffic density across a fixed 24x24 grid
// so high-traffic corridors gently wear dirt footpaths onto the diorama.
type TrailMap struct {
	cells    [trailGridN * trailGridN]float32
	lastTick int
}

// Reset clears all accumulated footpaths.
func (t *TrailMap) Reset() {
	for i := range t.cells {
		t.cells[i] = 0
	}
	t.lastTick = 0
}

// Sample records moving agents for the current simulation tick and decays older paths.
func (t *TrailMap) Sample(w *engine.World) {
	if w == nil || w.Bounds <= 0 {
		return
	}
	if w.Tick == 0 || w.Tick < t.lastTick {
		t.Reset()
		if w.Tick == 0 {
			return
		}
	}
	if w.Tick == t.lastTick {
		return
	}
	t.lastTick = w.Tick

	for i := range t.cells {
		v := t.cells[i] * 0.996
		if v < 0.002 {
			v = 0
		}
		t.cells[i] = v
	}

	cellSize := w.Bounds / float64(trailGridN)
	if cellSize <= 0 {
		return
	}
	for i := range w.Agents {
		a := &w.Agents[i]
		if !a.Alive || math.Hypot(a.VX, a.VY) < 0.25 {
			continue
		}
		gx := int(a.X / cellSize)
		gy := int(a.Y / cellSize)
		if gx < 0 {
			gx = 0
		} else if gx >= trailGridN {
			gx = trailGridN - 1
		}
		if gy < 0 {
			gy = 0
		} else if gy >= trailGridN {
			gy = trailGridN - 1
		}
		idx := gy*trailGridN + gx
		nv := t.cells[idx] + 0.032
		if nv > 1.0 {
			nv = 1.0
		}
		t.cells[idx] = nv
	}
}

// Draw renders worn dirt footpaths beneath buildings and blobs using GPU sprites.
func (t *TrailMap) Draw(dst *ebiten.Image, th *Theme, cam Camera, bounds float64) {
	if bounds <= 0 {
		return
	}
	cellSize := bounds / float64(trailGridN)
	rx, ry := cam.WorldCircleRadii(cellSize * 0.42)
	if rx < 1 || ry < 1 {
		return
	}
	dirt := color.RGBA{0xC6, 0xAF, 0x8A, 0xFF}
	if th != nil && th.Dark {
		dirt = color.RGBA{0x76, 0x62, 0x4A, 0xFF}
	}
	for gy := 0; gy < trailGridN; gy++ {
		wy := (float64(gy) + 0.5) * cellSize
		for gx := 0; gx < trailGridN; gx++ {
			v := t.cells[gy*trailGridN+gx]
			if v < 0.14 {
				continue
			}
			wx := (float64(gx) + 0.5) * cellSize
			sx, sy := cam.WorldToScreen(wx, wy)
			strength := clamp((float64(v)-0.14)/0.86, 0, 1)
			alpha := uint8(0x14 + 0x2E*strength)
			FillEllipse(dst, float32(sx), float32(sy), float32(rx), float32(ry), WithAlpha(dirt, alpha))
		}
	}
}
