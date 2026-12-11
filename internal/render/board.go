package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// BoardStyle controls whether the tabletop uses the procedural diorama surface
// and/or the engineering coordinate grid.
type BoardStyle struct {
	Diorama  bool
	ShowGrid bool
	Drought  float64
}

type boardCacheKey struct {
	w, h          int
	dark          bool
	modID         engine.ModuleID
	bounds        int
	originX       int
	originY       int
	zoomMilli     int
	dayBucket     int
	droughtBucket int
	diorama       bool
	showGrid      bool
}

// Board draws the isometric arena slab, its shadow, and its surface details.
type Board struct {
	path       vector.Path
	gridPath   vector.Path
	tuftPath   vector.Path
	pebblePath vector.Path

	cache      *ebiten.Image
	cacheKey   boardCacheKey
	cacheValid bool
	blitOp     ebiten.DrawImageOptions
}

func makeBoardCacheKey(w, h int, th *Theme, cam Camera, bounds, dayProgress float64, modID engine.ModuleID, style BoardStyle) boardCacheKey {
	if bounds <= 0 {
		bounds = 800
	}
	dark := th != nil && th.Dark
	p := clamp(dayProgress, 0, 1)
	return boardCacheKey{
		w:             w,
		h:             h,
		dark:          dark,
		modID:         modID,
		bounds:        int(math.Round(bounds)),
		originX:       int(math.Round(cam.OriginX * 2)),
		originY:       int(math.Round(cam.OriginY * 2)),
		zoomMilli:     int(math.Round(cam.Zoom * 1000)),
		dayBucket:     int(math.Round(p * 24)),
		droughtBucket: int(math.Round(clamp(style.Drought, 0, 1) * 10)),
		diorama:       style.Diorama,
		showGrid:      style.ShowGrid,
	}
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

// DioramaPalette computes biome-tinted tabletop surface, wood rim, grass tuft,
// and pebble colors while keeping high contrast in both Light and Dark themes.
func DioramaPalette(th *Theme, modID engine.ModuleID, base DayLight) (top, side, tuft, pebble color.RGBA) {
	top = base.BoardTop
	side = base.BoardSide
	switch modID {
	case engine.ModuleNatural, engine.ModuleHawkDove, engine.ModuleAltruism, engine.ModuleSociety, engine.ModuleSandbox:
		if th.Dark {
			top = LerpColor(base.BoardTop, color.RGBA{0x4A, 0x5B, 0x4C, 0xFF}, 0.55)
			side = LerpColor(base.BoardSide, color.RGBA{0x4A, 0x3B, 0x2E, 0xFF}, 0.55)
		} else {
			top = LerpColor(base.BoardTop, color.RGBA{0xE6, 0xEC, 0xDA, 0xFF}, 0.50)
			side = LerpColor(base.BoardSide, color.RGBA{0xBE, 0xA8, 0x8E, 0xFF}, 0.45)
		}
	case engine.ModuleMarket:
		if th.Dark {
			top = LerpColor(base.BoardTop, color.RGBA{0x64, 0x58, 0x48, 0xFF}, 0.45)
			side = LerpColor(base.BoardSide, color.RGBA{0x48, 0x3B, 0x2E, 0xFF}, 0.50)
		} else {
			top = LerpColor(base.BoardTop, color.RGBA{0xF6, 0xEC, 0xD8, 0xFF}, 0.45)
			side = LerpColor(base.BoardSide, color.RGBA{0xC8, 0xB4, 0x98, 0xFF}, 0.45)
		}
	default:
		if th.Dark {
			side = LerpColor(base.BoardSide, color.RGBA{0x44, 0x38, 0x2E, 0xFF}, 0.30)
		} else {
			side = LerpColor(base.BoardSide, color.RGBA{0xC8, 0xB8, 0xA2, 0xFF}, 0.30)
		}
	}
	tuft = WithAlpha(LerpColor(th.Role(engine.RoleTertiary), top, 0.45), 0x70)
	pebble = WithAlpha(shade(top, 0.72), 0x62)
	return top, side, tuft, pebble
}

// ApplyDroughtTint parches meadow surface and grass tufts toward golden-ochre
// when drought severity rises.
func ApplyDroughtTint(th *Theme, top, tuft color.RGBA, drought float64) (color.RGBA, color.RGBA) {
	d := clamp(drought, 0, 1)
	if d <= 0.02 {
		return top, tuft
	}
	dryTop := color.RGBA{0xDF, 0xC6, 0x8F, 0xFF}
	dryTuft := color.RGBA{0xBA, 0x9B, 0x56, 0x78}
	if th != nil && th.Dark {
		dryTop = color.RGBA{0x74, 0x5D, 0x3D, 0xFF}
		dryTuft = color.RGBA{0x9E, 0x80, 0x46, 0x78}
	}
	t := d * 0.65
	return LerpColor(top, dryTop, t), LerpColor(tuft, dryTuft, d*0.75)
}

func dioramaCoord(k int, salt uint32, bounds float64) (float64, float64) {
	span := bounds - 64
	if span < 40 {
		span = bounds * 0.6
	}
	margin := (bounds - span) * 0.5
	h1 := uint32(k)*0x9E3779B1 ^ salt
	h1 ^= h1 >> 15
	h1 *= 0x85EBCA6B
	h2 := uint32(k)*0xC2B2AE35 ^ (salt + 0x27D4EB2D)
	h2 ^= h2 >> 15
	h2 *= 0x165667B1
	u := float64(h1&0xFFFF) / 65535.0
	v := float64(h2&0xFFFF) / 65535.0
	return margin + u*span, margin + v*span
}

func (b *Board) drawDioramaDetails(dst *ebiten.Image, cam Camera, bounds float64, tuftClr, pebbleClr color.RGBA) {
	b.tuftPath.Reset()
	blade := float32(clamp(5.0*cam.Zoom, 2.5, 8.5))
	for k := 0; k < 28; k++ {
		wx, wy := dioramaCoord(k, 0x13572468, bounds)
		sx, sy := cam.WorldToScreen(wx, wy)
		cx, cy := float32(sx), float32(sy)
		b.tuftPath.MoveTo(cx, cy)
		b.tuftPath.LineTo(cx-blade*0.65, cy-blade*0.75)
		b.tuftPath.MoveTo(cx, cy)
		b.tuftPath.LineTo(cx, cy-blade)
		b.tuftPath.MoveTo(cx, cy)
		b.tuftPath.LineTo(cx+blade*0.65, cy-blade*0.72)
	}
	vector.StrokePath(dst, &b.tuftPath, &vector.StrokeOptions{Width: 1.2, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(tuftClr)})

	b.pebblePath.Reset()
	pr := float32(clamp(2.2*cam.Zoom, 1.1, 3.6))
	for k := 0; k < 18; k++ {
		wx, wy := dioramaCoord(k, 0x24681357, bounds)
		sx, sy := cam.WorldToScreen(wx, wy)
		appendCircle(&b.pebblePath, float32(sx), float32(sy), pr)
	}
	vector.FillPath(dst, &b.pebblePath, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(pebbleClr)})
}

