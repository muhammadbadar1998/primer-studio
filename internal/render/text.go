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

type textMeasureKey struct {
	text       string
	sizeTenths int
	bold       bool
	mono       bool
}

type textMeasureVal struct {
	w, h float64
}

type textTruncKey struct {
	text       string
	maxTenthPx int
	sizeTenths int
	bold       bool
	mono       bool
}

const maxTextCacheEntries = 2048

// Text draws UI and badge strings with the embedded Noto faces.
type Text struct {
	fonts        *assets.Fonts
	faces        map[faceKey]*text.GoTextFace
	measureCache map[textMeasureKey]textMeasureVal
	truncCache   map[textTruncKey]string
	op           text.DrawOptions
}

func NewText(fonts *assets.Fonts) *Text {
	return &Text{
		fonts:        fonts,
		faces:        make(map[faceKey]*text.GoTextFace, 16),
		measureCache: make(map[textMeasureKey]textMeasureVal, 256),
		truncCache:   make(map[textTruncKey]string, 128),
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

func snapTextPos(x, y float64) (float64, float64) {
	return math.Round(x), math.Round(y)
}

func (t *Text) Draw(dst *ebiten.Image, s string, x, y, size float64, clr color.Color, bold, mono bool) {
	if s == "" {
		return
	}
	sx, sy := snapTextPos(x, y)
	t.op.GeoM.Reset()
	t.op.ColorScale.Reset()
	t.op.Filter = ebiten.FilterNearest
	t.op.GeoM.Translate(sx, sy)
	t.op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, t.face(size, bold, mono), &t.op)
}

func (t *Text) DrawCentered(dst *ebiten.Image, s string, cx, y, size float64, clr color.Color, bold, mono bool) {
	w, _ := t.Measure(s, size, bold, mono)
	t.Draw(dst, s, cx-w/2, y, size, clr, bold, mono)
}

func (t *Text) Measure(s string, size float64, bold, mono bool) (float64, float64) {
	if s == "" {
		return 0, 0
	}
	key := textMeasureKey{
		text:       s,
		sizeTenths: int(math.Round(size * 10)),
		bold:       bold,
		mono:       mono,
	}
	if v, ok := t.measureCache[key]; ok {
		return v.w, v.h
	}
	w, h := text.Measure(s, t.face(size, bold, mono), size*1.35)
	if t.measureCache == nil {
		t.measureCache = make(map[textMeasureKey]textMeasureVal, 256)
	} else if len(t.measureCache) >= maxTextCacheEntries {
		clear(t.measureCache)
	}
	t.measureCache[key] = textMeasureVal{w: w, h: h}
	return w, h
}

func (t *Text) Truncate(s string, maxWidth, size float64, bold, mono bool) string {
	if s == "" {
		return ""
	}
	key := textTruncKey{
		text:       s,
		maxTenthPx: int(math.Round(maxWidth * 10)),
		sizeTenths: int(math.Round(size * 10)),
		bold:       bold,
		mono:       mono,
	}
	if cached, ok := t.truncCache[key]; ok {
		return cached
	}
	res := s
	if w, _ := t.Measure(s, size, bold, mono); w > maxWidth {
		runes := []rune(s)
		if len(runes) <= 1 {
			res = s
		} else {
			lo, hi, best := 1, len(runes)-1, 1
			for lo <= hi {
				mid := (lo + hi) / 2
				candidate := string(runes[:mid]) + "…"
				if cw, _ := t.Measure(candidate, size, bold, mono); cw <= maxWidth {
					best = mid
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			res = string(runes[:best]) + "…"
			if cw, _ := t.Measure(res, size, bold, mono); cw > maxWidth {
				res = string(runes[:1])
			}
		}
	}
	if t.truncCache == nil {
		t.truncCache = make(map[textTruncKey]string, 128)
	} else if len(t.truncCache) >= maxTextCacheEntries {
		clear(t.truncCache)
	}
	t.truncCache[key] = res
	return res
}
