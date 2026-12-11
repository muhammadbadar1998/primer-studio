package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

// AccountingBeatEnabled reports whether the visible day-end accounting beat
// should play at the current playback speed and workspace state.
func AccountingBeatEnabled(speed float64, turboActive bool, scrubbed int) bool {
	return !turboActive && scrubbed < 0 && speed <= 2.0
}

func beatDurations(speed float64) (holdSec, animSec, ribbonSec float64) {
	switch {
	case speed <= 1.0:
		return 0.65, 0.90, 2.2
	case speed <= 2.0:
		return 0.40, 0.60, 1.4
	default:
		return 0, 0, 0
	}
}

// FormatDayRibbon formats the concise 1-line day-end accounting summary ribbon.
func FormatDayRibbon(modID engine.ModuleID, s engine.DaySummary) string {
	switch modID {
	case engine.ModuleEpidemic:
		return fmt.Sprintf("Day %d: %d alive · +%d born · -%d died", s.Day, s.Survived, s.Born, s.Died)
	case engine.ModuleMarket:
		return fmt.Sprintf("Day %d: %d active · -%d exited", s.Day, s.Survived, s.Died)
	case engine.ModuleSociety:
		return fmt.Sprintf("Day %d: %d citizens · +%d born · -%d starved", s.Day, s.Survived, s.Born, s.Died)
	default:
		return fmt.Sprintf("Day %d: %d survived · +%d split · -%d starved", s.Day, s.Survived, s.Born, s.Died)
	}
}

func dayRibbonRect(stage image.Rectangle, textW float64) image.Rectangle {
	w := int(math.Ceil(textW)) + 26
	maxW := stage.Dx() - 24
	if maxW < 80 {
		maxW = 80
	}
	if w > maxW {
		w = maxW
	}
	if w < 80 {
		w = 80
	}
	const h = 24
	x := stage.Min.X + (stage.Dx()-w)/2
	y := stage.Max.Y - 76
	if y < stage.Min.Y+26 {
		y = stage.Min.Y + 26
	}
	return image.Rect(x, y, x+w, y+h)
}

type dayBeat struct {
	lastEng   *engine.Engine
	lastDay   int
	active    bool
	elapsed   float64
	holdDur   float64
	animDur   float64
	ribbonDur float64
	summary   engine.DaySummary
}

func (b *dayBeat) clear() {
	b.active = false
	b.elapsed = 0
	b.summary = engine.DaySummary{}
}

func (b *dayBeat) holding() bool {
	return b.active && b.elapsed < b.holdDur
}

func (b *dayBeat) animProgress() (float64, bool) {
	if !b.active || b.animDur <= 0 || b.elapsed >= b.animDur {
		return 0, false
	}
	return b.elapsed / b.animDur, true
}

func (b *dayBeat) ribbonAlpha() (float64, bool) {
	if !b.active || b.ribbonDur <= 0 || b.elapsed >= b.ribbonDur {
		return 0, false
	}
	alpha := 1.0
	if b.elapsed < 0.15 {
		alpha = b.elapsed / 0.15
	} else if rem := b.ribbonDur - b.elapsed; rem < 0.45 {
		alpha = rem / 0.45
	}
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	return alpha, true
}

func (b *dayBeat) syncAndTick(eng *engine.Engine, dt float64, enabled bool) {
	if !enabled || eng == nil {
		b.clear()
		if eng != nil {
			b.lastEng = eng
			b.lastDay = eng.Day()
		}
		return
	}
	if b.lastEng != eng {
		b.clear()
		b.lastEng = eng
		b.lastDay = eng.Day()
		return
	}
	if b.active {
		b.elapsed += dt
		if b.elapsed >= b.ribbonDur {
			b.clear()
		}
	}
}

func (b *dayBeat) observeDay(eng *engine.Engine, speed float64, enabled bool) bool {
	if !enabled || eng == nil {
		return false
	}
	cur := eng.Day()
	if cur < b.lastDay || cur > b.lastDay+1 {
		b.clear()
		b.lastDay = cur
		return false
	}
	if cur == b.lastDay+1 {
		b.lastDay = cur
		if sum, ok := eng.LastDaySummary(); ok && sum.Day == cur-1 {
			hold, anim, ribbon := beatDurations(speed)
			if sum.Born == 0 && sum.Died == 0 {
				hold = 0
			}
			b.active = true
			b.elapsed = 0
			b.holdDur = hold
			b.animDur = anim
			b.ribbonDur = ribbon
			b.summary = sum
			return true
		}
	}
	return false
}

func (a *App) drawDayRibbon(dst *ebiten.Image, stage image.Rectangle, s *side, modID engine.ModuleID) {
	if a.toyMenuOpen || !AccountingBeatEnabled(a.speed, a.turbo != nil, s.scrubbed) {
		return
	}
	alpha, ok := s.beat.ribbonAlpha()
	if !ok || alpha <= 0.01 {
		return
	}
	text := FormatDayRibbon(modID, s.beat.summary)
	tw, _ := a.tk.txt.Measure(text, 11, true, false)
	rect := dayRibbonRect(stage, tw)
	text = a.tk.txt.Truncate(text, float64(rect.Dx())-18, 11, true, false)
	accent := a.th.Accent
	if s.beat.summary.Born > s.beat.summary.Died {
		accent = a.th.Role(engine.RoleTertiary)
	} else if s.beat.summary.Died > s.beat.summary.Born {
		accent = a.th.Role(engine.RoleAlert)
	}
	render.FillRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 12, render.WithAlpha(a.th.Panel, uint8(0xE8*alpha)))
	render.StrokeRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 12, 1.2, render.WithAlpha(accent, uint8(0xB8*alpha)))
	cx := float64(rect.Min.X) + float64(rect.Dx())/2
	a.tk.txt.DrawCentered(dst, text, cx, float64(rect.Min.Y)+5, 11, render.WithAlpha(a.th.Text, uint8(0xFF*alpha)), true, false)
}
