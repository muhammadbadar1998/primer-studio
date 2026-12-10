package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/chartmath"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func (a *App) drawTimeline(dst *ebiten.Image) {
	lay := a.lastLayout
	r := lay.Timeline
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, a.th.Panel)
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 10, 1, a.th.Border)
	a.tk.drawSectionLabel(dst, float64(r.Min.X)+12, float64(r.Min.Y)+6, "Timeline")

	s := a.activeSide()
	right := r.Max.X - 12
	if s.scrubbed >= 0 {
		branchRect := image.Rect(right-118, r.Min.Y+4, right, r.Min.Y+24)
		if a.tk.button(dst, "tl-branch", branchRect, "Branch From Here", buttonAccent) {
			a.branchDay = s.scrubbed
			a.modal = modalBranch
		}
		right -= 124
		resumeRect := image.Rect(right-92, r.Min.Y+4, right, r.Min.Y+24)
		if a.tk.button(dst, "tl-resume", resumeRect, "Resume Live", buttonNormal) {
			s.scrubbed = -1
		}
		right -= 98
		status := fmt.Sprintf("Viewing day %d snapshot", s.scrubbed)
		sw, _ := a.tk.txt.Measure(status, 10, false, false)
		sx := float64(right) - sw - 6
		minX := float64(r.Min.X) + 84
		if sx >= minX {
			a.tk.txt.Draw(dst, status, sx, float64(r.Min.Y)+8, 10, a.th.Role(engine.RoleSecondary), false, false)
		}
	} else {
		hint := "Click a completed day to inspect; branch to fork history"
		hw, _ := a.tk.txt.Measure(hint, 9, false, false)
		a.tk.txt.Draw(dst, hint, float64(right)-hw, float64(r.Min.Y)+8, 9, a.th.Muted, false, false)
	}

	headH := 26.0
	lanes := a.sideCount()
	laneH := (float64(r.Dy()) - headH - 8) / float64(lanes)
	if laneH < 18 {
		laneH = 18
	}
	trackLeft := float64(r.Min.X) + 46
	trackRight := float64(r.Max.X) - 16
	if s.scrubbed >= 0 {
		trackRight = float64(r.Max.X) - 20
	}
	trackW := trackRight - trackLeft
	if trackW < 80 {
		return
	}

	hoverSide := -1
	hoverDay := 0
	for i := 0; i < lanes; i++ {
		side := a.sides[i]
		if side == nil {
			continue
		}
		laneTop := float64(r.Min.Y) + headH + float64(i)*laneH
		lane := image.Rect(r.Min.X+8, int(laneTop), r.Max.X-8, int(laneTop+laneH))
		labelStyle := a.th.Muted
		if i == a.active {
			labelStyle = a.th.Accent
		}
		a.tk.txt.Draw(dst, string(rune('A'+i)), float64(lane.Min.X)+8, laneTop+laneH/2-7, 11, labelStyle, true, false)

		days := a.snapshotDays(side)
		liveDay := side.eng.Day()
		minDay := float64(liveDay)
		maxDay := float64(liveDay)
		if len(days) > 0 {
			minDay = float64(days[0])
			if float64(days[len(days)-1]) > maxDay {
				maxDay = float64(days[len(days)-1])
			}
			if minDay > float64(liveDay) {
				minDay = float64(liveDay)
			}
		}
		if maxDay <= minDay {
			maxDay = minDay + 1
		}
		trackY := laneTop + laneH/2
		render.FillRoundRect(dst, float32(trackLeft), float32(trackY)-2, float32(trackW), 4, 2, a.th.PanelAlt)
		stride := 1
		if len(days) > 90 {
			stride = len(days) / 90
		}
		for d := 0; d < len(days); d += stride {
			x := chartmath.TimelineX(float64(days[d]), minDay, maxDay, trackLeft, trackW)
			render.StrokeLine(dst, float32(x), float32(trackY)-4, float32(x), float32(trackY)+4, 1, render.WithAlpha(a.th.Grid, 0xF0), true)
		}
		for _, change := range side.eng.Schedule() {
			x := chartmath.TimelineX(float64(change.Day), minDay, maxDay, trackLeft, trackW)
			render.Dot(dst, x, trackY-9, 3, a.th.Role(engine.RoleSecondary))
		}
		playDay := float64(liveDay)
		if side.scrubbed >= 0 {
			playDay = float64(side.scrubbed)
		}
		px := chartmath.TimelineX(playDay, minDay, maxDay, trackLeft, trackW)
		playClr := a.th.Accent
		if side.scrubbed >= 0 {
			playClr = a.th.Role(engine.RoleSecondary)
		}
		render.StrokeLine(dst, float32(px), float32(trackY)-7, float32(px), float32(trackY)+7, 2, playClr, true)
		render.FillCircle(dst, float32(px), float32(trackY), 5, playClr, true)
		render.StrokeCircle(dst, float32(px), float32(trackY), 5, 1, a.th.Panel, true)

		laneID := fmt.Sprintf("tl-lane-%d", i)
		onLane := a.tk.hover(lane) && a.in.MY >= trackY-11 && a.in.MY <= trackY+11
		if onLane {
			if day, ok := chartmath.TimelineDay(a.in.MX, minDay, maxDay, trackLeft, trackW); ok {
				hoverSide = i
				hoverDay = day
			}
			if a.in.JustDown && a.tk.active == "" && !a.tk.menuBlocking() && a.modal == modalNone {
				a.tk.active = laneID
			}
		}
		if a.tk.active == laneID {
			if a.in.Down || a.in.JustDown {
				if day, ok := chartmath.TimelineDay(a.in.MX, minDay, maxDay, trackLeft, trackW); ok {
					hoverSide = i
					hoverDay = day
					a.setActiveSide(i)
					a.scrubTo(i, day)
				}
			}
			if a.in.JustUp || !a.in.Down {
				a.tk.active = ""
				a.tk.consumeClick()
			}
		}
	}

	if hoverSide >= 0 {
		a.drawTimelineTooltip(dst, hoverSide, hoverDay, float64(r.Min.X)+46, float64(r.Min.Y)+headH-4)
	}
}

