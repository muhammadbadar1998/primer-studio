package ui

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func (a *App) drawTopBar(dst *ebiten.Image) {
	lay := a.lastLayout
	render.FillRoundRect(dst, 0, 0, float32(lay.W), topBarHeight, 0, a.th.Panel)
	render.StrokeLine(dst, 0, topBarHeight-0.5, float32(lay.W), topBarHeight-0.5, 1, a.th.Border, false)

	render.FillRoundRect(dst, 14, 16, 6, 22, 2, a.th.Accent)
	a.tk.txt.Draw(dst, "PRIMER STUDIO", 28, 18, 16, a.th.Text, true, false)

	infos := modules.AllInfos()
	names := make([]string, len(infos))
	current := 0
	activeCfg := a.activeSide().eng.Config().ModuleID
	for i, info := range infos {
		names[i] = info.Short
		if info.ID == activeCfg {
			current = i
		}
	}

	right := int(lay.W) - 14
	buttonY := 13
	buttonH := 28

	splitRect := image.Rect(right-48, buttonY, right, buttonY+buttonH)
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
	right -= 54

	if lay.W >= 1500 {
		fitRect := image.Rect(right-40, buttonY, right, buttonY+buttonH)
		if a.tk.button(dst, "fit", fitRect, "Fit", buttonNormal) {
			a.fitActive()
		}
		if a.tk.hover(fitRect) {
			a.tk.noteTooltip("Fit the active side's board to its stage.")
		}
		right -= 46
	}

	randRect := image.Rect(right-36, buttonY, right, buttonY+buttonH)
	if a.tk.button(dst, "rand", randRect, "Rnd", buttonNormal) {
		a.randomizeSeed()
	}
	if a.tk.hover(randRect) {
		a.tk.noteTooltip("Draw a new random seed and restart the run.")
	}
	right -= 42
	seedRect := image.Rect(right-82, buttonY, right, buttonY+buttonH)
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
	seedLabel := "seed"
	sw, _ := a.tk.txt.Measure(seedLabel, 10, false, false)
	a.tk.txt.Draw(dst, seedLabel, float64(seedRect.Min.X)-sw-6, float64(buttonY)+9, 10, a.th.Muted, false, false)
	right -= 112

	if a.turbo != nil && a.turbo.Running() {
		cancelRect := image.Rect(right-62, buttonY, right, buttonY+buttonH)
		if a.tk.button(dst, "turbo-cancel", cancelRect, "Cancel", buttonDanger) {
			a.cancelTurbo()
			a.toast("Turbo cancelled", false)
		}
		label := "Turbo running"
		lw, _ := a.tk.txt.Measure(label, 10, true, false)
		a.tk.txt.Draw(dst, label, float64(cancelRect.Min.X)-lw-8, float64(buttonY)+9, 10, a.th.Role(engine.RoleSecondary), true, false)
		right -= 140
	} else {
		turboRect := image.Rect(right-62, buttonY, right, buttonY+buttonH)
		if a.tk.button(dst, "turbo", turboRect, "Turbo", buttonNormal) {
			a.startTurbo(a.turboTarget())
		}
		if a.tk.hover(turboRect) {
			a.tk.noteTooltip("Fast-forward whole days in the background; the UI stays responsive.")
		}
		right -= 68
		targets := []string{"50d", "100d", "200d", "500d"}
		idx := a.turboTargetIndex()
		dropRect := image.Rect(right-66, buttonY, right, buttonY+buttonH)
		newIdx, changed := a.tk.dropdown(dst, "turbo-target", dropRect, targets, idx)
		if changed {
			a.setTurboTargetIndex(newIdx)
		}
		right -= 72
	}

	speeds := []string{"½x", "1x", "2x", "5x", "20x"}
	speedVals := []float64{0.5, 1, 2, 5, 20}
	speedIdx := 0
	for i, v := range speedVals {
		if v == a.speed {
			speedIdx = i
		}
	}
	speedRect := image.Rect(right-190, buttonY, right, buttonY+buttonH)
	if newIdx := a.tk.segmented(dst, "speed", speedRect, speeds, speedIdx); newIdx != speedIdx {
		a.setSpeed(speedVals[newIdx])
	}
	right -= 196

	resetRect := image.Rect(right-50, buttonY, right, buttonY+buttonH)
	if a.tk.button(dst, "reset", resetRect, "Reset", buttonNormal) {
		a.resetActive()
	}
	right -= 56
	dayRect := image.Rect(right-42, buttonY, right, buttonY+buttonH)
	if a.tk.button(dst, "step-day", dayRect, "Day", buttonNormal) {
		a.stepDay()
	}
	right -= 48
	tickRect := image.Rect(right-42, buttonY, right, buttonY+buttonH)
	if a.tk.button(dst, "step-tick", tickRect, "Tick", buttonNormal) {
		a.stepTick()
	}
	right -= 48
	playLabel := "Play"
	playStyle := buttonAccent
	if a.playing {
		playLabel = "Pause"
		playStyle = buttonNormal
	}
	playRect := image.Rect(right-56, buttonY, right, buttonY+buttonH)
	if a.tk.button(dst, "play", playRect, playLabel, playStyle) {
		a.playing = !a.playing
		if !a.playing {
			a.cancelTurbo()
		}
	}
	right -= 62

	if a.split {
		selRect := image.Rect(right-64, buttonY, right, buttonY+buttonH)
		if idx := a.tk.segmented(dst, "ab-side", selRect, []string{"A", "B"}, a.active); idx != a.active {
			a.active = idx
			a.inspectorOpen = false
		}
		right -= 70
	}

	moduleW := right - 164
	if moduleW > 190 {
		moduleW = 190
	}
	if moduleW < 120 {
		moduleW = 120
	}
	moduleRect := image.Rect(164, buttonY, 164+moduleW, buttonY+buttonH)
	newCurrent, changed := a.tk.dropdown(dst, "module", moduleRect, names, current)
	if changed && newCurrent != current {
		a.setModule(infos[newCurrent].ID)
	}
	if a.tk.hover(moduleRect) {
		a.tk.noteTooltip(infos[current].Name + ": " + infos[current].Description)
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
