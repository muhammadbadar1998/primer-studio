package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func livePartner(w *engine.World, a *engine.Agent) int {
	if w == nil || a == nil || a.Partner == 0 {
		return 0
	}
	if pi, ok := w.Find(a.Partner); ok && w.Agents[pi].Alive {
		return a.Partner
	}
	return 0
}

// PickSpotlightTarget selects an active blob (and optional live partner) for the
// Spotlight follow camera, keeping sticky hysteresis across holdTicks < 240.
func PickSpotlightTarget(w *engine.World, currentID, holdTicks int) (primaryID, partnerID int) {
	if w == nil {
		return 0, 0
	}
	if currentID > 0 && holdTicks < 240 {
		if idx, ok := w.Find(currentID); ok && w.Agents[idx].Alive {
			return currentID, livePartner(w, &w.Agents[idx])
		}
	}
	for i := len(w.Events) - 1; i >= 0; i-- {
		ev := w.Events[i]
		if w.Tick-ev.StartTick > 90 || !render.IsAmbientEvent(ev) || ev.TargetID <= 0 {
			continue
		}
		if idx, ok := w.Find(ev.TargetID); ok && w.Agents[idx].Alive {
			return ev.TargetID, livePartner(w, &w.Agents[idx])
		}
	}
	var best *engine.Agent
	bestTier := -1
	bestSpeed2 := -1.0
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		tier := 1
		if livePartner(w, ag) != 0 || ag.ClaimFood != 0 {
			tier = 3
		} else if ag.InfectionState == 2 {
			tier = 2
		}
		sp2 := ag.VX*ag.VX + ag.VY*ag.VY
		if tier > bestTier || (tier == bestTier && (sp2 > bestSpeed2 || (sp2 == bestSpeed2 && (best == nil || ag.ID < best.ID)))) {
			best = ag
			bestTier = tier
			bestSpeed2 = sp2
		}
	}
	if best != nil {
		return best.ID, livePartner(w, best)
	}
	return 0, 0
}

// SpotlightCameraTarget computes the zoomed isometric camera origin and zoom
// level centered on the primary agent (or midpoint of a close active pair).
func SpotlightCameraTarget(bounds float64, board image.Rectangle, px, py float64, hasPartner bool, qx, qy float64) (originX, originY, zoom float64) {
	var fit render.Camera
	fit.Fit(bounds, board)
	fx, fy := px, py
	zoom = clampFloat(fit.Zoom*2.15, 1.05, 1.75)
	if hasPartner {
		d := math.Hypot(px-qx, py-qy)
		if d <= 180 {
			fx, fy = (px+qx)/2, (py+qy)/2
			if d > 60 {
				zoom *= clampFloat(120/d, 0.72, 1.0)
			}
		}
	}
	cx := float64(board.Min.X + board.Dx()/2)
	cy := float64(board.Min.Y + board.Dy()/2)
	originX = cx - (fx-fy)*0.8660254037844386*zoom
	originY = cy - (fx+fy)*0.5*zoom
	return originX, originY, zoom
}

// ModuleRuleBanner returns a concise 1-line plain-English rule summary for a module.
func ModuleRuleBanner(modID engine.ModuleID) string {
	switch modID {
	case engine.ModuleNatural:
		return "Eat 1 food to survive; eat 2 to split. Faster & larger blobs burn more energy."
	case engine.ModuleHawkDove:
		return "Doves share food; Hawks steal from Doves—but Hawks hurt each other when they clash."
	case engine.ModuleAltruism:
		return "Alarm callers warn neighbors at personal risk; kinship or green-beard tags sustain altruism."
	case engine.ModulePD:
		return "Pairs play repeated rounds: cooperation pays well unless defectors exploit you."
	case engine.ModuleRPS:
		return "Rock beats Scissors, Scissors beats Paper, Paper beats Rock—spatial clumps form cycles."
	case engine.ModuleMarket:
		return "Buyers & sellers negotiate stall prices; trades clear only when bid >= ask."
	case engine.ModuleEpidemic:
		return "Infected blobs spread disease inside communities; travel bridges & distancing shape waves."
	case engine.ModuleSociety:
		return "Foragers, Builders, Traders & Raiders share finite regenerating groves, granaries, and shelters."
	case engine.ModuleSandbox:
		return "Compose custom traits, payoffs, and predators to test your own evolutionary rules."
	default:
		return ""
	}
}

