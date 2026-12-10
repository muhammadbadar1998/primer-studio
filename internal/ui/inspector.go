package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func inspectorCardRect(lay layout, active, fieldCount, logCount int, alive bool) image.Rectangle {
	if lay.Inspector.Dx() <= 0 || lay.Inspector.Dy() <= 0 {
		return image.Rectangle{}
	}
	pane := lay.Stage
	if active >= 0 && active < lay.StageCount && lay.Stages[active].Dx() >= 260 {
		pane = lay.Stages[active]
	}
	w := min(lay.Inspector.Dx(), pane.Dx()-24)
	if w <= 0 {
		return image.Rectangle{}
	}
	h := 92
	if alive {
		h = 66 + fieldCount*18 + 8
		if logCount > 0 {
			shown := min(logCount, 6)
			h += 24 + shown*14
		}
	}
	if h < 92 {
		h = 92
	}
	if h > lay.Inspector.Dy() {
		h = lay.Inspector.Dy()
	}
	top := lay.Inspector.Min.Y
	return image.Rect(pane.Max.X-w-12, top, pane.Max.X-12, top+h)
}

func (a *App) drawInspector(dst *ebiten.Image) {
	a.inspectorRect = image.Rectangle{}
	if !a.inspectorOpen {
		return
	}
	s := a.activeSide()
	if s == nil || s.selectedID == 0 {
		return
	}
	if a.lastLayout.Inspector.Dx() <= 0 {
		return
	}

	var info engine.AgentInfo
	alive := false
	a.viewWorld(s, func(w *engine.World, m engine.Module, _ *engine.History) {
		if idx, ok := w.Find(s.selectedID); ok {
			agent := &w.Agents[idx]
			if agent.Alive {
				info = m.DescribeAgent(w, agent)
				alive = true
			}
		}
	})
	if !alive {
		info = engine.AgentInfo{Title: fmt.Sprintf("Agent #%d", s.selectedID)}
	}
	rect := inspectorCardRect(a.lastLayout, a.active, len(info.Fields), len(info.Log), alive)
	if rect.Dx() <= 0 {
		return
	}
	a.inspectorRect = rect

	render.FillRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 9, render.WithAlpha(a.th.Panel, 0xF8))
	render.StrokeRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 9, 1, a.th.Border)
	title := a.tk.txt.Truncate(info.Title, float64(rect.Dx())-48, 14, true, false)
	a.tk.txt.Draw(dst, title, float64(rect.Min.X)+12, float64(rect.Min.Y)+9, 14, a.th.Text, true, false)
	closeRect := image.Rect(rect.Max.X-30, rect.Min.Y+7, rect.Max.X-8, rect.Min.Y+29)
	if a.tk.button(dst, "insp-close", closeRect, "x", buttonGhost) {
		a.inspectorOpen = false
	}
	followRect := image.Rect(rect.Min.X+10, rect.Min.Y+32, rect.Min.X+138, rect.Min.Y+54)
	value, changed := a.tk.checkbox(dst, "insp-follow", followRect, "Follow camera", s.follow)
	if changed {
		s.follow = value
	}
	senseRect := image.Rect(rect.Min.X+146, rect.Min.Y+32, rect.Max.X-10, rect.Min.Y+54)
	senseVal, senseChanged := a.tk.checkbox(dst, "insp-sense", senseRect, "Sense ring", a.showSense)
	if senseChanged {
		a.showSense = senseVal
	}

	y := float64(rect.Min.Y) + 60
	rowW := float64(rect.Dx()) - 24
	if !alive {
		a.tk.txt.Draw(dst, "This agent is no longer alive in the viewed snapshot.", float64(rect.Min.X)+12, y, 10, a.th.Role(engine.RoleAlert), false, false)
		return
	}
	for _, field := range info.Fields {
		if y+18 > float64(rect.Max.Y)-60 {
			break
		}
		a.tk.txt.Draw(dst, field.Label, float64(rect.Min.X)+12, y, 10, a.th.Muted, false, false)
		val := a.tk.txt.Truncate(field.Value, rowW-96, 10, false, true)
		vw, _ := a.tk.txt.Measure(val, 10, false, true)
		a.tk.txt.Draw(dst, val, float64(rect.Max.X)-12-vw, y, 10, a.th.Text, false, true)
		y += 18
	}
	if len(info.Log) > 0 {
		y += 4
		a.tk.drawSectionLabel(dst, float64(rect.Min.X)+12, y, "Recent decisions")
		y += 16
		start := 0
		if len(info.Log) > 6 {
			start = len(info.Log) - 6
		}
		for _, line := range info.Log[start:] {
			if y+14 > float64(rect.Max.Y)-8 {
				break
			}
			a.tk.txt.Draw(dst, a.tk.txt.Truncate("- "+line, rowW, 9, false, false), float64(rect.Min.X)+12, y, 9, a.th.Muted, false, false)
			y += 14
		}
	}
}
