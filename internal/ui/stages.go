package ui

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/audio"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

type stageStats struct {
	day         int
	tickInDay   int
	ticksPerDay int
	population  int
	live        bool
	metrics     []engine.Metric
	groups      []engine.GroupCount
	story       engine.StageStory
	hasStory    bool
	nextDay     int
	nextLabel   string
	hasNext     bool
	tick        int
	events      int
	snapshots   int
	telemetry   int
	banner      string
}

func (a *App) drawStages(dst *ebiten.Image) {
	lay := a.lastLayout
	a.toyMenuRect = image.Rectangle{}
	for i := 0; i < lay.StageCount; i++ {
		s := a.sides[i]
		if s == nil {
			continue
		}
		stageRect := lay.Stages[i]
		render.FillRoundRect(dst, float32(stageRect.Min.X), float32(stageRect.Min.Y), float32(stageRect.Dx()), float32(stageRect.Dy()), 10, a.th.Panel)
		render.StrokeRoundRect(dst, float32(stageRect.Min.X), float32(stageRect.Min.Y), float32(stageRect.Dx()), float32(stageRect.Dy()), 10, 1, a.th.Border)

		info := s.eng.ModuleInfo()
		if !a.cinema {
			stageLabel := string([]rune(s.label)[:1])
			a.tk.txt.Draw(dst, stageLabel, float64(stageRect.Min.X)+10, float64(stageRect.Min.Y)+5, 11, a.th.Accent, true, false)
			status := "LIVE"
			statusClr := a.th.Role(engine.RoleTertiary)
			if s.scrubbed >= 0 {
				status = fmt.Sprintf("SNAPSHOT DAY %d", s.scrubbed)
				statusClr = a.th.Role(engine.RoleSecondary)
			}
			sw, _ := a.tk.txt.Measure(status, 11, true, false)
			statusX := float64(stageRect.Max.X) - 10 - sw
			diagRect := image.Rect(int(statusX)-72, stageRect.Min.Y+2, int(statusX)-6, stageRect.Min.Y+22)
			fxRect := image.Rect(diagRect.Min.X-38, stageRect.Min.Y+2, diagRect.Min.X-4, stageRect.Min.Y+22)
			spotRect := image.Rect(fxRect.Min.X-48, stageRect.Min.Y+2, fxRect.Min.X-4, stageRect.Min.Y+22)
			moduleMax := float64(spotRect.Min.X) - (float64(stageRect.Min.X) + 34) - 8
			if moduleMax < 30 {
				moduleMax = 30
			}
			a.tk.txt.Draw(dst, a.tk.txt.Truncate(info.Name, moduleMax, 11, false, false), float64(stageRect.Min.X)+34, float64(stageRect.Min.Y)+5, 11, a.th.Muted, false, false)
			a.tk.txt.Draw(dst, status, statusX, float64(stageRect.Min.Y)+6, 11, statusClr, true, false)
			spotStyle := buttonGhost
			if s.spotlight {
				spotStyle = buttonAccent
			}
			if a.tk.button(dst, fmt.Sprintf("stage-spot-%d", i), spotRect, "SPOT", spotStyle) {
				a.toggleSpotlightSide(s)
			}
			if a.tk.hover(spotRect) {
				a.tk.noteTooltip("Toggle Spotlight auto-zoom camera (S).")
			}
			fxStyle := buttonGhost
			if a.showFX {
				fxStyle = buttonAccent
			}
			if a.tk.button(dst, fmt.Sprintf("stage-fx-%d", i), fxRect, "FX", fxStyle) {
				a.showFX = !a.showFX
			}
			if a.tk.hover(fxRect) {
				a.tk.noteTooltip("Toggle interaction arcs & event cues (E).")
			}
			diagStyle := buttonGhost
			if a.debugHUD {
				diagStyle = buttonAccent
			}
			diagLabel := fmt.Sprintf("%.0f FPS", a.fpsShown)
			if a.tk.button(dst, fmt.Sprintf("stage-diag-%d", i), diagRect, diagLabel, diagStyle) {
				a.debugHUD = !a.debugHUD
			}
			if a.tk.hover(diagRect) {
				a.tk.noteTooltip("Toggle the diagnostics overlay (F3).")
			}
		}
		if i == a.active && lay.StageCount > 1 {
			render.FillRoundRect(dst, float32(stageRect.Min.X)+2, float32(stageRect.Min.Y)+2, 3, float32(stageRect.Dy())-4, 2, a.th.Accent)
		}

		board := a.boardRect(i)
		if s.fitPending || s.lastBoard != board {
			bounds := s.eng.Config().Bounds
			if bounds <= 0 {
				bounds = 800
			}
			fitRect := board
			if a.cinema && board.Dx() > 160 && board.Dy() > 160 {
				fitRect = image.Rect(board.Min.X+8, board.Min.Y+54, board.Max.X-8, board.Max.Y-48)
			}
			s.cam.Fit(bounds, fitRect)
			s.lastBoard = board
			s.fitPending = false
		}

		overlaysOpen := a.modal != modalNone || a.tk.menuBlocking() || a.tk.active != "" || a.tk.inputBlocked()
		posX, posY := a.in.MX, a.in.MY
		overStageCard := rectContains(s.hudRect, posX, posY) || rectContains(s.legendRect, posX, posY) ||
			rectContains(s.toolbarRect, posX, posY) || rectContains(s.matchupRect, posX, posY) ||
			rectContains(s.betRect, posX, posY) || rectContains(s.challengeRect, posX, posY) ||
			rectContains(a.inspectorRect, posX, posY) || rectContains(a.toyMenuRect, posX, posY) ||
			rectContains(s.startBtnRect, posX, posY) || rectContains(s.antCamRect, posX, posY)
		inBoard := rectContains(board, posX, posY) && !lay.overUI(posX, posY) && !overStageCard && !overlaysOpen
		if !overlaysOpen && inBoard {
			if a.in.JustDown {
				a.dragActive = true
				a.dragSide = i
				a.dragLastX = posX
				a.dragLastY = posY
				a.dragMoved = false
				a.active = i
				switch a.tool {
				case engine.ToolDropFood:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before dropping food", true)
					} else if !s.challenge.CanSpend(engine.ToolDropFood) {
						a.toast("Out of Food charges for this challenge!", true)
					} else {
						wx, wy := s.cam.ScreenToWorld(posX, posY)
						if n := s.eng.DropFoodBrush(wx, wy, a.toy.ToolRadius, a.toy.FoodBrushCount); n > 0 {
							s.challenge.TrySpend(engine.ToolDropFood)
							if a.sfx != nil {
								a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
							}
						}
					}
				case engine.ToolSpawn:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before spawning entities", true)
					} else if !s.challenge.CanSpend(engine.ToolSpawn) {
						a.toast("Out of Spawn charges for this challenge!", true)
					} else {
						wx, wy := s.cam.ScreenToWorld(posX, posY)
						if _, _, ok := s.eng.SpawnAt(wx, wy, s.spawnVariant); ok {
							s.challenge.TrySpend(engine.ToolSpawn)
							s.spawnVariant++
							if a.sfx != nil {
								a.sfx.Play(audio.SoundSplit, a.speed, a.turbo != nil, s.scrubbed)
							}
						}
					}
				case engine.ToolZap:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before using Zap", true)
					} else if !s.challenge.CanSpend(engine.ToolZap) {
						a.toast("Out of Zap charges for this challenge!", true)
					} else {
						pickedID := s.arena.PickAgent(posX, posY, 8)
						wx, wy := s.cam.ScreenToWorld(posX, posY)
						s.eng.ZapWithKnockback(wx, wy, a.toy.ToolRadius/math.Max(0.35, s.cam.Zoom), a.toy.ZapForce, pickedID)
						s.challenge.TrySpend(engine.ToolZap)
						s.zapFX.AddStrike(wx, wy)
						s.shake.Add(0.65)
						if a.sfx != nil {
							a.sfx.Play(audio.SoundClash, a.speed, a.turbo != nil, s.scrubbed)
						}
					}
				case engine.ToolHerd:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before using Herd", true)
					}
				case engine.ToolSpecial:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before using Special power", true)
					} else {
						wx, wy := s.cam.ScreenToWorld(posX, posY)
						worldR := (a.toy.ToolRadius * 1.25) / math.Max(0.35, s.cam.Zoom)
						n, lbl := s.eng.ApplySpecialAt(wx, wy, worldR)
						if s.eng.Config().ModuleID == engine.ModuleSociety {
							s.weather.TriggerRain(4.5)
						}
						if n > 0 {
							if lbl != "" {
								a.toast(fmt.Sprintf("%s (%d)", lbl, n), false)
							}
							if a.sfx != nil {
								a.sfx.Play(audio.SoundTrade, a.speed, a.turbo != nil, s.scrubbed)
							}
						} else if s.eng.Config().ModuleID != engine.ModuleSociety {
							a.toast("No valid targets in range", false)
						}
					}
				case engine.ToolWall:
					if s.scrubbed >= 0 || a.turbo != nil {
						a.toast("Resume live before placing walls", true)
					} else {
						wx, wy := s.cam.ScreenToWorld(posX, posY)
						if a.in.ShiftHeld {
							if n := s.eng.EraseBarriersAt(wx, wy, a.toy.ToolRadius*0.75); n > 0 && a.sfx != nil {
								a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
							}
						} else if _, ok := s.eng.AddBarrierAt(wx, wy, 16); ok && a.sfx != nil {
							a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
						}
					}
				}
			}
			if a.in.WheelY != 0 {
				factor := math.Pow(1.12, a.in.WheelY)
				s.cam.ZoomAt(factor, posX, posY)
				s.spotlight = false
			}
		}
		if a.dragActive && a.dragSide == i && a.in.Down {
			switch a.tool {
			case engine.ToolInspect:
				dx := posX - a.dragLastX
				dy := posY - a.dragLastY
				if math.Abs(dx)+math.Abs(dy) > 0.01 {
					if math.Abs(dx)+math.Abs(dy) > 1.5 {
						a.dragMoved = true
					}
					if a.dragMoved {
						s.cam.Pan(dx, dy)
						s.spotlight = false
					}
				}
			case engine.ToolDropFood:
				a.dragMoved = true
				if inBoard && s.scrubbed < 0 && a.turbo == nil && s.challenge.CanSpend(engine.ToolDropFood) {
					wx, wy := s.cam.ScreenToWorld(posX, posY)
					if n := s.eng.DropFoodBrush(wx, wy, a.toy.ToolRadius, a.toy.FoodBrushCount); n > 0 {
						s.challenge.TrySpend(engine.ToolDropFood)
						if a.sfx != nil {
							a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
						}
					}
				}
			case engine.ToolHerd:
				a.dragMoved = true
				if inBoard && s.scrubbed < 0 && a.turbo == nil {
					wx, wy := s.cam.ScreenToWorld(posX, posY)
					force := a.toy.HerdForce
					if a.in.ShiftHeld {
						force = -force
					}
					s.eng.ApplyForceAt(wx, wy, a.toy.ToolRadius*1.6, force)
				}
			case engine.ToolWall:
				a.dragMoved = true
				if inBoard && s.scrubbed < 0 && a.turbo == nil {
					wx, wy := s.cam.ScreenToWorld(posX, posY)
					if a.in.ShiftHeld {
						if n := s.eng.EraseBarriersAt(wx, wy, a.toy.ToolRadius*0.75); n > 0 && a.sfx != nil {
							a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
						}
					} else if _, ok := s.eng.AddBarrierAt(wx, wy, 16); ok && a.sfx != nil {
						a.sfx.Play(audio.SoundEat, a.speed, a.turbo != nil, s.scrubbed)
					}
				}
			}
			a.dragLastX = posX
			a.dragLastY = posY
		}
		if a.dragActive && a.dragSide == i && (!a.in.Down || a.in.JustUp) {
			a.dragActive = false
			if a.tool == engine.ToolInspect && !a.dragMoved && inBoard {
				a.clickReady = true
				a.clickSide = i
				a.clickX = posX
				a.clickY = posY
			}
		}

		s.shake.Intensity = a.toy.ShakeIntensity
		sox, soy := s.shake.Update(1.0 / 60.0)
		renderCam := s.cam
		renderCam.OriginX += sox
		renderCam.OriginY += soy

		schedule := s.eng.Schedule()
		stats := stageStats{live: s.scrubbed < 0}
		var factions []FactionSlice
		var overlays []engine.Overlay
		a.viewWorld(s, func(w *engine.World, m engine.Module, h *engine.History) {
			drought := 0.0
			if info.ID == engine.ModuleSociety {
				drought = engine.Float(m.Params(), "drought_severity", 0)
			}
			s.trails.Sample(w)
			s.weather.Update(engine.SimTick, drought)
			if !board.Empty() {
				stageDst := dst.SubImage(board).(*ebiten.Image)
				a.board.Draw(stageDst, a.th, renderCam, w.Bounds, w.DayProgress(), info.ID, render.BoardStyle{
					Diorama:  a.toy.Diorama,
					ShowGrid: a.toy.ShowGrid,
					Drought:  drought,
				})
				if a.toy.Diorama {
					s.trails.Draw(stageDst, a.th, renderCam, w.Bounds)
				}
				s.zapFX.DrawScorches(stageDst, a.th, renderCam)
				overlays = m.Overlays(w)
				render.DrawOverlays(stageDst, a.th, a.tk.txt, renderCam, overlays)
				render.DrawBarriers(stageDst, a.th, renderCam, w.Barriers)
				if inBoard && a.tool != engine.ToolInspect && s.scrubbed < 0 && a.turbo == nil {
					wx, wy := s.cam.ScreenToWorld(posX, posY)
					render.DrawToolCursor(stageDst, a.th, renderCam, wx, wy, a.toy.ToolRadius, a.tool, a.in.ShiftHeld)
				}
				a.food.Draw(stageDst, a.th, renderCam, w)
				s.arena.DrawAgents(stageDst, a.th, a.tk.txt, renderCam, w, m, s.selectedID, s.hoverID, a.showSense)
				if s.spotlight && s.spotlightID > 0 && a.turbo == nil && s.scrubbed < 0 {
					s.arena.DrawSpotlightRing(stageDst, a.th, s.spotlightID, s.spotlightPartnerID)
				}
				if prog, ok := s.beat.animProgress(); ok && AccountingBeatEnabled(a.speed, a.turbo != nil, s.scrubbed) {
					s.arena.DrawGhosts(stageDst, a.th, renderCam, s.beat.summary.Ghosts, prog)
					s.arena.DrawNewbornPops(stageDst, a.th, s.beat.summary.NewbornIDs, prog)
				}
				if a.showFX {
					a.effects.Draw(stageDst, a.th, renderCam, w)
					s.weather.Draw(stageDst, a.th, board, drought)
				}
				s.particles.UpdateAndDraw(stageDst, a.th, renderCam, w, a.showFX)
				s.zapFX.DrawBolts(stageDst, a.th, renderCam)
				render.DrawOverlayLabels(stageDst, a.th, a.tk.txt, renderCam, overlays)
				render.DrawEvents(stageDst, a.th, a.tk.txt, renderCam, w, s.selectedID, s.hoverID, a.speed, a.showFX)
			}

			stats.day = w.Day
			stats.tickInDay = w.TickInDay
			stats.ticksPerDay = w.TicksPerDay
			stats.tick = w.Tick
			stats.population = w.AliveCount()
			stats.events = len(w.Events)
			stats.snapshots = len(h.Snapshots)
			stats.telemetry = len(h.Telemetry)
			if st, ok := m.(engine.Storyteller); ok {
				stats.story = st.Story(w)
				stats.hasStory = true
			}
			stats.banner = StoryBannerText(info.ID, s.presetID, w.Day, schedule, s.spotlight, w, s.spotlightID)
			factions = MatchupFactions(info.ID, w)
			if s.scrubbed >= 0 {
				if tel, ok := h.TelemetryAt(s.scrubbed); ok {
					stats.metrics = tel.Metrics
					stats.groups = tel.Groups
				}
			} else {
				if tel, ok := h.LatestTelemetry(); ok {
					stats.metrics = tel.Metrics
					stats.groups = tel.Groups
					s.day0Valid = false
				}
				if len(stats.metrics) == 0 {
					popNow := w.AliveCount()
					foodNow := len(w.Foods)
					if !s.day0Valid || s.day0Tick != w.Tick || s.day0Pop != popNow || s.day0Foods != foodNow || s.day0Rev != a.paramRev {
						s.day0Tel = m.Telemetry(w)
						s.day0Tick = w.Tick
						s.day0Pop = popNow
						s.day0Foods = foodNow
						s.day0Rev = a.paramRev
						s.day0Valid = true
					}
					stats.metrics = s.day0Tel.Metrics
					stats.groups = s.day0Tel.Groups
				}
			}

			hover := 0
			if inBoard {
				hover = s.arena.PickAgent(posX, posY, 5)
			}
			s.hoverID = hover

			if a.clickReady && a.clickSide == i {
				a.clickReady = false
				best := s.arena.PickAgent(a.clickX, a.clickY, 6)
				s.selectedID = best
				if best != 0 {
					a.inspectorOpen = true
					s.follow = false
				}
			}
		})

		if next, ok := s.eng.NextScheduledDay(s.eng.Day()); ok {
			for _, c := range s.eng.Schedule() {
				if c.Day == next {
					stats.nextDay = next
					stats.nextLabel = c.Label
					stats.hasNext = true
				}
			}
		}

		s.toolbarRect = a.drawToolToolbar(dst, stageRect, i)
		s.antCamRect = a.drawAntCamCard(dst, stageRect, s.toolbarRect, s, info.ID)
		s.startBtnRect = image.Rectangle{}
		if a.toyMenuOpen && i == a.active {
			a.toyMenuRect = a.drawToySettingsPopover(dst, stageRect, s.toolbarRect)
		} else if !a.playing && stats.day == 0 && stats.tick == 0 && s.scrubbed < 0 && a.turbo == nil && i == a.active && !s.toolbarRect.Empty() {
			if !a.welcomeDismissed && !a.split {
				s.startBtnRect = a.drawWelcomeBrief(dst, stageRect, s.toolbarRect, info, stats)
			} else {
				s.startBtnRect = a.drawStartCTA(dst, stageRect, s.toolbarRect)
			}
		}
		if inBoard && s.hoverID == 0 && !a.toyMenuOpen && !rectContains(s.startBtnRect, posX, posY) {
			if tip := PickOverlayTooltip(overlays, renderCam, posX, posY, info.ID); tip != "" {
				a.tk.noteTooltip(tip)
			}
		}
		var hudRect image.Rectangle
		showWelcome := !a.welcomeDismissed && !a.playing && stats.day == 0 && stats.tick == 0 && !a.split && s.scrubbed < 0 && a.turbo == nil && i == a.active
		if a.cinema {
			dayLabel := fmt.Sprintf("Day %d", stats.day)
			dw, _ := a.tk.txt.Measure(dayLabel, 13, true, false)
			cw := int(math.Ceil(dw)) + 20
			hr := image.Rect(stageRect.Min.X+12, stageRect.Min.Y+10, stageRect.Min.X+12+cw, stageRect.Min.Y+36)
			render.FillRoundRect(dst, float32(hr.Min.X), float32(hr.Min.Y), float32(hr.Dx()), float32(hr.Dy()), 8, render.WithAlpha(a.th.PanelAlt, 0xE2))
			render.StrokeRoundRect(dst, float32(hr.Min.X), float32(hr.Min.Y), float32(hr.Dx()), float32(hr.Dy()), 8, 1, render.WithAlpha(a.th.Border, 0xC8))
			a.tk.txt.Draw(dst, dayLabel, float64(hr.Min.X+10), float64(hr.Min.Y+5), 13, a.th.Text, true, false)
			hudRect = hr
			s.legendRect = image.Rectangle{}
		} else if !showWelcome {
			hudRect = a.drawStageStats(dst, stageRect, s, stats, i)
			s.legendRect = a.drawStageLegend(dst, stageRect, hudRect, stats, i)
		} else {
			s.legendRect = image.Rectangle{}
		}
		s.hudRect = hudRect
		s.matchupRect = image.Rectangle{}
		s.betRect = image.Rectangle{}
		inspRect := image.Rectangle{}
		if a.inspectorOpen && !a.cinema {
			if !a.inspectorRect.Empty() {
				if a.inspectorRect.Overlaps(stageRect) {
					inspRect = a.inspectorRect
				}
			} else if lay.StageCount == 1 || i == a.active {
				inspRect = lay.Inspector
			}
		}
		var calloutAnchor image.Rectangle
		if len(factions) > 0 {
			s.matchupRect = a.drawMatchupBar(dst, stageRect, hudRect, inspRect, s, factions)
			s.betRect = a.drawPickWinnerChips(dst, stageRect, s.matchupRect, s, info.ID, stats.day, factions, i)
			if !s.betRect.Empty() {
				calloutAnchor = s.betRect
			} else {
				calloutAnchor = s.matchupRect
			}
		} else if !a.cinema && !showWelcome {
			calloutAnchor = a.drawStoryBanner(dst, stageRect, hudRect, inspRect, s.spotlight, stats.banner)
		}
		s.challengeRect = a.drawChallengeHUD(dst, stageRect, calloutAnchor, s, stats.day)
		if !s.challengeRect.Empty() {
			calloutAnchor = s.challengeRect
		}
		a.drawCalloutBanner(dst, stageRect, calloutAnchor, s)
		a.drawStatusStrip(dst, stageRect, s)
		a.drawDayRibbon(dst, stageRect, s, info.ID)
	}

	if lay.StageCount == 2 {
		mid := lay.Stage.Min.X + lay.Stage.Dx()/2
		render.FillRoundRect(dst, float32(mid)-1, float32(lay.Stage.Min.Y)+8, 2, float32(lay.Stage.Dy())-16, 1, a.th.Border)
	}
}