// PresetRuleBanner returns a concise 1-line plain-English rule summary for a built-in preset.
func PresetRuleBanner(presetID string) string {
	switch presetID {
	case "natural-speed-size":
		return "Speed vs size trade-off: faster foragers grab food first, but burn more energy each tick."
	case "natural-sense-scarce":
		return "Scarce food clusters: wider sense finds distant patches, but costs daily energy."
	case "hawk-dove-balanced":
		return "Balanced Hawk-Dove (V=2, C=3): Hawks steal safely until clashes push share toward V/C."
	case "hawk-dove-takeover":
		return "Hawk takeover (V=3 ≥ C=2): fighting pays more than sharing, so Hawks invade."
	case "green-beard-collapse":
		return "Green-beard altruism: tag mutation spawns fake beards that take warnings without calling."
	case "kin-hamilton":
		return "Hamilton's rule (rB > C): close kin share alarm benefits, sustaining self-sacrifice."
	case "tit-for-tat":
		return "Tit-for-Tat vs defectors: start nice, mirror your partner, and protect cooperators."
	case "rps-spatial-vs-mixed":
		return "Spatial vs well-mixed RPS: local neighborhoods sustain swirling rock-paper-scissors waves."
	case "market-ceiling-shock":
		return "Free market then day-25 price ceiling: watch surplus shrink when trades are capped."
	case "epidemic-endemic-waves":
		return "Two communities with waning immunity: travel bridges re-seed endemic infection waves."
	case "society-commons":
		return "Open commons vs private plots: compare tragedy of the commons with stewarded granary buffers."
	case "society-drought-granaries":
		return "Drought & Granaries: Builders stock silos before Day-12 severe drought cuts grove regrowth."
	case "society-living-civ":
		return "Living Civilization: traits evolve as citizens build granaries before Day-10 drought and Day-16 plague."
	default:
		return ""
	}
}

// StoryBannerText chooses the highest-priority 1-line banner for the stage top strip.
func StoryBannerText(modID engine.ModuleID, presetID string, day int, schedule []engine.ScheduledChange, spotlightOn bool, w *engine.World, spotID int) string {
	for _, c := range schedule {
		if c.Day == day && c.Label != "" {
			return fmt.Sprintf("Day %d event: %s — watch how the system adapts.", day, c.Label)
		}
	}
	if spotlightOn && w != nil && spotID > 0 {
		for i := len(w.Events) - 1; i >= 0; i-- {
			ev := w.Events[i]
			if ev.TargetID == spotID && w.Tick-ev.StartTick <= 60 {
				if lbl := render.EventLabel(ev); lbl != "" {
					return "Spotlight: " + lbl
				}
			}
		}
	}
	if presetID != "" {
		if b := PresetRuleBanner(presetID); b != "" {
			return b
		}
	}
	return ModuleRuleBanner(modID)
}

func storyBannerRect(stage, hud, inspector image.Rectangle, textW float64) image.Rectangle {
	left := stage.Min.X + 12
	if !hud.Empty() {
		left = hud.Max.X + 10
	}
	right := stage.Max.X - 12
	if !inspector.Empty() && inspector.Min.X > stage.Min.X && inspector.Min.X < stage.Max.X {
		right = min(right, inspector.Min.X-10)
	}
	avail := right - left
	if avail < 140 {
		return image.Rectangle{}
	}
	w := min(avail, max(140, int(math.Ceil(textW))+24))
	x := left + (avail-w)/2
	y := stage.Min.Y + 26
	return image.Rect(x, y, x+w, y+24)
}

func (a *App) toggleSpotlight() {
	a.toggleSpotlightSide(a.activeSide())
}

func (a *App) toggleSpotlightSide(s *side) {
	if s == nil {
		return
	}
	s.spotlight = !s.spotlight
	s.spotlightID = 0
	s.spotlightPartnerID = 0
	s.spotlightTicks = 0
	if s.spotlight {
		s.follow = false
	} else {
		s.fitPending = true
	}
}

func (a *App) drawStoryBanner(dst *ebiten.Image, stage, hud, inspector image.Rectangle, spotlightOn bool, text string) image.Rectangle {
	if text == "" {
		return image.Rectangle{}
	}
	tw, _ := a.tk.txt.Measure(text, 10.5, false, false)
	rect := storyBannerRect(stage, hud, inspector, tw)
	if rect.Empty() {
		return image.Rectangle{}
	}
	text = a.tk.txt.Truncate(text, float64(rect.Dx()-18), 10.5, false, false)
	border := a.th.Border
	if spotlightOn {
		border = a.th.Role(engine.RoleYellow)
	}
	render.FillRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 7, render.WithAlpha(a.th.PanelAlt, 0xE0))
	render.StrokeRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 7, 1, render.WithAlpha(border, 0xD0))
	cx := float64(rect.Min.X) + float64(rect.Dx())/2
	a.tk.txt.DrawCentered(dst, text, cx, float64(rect.Min.Y)+5, 10.5, a.th.Text, false, false)
	return rect
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
