// Package render draws the isometric arena, agents, badges, and chart primitives.
package render

import (
	"image/color"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// Theme is the studio palette for one mode.
type Theme struct {
	Dark       bool
	Background color.RGBA
	Panel      color.RGBA
	PanelAlt   color.RGBA
	Border     color.RGBA
	Text       color.RGBA
	Muted      color.RGBA
	Accent     color.RGBA
	Grid       color.RGBA
	Shadow     color.RGBA
	BoardTop   color.RGBA
	BoardSide  color.RGBA
	Roles      [9]color.RGBA
}

func LightTheme() *Theme {
	return &Theme{
		Dark:       false,
		Background: color.RGBA{0xF4, 0xF5, 0xF7, 0xFF},
		Panel:      color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
		PanelAlt:   color.RGBA{0xEC, 0xEF, 0xF2, 0xFF},
		Border:     color.RGBA{0xD6, 0xDA, 0xE0, 0xFF},
		Text:       color.RGBA{0x22, 0x26, 0x2B, 0xFF},
		Muted:      color.RGBA{0x5B, 0x64, 0x70, 0xFF},
		Accent:     color.RGBA{0x00, 0x72, 0xB2, 0xFF},
		Grid:       color.RGBA{0xDF, 0xD8, 0xC9, 0xFF},
		Shadow:     color.RGBA{0x28, 0x24, 0x1E, 0x3C},
		BoardTop:   color.RGBA{0xF5, 0xF1, 0xE8, 0xFF},
		BoardSide:  color.RGBA{0xD6, 0xCE, 0xC0, 0xFF},
		Roles:      rolePalette(false),
	}
}

func DarkTheme() *Theme {
	return &Theme{
		Dark:       true,
		Background: color.RGBA{0x12, 0x14, 0x18, 0xFF},
		Panel:      color.RGBA{0x1A, 0x1E, 0x24, 0xFF},
		PanelAlt:   color.RGBA{0x22, 0x28, 0x31, 0xFF},
		Border:     color.RGBA{0x2E, 0x35, 0x40, 0xFF},
		Text:       color.RGBA{0xE8, 0xEA, 0xED, 0xFF},
		Muted:      color.RGBA{0xA7, 0xB0, 0xBA, 0xFF},
		Accent:     color.RGBA{0x56, 0xB4, 0xE9, 0xFF},
		Grid:       color.RGBA{0x6C, 0x65, 0x5A, 0xFF},
		Shadow:     color.RGBA{0x00, 0x00, 0x00, 0x7A},
		BoardTop:   color.RGBA{0x58, 0x52, 0x49, 0xFF},
		BoardSide:  color.RGBA{0x34, 0x30, 0x2A, 0xFF},
		Roles:      rolePalette(true),
	}
}

func rolePalette(dark bool) [9]color.RGBA {
	return [9]color.RGBA{
		engine.RolePrimary:   {0x00, 0x72, 0xB2, 0xFF},
		engine.RoleSecondary: {0xE6, 0x9F, 0x00, 0xFF},
		engine.RoleTertiary:  {0x00, 0x9E, 0x73, 0xFF},
		engine.RoleAlert:     {0xD5, 0x5E, 0x00, 0xFF},
		engine.RoleNeutral:   {0x7F, 0x8C, 0x8D, 0xFF},
		engine.RoleSky:       {0x56, 0xB4, 0xE9, 0xFF},
		engine.RoleYellow:    {0xF0, 0xE4, 0x42, 0xFF},
		engine.RolePurple:    {0xCC, 0x79, 0xA7, 0xFF},
		engine.RoleCharcoal:  {0x33, 0x38, 0x3D, 0xFF},
	}
}

func (t *Theme) Role(role engine.Role) color.RGBA {
	if int(role) < 0 || int(role) >= len(t.Roles) {
		return t.Roles[engine.RoleCharcoal]
	}
	return t.Roles[role]
}

func (t *Theme) Toggle() *Theme {
	if t.Dark {
		return LightTheme()
	}
	return DarkTheme()
}

// WithAlpha returns a premultiplied colour with the given alpha. Ebitengine
// treats color.RGBA values as alpha-premultiplied, so RGB must be scaled too;
// otherwise translucent fills render far too bright.
func WithAlpha(c color.RGBA, a uint8) color.RGBA {
	af := float64(a) / 255
	return color.RGBA{
		R: uint8(float64(c.R) * af),
		G: uint8(float64(c.G) * af),
		B: uint8(float64(c.B) * af),
		A: a,
	}
}

func LerpColor(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t)
	}
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), mix(a.A, b.A)}
}
