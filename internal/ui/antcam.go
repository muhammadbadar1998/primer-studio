package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

// AgentBio summarizes an individual blob's life story in plain English for Ant Cam.
type AgentBio struct {
	Title   string
	Tagline string
	Energy  float64
	Alive   bool
	Swatch  engine.LegendItem
}

// BuildAgentBio builds a readable miniature biography for the followed agent.
func BuildAgentBio(modID engine.ModuleID, w *engine.World, m engine.Module, a *engine.Agent) AgentBio {
	if a == nil {
		return AgentBio{Title: "Unknown", Tagline: "No agent selected"}
	}
	vis := m.Visual(w, a)
	title := fmt.Sprintf("%s #%d", vis.Label, a.ID)
	if vis.Label == "" {
		title = fmt.Sprintf("Blob #%d", a.ID)
	}
	bio := AgentBio{
		Title:  title,
		Energy: a.Energy,
		Alive:  a.Alive,
		Swatch: engine.LegendItem{
			Role:      vis.Role,
			Accessory: vis.Accessory,
			Ring:      vis.Ring,
			Swatch:    engine.SwatchBlob,
		},
	}
	if !a.Alive {
		bio.Tagline = fmt.Sprintf("Lived %dd · %d offspring", a.AgeDays, a.Offspring)
		return bio
	}

	kids := ""
	if a.Offspring == 1 {
		kids = " · 1 child"
	} else if a.Offspring > 1 {
		kids = fmt.Sprintf(" · %d children", a.Offspring)
	}

	switch modID {
	case engine.ModuleSociety:
		status := fmt.Sprintf("%.0f coins · %.1f food", a.Wealth, a.Food)
		if a.Kind == 1 && a.Surplus >= 1 {
			status = fmt.Sprintf("Hauling %.1f wood · %.0f coins", a.Surplus, a.Wealth)
		} else if a.Energy < 22 {
			status = "Hungry — seeking food"
		}
		bio.Tagline = fmt.Sprintf("Age %dd%s · %s", a.AgeDays, kids, status)
	case engine.ModuleNatural, engine.ModuleSandbox:
		bio.Tagline = fmt.Sprintf("Age %dd%s · Spd %.2f · Size %.2f", a.AgeDays, kids, a.Speed, a.Size)
	case engine.ModuleEpidemic:
		state := "Susceptible"
		switch a.InfectionState {
		case 1:
			state = "Exposed"
		case 2:
			state = "Infectious"
		case 3:
			state = "Recovered"
		}
		if a.Quarantined {
			state += " (Quarantined)"
		}
		bio.Tagline = fmt.Sprintf("Community %c · %s", 'A'+(a.Community%4+4)%4, state)
	case engine.ModuleMarket:
		if a.Kind == 0 {
			bio.Tagline = fmt.Sprintf("Buyer · Max WTP $%.0f · Bid $%.0f", a.WTP, a.Bid)
		} else {
			bio.Tagline = fmt.Sprintf("Seller · Cost $%.0f · Ask $%.0f", a.MC, a.Ask)
		}
	default:
		bio.Tagline = fmt.Sprintf("Age %dd%s · Food %.1f", a.AgeDays, kids, a.Food)
	}
	return bio
}

func antCamCardRect(stage, toolbar image.Rectangle) image.Rectangle {
	if stage.Dx() < 260 {
		return image.Rectangle{}
	}
	const w = 276
	const h = 64
	x := stage.Min.X + 12
	y := stage.Max.Y - h - 10
	if !toolbar.Empty() && toolbar.Min.X < x+w+8 {
		y = toolbar.Min.Y - h - 8
	}
	if y < stage.Min.Y+30 {
		return image.Rectangle{}
	}
	return image.Rect(x, y, x+w, y+h)
}

func (a *App) drawAntCamCard(dst *ebiten.Image, stage, toolbar image.Rectangle, s *side, modID engine.ModuleID) image.Rectangle {
	if s == nil || !s.follow || s.selectedID <= 0 {
		return image.Rectangle{}
	}
	r := antCamCardRect(stage, toolbar)
	if r.Empty() {
		return image.Rectangle{}
	}

	var bio AgentBio
	found := false
	a.viewWorld(s, func(w *engine.World, m engine.Module, _ *engine.History) {
		if idx, ok := w.Find(s.selectedID); ok {
			bio = BuildAgentBio(modID, w, m, &w.Agents[idx])
			found = true
		}
	})
	if !found {
		return image.Rectangle{}
	}

	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, render.WithAlpha(a.th.Panel, 0xF2))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, 1.2, render.WithAlpha(a.th.Accent, 0xD0))

	render.DrawLegendSwatch(dst, a.th, float32(r.Min.X+18), float32(r.Min.Y+22), bio.Swatch)

	btnX := r.Max.X - 116
	titleW := float64(btnX - (r.Min.X + 34) - 6)
	title := a.tk.txt.Truncate(bio.Title, titleW, 12, true, false)
	a.tk.txt.Draw(dst, title, float64(r.Min.X+34), float64(r.Min.Y+8), 12, a.th.Text, true, false)

	unfollowRect := image.Rect(r.Max.X-114, r.Min.Y+7, r.Max.X-58, r.Min.Y+27)
	if a.tk.button(dst, "antcam-unfollow", unfollowRect, "Unfollow", buttonGhost) {
		s.follow = false
	}
	detailsRect := image.Rect(r.Max.X-54, r.Min.Y+7, r.Max.X-8, r.Min.Y+27)
	detStyle := buttonGhost
	if a.inspectorOpen {
		detStyle = buttonAccent
	}
	if a.tk.button(dst, "antcam-details", detailsRect, "Details", detStyle) {
		a.inspectorOpen = !a.inspectorOpen
	}

	tag := a.tk.txt.Truncate(bio.Tagline, float64(r.Dx()-24), 10, false, false)
	a.tk.txt.Draw(dst, tag, float64(r.Min.X+12), float64(r.Min.Y+32), 10, a.th.Muted, false, false)

	// Mini energy bar along the bottom edge.
	pct := bio.Energy / 100.0
	if pct < 0 {
		pct = 0
	} else if pct > 1 {
		pct = 1
	}
	barX, barY, barW := float32(r.Min.X+12), float32(r.Max.Y-11), float32(r.Dx()-24)
	render.FillRoundRect(dst, barX, barY, barW, 4, 2, a.th.PanelAlt)
	if pct > 0 && bio.Alive {
		barClr := a.th.Role(engine.RoleTertiary)
		if pct < 0.25 {
			barClr = a.th.Role(engine.RoleAlert)
		}
		render.FillRoundRect(dst, barX, barY, barW*float32(pct), 4, 2, barClr)
	}
	return r
}