func (a *App) drawStageStats(dst *ebiten.Image, stage image.Rectangle, s *side, stats stageStats, index int) image.Rectangle {
	cardW := 264.0
	cardH := 76.0
	if stats.hasNext {
		cardH = 88.0
	}
	if stage.Dx() < 520 {
		cardW = 216
	}
	x := float64(stage.Min.X) + 12
	y := float64(stage.Min.Y) + 26
	render.FillRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 8, render.WithAlpha(a.th.PanelAlt, 0xE8))
	render.StrokeRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 8, 1, render.WithAlpha(a.th.Border, 0xD0))
	a.tk.txt.Draw(dst, fmt.Sprintf("Day %d", stats.day), x+10, y+6, 16, a.th.Text, true, false)
	pop := fmt.Sprintf("Pop %d", stats.population)
	pw, _ := a.tk.txt.Measure(pop, 11, false, true)
	a.tk.txt.Draw(dst, pop, x+cardW-10-pw, y+10, 11, a.th.Muted, false, true)
	progress := 0.0
	if stats.ticksPerDay > 0 {
		progress = float64(stats.tickInDay) / float64(stats.ticksPerDay)
	}
	barY := y + 32.0
	barW := cardW - 20
	if stats.hasStory && stats.story.Phase != "" {
		phase := a.tk.txt.Truncate(stats.story.Phase, cardW*0.56, 10, true, false)
		phW, _ := a.tk.txt.Measure(phase, 10, true, false)
		a.tk.txt.Draw(dst, phase, x+cardW-10-phW, y+28, 10, a.th.Accent, true, false)
		barW = math.Max(40, cardW-20-phW-8)
		barY = y + 33
	}
	render.FillRoundRect(dst, float32(x)+10, float32(barY), float32(barW), 4, 2, a.th.Panel)
	render.FillRoundRect(dst, float32(x)+10, float32(barY), float32(barW*progress), 4, 2, a.th.Accent)

	if stats.hasStory && stats.story.Summary != "" {
		summary := a.tk.txt.Truncate(stats.story.Summary, cardW-20, 10, false, false)
		a.tk.txt.Draw(dst, summary, x+10, y+47, 10, a.th.Text, false, false)
	} else {
		chipX := x + 10
		chipY := y + 44
		for _, metric := range stats.metrics {
			if chipX > x+cardW-60 {
				break
			}
			text := fmt.Sprintf("%s %s", metric.Label, formatFloat(metric.Value))
			tw, _ := a.tk.txt.Measure(text, 10, false, false)
			render.FillRoundRect(dst, float32(chipX), float32(chipY), float32(tw)+10, 17, 5, render.WithAlpha(a.th.Panel, 0xD0))
			a.tk.txt.Draw(dst, text, chipX+5, chipY+3, 10, a.th.Muted, false, false)
			chipX += tw + 16
		}
	}
	if stats.hasNext {
		label := fmt.Sprintf("Next: %s (day %d)", stats.nextLabel, stats.nextDay)
		a.tk.txt.Draw(dst, a.tk.txt.Truncate(label, cardW-20, 9, false, false), x+10, y+cardH-16, 9, a.th.Role(engine.RoleSecondary), false, false)
	}

	if a.debugHUD {
		lines := []string{
			fmt.Sprintf("FPS %.0f  TPS %.0f  speed %gx", a.fpsShown, ebiten.ActualTPS(), a.speed),
			fmt.Sprintf("update %.2fms  step %.2fms  draw %.2fms", a.updateMs, a.stepMs, a.drawMs),
			fmt.Sprintf("stage %.2f  sidebar %.2f  top %.2f  charts %.2f", a.drawStageMs, a.drawSidebarMs, a.drawTopMs, a.drawAnalyticsMs),
			fmt.Sprintf("tick %d  day %d  agents %d  events %d", stats.tick, stats.day, stats.population, stats.events),
			fmt.Sprintf("snapshots %d  telemetry rows %d", stats.snapshots, stats.telemetry),
			fmt.Sprintf("live %v  turbo %v", s.scrubbed < 0, a.turbo != nil),
			fmt.Sprintf("cpu %.0f%%  rss %.0fMB  heap %.0fMB  goroutines %d", a.sysCPU, a.sysRSSMB, a.sysHeapMB, a.sysGoroutines),
			fmt.Sprintf("host load %.2f  mem %.0f%%", a.sysLoad, a.sysMemPct),
		}
		dx := float64(stage.Min.X) + 12
		dy := float64(stage.Max.Y) - 150
		render.FillRoundRect(dst, float32(dx), float32(dy), 340, 138, 6, render.WithAlpha(a.th.Panel, 0xE8))
		render.StrokeRoundRect(dst, float32(dx), float32(dy), 340, 138, 6, 1, render.WithAlpha(a.th.Border, 0xD0))
		for i, line := range lines {
			a.tk.txt.Draw(dst, line, dx+8, dy+6+float64(i)*16, 10, a.th.Muted, false, true)
		}
	}

	hint := "Drag to pan  ·  wheel to zoom  ·  click a blob"
	hw, _ := a.tk.txt.Measure(hint, 10, false, false)
	hintRight := float64(stage.Max.X) - 12
	if !a.analyticsOpen && a.lastLayout.ChartsButton.Dx() > 0 && stage.Max.X >= a.lastLayout.ChartsButton.Min.X {
		hintRight = float64(a.lastLayout.ChartsButton.Min.X) - 10
	}
	hintX := hintRight - hw
	minHintX := float64(stage.Min.X) + 12
	if !s.toolbarRect.Empty() {
		minHintX = math.Max(minHintX, float64(s.toolbarRect.Max.X)+8)
	}
	if a.debugHUD {
		minHintX = math.Max(minHintX, float64(stage.Min.X)+360)
	}
	if hintX >= minHintX {
		a.tk.txt.Draw(dst, hint, hintX, float64(stage.Max.Y)-19, 10, a.th.Muted, false, false)
	}
	_ = index
	return image.Rect(int(x), int(y), int(x+cardW), int(y+cardH))
}

