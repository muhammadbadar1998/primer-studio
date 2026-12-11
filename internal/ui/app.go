package ui

import (
	"fmt"
	"image"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/assets"
	"github.com/muhammadbadar1998/primer-studio/internal/audio"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

type side struct {
	eng           *engine.Engine
	cam           render.Camera
	arena         render.Arena
	particles     render.ParticlePool
	specs         []engine.ParamSpec
	selectedID    int
	follow        bool
	scrubbed      int
	hoverID       int
	label         string
	fitPending    bool
	lastBoard     image.Rectangle
	hudRect       image.Rectangle
	legendRect    image.Rectangle
	toolbarRect   image.Rectangle
	matchupRect   image.Rectangle
	betRect       image.Rectangle
	challengeRect image.Rectangle
	startBtnRect  image.Rectangle
	antCamRect    image.Rectangle
	spawnVariant  int

	shake      render.ScreenShake
	zapFX      render.ZapVisuals
	trails     render.TrailMap
	weather    render.WeatherFX
	matchup    matchupState
	milestones milestoneTracker
	bet        WinnerBet
	challenge  ChallengeState

	telCache  []engine.Telemetry
	telKey    telemetryCacheKey
	telValid  bool
	day0Tel   engine.Telemetry
	day0Tick  int
	day0Pop   int
	day0Foods int
	day0Rev   uint64
	day0Valid bool
	beat      dayBeat

	presetID           string
	spotlight          bool
	spotlightID        int
	spotlightPartnerID int
	spotlightTicks     int
	lastSoundEventID   int
	lastSoundTick      int
}

type telemetryCacheKey struct {
	before  int
	length  int
	lastDay int
}

type chartCacheKey struct {
	tab      string
	active   int
	split    bool
	dark     bool
	w, h     int
	engA     *engine.Engine
	engB     *engine.Engine
	dayA     int
	dayB     int
	lenA     int
	lenB     int
	scrubA   int
	scrubB   int
	tickA    int
	paramRev uint64
}

type toast struct {
	text  string
	err   bool
	until time.Time
}

type modalKind int

const (
	modalNone modalKind = iota
	modalBranch
	modalImportError
	modalSummary
)

const (
	defaultSpeed      = 0.5
	starterPopulation = 16
	starterFoodCount  = 48
)

// ToyConfig holds user-editable tabletop god-tool and screen-shake tuning.
type ToyConfig struct {
	ToolRadius     float64
	FoodBrushCount int
	ZapForce       float64
	HerdForce      float64
	ShakeIntensity float64
	Diorama        bool
	ShowGrid       bool
	AmbientAudio   bool
}

func defaultToyConfig() ToyConfig {
	return ToyConfig{
		ToolRadius:     36,
		FoodBrushCount: 3,
		ZapForce:       2.2,
		HerdForce:      1.6,
		ShakeIntensity: 0.75,
		Diorama:        true,
		ShowGrid:       false,
		AmbientAudio:   true,
	}
}

// App is the Primer Studio immediate-mode application shell.
type App struct {
	fonts   *assets.Fonts
	txt     *render.Text
	th      *render.Theme
	tk      *toolkit
	board   render.Board
	food    render.FoodRenderer
	effects render.Effects
	sfx     *audio.Mixer

	paramRev uint64
	chartBuf *ebiten.Image
	chartKey chartCacheKey
	chartOp  ebiten.DrawImageOptions

	provider    storage.Provider
	providerErr string

	sides           [2]*side
	active          int
	split           bool
	playing         bool
	speed           float64
	turbo           *engine.Turbo
	turboTargetDays int

	sidebarCollapsed      bool
	labOpen               bool
	welcomeDismissed      bool
	sidebarTab            int
	analyticsOpen         bool
	analyticsExpanded     bool
	analyticsTab          string
	inspectorOpen         bool
	legendOpen            bool
	showFX                bool
	debugHUD              bool
	showSense             bool
	tool                  engine.GodTool
	toy                   ToyConfig
	toyMenuOpen           bool
	toyMenuRect           image.Rectangle
	cinema                bool
	savedSidebarCollapsed bool
	savedAnalyticsOpen    bool
	savedInspectorOpen    bool
	savedLegendOpen       bool
	savedDebugHUD         bool

	scatterX string
	scatterY string

	modal      modalKind
	branchDay  int
	modalMsg   string
	runSummary RunSummary

	configName string
	configs    []storage.Entry
	configErr  string
	seedText   string
	medals     map[string]storage.MedalTier

	toasts []toast

	updateMs        float64
	drawMs          float64
	stepMs          float64
	drawStageMs     float64
	drawSidebarMs   float64
	drawTimelineMs  float64
	drawAnalyticsMs float64
	drawTopMs       float64

	sysCPU          float64
	sysRSSMB        float64
	sysHeapMB       float64
	sysLoad         float64
	sysMemPct       float64
	sysGoroutines   int
	sysLastCPUTicks uint64
	sysLastSample   time.Time
	fpsShown        float64

	in            Input
	pending       Input
	frame         int
	lastLayout    layout
	inspectorRect image.Rectangle

	dragActive bool
	dragSide   int
	dragLastX  float64
	dragLastY  float64
	dragMoved  bool
	clickSide  int
	clickX     float64
	clickY     float64
	clickReady bool
}

// NewApp builds the default natural-selection workspace.
func NewApp() *App {
	fonts, err := assets.Load()
	if err != nil {
		panic("primer-studio: embedded fonts failed to load: " + err.Error())
	}
	a := &App{
		fonts:             fonts,
		txt:               render.NewText(fonts),
		th:                render.DarkTheme(),
		sfx:               audio.New(),
		speed:             defaultSpeed,
		turboTargetDays:   100,
		playing:           false,
		toy:               defaultToyConfig(),
		fpsShown:          60,
		analyticsOpen:     false,
		analyticsTab:      tabPopulation,
		scatterX:          "speed",
		scatterY:          "size",
		configName:        "natural-run",
		medals:            make(map[string]storage.MedalTier),
		showSense:         true,
		clickSide:         -1,
		dragSide:          -1,
		branchDay:         -1,
		modal:             modalNone,
		providerErr:       "",
		sidebarCollapsed:  true,
		labOpen:           false,
		welcomeDismissed:  false,
		analyticsExpanded: false,
		legendOpen:        false,
		showFX:            true,
	}
	a.tk = newToolkit(a.txt)
	if p, err := storage.NewProvider(); err != nil {
		a.providerErr = err.Error()
	} else {
		a.provider = p
	}
	mod := mustModule(engine.ModuleNatural)
	_ = mod.SetParams(engine.Params{
		"starting_population": starterPopulation,
		"food_count":          starterFoodCount,
	})
	eng, err := engine.NewEngine(engine.Config{Seed: 42, TicksPerDay: 300, ModuleID: engine.ModuleNatural}, mod)
	if err != nil {
		panic("primer-studio: engine init failed: " + err.Error())
	}
	a.sides[0] = a.makeSide(eng, "A")
	a.seedText = strconv.FormatInt(eng.Config().Seed, 10)
	a.loadMedals()
	a.refreshConfigs()
	if tok := initialShareToken(); tok != "" {
		if a.applyShareToken(tok) {
			return a
		}
	}
	if id := os.Getenv("PRIMER_PRESET"); id != "" {
		for _, p := range presets.All() {
			if p.ID == id {
				a.loadPreset(p)
				break
			}
		}
	}
	if v := os.Getenv("PRIMER_WARM_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			for i := 0; i < n; i++ {
				for s := 0; s < a.sideCount(); s++ {
					a.sides[s].eng.StepDay()
				}
			}
		}
	}
	if os.Getenv("PRIMER_ANALYTICS") != "" {
		a.analyticsOpen = true
	}
	if tab := os.Getenv("PRIMER_TAB"); tab != "" {
		a.analyticsTab = tab
	}
	if os.Getenv("PRIMER_INSPECT") != "" {
		s := a.sides[0]
		s.eng.View(func(w *engine.World, _ engine.Module) {
			for j := range w.Agents {
				if w.Agents[j].Alive {
					s.selectedID = w.Agents[j].ID
					a.inspectorOpen = true
					return
				}
			}
		})
	}
	return a
}