func (b *Board) Draw(dst *ebiten.Image, th *Theme, cam Camera, bounds, dayProgress float64, modID engine.ModuleID, style BoardStyle) {
	if bounds <= 0 {
		bounds = 800
	}
	rect := dst.Bounds()
	w, h := rect.Dx(), rect.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	key := makeBoardCacheKey(w, h, th, cam, bounds, dayProgress, modID, style)
	if !b.cacheValid || b.cache == nil || b.cacheKey != key {
		if b.cache == nil || b.cache.Bounds().Dx() != w || b.cache.Bounds().Dy() != h {
			if b.cache != nil {
				b.cache.Deallocate()
			}
			b.cache = ebiten.NewImage(w, h)
		} else {
			b.cache.Clear()
		}
		localCam := cam
		localCam.OriginX -= float64(rect.Min.X)
		localCam.OriginY -= float64(rect.Min.Y)
		b.drawUncached(b.cache, th, localCam, bounds, float64(key.dayBucket)/24.0, modID, style)
		b.cacheKey = key
		b.cacheValid = true
	}
	b.blitOp.GeoM.Reset()
	b.blitOp.ColorScale.Reset()
	b.blitOp.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	dst.DrawImage(b.cache, &b.blitOp)
}

func (b *Board) drawUncached(dst *ebiten.Image, th *Theme, cam Camera, bounds, dayProgress float64, modID engine.ModuleID, style BoardStyle) {
	if bounds <= 0 {
		bounds = 800
	}
	dl := DayAtmosphere(th, dayProgress)
	boardTop := dl.BoardTop
	boardSide := dl.BoardSide
	var tuftClr, pebbleClr color.RGBA
	if style.Diorama {
		boardTop, boardSide, tuftClr, pebbleClr = DioramaPalette(th, modID, dl)
		if style.Drought > 0.05 {
			boardTop, tuftClr = ApplyDroughtTint(th, boardTop, tuftClr, style.Drought)
		}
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
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(boardSide)})

	b.path.Reset()
	b.path.MoveTo(float32(x01), float32(y01))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x11), float32(y11+thickness))
	b.path.LineTo(float32(x01), float32(y01+thickness))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(boardSide, 0.84))})

	b.path.Reset()
	b.path.MoveTo(float32(x00), float32(y00))
	b.path.LineTo(float32(x10), float32(y10))
	b.path.LineTo(float32(x11), float32(y11))
	b.path.LineTo(float32(x01), float32(y01))
	b.path.Close()
	vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(boardTop)})

	// Subtle overhead lamp sheen across the tabletop, drifting from morning to dusk.
	cx, cy := cam.WorldToScreen(bounds*(0.5+dl.SheenShift), bounds*0.5)
	rx, ry := cam.WorldCircleRadii(bounds * 0.42)
	FillEllipse(dst, float32(cx), float32(cy), float32(rx), float32(ry), WithAlpha(dl.Sheen, 0x34))

	if style.Diorama {
		b.drawDioramaDetails(dst, cam, bounds, tuftClr, pebbleClr)
	}

	if style.ShowGrid {
		step := bounds / 12
		if step < 20 {
			step = 20
		}
		gridAlpha := uint8(0x78)
		if style.Diorama {
			gridAlpha = 0x4C
		}
		grid := WithAlpha(th.Grid, gridAlpha)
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
	}

	if dl.DuskWash.A > 0 {
		vector.FillPath(dst, &b.path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(dl.DuskWash)})
	}

	// Crisp perimeter border and top-back bevel highlight.
	vector.StrokePath(dst, &b.path, &vector.StrokeOptions{Width: 1.5, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(boardSide, 0.78))})
	bevel := WithAlpha(shade(boardTop, 1.28), 0xA8)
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