func (a *App) drawStageLegend(dst *ebiten.Image, stage image.Rectangle, hud image.Rectangle, stats stageStats, index int) image.Rectangle {
	if !stats.hasStory || len(stats.story.Legend) == 0 {
		return image.Rectangle{}
	}
	cardW := 220.0
	if stage.Dx() < 520 {
		cardW = 186
	}
	x := float64(hud.Min.X)
	y := float64(hud.Max.Y) + 8
	const headH = 24.0
	const rowH = 19.0

	maxBottom := float64(stage.Max.Y) - 26
	if a.debugHUD {
		maxBottom = math.Min(maxBottom, float64(stage.Max.Y)-156)
	}
	if y+headH > maxBottom {
		return image.Rectangle{}
	}

	visibleRows := 0
	if a.legendOpen {
		maxRows := int((maxBottom - y - headH - 6) / rowH)
		if maxRows < 0 {
			maxRows = 0
		}
		visibleRows = len(stats.story.Legend)
		if visibleRows > maxRows {
			visibleRows = maxRows
		}
	}
	cardH := headH
	if visibleRows > 0 {
		cardH += float64(visibleRows)*rowH + 6
	}
	cardRect := image.Rect(int(x), int(y), int(x+cardW), int(y+cardH))
	render.FillRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 8, render.WithAlpha(a.th.PanelAlt, 0xE2))
	render.StrokeRoundRect(dst, float32(x), float32(y), float32(cardW), float32(cardH), 8, 1, render.WithAlpha(a.th.Border, 0xC8))

	a.tk.txt.Draw(dst, "KEY", x+10, y+6, 9, a.th.Muted, true, false)
	toggleLabel := "-"
	if !a.legendOpen {
		toggleLabel = "+"
	}
	toggleRect := image.Rect(int(x+cardW)-26, int(y)+2, int(x+cardW)-4, int(y+headH)-2)
	if a.tk.button(dst, fmt.Sprintf("stage-legend-toggle-%d", index), toggleRect, toggleLabel, buttonGhost) {
		a.legendOpen = !a.legendOpen
	}
	if a.tk.hover(toggleRect) {
		a.tk.noteTooltip("Toggle visual legend (L).")
	}

	for r := 0; r < visibleRows; r++ {
		item := stats.story.Legend[r]
		rowY := y + headH + float64(r)*rowH
		rowRect := image.Rect(int(x)+4, int(rowY), int(x+cardW)-4, int(rowY+rowH))
		if item.Detail != "" && a.tk.hover(rowRect) {
			render.FillRoundRect(dst, float32(rowRect.Min.X), float32(rowRect.Min.Y), float32(rowRect.Dx()), float32(rowRect.Dy()), 4, render.WithAlpha(a.th.Panel, 0xA0))
			a.tk.noteTooltip(item.Label + " — " + item.Detail)
		}
		render.DrawLegendSwatch(dst, a.th, float32(x+16), float32(rowY+9.5), item)
		rightReserve := 10.0
		if item.HasCount {
			cs := strconv.Itoa(item.Count)
			cw, _ := a.tk.txt.Measure(cs, 10, false, true)
			a.tk.txt.Draw(dst, cs, x+cardW-10-cw, rowY+3, 10, a.th.Muted, false, true)
			rightReserve = cw + 18
		}
		labelW := cardW - 30 - rightReserve
		if labelW > 12 {
			a.tk.txt.Draw(dst, a.tk.txt.Truncate(item.Label, labelW, 10, false, false), x+29, rowY+3, 10, a.th.Text, false, false)
		}
	}
	return cardRect
}