func (a *App) makeSide(eng *engine.Engine, label string) *side {
	var specs []engine.ParamSpec
	eng.View(func(_ *engine.World, m engine.Module) {
		specs = m.ParamSpecs()
	})
	return &side{
		eng:        eng,
		cam:        render.NewCamera(),
		specs:      specs,
		label:      label,
		scrubbed:   -1,
		selectedID: 0,
		fitPending: true,
	}
}

func (a *App) sideCount() int {
	if a.split {
		return 2
	}
	return 1
}

func (a *App) activeSide() *side { return a.sides[a.active] }

func (a *App) viewWorld(s *side, fn func(*engine.World, engine.Module, *engine.History)) {
	if s == nil {
		return
	}
	if s.scrubbed < 0 {
		s.eng.ViewAll(fn)
		return
	}
	s.eng.ViewHistory(func(h *engine.History) {
		if snap, ok := h.SnapshotAt(s.scrubbed); ok && snap.World != nil && snap.Module != nil {
			fn(snap.World, snap.Module, h)
		}
	})
}

func (a *App) telemetryCopy(s *side, beforeDay int) []engine.Telemetry {
	if s == nil {
		return nil
	}
	var out []engine.Telemetry
	s.eng.ViewHistory(func(h *engine.History) {
		key := telemetryCacheKey{before: beforeDay, length: len(h.Telemetry), lastDay: -1}
		if n := len(h.Telemetry); n > 0 {
			key.lastDay = h.Telemetry[n-1].Day
		}
		if s.telValid && s.telKey == key {
			out = s.telCache
			return
		}
		if beforeDay < 0 {
			out = append([]engine.Telemetry(nil), h.Telemetry...)
		} else {
			for _, t := range h.Telemetry {
				if t.Day < beforeDay {
					out = append(out, t)
				}
			}
		}
		s.telCache = out
		s.telKey = key
		s.telValid = true
	})
	return out
}

