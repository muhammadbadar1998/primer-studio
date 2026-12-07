package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

const foodSpriteSize = 32

// FoodRenderer draws food resources as distinct sprites: pellets are small
// seeds, shared pairs are linked golden seeds, and trees are canopies with
// trunks. Food is drawn under agents and never receives an agent shadow.
type FoodRenderer struct {
	spriteTheme *Theme
	sprites     [3]*ebiten.Image
}

func (f *FoodRenderer) Draw(dst *ebiten.Image, th *Theme, cam Camera, w *engine.World) {
	f.ensureSprites(th)
	for i := range w.Foods {
		food := &w.Foods[i]
		if food.Amount <= 0 {
			continue
		}
		kind := int(food.Kind)
		if kind < 0 || kind >= len(f.sprites) {
			kind = 0
		}
		sx, sy := cam.WorldToScreen(food.X, food.Y)
		scale := cam.Zoom
		switch engine.FoodKind(kind) {
		case engine.FoodPair:
			scale *= 1.1
		case engine.FoodTree:
			scale *= 1.35
		}
		if scale < 0.55 {
			scale = 0.55
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(sx-foodSpriteSize/2*scale, sy-foodSpriteSize/2*scale)
		dst.DrawImage(f.sprites[kind], op)
	}
}

func (f *FoodRenderer) ensureSprites(th *Theme) {
	if f.spriteTheme == th && f.sprites[0] != nil {
		return
	}
	f.spriteTheme = th
	f.sprites[0] = buildPelletSprite(th)
	f.sprites[1] = buildPairSprite(th)
	f.sprites[2] = buildTreeFoodSprite(th)
}

func buildPelletSprite(th *Theme) *ebiten.Image {
	img := ebiten.NewImage(foodSpriteSize, foodSpriteSize)
	green := th.Role(engine.RoleTertiary)
	dark := shade(green, 0.62)
	vector.FillCircle(img, 16, 18, 5.6, dark, true)
	vector.FillCircle(img, 16, 17, 4.8, green, true)
	vector.FillCircle(img, 14.4, 15.4, 1.4, WithAlpha(shade(green, 1.45), 0xC8), true)
	var p vector.Path
	p.MoveTo(16, 13)
	p.QuadTo(19, 8, 23, 9)
	p.QuadTo(20, 13, 16, 13)
	p.Close()
	vector.FillPath(img, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(shade(green, 1.2))})
	return img
}

func buildPairSprite(th *Theme) *ebiten.Image {
	img := ebiten.NewImage(foodSpriteSize, foodSpriteSize)
	gold := th.Role(engine.RoleYellow)
	dark := shade(gold, 0.65)
	vector.StrokeLine(img, 12, 19, 20, 19, 2, WithAlpha(shade(gold, 0.8), 0xE0), true)
	for _, cx := range []float32{11, 21} {
		vector.FillCircle(img, cx, 19, 5.4, dark, true)
		vector.FillCircle(img, cx, 18, 4.6, gold, true)
		vector.FillCircle(img, cx-1.4, 16.4, 1.2, WithAlpha(shade(gold, 1.5), 0xD0), true)
	}
	return img
}

func buildTreeFoodSprite(th *Theme) *ebiten.Image {
	img := ebiten.NewImage(foodSpriteSize, foodSpriteSize)
	green := th.Role(engine.RoleTertiary)
	trunk := color.RGBA{0x7A, 0x59, 0x3A, 0xFF}
	vector.FillRect(img, 15, 17, 3, 11, trunk, true)
	vector.FillCircle(img, 16, 12, 8, shade(green, 0.72), true)
	vector.FillCircle(img, 11, 14, 5.5, shade(green, 0.86), true)
	vector.FillCircle(img, 21, 14, 5.5, shade(green, 0.80), true)
	vector.FillCircle(img, 14, 9, 2.2, WithAlpha(shade(green, 1.35), 0xC8), true)
	return img
}