func (a *App) drawStatusStrip(dst *ebiten.Image, stage image.Rectangle, s *side) {
	if a.turbo != nil && a.turbo.Running() && a.sides[a.active] == s {
		width := float64(stage.Dx()) - 24
		pct := 0.0
		target := a.turbo.Target()
		if target > 0 {
			pct = float64(s.eng.Day()) / float64(target)
			if pct > 1 {
				pct = 1
			}
		}
		y := float64(stage.Max.Y) - 34
		render.FillRoundRect(dst, float32(stage.Min.X)+12, float32(y), float32(width), 5, 2, a.th.Panel)
		render.FillRoundRect(dst, float32(stage.Min.X)+12, float32(y), float32(width*pct), 5, 2, a.th.Role(engine.RoleSecondary))
		label := fmt.Sprintf("Turbo day %d / %d", s.eng.Day(), target)
		a.tk.txt.Draw(dst, label, float64(stage.Min.X)+12, float64(y)-16, 10, a.th.Role(engine.RoleSecondary), true, false)
	}
}

// SpecialToolMeta returns the contextual toolbar label and tooltip for ToolSpecial.
func SpecialToolMeta(modID engine.ModuleID) (shortLabel, tooltip string) {
	switch modID {
	case engine.ModuleSociety:
		return "6 Rain", "Call a localized Rain Blessing: grows food pellets and supplies builders (6)."
	case engine.ModuleNatural, engine.ModuleSandbox:
		return "6 Mutate", "Blast blobs with Mutagen to randomize speed, size & sense traits (6)."
	case engine.ModuleEpidemic:
		return "6 Vaccine", "Vaccinate susceptible/exposed blobs inside the ring to build immunity (6)."
	case engine.ModuleMarket:
		return "6 Coin", "Economic stimulus: boosts Buyer bids & cuts Seller costs in range (6)."
	case engine.ModuleRPS:
		return "6 Shift", "Cycle Rock/Paper/Scissors morphs inside the ring (6)."
	default:
		return "6 Inspire", "Convert aggressive/selfish strategies in range toward cooperation (6)."
	}
}