func (a *App) liveTelemetry(s *side) (engine.Telemetry, bool) {
	var tel engine.Telemetry
	ok := false
	a.viewWorld(s, func(w *engine.World, m engine.Module, _ *engine.History) {
		tel = m.Telemetry(w)
		ok = true
	})
	return tel, ok
}

// Layout maps the window into a logical canvas matching the viewport 1:1 down to
// a compact minimum floor so text renders sharp without downscaling blur.
func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	w := outsideWidth
	h := outsideHeight
	if w <= 0 {
		w = 1600
	}
	if h <= 0 {
		h = 960
	}
	if w < 760 {
		w = 760
	}
	if h < 520 {
		h = 520
	}
	return w, h
}

// Update advances simulation, handles global shortcuts, and refreshes state.
func (a *App) Update() error {
	started := time.Now()
	a.frame++
	fresh := readInput()
	mergeInput(&a.pending, fresh)
	if fresh.JustDown || len(fresh.JustKeys) > 0 || len(fresh.Chars) > 0 {
		if a.sfx != nil {
			a.sfx.Unlock()
		}
	}

	if a.turbo != nil && !a.turbo.Running() {
		a.turbo = nil
		a.toast("Turbo finished", false)
	}
	dt := 1.0 / float64(ebiten.TPS())
	if dt <= 0 {
		dt = 1.0 / 60.0
	}
	stepStart := time.Now()
	didAdvance := false
	for i := 0; i < a.sideCount(); i++ {
		s := a.sides[i]
		enabled := AccountingBeatEnabled(a.speed, a.turbo != nil, s.scrubbed)
		s.beat.syncAndTick(s.eng, dt, enabled)
		if a.turbo == nil && a.playing && a.modal == modalNone && s.scrubbed < 0 && !s.beat.holding() {
			s.eng.Advance(dt*a.speed, 1)
			didAdvance = true
		}
		if s.beat.observeDay(s.eng, a.speed, enabled) && i == a.active && a.sfx != nil {
			kind := audio.SoundDayEnd
			if s.beat.summary.Survived == 0 && s.beat.summary.Died > 0 {
				kind = audio.SoundDramatic
			}
			a.sfx.Play(kind, a.speed, a.turbo != nil, s.scrubbed)
		}
		if s.scrubbed < 0 && a.turbo == nil {
			modID := s.eng.Config().ModuleID
			var resolvedNow, wonNow bool
			var reasonNow, betText string
			var dayNow, popNow int
			var mvpNow MVPStats
			wasBetResolved := s.bet.Resolved
			s.eng.View(func(w *engine.World, _ engine.Module) {
				factions := MatchupFactions(modID, w)
				s.matchup.Update(factions, dt)
				s.milestones.Observe(modID, w, factions, &s.bet)
				resolvedNow, wonNow, reasonNow = s.challenge.Evaluate(w, factions)
				if resolvedNow || (!wasBetResolved && s.bet.Resolved) {
					dayNow = w.Day
					popNow = w.AliveCount()
					mvpNow = ComputeMVP(w)
					betText = s.bet.ResultText
				}
			})
			if i == a.active {
				if resolvedNow {
					a.playing = false
					var earned storage.MedalTier
					if wonNow {
						earned = ComputeChallengeMedal(s.challenge)
						a.recordMedal(s.challenge.Rule.ID, earned)
					}
					title := "Challenge Failed"
					if wonNow {
						title = "Challenge Complete!"
					}
					a.runSummary = RunSummary{
						Title:      title,
						Subtitle:   reasonNow,
						BetNote:    betText,
						Won:        wonNow,
						Day:        dayNow,
						Population: popNow,
						Medal:      earned,
						MVP:        mvpNow,
					}
					a.modal = modalSummary
					if !wonNow {
						s.shake.Add(0.50)
					}
					if a.sfx != nil {
						kind := audio.SoundDramatic
						if wonNow {
							kind = audio.SoundMilestone
						}
						a.sfx.Play(kind, a.speed, a.turbo != nil, s.scrubbed)
					}
				} else if !wasBetResolved && s.bet.Resolved && !s.challenge.Active {
					a.playing = false
					title := "Day 30 Result"
					if s.bet.Won {
						title = "You Called It!"
					}
					a.runSummary = RunSummary{
						Title:      title,
						Subtitle:   betText,
						Won:        s.bet.Won,
						Day:        dayNow,
						Population: popNow,
						MVP:        mvpNow,
					}
					a.modal = modalSummary
				}
			}
		}
		s.zapFX.Update(dt)
		if promoted := s.milestones.Step(dt); promoted != nil && i == a.active {
			if promoted.Dramatic {
				s.shake.Add(0.35)
			}
			if a.sfx != nil {
				kind := audio.SoundMilestone
				if promoted.Dramatic {
					kind = audio.SoundDramatic
				}
				a.sfx.Play(kind, a.speed, a.turbo != nil, s.scrubbed)
			}
		}
		if i == a.active && a.sfx != nil {
			a.sfx.SetAmbientEnabled(a.toy.AmbientAudio)
			a.sfx.PlayAmbient(a.playing, a.speed, a.turbo != nil, s.scrubbed, s.eng.Population())
		}
	}
	a.pollActiveAudio()
	if didAdvance {
		a.stepMs = ema(a.stepMs, elapsedMs(stepStart))
	}

	if a.tk.focusID() == "" {
		a.handleShortcuts(fresh)
	}
	a.updateFollow()
	if a.tk.focusID() != "seed" {
		a.seedText = strconv.FormatInt(a.activeSide().eng.Config().Seed, 10)
	}
	now := time.Now()
	if now.Sub(a.sysLastSample) >= time.Second {
		a.sampleSystem(now)
		a.fpsShown = ebiten.ActualFPS()
	}
	kept := a.toasts[:0]
	for _, t := range a.toasts {
		if now.Before(t.until) {
			kept = append(kept, t)
		}
	}
	a.toasts = kept
	a.updateMs = ema(a.updateMs, elapsedMs(started))
	return nil
}

