package render

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const foodSpriteSize = 32

// FoodRenderer draws food resources from a packed sprite atlas: pellets are
// small seeds, shared pairs are linked golden seeds, and trees are canopies
// with trunks. Food is drawn under agents and never receives an agent shadow.
type FoodRenderer struct {
	spriteTheme *Theme
	atlas       *ebiten.Image
	subs        [3]*ebiten.Image
	op          ebiten.DrawImageOptions
}

func (f *FoodRenderer) Draw(dst *ebiten.Image, th *Theme, cam Camera, w *engine.World) {
	f.ensureSprites(th)
	for i := range w.Foods {
		food := &w.Foods[i]
		if food.Amount <= 0 {
			continue
		}
		kind := int(food.Kind)
		if kind < 0 || kind >= len(f.subs) {
			kind = 0
		}
		sx, sy := cam.WorldToScreen(food.X, food.Y)
		scale := cam.Zoom * 1.25
		switch engine.FoodKind(kind) {
		case engine.FoodPair:
			scale *= 1.1
		case engine.FoodTree:
			scale *= 1.35
		}
		if scale < 0.72 {
			scale = 0.72
		}
		f.op.GeoM.Reset()
		f.op.ColorScale.Reset()
		f.op.Filter = ebiten.FilterLinear
		f.op.GeoM.Scale(scale, scale)
		f.op.GeoM.Translate(sx-foodSpriteSize/2*scale, sy-foodSpriteSize/2*scale)
		dst.DrawImage(f.subs[kind], &f.op)
	}
}

func (f *FoodRenderer) ensureSprites(th *Theme) {
	if f.spriteTheme == th && f.atlas != nil {
		return
	}
	if f.atlas != nil {
		f.atlas.Deallocate()
	}
	f.spriteTheme = th
	f.atlas = ebiten.NewImage(3*foodSpriteSize, foodSpriteSize)
	for kind := 0; kind < 3; kind++ {
		rect := image.Rect(kind*foodSpriteSize, 0, (kind+1)*foodSpriteSize, foodSpriteSize)
		sub := f.atlas.SubImage(rect).(*ebiten.Image)
		ox := float32(kind * foodSpriteSize)
		switch kind {
		case 0:
			drawPelletSprite(sub, th, ox)
		case 1:
			drawPairSprite(sub, th, ox)
		case 2:
			drawTreeFoodSprite(sub, th, ox)
		}
		f.subs[kind] = sub
	}
}

func drawPelletSprite(img *ebiten.Image, th *Theme, ox float32) {
	green := th.Role(engine.RoleTertiary)
	dark := shade(green, 0.62)
	vector.FillCircle(img, ox+16, 18, 5.6, dark, true)
	vector.FillCircle(img, ox+16, 17, 4.8, green, true)
	vector.FillCircle(img, ox+14.4, 15.4, 1.4, WithAlpha(shade(green, 1.45), 0xC8), true)
	var p vector.Path
	p.MoveTo(ox+16, 13)
	p.QuadTo(ox+19, 8, ox+23, 9)
	p.QuadTo(ox+20, 13, ox+16, 13)
	p.Close()
	vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(green, 1.2))})
}

func drawPairSprite(img *ebiten.Image, th *Theme, ox float32) {
	gold := th.Role(engine.RoleYellow)
	dark := shade(gold, 0.65)
	vector.StrokeLine(img, ox+12, 19, ox+20, 19, 2, WithAlpha(shade(gold, 0.8), 0xE0), true)
	for _, cx := range []float32{11, 21} {
		vector.FillCircle(img, ox+cx, 19, 5.4, dark, true)
		vector.FillCircle(img, ox+cx, 18, 4.6, gold, true)
		vector.FillCircle(img, ox+cx-1.4, 16.4, 1.2, WithAlpha(shade(gold, 1.5), 0xD0), true)
	}
}

func drawTreeFoodSprite(img *ebiten.Image, th *Theme, ox float32) {
	green := th.Role(engine.RoleTertiary)
	trunk := color.RGBA{0x7A, 0x59, 0x3A, 0xFF}
	vector.FillRect(img, ox+15, 17, 3, 11, trunk, true)
	vector.FillCircle(img, ox+16, 12, 8, shade(green, 0.72), true)
	vector.FillCircle(img, ox+11, 14, 5.5, shade(green, 0.86), true)
	vector.FillCircle(img, ox+21, 14, 5.5, shade(green, 0.80), true)
	vector.FillCircle(img, ox+14, 9, 2.2, WithAlpha(shade(green, 1.35), 0xC8), true)
}
