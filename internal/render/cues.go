package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

// CueKind classifies a compact iconic world-event micro-cue.
type CueKind uint8

const (
	CueNone CueKind = iota
	CueClash
	CueSteal
	CueShare
	CueWin
	CueTrade
	CueNoDeal
	CueAlarm
	CueInfect
	CueRecover
	CueSplit
	CueMutate
	CueFlee
)

// EventCueKind maps a world event to its iconic micro-cue.
func EventCueKind(e engine.Event) CueKind {
	switch e.Outcome {
	case engine.OutcomeFight, engine.OutcomeDefectMutual, engine.OutcomePredation:
		return CueClash
	case engine.OutcomeSteal, engine.OutcomeCoopBetrayed:
		return CueSteal
	case engine.OutcomeShare, engine.OutcomeCoopMutual:
		return CueShare
	case engine.OutcomeDominated:
		return CueWin
	case engine.OutcomeTradeDeal:
		return CueTrade
	case engine.OutcomeNoDeal:
		return CueNoDeal
	case engine.OutcomeAlarmCall:
		return CueAlarm
	case engine.OutcomeInfect:
		return CueInfect
	}
	switch e.Kind {
	case engine.EventContest:
		return CueClash
	case engine.EventTrade:
		return CueTrade
	case engine.EventCall, engine.EventWarned:
		return CueAlarm
	case engine.EventInfected:
		return CueInfect
	case engine.EventRecovered:
		return CueRecover
	case engine.EventReproduced:
		return CueSplit
	case engine.EventMutated:
		return CueMutate
	case engine.EventFled:
		return CueFlee
	default:
		return CueNone
	}
}

func drawEventCue(dst *ebiten.Image, th *Theme, txt *Text, cx, cy float32, cue CueKind, clr color.RGBA, fade float64) {
	if cue == CueNone || fade <= 0 {
		return
	}
	const r = float32(8.5)
	bg := WithAlpha(th.Panel, uint8(0xDC*fade))
	ring := WithAlpha(clr, uint8(0xC8*fade))
	fg := WithAlpha(clr, uint8(0xFF*fade))
	vector.FillCircle(dst, cx, cy, r, bg, true)
	vector.StrokeCircle(dst, cx, cy, r, 1.3, ring, true)

	switch cue {
	case CueClash:
		drawCrossMark(dst, cx, cy, 3.6, 1.6, fg)
	case CueSteal:
		vector.StrokeLine(dst, cx-3.4, cy+2.4, cx+0.4, cy-0.8, 1.5, fg, true)
		vector.StrokeLine(dst, cx+0.4, cy-0.8, cx-0.8, cy-2.6, 1.5, fg, true)
		vector.StrokeLine(dst, cx-0.8, cy-2.6, cx+3.4, cy-2.6, 1.5, fg, true)
		vector.StrokeLine(dst, cx+3.4, cy-2.6, cx+3.0, cy+1.0, 1.5, fg, true)
	case CueShare:
		vector.StrokeLine(dst, cx-3.6, cy+0.2, cx-1.0, cy+2.8, 1.7, fg, true)
		vector.StrokeLine(dst, cx-1.0, cy+2.8, cx+3.8, cy-2.8, 1.7, fg, true)
	case CueWin:
		vector.StrokeLine(dst, cx-3.6, cy+1.8, cx, cy-2.6, 1.7, fg, true)
		vector.StrokeLine(dst, cx, cy-2.6, cx+3.6, cy+1.8, 1.7, fg, true)
	case CueTrade:
		if txt != nil {
			txt.DrawCentered(dst, "$", float64(cx), float64(cy)-5.5, 10, fg, true, false)
		} else {
			vector.StrokeLine(dst, cx, cy-4.0, cx, cy+4.0, 1.4, fg, true)
			vector.StrokeCircle(dst, cx, cy, 2.5, 1.3, fg, true)
		}
	case CueNoDeal:
		vector.StrokeCircle(dst, cx, cy, 3.6, 1.4, fg, true)
		vector.StrokeLine(dst, cx-2.6, cy+2.6, cx+2.6, cy-2.6, 1.4, fg, true)
	case CueAlarm:
		vector.StrokeLine(dst, cx, cy-4.0, cx, cy+0.8, 1.8, fg, true)
		vector.FillCircle(dst, cx, cy+3.3, 1.1, fg, true)
	case CueInfect:
		vector.FillCircle(dst, cx, cy, 2.0, fg, true)
		for _, off := range [][2]float32{{0, -4.1}, {0, 4.1}, {-3.6, -2.1}, {3.6, 2.1}, {-3.6, 2.1}, {3.6, -2.1}} {
			vector.StrokeLine(dst, cx+off[0]*0.45, cy+off[1]*0.45, cx+off[0], cy+off[1], 1.2, fg, true)
		}
	case CueRecover:
		vector.StrokeLine(dst, cx-3.5, cy, cx+3.5, cy, 1.7, fg, true)
		vector.StrokeLine(dst, cx, cy-3.5, cx, cy+3.5, 1.7, fg, true)
	case CueSplit:
		vector.FillCircle(dst, cx-2.3, cy, 2.0, fg, true)
		vector.FillCircle(dst, cx+2.3, cy, 2.0, fg, true)
	case CueMutate:
		vector.StrokeLine(dst, cx-3.8, cy, cx+3.8, cy, 1.4, fg, true)
		vector.StrokeLine(dst, cx, cy-3.8, cx, cy+3.8, 1.4, fg, true)
		vector.StrokeLine(dst, cx-2.2, cy-2.2, cx+2.2, cy+2.2, 1.1, fg, true)
		vector.StrokeLine(dst, cx-2.2, cy+2.2, cx+2.2, cy-2.2, 1.1, fg, true)
	case CueFlee:
		vector.StrokeLine(dst, cx-3.8, cy-2.6, cx-1.0, cy, 1.5, fg, true)
		vector.StrokeLine(dst, cx-3.8, cy+2.6, cx-1.0, cy, 1.5, fg, true)
		vector.StrokeLine(dst, cx+0.4, cy-2.6, cx+3.4, cy, 1.5, fg, true)
		vector.StrokeLine(dst, cx+0.4, cy+2.6, cx+3.4, cy, 1.5, fg, true)
	}
}