func (a *App) setActiveSide(i int) {
	if i < 0 || i >= a.sideCount() {
		return
	}
	if a.active != i {
		a.active = i
		a.inspectorOpen = false
	}
}

func (a *App) snapshotDays(s *side) []int {
	var days []int
	s.eng.ViewHistory(func(h *engine.History) {
		days = h.SnapshotDays()
	})
	return days
}

func (a *App) scrubTo(index, day int) {
	s := a.sides[index]
	days := a.snapshotDays(s)
	if len(days) == 0 {
		return
	}
	live := s.eng.Day()
	if day >= live {
		s.scrubbed = -1
		return
	}
	best := days[0]
	for _, d := range days {
		if math.Abs(float64(d-day)) < math.Abs(float64(best-day)) {
			best = d
		}
	}
	s.scrubbed = best
	a.playing = false
	a.cancelTurbo()
}

func (a *App) drawTimelineTooltip(dst *ebiten.Image, sideIndex, day int, x, y float64) {
	s := a.sides[sideIndex]
	var tel engine.Telemetry
	ok := false
	s.eng.ViewHistory(func(h *engine.History) {
		for _, t := range h.Telemetry {
			if t.Day <= day {
				tel = t
				ok = true
			}
		}
	})
	lines := []string{fmt.Sprintf("Day %d", day)}
	if ok {
		lines = append(lines, fmt.Sprintf("Population %d", tel.Population))
		for i, g := range tel.Groups {
			if i >= 3 {
				break
			}
			lines = append(lines, fmt.Sprintf("%s %d", g.Label, g.Count))
		}
	} else {
		lines = append(lines, "No telemetry yet")
	}
	width := 140.0
	height := float64(len(lines))*14 + 10
	render.FillRoundRect(dst, float32(x), float32(y-height), float32(width), float32(height), 6, render.WithAlpha(a.th.Panel, 0xF2))
	render.StrokeRoundRect(dst, float32(x), float32(y-height), float32(width), float32(height), 6, 1, a.th.Border)
	for i, line := range lines {
		a.tk.txt.Draw(dst, line, x+8, y-height+5+float64(i)*14, 10, a.th.Text, i == 0, false)
	}
}
