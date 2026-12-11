package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

type quickScenario struct {
	label    string
	presetID string
}

var quickScenarios = []quickScenario{
	{label: "Society", presetID: "society-drought-granaries"},
	{label: "Hawk vs Dove", presetID: "hawk-dove-balanced"},
	{label: "Traits", presetID: "natural-speed-size"},
	{label: "Epidemic", presetID: "epidemic-endemic-waves"},
}

func welcomeCardRect(stage, toolbar image.Rectangle) image.Rectangle {
	if stage.Dx() < 290 || stage.Dy() < 260 {
		return image.Rectangle{}
	}
	w := min(472, stage.Dx()-28)
	const h = 216
	y := toolbar.Min.Y - h - 10
	if y < stage.Min.Y+36 {
		return image.Rectangle{}
	}
	x := toolbar.Min.X + (toolbar.Dx()-w)/2
	if x < stage.Min.X+14 {
		x = stage.Min.X + 14
	}
	if x+w > stage.Max.X-14 {
		x = stage.Max.X - 14 - w
	}
	return image.Rect(x, y, x+w, y+h)
}

func (a *App) loadPresetByID(id string) bool {
	for _, p := range presets.All() {
		if p.ID == id {
			a.loadPreset(p)
			return true
		}
	}
	return false
}

func (a *App) drawWelcomeBrief(dst *ebiten.Image, stage, toolbar image.Rectangle, info engine.ModuleInfo, stats stageStats) image.Rectangle {
	r := welcomeCardRect(stage, toolbar)
	if r.Empty() {
		return a.drawStartCTA(dst, stage, toolbar)
	}

	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 11, render.WithAlpha(a.th.Panel, 0xF5))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 11, 1.2, render.WithAlpha(a.th.Border, 0xE0))

	title := info.Name
	if title == "" {
		title = "Primer Studio"
	}
	a.tk.txt.Draw(dst, title, float64(r.Min.X+14), float64(r.Min.Y+10), 14, a.th.Text, true, false)

	totalChallenges := len(BuiltinChallenges())
	earnedMedals := a.earnedMedalCount()
	medalBadge := fmt.Sprintf("Medals %d/%d", earnedMedals, totalChallenges)
	mbw, _ := a.tk.txt.Measure(medalBadge, 10, true, false)
	mbClr := a.th.Muted
	if earnedMedals > 0 {
		mbClr = a.th.Role(engine.RoleYellow)
	}
	a.tk.txt.Draw(dst, medalBadge, float64(r.Max.X-34)-mbw, float64(r.Min.Y+12), 10, mbClr, true, false)

	closeRect := image.Rect(r.Max.X-28, r.Min.Y+7, r.Max.X-8, r.Min.Y+27)
	if a.tk.button(dst, "welcome-close", closeRect, "x", buttonGhost) {
		a.welcomeDismissed = true
	}

	rule := stats.banner
	if rule == "" {
		rule = ModuleRuleBanner(info.ID)
	}
	if rule == "" {
		rule = info.Description
	}
	rule = a.tk.txt.Truncate(rule, float64(r.Dx()-28), 11, false, false)
	a.tk.txt.Draw(dst, rule, float64(r.Min.X+14), float64(r.Min.Y+30), 11, a.th.Muted, false, false)

	// Cast legend with live sprite thumbnails so every blob makes immediate sense.
	castY := r.Min.Y + 52
	castItems := stats.story.Legend
	if len(castItems) > 4 {
		castItems = castItems[:4]
	}
	colW := (r.Dx() - 28) / 2
	for idx, item := range castItems {
		col := idx % 2
		row := idx / 2
		ix := float64(r.Min.X+14+col*colW) + 8
		iy := float64(castY+row*26) + 9
		render.DrawLegendSwatch(dst, a.th, float32(ix), float32(iy), item)
		lbl := item.Label
		if item.Detail != "" {
			lbl += " — " + item.Detail
		}
		lbl = a.tk.txt.Truncate(lbl, float64(colW-24), 10, false, false)
		a.tk.txt.Draw(dst, lbl, ix+12, iy-6, 10, a.th.Text, false, false)
	}

	// Quick-start scenario strip.
	pickY := r.Min.Y + 114
	a.tk.txt.Draw(dst, "Quick scenarios:", float64(r.Min.X+14), float64(pickY), 10, a.th.Muted, true, false)
	btnY := pickY + 16
	const gap = 6
	btnW := (r.Dx() - 28 - (len(quickScenarios)-1)*gap) / len(quickScenarios)
	for idx, qs := range quickScenarios {
		br := image.Rect(r.Min.X+14+idx*(btnW+gap), btnY, r.Min.X+14+idx*(btnW+gap)+btnW, btnY+24)
		style := buttonNormal
		if a.sides[a.active] != nil && a.sides[a.active].presetID == qs.presetID {
			style = buttonAccent
		}
		lbl := a.tk.txt.Truncate(qs.label, float64(btnW-8), 10, true, false)
		if a.tk.button(dst, "welcome-qs-"+qs.presetID, br, lbl, style) {
			a.loadPresetByID(qs.presetID)
		}
	}

	// Bottom CTA row.
	actY := r.Max.Y - 40
	labBtnW := 96
	startW := r.Dx() - 28 - labBtnW - 8
	startRect := image.Rect(r.Min.X+14, actY, r.Min.X+14+startW, actY+28)
	if a.tk.button(dst, "welcome-start", startRect, "Start Simulation (Space)", buttonAccent) {
		a.playing = true
		a.welcomeDismissed = true
		if a.sfx != nil {
			a.sfx.Unlock()
		}
	}
	labRect := image.Rect(startRect.Max.X+8, actY, r.Max.X-14, actY+28)
	if a.tk.button(dst, "welcome-lab", labRect, "Open Lab", buttonNormal) {
		a.setLabMode(true)
	}
	if a.tk.hover(labRect) {
		a.tk.noteTooltip("Open Lab parameters, presets, A/B compare, Seed, and Turbo tools.")
	}
	return r
}
