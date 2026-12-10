package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/assets"
)

type faceKey struct {
	sizeTenths int
	bold       bool
	mono       bool
}

// Text draws UI and badge strings with the embedded Noto faces.
type Text struct {
	fonts *assets.Fonts
	faces map[faceKey]*text.GoTextFace
	op    text.DrawOptions
}

func NewText(fonts *assets.Fonts) *Text {
	return &Text{
		fonts: fonts,
		faces: make(map[faceKey]*text.GoTextFace, 16),
	}
}

func (t *Text) face(size float64, bold, mono bool) *text.GoTextFace {
	if t.faces == nil {
		t.faces = make(map[faceKey]*text.GoTextFace, 16)
	}
	tenths := int(math.Round(size * 10))
	key := faceKey{sizeTenths: tenths, bold: bold, mono: mono}
	if f, ok := t.faces[key]; ok {
		return f
	}
	face := &text.GoTextFace{Size: float64(tenths) / 10}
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
	t.faces[key] = face
	return face
}

func (t *Text) Draw(dst *ebiten.Image, s string, x, y, size float64, clr color.Color, bold, mono bool) {
	if s == "" {
		return
	}
	t.op.GeoM.Reset()
	t.op.ColorScale.Reset()
	t.op.GeoM.Translate(x, y)
	t.op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, t.face(size, bold, mono), &t.op)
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