func (a *App) drawToolToolbar(dst *ebiten.Image, stage image.Rectangle, index int) image.Rectangle {
	if stage.Dx() < 260 {
		return image.Rectangle{}
	}
	var modID engine.ModuleID
	if index >= 0 && index < len(a.sides) && a.sides[index] != nil && a.sides[index].eng != nil {
		modID = a.sides[index].eng.Config().ModuleID
	}
	specLabel, specTip := SpecialToolMeta(modID)
	tools := []struct {
		tool  engine.GodTool
		label string
		tip   string
		w     int
		wSm   int
	}{
		{engine.ToolInspect, "1 Inspect", "Inspect blobs & pan the board (1 or Esc).", 72, 62},
		{engine.ToolDropFood, "2 Food", "Click or drag on the board to scatter food pellets (2).", 58, 50},
		{engine.ToolSpawn, "3 Spawn", "Click on the board to spawn a module-appropriate entity (3).", 64, 56},
		{engine.ToolZap, "4 Zap", "Strike with lightning, knockback & zap/quarantine (4).", 54, 46},
		{engine.ToolHerd, "5 Herd", "Hold to attract blobs toward cursor; Shift+hold to repel (5).", 56, 48},
		{engine.ToolSpecial, specLabel, specTip, 70, 60},
		{engine.ToolWall, "7 Wall", "Click/drag to build stone walls; Shift+drag to erase (7).", 58, 50},
	}
	compact := stage.Dx() < 560
	editW := 40
	if compact {
		editW = 36
	}
	const gap = 4
	const pad = 4
	const btnH = 22
	totalW := len(tools)*gap + pad*2 + editW
	for _, item := range tools {
		if compact {
			totalW += item.wSm
		} else {
			totalW += item.w
		}
	}
	totalH := btnH + pad*2
	x := stage.Min.X + (stage.Dx()-totalW)/2
	y := stage.Max.Y - totalH - 8
	if y < stage.Min.Y+26 {
		return image.Rectangle{}
	}
	barRect := image.Rect(x, y, x+totalW, y+totalH)
	render.FillRoundRect(dst, float32(barRect.Min.X), float32(barRect.Min.Y), float32(barRect.Dx()), float32(barRect.Dy()), 10, render.WithAlpha(a.th.PanelAlt, 0xEA))
	render.StrokeRoundRect(dst, float32(barRect.Min.X), float32(barRect.Min.Y), float32(barRect.Dx()), float32(barRect.Dy()), 10, 1, render.WithAlpha(a.th.Border, 0xD0))

	bx := x + pad
	by := y + pad
	for _, item := range tools {
		btnW := item.w
		if compact {
			btnW = item.wSm
		}
		r := image.Rect(bx, by, bx+btnW, by+btnH)
		style := buttonGhost
		if a.tool == item.tool {
			if item.tool == engine.ToolZap {
				style = buttonDanger
			} else {
				style = buttonAccent
			}
		}
		if a.tk.button(dst, fmt.Sprintf("godtool-%d-%d", index, item.tool), r, item.label, style) {
			a.setTool(item.tool)
		}
		if a.tk.hover(r) {
			a.tk.noteTooltip(item.tip)
		}
		bx += btnW + gap
	}
	editRect := image.Rect(bx, by, bx+editW, by+btnH)
	editStyle := buttonGhost
	if a.toyMenuOpen {
		editStyle = buttonAccent
	}
	if a.tk.button(dst, fmt.Sprintf("godtool-edit-%d", index), editRect, "Edit", editStyle) {
		a.toyMenuOpen = !a.toyMenuOpen
	}
	if a.tk.hover(editRect) {
		a.tk.noteTooltip("Edit god-tool radius, food brush size, zap/herd force, and screen-shake.")
	}
	return barRect
}