func (a *App) pollActiveAudio() {
	if a.sfx == nil {
		return
	}
	s := a.activeSide()
	if s == nil || s.eng == nil || s.scrubbed >= 0 || a.turbo != nil {
		return
	}
	s.eng.View(func(w *engine.World, _ engine.Module) {
		tickDelta := w.Tick - s.lastSoundTick
		tickJump := s.lastSoundTick != 0 && (tickDelta < 0 || tickDelta > 15)
		if tickJump || w.Tick == 0 {
			maxID := 0
			for i := range w.Events {
				if w.Events[i].ID > maxID {
					maxID = w.Events[i].ID
				}
			}
			s.lastSoundEventID = maxID
			s.lastSoundTick = w.Tick
			return
		}
		for i := range w.Events {
			ev := &w.Events[i]
			if ev.ID <= s.lastSoundEventID {
				continue
			}
			s.lastSoundEventID = ev.ID
			if w.Tick-ev.StartTick > 15 {
				continue
			}
			if kind, ok := audio.EventSound(*ev); ok {
				a.sfx.Play(kind, a.speed, a.turbo != nil, s.scrubbed)
			}
		}
		s.lastSoundTick = w.Tick
	})
}

func (a *App) handleShortcuts(in Input) {
	just := in.Just
	if a.modal != modalNone {
		if just(ebiten.KeyEscape) {
			a.modal = modalNone
		}
		return
	}
	switch {
	case just(ebiten.KeySpace):
		a.playing = !a.playing
		if a.playing {
			a.welcomeDismissed = true
			if a.sfx != nil {
				a.sfx.Unlock()
			}
		}
		if a.turbo != nil && !a.playing {
			a.cancelTurbo()
		}
	case just(ebiten.KeyPeriod):
		a.stepTick()
	case just(ebiten.KeyD):
		a.stepDay()
	case just(ebiten.KeyR):
		a.resetActive()
	case just(ebiten.KeyF):
		a.fitActive()
	case just(ebiten.KeyS):
		a.toggleSpotlight()
	case just(ebiten.KeyC):
		a.analyticsOpen = !a.analyticsOpen
	case just(ebiten.KeyI):
		a.inspectorOpen = !a.inspectorOpen
	case just(ebiten.KeyL):
		a.legendOpen = !a.legendOpen
	case just(ebiten.KeyE):
		a.showFX = !a.showFX
	case just(ebiten.KeyT):
		a.toggleTheme()
	case just(ebiten.KeyM):
		a.toggleMute()
	case just(ebiten.KeyH):
		a.toggleCinema()
	case just(ebiten.Key1):
		a.setTool(engine.ToolInspect)
	case just(ebiten.Key2):
		a.setTool(engine.ToolDropFood)
	case just(ebiten.Key3):
		a.setTool(engine.ToolSpawn)
	case just(ebiten.Key4):
		a.setTool(engine.ToolZap)
	case just(ebiten.Key5):
		a.setTool(engine.ToolHerd)
	case just(ebiten.Key6):
		a.setTool(engine.ToolSpecial)
	case just(ebiten.Key7):
		a.setTool(engine.ToolWall)
	case just(ebiten.KeyZ):
		a.rewindDays(1)
	case just(ebiten.KeyF3):
		a.debugHUD = !a.debugHUD
	case just(ebiten.KeyEscape):
		if a.tk.menuID != "" {
			a.tk.menuID = ""
			a.tk.menuRect = image.Rectangle{}
			return
		}
		if a.toyMenuOpen {
			a.toyMenuOpen = false
			return
		}
		if a.tool != engine.ToolInspect {
			a.setTool(engine.ToolInspect)
			return
		}
		if a.inspectorOpen {
			a.inspectorOpen = false
		}
	}
}