// DrawToolCursor renders an isometric ground-plane ring preview for active
// tabletop god tools (Food, Spawn, Zap, Herd).
func DrawToolCursor(dst *ebiten.Image, th *Theme, cam Camera, wx, wy, radius float64, tool engine.GodTool, repel bool) {
	if th == nil || tool == engine.ToolInspect {
		return
	}
	sx, sy := cam.WorldToScreen(wx, wy)
	cx, cy := float32(sx), float32(sy)

	if radius <= 0 {
		radius = 36
	}
	var r float64
	var clr color.RGBA
	switch tool {
	case engine.ToolDropFood:
		r = radius * 0.72
		clr = th.Role(engine.RoleTertiary)
	case engine.ToolSpawn:
		r = clamp(radius*0.58, 16, 36)
		clr = th.Role(engine.RoleSky)
	case engine.ToolZap:
		r = radius
		clr = th.Role(engine.RoleAlert)
	case engine.ToolHerd:
		r = radius * 1.6
		if repel {
			clr = th.Role(engine.RoleSecondary)
		} else {
			clr = th.Role(engine.RolePurple)
		}
	case engine.ToolSpecial:
		r = radius * 1.25
		clr = th.Role(engine.RoleSky)
	case engine.ToolWall:
		r = 16
		if repel {
			r = radius * 0.75
			clr = th.Role(engine.RoleAlert)
		} else {
			clr = th.Role(engine.RoleNeutral)
		}
	default:
		return
	}
	rx, ry := cam.WorldCircleRadii(r)
	if rx < 6 {
		rx, ry = 6, 3.5
	}
	FillEllipse(dst, cx, cy, float32(rx), float32(ry), WithAlpha(clr, 0x24))
	StrokeEllipse(dst, cx, cy, float32(rx), float32(ry), 1.8, WithAlpha(clr, 0xD8))

	switch tool {
	case engine.ToolDropFood:
		vector.FillCircle(dst, cx, cy, 3.2, WithAlpha(clr, 0xEA), true)
	case engine.ToolSpawn:
		arm := float32(4.5)
		vector.StrokeLine(dst, cx-arm, cy, cx+arm, cy, 1.8, clr, true)
		vector.StrokeLine(dst, cx, cy-arm, cx, cy+arm, 1.8, clr, true)
	case engine.ToolZap:
		drawCrossMark(dst, cx, cy, 4.5, 1.8, clr)
	case engine.ToolHerd:
		vector.StrokeCircle(dst, cx, cy, 4.0, 1.5, clr, true)
	case engine.ToolSpecial:
		StrokeEllipse(dst, cx, cy, float32(rx*0.65), float32(ry*0.65), 1.4, WithAlpha(th.Role(engine.RoleYellow), 0xE0))
		vector.FillCircle(dst, cx, cy, 3.0, th.Role(engine.RoleYellow), true)
	case engine.ToolWall:
		if repel {
			drawCrossMark(dst, cx, cy, 4.5, 1.8, clr)
		} else {
			vector.FillRect(dst, cx-3.5, cy-3.5, 7, 7, clr, true)
		}
	}
}