func (a *App) drawStartCTA(dst *ebiten.Image, stage, toolbar image.Rectangle) image.Rectangle {
	const w = 186
	const h = 30
	x := toolbar.Min.X + (toolbar.Dx()-w)/2
	y := toolbar.Min.Y - h - 8
	if y < stage.Min.Y+40 {
		return image.Rectangle{}
	}
	r := image.Rect(x, y, x+w, y+h)
	if a.tk.button(dst, "start-cta", r, "Play / Space to Start", buttonAccent) {
		a.playing = true
		a.welcomeDismissed = true
		if a.sfx != nil {
			a.sfx.Unlock()
		}
	}
	if a.tk.hover(r) {
		a.tk.noteTooltip("Start the simulation (Space).")
	}
	return r
}

func (a *App) drawToySettingsPopover(dst *ebiten.Image, stage, toolbar image.Rectangle) image.Rectangle {
	const w = 260
	const h = 230
	x := toolbar.Min.X + (toolbar.Dx()-w)/2
	if x < stage.Min.X+8 {
		x = stage.Min.X + 8
	}
	if x+w > stage.Max.X-8 {
		x = stage.Max.X - 8 - w
	}
	y := toolbar.Min.Y - h - 8
	if y < stage.Min.Y+30 {
		return image.Rectangle{}
	}
	r := image.Rect(x, y, x+w, y+h)
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, render.WithAlpha(a.th.Panel, 0xF8))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, 1, a.th.Border)
	a.tk.txt.Draw(dst, "Toy Settings", float64(r.Min.X)+12, float64(r.Min.Y)+8, 12, a.th.Text, true, false)
	closeRect := image.Rect(r.Max.X-28, r.Min.Y+5, r.Max.X-6, r.Min.Y+25)
	if a.tk.button(dst, "toy-close", closeRect, "x", buttonGhost) {
		a.toyMenuOpen = false
	}

	type sliderRow struct {
		id   string
		lbl  string
		val  float64
		min  float64
		max  float64
		step float64
		fmt  string
		set  func(float64)
	}
	rows := []sliderRow{
		{"toy-rad", "Radius", a.toy.ToolRadius, 16, 90, 2, "%.0f", func(v float64) { a.toy.ToolRadius = v }},
		{"toy-food", "Food brush", float64(a.toy.FoodBrushCount), 1, 8, 1, "%.0f", func(v float64) { a.toy.FoodBrushCount = int(math.Round(v)) }},
		{"toy-zap", "Zap force", a.toy.ZapForce, 0, 4, 0.2, "%.1f", func(v float64) { a.toy.ZapForce = v }},
		{"toy-herd", "Herd force", a.toy.HerdForce, 0.4, 3.5, 0.2, "%.1f", func(v float64) { a.toy.HerdForce = v }},
		{"toy-shake", "Shake", a.toy.ShakeIntensity, 0, 1.5, 0.05, "%.2f", func(v float64) { a.toy.ShakeIntensity = v }},
	}
	ry := r.Min.Y + 30
	for _, row := range rows {
		a.tk.txt.Draw(dst, row.lbl, float64(r.Min.X)+12, float64(ry)+4, 10, a.th.Muted, false, false)
		valStr := fmt.Sprintf(row.fmt, row.val)
		vw, _ := a.tk.txt.Measure(valStr, 10, false, true)
		a.tk.txt.Draw(dst, valStr, float64(r.Max.X)-12-vw, float64(ry)+4, 10, a.th.Text, false, true)
		sr := image.Rect(r.Min.X+76, ry+2, r.Max.X-46, ry+22)
		if nv, changed, _, _ := a.tk.slider(dst, row.id, sr, row.val, row.min, row.max, row.step, ""); changed {
			row.set(nv)
		}
		ry += 26
	}

	cy := ry + 4
	diorRect := image.Rect(r.Min.X+10, cy, r.Min.X+94, cy+22)
	if v, ch := a.tk.checkbox(dst, "toy-diorama", diorRect, "Diorama", a.toy.Diorama); ch {
		a.toy.Diorama = v
	}
	gridRect := image.Rect(r.Min.X+98, cy, r.Min.X+168, cy+22)
	if v, ch := a.tk.checkbox(dst, "toy-grid", gridRect, "Grid", a.toy.ShowGrid); ch {
		a.toy.ShowGrid = v
	}
	ambRect := image.Rect(r.Min.X+172, cy, r.Max.X-8, cy+22)
	if v, ch := a.tk.checkbox(dst, "toy-ambient", ambRect, "Ambient", a.toy.AmbientAudio); ch {
		a.toy.AmbientAudio = v
	}

	wallCount := 0
	if s := a.activeSide(); s != nil && s.eng != nil {
		s.eng.View(func(w *engine.World, _ engine.Module) {
			wallCount = len(w.Barriers)
		})
	}
	clearRect := image.Rect(r.Min.X+10, cy+28, r.Max.X-10, cy+52)
	clearLbl := fmt.Sprintf("Clear Walls (%d)", wallCount)
	if a.tk.button(dst, "toy-clear-walls", clearRect, clearLbl, buttonNormal) {
		if s := a.activeSide(); s != nil && s.eng != nil {
			if n := s.eng.ClearBarriers(); n > 0 {
				a.toast(fmt.Sprintf("Cleared %d wall posts", n), false)
			}
		}
	}
	return r
}