func (a *App) updateFollow() {
	for i := 0; i < a.sideCount(); i++ {
		s := a.sides[i]
		if s.spotlight {
			if a.turbo != nil || s.scrubbed >= 0 {
				continue
			}
			var px, py, qx, qy, bounds float64
			var hasPartner, found bool
			s.eng.View(func(w *engine.World, _ engine.Module) {
				primary, partner := PickSpotlightTarget(w, s.spotlightID, s.spotlightTicks)
				if primary != s.spotlightID {
					s.spotlightID = primary
					s.spotlightTicks = 0
				} else {
					s.spotlightTicks++
				}
				s.spotlightPartnerID = partner
				bounds = w.Bounds
				if primary > 0 {
					if idx, ok := w.Find(primary); ok && w.Agents[idx].Alive {
						px, py = w.Agents[idx].X, w.Agents[idx].Y
						found = true
					}
				}
				if partner > 0 {
					if pidx, ok := w.Find(partner); ok && w.Agents[pidx].Alive {
						qx, qy = w.Agents[pidx].X, w.Agents[pidx].Y
						hasPartner = true
					}
				}
			})
			if !found {
				continue
			}
			tx, ty, tz := SpotlightCameraTarget(bounds, a.boardRect(i), px, py, hasPartner, qx, qy)
			s.cam.Zoom += (tz - s.cam.Zoom) * 0.08
			s.cam.OriginX += (tx - s.cam.OriginX) * 0.12
			s.cam.OriginY += (ty - s.cam.OriginY) * 0.12
			continue
		}
		if !s.follow || s.selectedID == 0 || s.scrubbed >= 0 {
			continue
		}
		var px, py float64
		found := false
		s.eng.View(func(w *engine.World, _ engine.Module) {
			if idx, ok := w.Find(s.selectedID); ok && w.Agents[idx].Alive {
				px, py = w.Agents[idx].X, w.Agents[idx].Y
				found = true
			}
		})
		if !found {
			continue
		}
		board := a.boardRect(i)
		fitCam := s.cam
		fitCam.Fit(s.eng.Config().Bounds, board)
		wantZoom := math.Min(2.2, math.Max(s.cam.Zoom, fitCam.Zoom*1.35))
		s.cam.Zoom += (wantZoom - s.cam.Zoom) * 0.08
		cx := float64(board.Min.X + board.Dx()/2)
		cy := float64(board.Min.Y + board.Dy()/2)
		targetX := cx - (px-py)*0.8660254037844386*s.cam.Zoom
		targetY := cy - (px+py)*0.5*s.cam.Zoom
		s.cam.OriginX += (targetX - s.cam.OriginX) * 0.18
		s.cam.OriginY += (targetY - s.cam.OriginY) * 0.18
	}
}

