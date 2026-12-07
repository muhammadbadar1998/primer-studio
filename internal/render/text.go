package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/assets"
)

// Text draws UI and badge strings with the embedded Noto faces.
type Text struct {
	fonts *assets.Fonts
}

func NewText(fonts *assets.Fonts) *Text {
	return &Text{fonts: fonts}
}

func (t *Text) face(size float64, bold, mono bool) *text.GoTextFace {
	face := &text.GoTextFace{Size: size}
	switch {
	case mono && bold:
		face.Source = t.fonts.MonoBold
	case mono:
		face.Source = t.fonts.Mono
	case bold:
		face.Source = t.fonts.SansBold
	default:
		face.Source = t.fonts.Sans
	}
	return face
}

func (t *Text) Draw(dst *ebiten.Image, s string, x, y, size float64, clr color.Color, bold, mono bool) {
	if s == "" {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, t.face(size, bold, mono), op)
}

func (t *Text) DrawCentered(dst *ebiten.Image, s string, cx, y, size float64, clr color.Color, bold, mono bool) {
	w, _ := t.Measure(s, size, bold, mono)
	t.Draw(dst, s, cx-w/2, y, size, clr, bold, mono)
}

func (t *Text) Measure(s string, size float64, bold, mono bool) (float64, float64) {
	return text.Measure(s, t.face(size, bold, mono), size*1.35)
}

func (t *Text) Truncate(s string, maxWidth, size float64, bold, mono bool) string {
	if w, _ := t.Measure(s, size, bold, mono); w <= maxWidth {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + "…"
		if w, _ := t.Measure(candidate, size, bold, mono); w <= maxWidth {
			return candidate
		}
	}
	return string(runes)
}
