package ui

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

const speedSegmentWidth = 205

type rightPacker struct {
	right int
	y     int
	h     int
	gap   int
}

func (p *rightPacker) next(w int) image.Rectangle {
	r := image.Rect(p.right-w, p.y, p.right, p.y+p.h)
	p.right -= w + p.gap
	return r
}

func (a *App) drawTopBar(dst *ebiten.Image) {
	lay := a.lastLayout
	render.FillRoundRect(dst, 0, 0, float32(lay.W), topBarHeight, 0, a.th.Panel)
	render.StrokeLine(dst, 0, topBarHeight-0.5, float32(lay.W), topBarHeight-0.5, 1, a.th.Border, false)

	render.FillRoundRect(dst, 14, 16, 6, 22, 2, a.th.Accent)
	brand := "PRIMER STUDIO"
	if lay.W < 1280 {
		brand = "PRIMER"
	}
	a.tk.txt.Draw(dst, brand, 28, 18, 16, a.th.Text, true, false)
	brandW, _ := a.tk.txt.Measure(brand, 16, true, false)
	brandRight := 28 + int(brandW)

	infos := modules.AllInfos()
	current := 0
	activeCfg := a.activeSide().eng.Config().ModuleID
	for i, info := range infos {
		if info.ID == activeCfg {
			current = i
		}
	}

	const buttonY = 13
	const buttonH = 28
	pack := rightPacker{right: int(lay.W) - 12, y: buttonY, h: buttonH, gap: 6}

	themeLabel := "Light"
	if !a.th.Dark {
		themeLabel = "Dark"
	}
	themeRect := pack.next(48)
	if a.tk.button(dst, "theme", themeRect, themeLabel, buttonNormal) {
		a.toggleTheme()
	}
	if a.tk.hover(themeRect) {
		a.tk.noteTooltip("Switch between Dark and Light themes (T).")
	}

	sfxLabel := "SFX"
	sfxStyle := buttonNormal
	if a.sfx != nil && a.sfx.Muted() {
		sfxLabel = "Mute"
		sfxStyle = buttonDanger
	}
	sfxRect := pack.next(42)
	if a.tk.button(dst, "mute", sfxRect, sfxLabel, sfxStyle) {
		a.toggleMute()
	}
	if a.tk.hover(sfxRect) {
		a.tk.noteTooltip("Toggle procedural sound effects (M).")
	}

	labStyle := buttonNormal
	if a.labOpen {
		labStyle = buttonAccent
	}
	labRect := pack.next(42)
	if a.tk.button(dst, "lab", labRect, "Lab", labStyle) {
		a.setLabMode(!a.labOpen)
	}
	if a.tk.hover(labRect) {
		a.tk.noteTooltip("Show or hide Lab controls (parameters, presets, A/B compare, Seed & Turbo).")
	}

	shareRect := pack.next(46)
	if a.tk.button(dst, "share", shareRect, "Share", buttonNormal) {
		a.shareActiveScenario()
	}
	if a.tk.hover(shareRect) {
		a.tk.noteTooltip("Generate a shareable scenario URL link for this module, seed & rules.")
	}

	if a.labOpen || a.cinema {
		cineStyle := buttonNormal
		if a.cinema {
			cineStyle = buttonAccent
		}
		cineRect := pack.next(44)
		if a.tk.button(dst, "cinema", cineRect, "Cine", cineStyle) {
			a.toggleCinema()
		}
		if a.tk.hover(cineRect) {
			a.tk.noteTooltip("Toggle Cinema / Play Mode (H) — hides sidebar & engineering chrome.")
		}
	}

	if a.labOpen || a.split {
		splitRect := pack.next(38)
		splitStyle := buttonNormal
		if a.split {
			splitStyle = buttonAccent
		}
		if a.tk.button(dst, "split", splitRect, "A/B", splitStyle) {
			a.setSplit(!a.split)
		}
		if a.tk.hover(splitRect) {
			a.tk.noteTooltip("Split into A and B sides with the same seed to compare rules.")
		}
	}

	if a.labOpen {
		if lay.W >= 1220 {
			fitRect := pack.next(34)
			if a.tk.button(dst, "fit", fitRect, "Fit", buttonNormal) {
				a.fitActive()
			}
			if a.tk.hover(fitRect) {
				a.tk.noteTooltip("Fit the active side's board to its stage (F).")
			}
		}

		randRect := pack.next(38)
		if a.tk.button(dst, "rand", randRect, "Rnd", buttonNormal) {
			a.randomizeSeed()
		}
		if a.tk.hover(randRect) {
			a.tk.noteTooltip("Draw a new random seed and restart the run.")
		}

		seedRect := pack.next(72)
		value, changed, submitted := a.tk.textField(dst, "seed", seedRect, a.seedText, 10)
		if changed {
			a.seedText = value
		}
		if submitted {
			if seed, err := strconv.ParseInt(value, 10, 64); err == nil {
				a.applySeed(seed)
			} else {
				a.toast("Seed must be an integer", true)
			}
		}
		if a.tk.hover(seedRect) {
			a.tk.noteTooltip("Simulation RNG seed; press Enter to apply and restart.")
		}
		if lay.W >= 1240 {
			seedLabel := "seed"
			sw, _ := a.tk.txt.Measure(seedLabel, 10, false, false)
			a.tk.txt.Draw(dst, seedLabel, float64(seedRect.Min.X)-sw-5, float64(buttonY)+9, 10, a.th.Muted, false, false)
			pack.right -= int(sw) + 6
		}
	}

	if a.turbo != nil && a.turbo.Running() {
		cancelRect := pack.next(58)
		if a.tk.button(dst, "turbo-cancel", cancelRect, "Cancel", buttonDanger) {
			a.cancelTurbo()
			a.toast("Turbo cancelled", false)
		}
		label := "Turbo"
		lw, _ := a.tk.txt.Measure(label, 10, true, false)
		a.tk.txt.Draw(dst, label, float64(cancelRect.Min.X)-lw-6, float64(buttonY)+9, 10, a.th.Role(engine.RoleSecondary), true, false)
		pack.right -= int(lw) + 10
	} else if a.labOpen {
		turboRect := pack.next(52)
		if a.tk.button(dst, "turbo", turboRect, "Turbo", buttonNormal) {
			a.startTurbo(a.turboTarget())
		}
		if a.tk.hover(turboRect) {
			a.tk.noteTooltip("Fast-forward whole days in the background; the UI stays responsive.")
		}
		targets := []string{"50d", "100d", "200d", "500d"}
		idx := a.turboTargetIndex()
		dropRect := pack.next(54)
		newIdx, changed := a.tk.dropdown(dst, "turbo-target", dropRect, targets, idx)
		if changed {
			a.setTurboTargetIndex(newIdx)
		}
	}

	speeds := []string{"½x", "1x", "2x", "5x", "20x"}
	speedVals := []float64{0.5, 1, 2, 5, 20}
	speedIdx := 1
	for i, v := range speedVals {
		if v == a.speed {
			speedIdx = i
		}
	}
	speedRect := pack.next(speedSegmentWidth)
	if newIdx := a.tk.segmented(dst, "speed", speedRect, speeds, speedIdx); newIdx != speedIdx {
		a.setSpeed(speedVals[newIdx])
	}

	resetRect := pack.next(46)
	if a.tk.button(dst, "reset", resetRect, "Reset", buttonNormal) {
		a.resetActive()
	}
	if a.labOpen {
		dayRect := pack.next(36)
		if a.tk.button(dst, "step-day", dayRect, "Day", buttonNormal) {
			a.stepDay()
		}
		tickRect := pack.next(38)
		if a.tk.button(dst, "step-tick", tickRect, "Tick", buttonNormal) {
			a.stepTick()
		}
	}
	playLabel := "Play"
	playStyle := buttonAccent
	if a.playing {
		playLabel = "Pause"
		playStyle = buttonNormal
	}
	playRect := pack.next(52)
	if a.tk.button(dst, "play", playRect, playLabel, playStyle) {
		a.playing = !a.playing
		if a.playing {
			a.welcomeDismissed = true
			if a.sfx != nil {
				a.sfx.Unlock()
			}
		}
		if !a.playing {
			a.cancelTurbo()
		}
	}

	if a.split {
		selRect := pack.next(54)
		if idx := a.tk.segmented(dst, "ab-side", selRect, []string{"A", "B"}, a.active); idx != a.active {
			a.setActiveSide(idx)
		}
	}

	moduleLeft := brandRight + 10
	moduleMaxRight := pack.right - 2
	moduleW := moduleMaxRight - moduleLeft
	maxModuleW := 225
	if a.labOpen {
		maxModuleW = 190
	}
	if moduleW > maxModuleW {
		moduleW = maxModuleW
	}
	names := make([]string, len(infos))
	for i, info := range infos {
		if moduleW >= 180 {
			names[i] = info.Name
		} else {
			names[i] = info.Short
		}
	}
	if moduleW >= 60 {
		moduleRect := image.Rect(moduleLeft, buttonY, moduleLeft+moduleW, buttonY+buttonH)
		newCurrent, changed := a.tk.dropdown(dst, "module", moduleRect, names, current)
		if changed && newCurrent != current {
			a.setModule(infos[newCurrent].ID)
		}
		if a.tk.hover(moduleRect) {
			a.tk.noteTooltip(infos[current].Name + ": " + infos[current].Description)
		}
	}
}

func (a *App) turboTarget() int {
	targets := []int{50, 100, 200, 500}
	idx := a.turboTargetIndex()
	return targets[idx]
}

func (a *App) turboTargetIndex() int {
	if a.turboTargetDays <= 0 {
		return 1
	}
	targets := []int{50, 100, 200, 500}
	for i, v := range targets {
		if v == a.turboTargetDays {
			return i
		}
	}
	return 1
}

func (a *App) setTurboTargetIndex(i int) {
	targets := []int{50, 100, 200, 500}
	if i >= 0 && i < len(targets) {
		a.turboTargetDays = targets[i]
	}
}