func (a *App) boardRect(index int) image.Rectangle {
	lay := a.lastLayout
	if index < 0 || index >= lay.StageCount {
		return lay.Stage
	}
	r := lay.Stages[index]
	if a.cinema {
		return image.Rect(r.Min.X+4, r.Min.Y+4, r.Max.X-4, r.Max.Y-4)
	}
	return image.Rect(r.Min.X+4, r.Min.Y+22, r.Max.X-4, r.Max.Y-4)
}

// Draw renders the whole studio.
func (a *App) Draw(screen *ebiten.Image) {
	started := time.Now()
	defer func() { a.drawMs = ema(a.drawMs, elapsedMs(started)) }()
	if a.cinema {
		a.inspectorRect = image.Rectangle{}
		a.lastLayout = computeLayoutCinema(screen.Bounds().Dx(), screen.Bounds().Dy(), a.split)
	} else {
		a.lastLayout = computeLayout(screen.Bounds().Dx(), screen.Bounds().Dy(), a.sidebarCollapsed, a.analyticsOpen, a.analyticsExpanded, a.inspectorOpen, a.split)
	}
	a.in = a.pending
	screen.Fill(a.th.Background)
	a.tk.begin(a.th, a.in, a.frame, float64(a.lastLayout.W), float64(a.lastLayout.H))
	if a.modal != modalNone {
		real := a.tk.in
		a.tk.in = Input{MX: real.MX, MY: real.MY}
		a.timeDraw(&a.drawStageMs, func() { a.drawStages(screen) })
		if !a.cinema {
			a.timeDraw(&a.drawSidebarMs, func() { a.drawSidebar(screen) })
			a.timeDraw(&a.drawTimelineMs, func() { a.drawTimeline(screen) })
			a.timeDraw(&a.drawAnalyticsMs, func() { a.drawAnalytics(screen) })
			a.drawInspector(screen)
		}
		a.timeDraw(&a.drawTopMs, func() { a.drawTopBar(screen) })
		a.tk.in = real
		a.tk.drawPendingMenus(screen)
		a.drawModals(screen)
	} else {
		a.timeDraw(&a.drawStageMs, func() { a.drawStages(screen) })
		if !a.cinema {
			a.timeDraw(&a.drawSidebarMs, func() { a.drawSidebar(screen) })
			a.timeDraw(&a.drawTimelineMs, func() { a.drawTimeline(screen) })
			a.timeDraw(&a.drawAnalyticsMs, func() { a.drawAnalytics(screen) })
			a.drawInspector(screen)
		}
		a.timeDraw(&a.drawTopMs, func() { a.drawTopBar(screen) })
		a.tk.drawPendingMenus(screen)
	}
	a.drawToasts(screen)
	a.tk.drawTooltip(screen)
	a.pending.clearEvents()
	a.tk.in = a.pending
}

func (a *App) toast(text string, isErr bool) {
	a.toasts = append(a.toasts, toast{text: text, err: isErr, until: time.Now().Add(4 * time.Second)})
	if len(a.toasts) > 4 {
		a.toasts = a.toasts[len(a.toasts)-4:]
	}
}

func (a *App) stepTick() {
	if a.turbo != nil {
		a.toast("Cancel turbo before stepping", true)
		return
	}
	s := a.activeSide()
	if s.scrubbed >= 0 {
		a.toast("Resume live before stepping", true)
		return
	}
	s.eng.StepTick()
	a.playing = false
}

func (a *App) stepDay() {
	if a.turbo != nil {
		a.toast("Cancel turbo before stepping", true)
		return
	}
	s := a.activeSide()
	if s.scrubbed >= 0 {
		a.toast("Resume live before stepping", true)
		return
	}
	s.eng.StepDay()
	a.playing = false
}

func (a *App) resetActive() {
	a.cancelTurbo()
	s := a.activeSide()
	s.eng.Reset()
	s.day0Valid = false
	s.trails.Reset()
	s.weather.Reset()
	s.selectedID = 0
	s.scrubbed = -1
	s.spotlight = false
	s.spotlightID = 0
	s.spotlightPartnerID = 0
	s.spotlightTicks = 0
	s.milestones.Reset()
	s.bet = WinnerBet{}
	s.matchup = matchupState{}
	if s.challenge.Active {
		s.challenge.Start(s.challenge.Rule)
	}
	s.fitPending = true
	a.playing = false
	a.paramRev++
	a.toast("Reset to day 0", false)
}

func (a *App) fitActive() {
	s := a.activeSide()
	s.spotlight = false
	s.spotlightID = 0
	s.spotlightPartnerID = 0
	s.spotlightTicks = 0
	s.milestones.Reset()
	s.bet = WinnerBet{}
	s.matchup = matchupState{}
	if s.challenge.Active {
		s.challenge.Start(s.challenge.Rule)
	}
	s.fitPending = true
}

func (a *App) cancelTurbo() {
	if a.turbo != nil {
		a.turbo.Cancel()
		a.turbo = nil
	}
}

func (a *App) startTurbo(days int) {
	s := a.activeSide()
	if s.scrubbed >= 0 {
		a.toast("Resume live before turbo", true)
		return
	}
	if days <= 0 {
		days = 100
	}
	a.playing = false
	a.turbo = s.eng.StartTurbo(s.eng.Day()+days, nil)
	a.toast(fmt.Sprintf("Turbo target: day %d", s.eng.Day()+days), false)
}

func (a *App) setSpeed(speed float64) {
	if speed < 0.25 {
		speed = 0.25
	}
	a.speed = speed
}

func (a *App) currentTick() int {
	s := a.activeSide()
	if s.scrubbed >= 0 {
		return s.scrubbed
	}
	return s.eng.Day()
}

func (a *App) configSummary() string {
	cfg := a.activeSide().eng.Config()
	info := a.activeSide().eng.ModuleInfo()
	return fmt.Sprintf("%s · seed %d · %d ticks/day", info.Name, cfg.Seed, cfg.TicksPerDay)
}

func mustModule(id engine.ModuleID) engine.Module {
	m, ok := modules.NewModule(id)
	if !ok {
		panic("primer-studio: unknown module " + string(id))
	}
	return m
}

func elapsedMs(start time.Time) float64 {
	return float64(time.Since(start).Microseconds()) / 1000
}

func ema(old, v float64) float64 {
	if old <= 0 {
		return v
	}
	return old*0.9 + v*0.1
}

func (a *App) timeDraw(target *float64, fn func()) {
	start := time.Now()
	fn()
	*target = ema(*target, elapsedMs(start))
}
