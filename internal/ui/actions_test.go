package ui

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

func testEngine(t testing.TB, id engine.ModuleID, seed int64) *engine.Engine {
	t.Helper()
	m, ok := modules.NewModule(id)
	if !ok {
		t.Fatalf("module %s not registered", id)
	}
	e, err := engine.NewEngine(engine.Config{Seed: seed, TicksPerDay: 120, ModuleID: id}, m)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	return e
}

func TestBuildScenarioRoundTrip(t *testing.T) {
	e := testEngine(t, engine.ModuleRPS, 1234)
	if err := e.SetParams(engine.Params{"mode": "spatial", "interactions_per_day": 7}); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	a := &App{configName: "ui-roundtrip"}
	a.sides[0] = &side{eng: e, label: "A", scrubbed: -1}

	sc, err := a.buildScenario("ui-roundtrip.json")
	if err != nil {
		t.Fatalf("buildScenario: %v", err)
	}
	if sc.Name != "ui-roundtrip" {
		t.Fatalf("name = %q, want ui-roundtrip", sc.Name)
	}
	if sc.Module != engine.ModuleRPS || sc.Seed != 1234 || sc.TicksPerDay != 120 {
		t.Fatalf("scenario header = %s/%d/%d", sc.Module, sc.Seed, sc.TicksPerDay)
	}
	if got := engine.Enum(sc.Params, "mode", ""); got != "spatial" {
		t.Fatalf("mode = %q, want spatial", got)
	}
	if got := engine.Int(sc.Params, "interactions_per_day", 0); got != 7 {
		t.Fatalf("interactions_per_day = %d, want 7", got)
	}

	data, err := sc.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	back, err := storage.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Name != sc.Name || back.Module != sc.Module || back.Seed != sc.Seed {
		t.Fatalf("round trip lost header: %+v", back)
	}
	if got := engine.Enum(back.Params, "mode", ""); got != "spatial" {
		t.Fatalf("round trip mode = %q", got)
	}
}

func TestBuildScenarioIncludesVariantB(t *testing.T) {
	a := &App{configName: "ab"}
	a.sides[0] = &side{eng: testEngine(t, engine.ModuleHawkDove, 9), label: "A", scrubbed: -1}
	a.sides[1] = &side{eng: testEngine(t, engine.ModuleHawkDove, 9), label: "B spatial", scrubbed: -1}
	a.split = true
	sc, err := a.buildScenario("ab")
	if err != nil {
		t.Fatalf("buildScenario: %v", err)
	}
	if sc.VariantB == nil {
		t.Fatal("VariantB is nil for a split workspace")
	}
	if sc.VariantB.Label != "B spatial" {
		t.Fatalf("VariantB label = %q", sc.VariantB.Label)
	}
}

func TestAnalyticsTabsDeduplicateModuleCharts(t *testing.T) {
	charts := []engine.ChartSpec{
		{Kind: engine.ChartPopulation, Title: "Population"},
		{Kind: engine.ChartSimplex, Title: "Simplex"},
		{Kind: engine.ChartSimplex, Title: "Duplicate simplex"},
		{Kind: engine.ChartAltruism, Title: "Altruism"},
		{Kind: engine.ChartHawkDove, Title: "Hawk-Dove"},
	}
	tabs := buildAnalyticsTabs(charts)
	keys := make([]string, len(tabs))
	for i, tab := range tabs {
		keys[i] = tab.key
	}
	want := []string{tabPopulation, tabTraits, tabScatter, tabFormulas, tabSimplex, tabAltruism, tabHawkDove}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("tabs = %v, want %v", keys, want)
	}
	if tabs[4].label != "Simplex" {
		t.Fatalf("simplex label = %q", tabs[4].label)
	}
}

func TestParamVisibleAndSliderFormat(t *testing.T) {
	spec := engine.ParamSpec{Key: "mode", VisibleWhen: &engine.Condition{Key: "mode", Equals: "spatial"}}
	if !paramVisible(spec, engine.Params{"mode": "spatial"}) {
		t.Fatal("visible condition rejected matching value")
	}
	if paramVisible(spec, engine.Params{"mode": "well_mixed"}) {
		t.Fatal("visible condition accepted non-matching value")
	}
	cases := []struct {
		step float64
		want string
	}{
		{1, "%.0f"},
		{0.5, "%.1f"},
		{0.01, "%.2f"},
		{0.001, "%.3f"},
		{0.0001, "%.4f"},
	}
	for _, tc := range cases {
		if got := sliderFormat(engine.ParamSpec{Step: tc.step}); got != tc.want {
			t.Fatalf("sliderFormat(step=%v) = %q, want %q", tc.step, got, tc.want)
		}
	}
}

func TestNewAppDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	if a.sides[0] == nil || a.split || a.active != 0 {
		t.Fatalf("unexpected initial sides: split=%v active=%d", a.split, a.active)
	}
	if id := a.activeSide().eng.ModuleInfo().ID; id != engine.ModuleNatural {
		t.Fatalf("initial module = %s", id)
	}
	cfg := a.activeSide().eng.Config()
	if !a.th.Dark {
		t.Fatal("default theme should be dark")
	}
	if cfg.Seed != 42 || cfg.TicksPerDay != 300 {
		t.Fatalf("initial config = seed %d, ticks %d", cfg.Seed, cfg.TicksPerDay)
	}
	if a.seedText != "42" || a.playing || a.speed != 0.5 || a.analyticsOpen || a.analyticsTab != tabPopulation {
		t.Fatalf("unexpected initial UI state: seed=%q playing=%v speed=%g analytics=%v tab=%q", a.seedText, a.playing, a.speed, a.analyticsOpen, a.analyticsTab)
	}
	if w, h := a.Layout(500, 400); w != 760 || h != 520 {
		t.Fatalf("Layout(500,400) = %dx%d, want 760x520", w, h)
	}
	if w, h := a.Layout(860, 860); w != 860 || h != 860 {
		t.Fatalf("Layout(860,860) = %dx%d, want 860x860 (1:1 crisp)", w, h)
	}
	if a.provider == nil {
		t.Fatalf("native provider failed: %s", a.providerErr)
	}
}

func TestLayoutInvariants(t *testing.T) {
	lay := computeLayout(1600, 960, false, true, false, true, true)
	if lay.StageCount != 2 {
		t.Fatalf("StageCount = %d, want 2", lay.StageCount)
	}
	if lay.Stage.Empty() || lay.Timeline.Empty() || lay.Analytics.Empty() {
		t.Fatal("stage, timeline, and analytics must be non-empty")
	}
	if lay.Stages[0].Overlaps(lay.Stages[1]) {
		t.Fatal("split stages overlap")
	}
	for _, r := range [][2]float64{
		{float64(lay.Stages[0].Min.X), float64(lay.Stages[0].Min.Y)},
		{float64(lay.Stages[1].Max.X - 1), float64(lay.Stages[1].Max.Y - 1)},
	} {
		if !rectContains(lay.Stage, r[0], r[1]) {
			t.Fatalf("split stage point %v outside stage %v", r, lay.Stage)
		}
	}
	if lay.Timeline.Max.Y > lay.Analytics.Min.Y {
		t.Fatalf("timeline %v overlaps analytics %v", lay.Timeline, lay.Analytics)
	}
	if lay.Analytics.Max.Y > 960-9 {
		t.Fatalf("analytics extends past screen: %v", lay.Analytics)
	}
	if lay.ChartsButton.Dx() != 0 {
		t.Fatalf("ChartsButton should be empty when analytics is open: %v", lay.ChartsButton)
	}
	if !rectContains(lay.Stage, float64(lay.Inspector.Min.X), float64(lay.Inspector.Min.Y)) ||
		!rectContains(lay.Stage, float64(lay.Inspector.Max.X-1), float64(lay.Inspector.Max.Y-1)) {
		t.Fatalf("inspector %v outside stage %v", lay.Inspector, lay.Stage)
	}

	collapsed := computeLayout(1600, 960, false, false, false, false, false)
	if collapsed.ChartsButton.Empty() {
		t.Fatal("ChartsButton must be non-empty when analytics is closed")
	}
	cx := float64(collapsed.ChartsButton.Min.X + collapsed.ChartsButton.Dx()/2)
	cy := float64(collapsed.ChartsButton.Min.Y + collapsed.ChartsButton.Dy()/2)
	if !collapsed.overUI(cx, cy) {
		t.Fatalf("overUI must include collapsed ChartsButton %v", collapsed.ChartsButton)
	}
}

func TestToggleThemeAndSupplyShock(t *testing.T) {
	a := &App{th: render.DarkTheme()}
	a.toggleTheme()
	if a.th.Dark {
		t.Fatal("toggleTheme did not switch dark to light")
	}
	a.toggleTheme()
	if !a.th.Dark {
		t.Fatal("toggleTheme did not switch light to dark")
	}

	a.sides[0] = &side{eng: testEngine(t, engine.ModuleNatural, 1), label: "A", scrubbed: -1}
	if a.triggerSupplyShock() {
		t.Fatal("expected triggerSupplyShock to fail on non-market module")
	}

	a.sides[0] = &side{eng: testEngine(t, engine.ModuleMarket, 1), label: "A", scrubbed: 0}
	if a.triggerSupplyShock() {
		t.Fatal("expected triggerSupplyShock to be blocked while scrubbed")
	}

	a.sides[0].scrubbed = -1
	if !a.triggerSupplyShock() {
		t.Fatal("expected triggerSupplyShock to succeed on live market module")
	}
}

func TestChartCacheKeyInvalidation(t *testing.T) {
	e := testEngine(t, engine.ModuleNatural, 7)
	e.StepDay()
	a := &App{
		th:           render.DarkTheme(),
		analyticsTab: tabPopulation,
	}
	a.sides[0] = &side{eng: e, label: "A", scrubbed: -1}
	rect := image.Rect(0, 0, 800, 240)

	k0 := a.buildChartCacheKey(tabPopulation, rect)
	// Mid-day ticks must not invalidate cached charts once telemetry exists.
	e.StepTick()
	e.StepTick()
	kMid := a.buildChartCacheKey(tabPopulation, rect)
	if k0 != kMid {
		t.Fatalf("mid-day tick invalidated cache key: %+v vs %+v", k0, kMid)
	}

	// Day advance invalidates.
	e.StepDay()
	kDay := a.buildChartCacheKey(tabPopulation, rect)
	if kDay == k0 {
		t.Fatal("day advance did not invalidate chart cache key")
	}

	// Theme toggle invalidates.
	a.toggleTheme()
	kTheme := a.buildChartCacheKey(tabPopulation, rect)
	if kTheme == kDay {
		t.Fatal("theme toggle did not invalidate chart cache key")
	}

	// Param edit invalidates via paramRev.
	a.applyParamValue(engine.ParamSpec{Key: "food_count", Apply: engine.ApplyLive}, 180)
	kParam := a.buildChartCacheKey(tabPopulation, rect)
	if kParam == kTheme {
		t.Fatal("param edit did not invalidate chart cache key")
	}

	// Scrubbing invalidates.
	a.sides[0].scrubbed = 0
	kScrub := a.buildChartCacheKey(tabPopulation, rect)
	if kScrub == kParam {
		t.Fatal("scrubbing did not invalidate chart cache key")
	}

	// Resize invalidates.
	kResize := a.buildChartCacheKey(tabPopulation, image.Rect(0, 0, 900, 240))
	if kResize == kScrub {
		t.Fatal("resize did not invalidate chart cache key")
	}

	// Tab switch invalidates.
	kTab := a.buildChartCacheKey(tabTraits, image.Rect(0, 0, 900, 240))
	if kTab == kResize {
		t.Fatal("tab switch did not invalidate chart cache key")
	}
}

func TestSidebarItemsHaveDrawFunctions(t *testing.T) {
	a := &App{configName: "sidebar-test"}
	a.sides[0] = &side{eng: testEngine(t, engine.ModuleNatural, 3), label: "A", scrubbed: -1}
	for tab := range sidebarTabs {
		a.sidebarTab = tab
		for i, item := range a.sidebarItems(a.sides[0], 10, 300) {
			if item.height < 0 {
				t.Fatalf("tab %d item %d has negative height", tab, i)
			}
			if item.draw == nil {
				t.Fatalf("tab %d item %d (height %.0f) has nil draw", tab, i, item.height)
			}
		}
	}
}

func TestMergeInputAccumulatesEvents(t *testing.T) {
	var pending Input
	mergeInput(&pending, Input{MX: 10, MY: 20, JustDown: true, WheelY: 1, Chars: []rune("ab"), JustKeys: map[ebiten.Key]bool{ebiten.KeyA: true}})
	mergeInput(&pending, Input{MX: 30, MY: 40, JustUp: true, WheelY: 2, Chars: []rune("cd"), JustKeys: map[ebiten.Key]bool{ebiten.KeyD: true}})
	if !pending.JustDown || !pending.JustUp {
		t.Fatalf("mouse edges lost: %+v", pending)
	}
	if pending.WheelY != 3 {
		t.Fatalf("wheel = %v, want 3", pending.WheelY)
	}
	if string(pending.Chars) != "abcd" {
		t.Fatalf("chars = %q, want abcd", string(pending.Chars))
	}
	if !pending.JustKeys[ebiten.KeyA] || !pending.JustKeys[ebiten.KeyD] {
		t.Fatalf("keys lost: %v", pending.JustKeys)
	}
	if pending.MX != 30 || pending.MY != 40 {
		t.Fatalf("position = (%v, %v), want (30, 40)", pending.MX, pending.MY)
	}
	pending.clearEvents()
	if pending.JustDown || pending.JustUp || pending.WheelY != 0 || pending.Chars != nil || pending.JustKeys != nil {
		t.Fatalf("clearEvents left events: %+v", pending)
	}
}

func TestInspectorDoesNotOverlapChartsButtonOrHint(t *testing.T) {
	for _, tc := range []struct {
		w, h      int
		analytics bool
	}{
		{1440, 900, false},
		{1440, 900, true},
		{1100, 700, false},
		{1100, 700, true},
	} {
		lay := computeLayout(tc.w, tc.h, false, tc.analytics, false, true, false)
		if !tc.analytics && lay.Inspector.Overlaps(lay.ChartsButton) {
			t.Fatalf("%dx%d inspector %v overlaps ChartsButton %v", tc.w, tc.h, lay.Inspector, lay.ChartsButton)
		}
		if lay.Inspector.Max.Y > lay.Stage.Max.Y-38 {
			t.Fatalf("%dx%d (analytics=%v) inspector Max.Y=%d intrudes on bottom hint/button zone (Stage.Max.Y=%d)", tc.w, tc.h, tc.analytics, lay.Inspector.Max.Y, lay.Stage.Max.Y)
		}
	}
}

func TestAccountingBeatSpeedGatingAndLifecycle(t *testing.T) {
	for _, spd := range []float64{0.5, 1.0, 2.0} {
		if !AccountingBeatEnabled(spd, false, -1) {
			t.Fatalf("AccountingBeatEnabled(%v, false, -1) = false, want true", spd)
		}
	}
	for _, tc := range []struct {
		speed float64
		turbo bool
		scrub int
	}{
		{5.0, false, -1},
		{10.0, false, -1},
		{1.0, true, -1},
		{1.0, false, 3},
	} {
		if AccountingBeatEnabled(tc.speed, tc.turbo, tc.scrub) {
			t.Fatalf("AccountingBeatEnabled(%+v) = true, want false", tc)
		}
	}

	e := testEngine(t, engine.ModuleNatural, 17)
	var b dayBeat
	b.syncAndTick(e, 1.0/60.0, true)
	e.StepDay()
	b.observeDay(e, 1.0, true)
	sum, ok := e.LastDaySummary()
	if !ok {
		t.Fatal("expected LastDaySummary after StepDay")
	}
	if (sum.Born > 0 || sum.Died > 0) && !b.holding() {
		t.Fatal("expected dayBeat to hold when births or deaths occurred")
	}
	if _, ok := b.animProgress(); !ok {
		t.Fatal("expected active animProgress after day advance")
	}
	if _, ok := b.ribbonAlpha(); !ok {
		t.Fatal("expected active ribbonAlpha after day advance")
	}

	// Jumping to 5x must immediately clear the beat.
	b.syncAndTick(e, 1.0/60.0, AccountingBeatEnabled(5.0, false, -1))
	if b.active || b.holding() {
		t.Fatal("expected beat to clear immediately at 5x")
	}

	// Zero-birth/zero-death days show ribbon without blocking simulation advance.
	var bZero dayBeat
	bZero.lastEng = e
	bZero.lastDay = e.Day()
	eZero := testEngine(t, engine.ModuleMarket, 19)
	bZero.syncAndTick(eZero, 1.0/60.0, true)
	eZero.StepDay()
	bZero.observeDay(eZero, 1.0, true)
	if sum0, ok := eZero.LastDaySummary(); ok && sum0.Born == 0 && sum0.Died == 0 {
		if bZero.holding() {
			t.Fatal("zero-birth/zero-death day should not hold simulation")
		}
		if _, ok := bZero.ribbonAlpha(); !ok {
			t.Fatal("zero-birth/zero-death day should still display ribbon")
		}
	}

	natSum := engine.DaySummary{Day: 3, Survived: 42, Born: 7, Died: 5}
	if got := FormatDayRibbon(engine.ModuleNatural, natSum); got != "Day 3: 42 survived · +7 split · -5 starved" {
		t.Fatalf("Natural ribbon = %q", got)
	}
	if got := FormatDayRibbon(engine.ModuleEpidemic, engine.DaySummary{Day: 4, Survived: 180, Born: 2, Died: 1}); got != "Day 4: 180 alive · +2 born · -1 died" {
		t.Fatalf("Epidemic ribbon = %q", got)
	}
	if got := FormatDayRibbon(engine.ModuleMarket, engine.DaySummary{Day: 5, Survived: 110, Died: 3}); got != "Day 5: 110 active · -3 exited" {
		t.Fatalf("Market ribbon = %q", got)
	}

	stage := image.Rect(300, 50, 1200, 800)
	hud := image.Rect(312, 76, 576, 152)
	r := dayRibbonRect(stage, 260)
	if !r.In(stage) {
		t.Fatalf("dayRibbonRect %v outside stage %v", r, stage)
	}
	if r.Overlaps(hud) {
		t.Fatalf("dayRibbonRect %v overlaps hudRect %v", r, hud)
	}
}

func TestSpotlightTargetSelectionAndHysteresis(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(1))
	i1 := w.AddAgent(engine.Agent{X: 100, Y: 100, VX: 0.2})
	i2 := w.AddAgent(engine.Agent{X: 200, Y: 200, VX: 1.5})
	i3 := w.AddAgent(engine.Agent{X: 210, Y: 200})
	w.Agents[i2].Partner = w.Agents[i3].ID
	w.Agents[i3].Partner = w.Agents[i2].ID

	// Sticky hysteresis holds current target while holdTicks < 240.
	p, partner := PickSpotlightTarget(w, w.Agents[i1].ID, 120)
	if p != w.Agents[i1].ID || partner != 0 {
		t.Fatalf("sticky PickSpotlightTarget = (%d, %d), want (%d, 0)", p, partner, w.Agents[i1].ID)
	}

	// Recent ambient event wins when not holding sticky target.
	w.Tick = 50
	w.AddRichEvent(engine.Event{Kind: engine.EventTrade, Outcome: engine.OutcomeTradeDeal, TargetID: w.Agents[i2].ID})
	p, partner = PickSpotlightTarget(w, w.Agents[i1].ID, 240)
	if p != w.Agents[i2].ID || partner != w.Agents[i3].ID {
		t.Fatalf("event PickSpotlightTarget = (%d, %d), want (%d, %d)", p, partner, w.Agents[i2].ID, w.Agents[i3].ID)
	}

	// Switches immediately if current sticky target dies.
	w.Agents[i1].Alive = false
	p, _ = PickSpotlightTarget(w, w.Agents[i1].ID, 10)
	if p != w.Agents[i2].ID {
		t.Fatalf("dead sticky PickSpotlightTarget = %d, want %d", p, w.Agents[i2].ID)
	}
}

func TestSpotlightCameraTargetZoomAndFraming(t *testing.T) {
	board := image.Rect(300, 50, 1200, 750)
	var fit render.Camera
	fit.Fit(800, board)

	ox, oy, zoom := SpotlightCameraTarget(800, board, 400, 400, false, 0, 0)
	if zoom <= fit.Zoom || zoom < 1.05 || zoom > 1.75 {
		t.Fatalf("single Spotlight zoom = %v (fit=%v), want in [1.05, 1.75] > fit", zoom, fit.Zoom)
	}
	cam := render.Camera{OriginX: ox, OriginY: oy, Zoom: zoom}
	sx, sy := cam.WorldToScreen(400, 400)
	cx := float64(board.Min.X + board.Dx()/2)
	cy := float64(board.Min.Y + board.Dy()/2)
	if math.Hypot(sx-cx, sy-cy) > 1e-6 {
		t.Fatalf("focused point screened at (%.2f, %.2f), want board center (%.2f, %.2f)", sx, sy, cx, cy)
	}

	// Close partner frames midpoint.
	ox2, oy2, zoom2 := SpotlightCameraTarget(800, board, 300, 300, true, 340, 300)
	cam2 := render.Camera{OriginX: ox2, OriginY: oy2, Zoom: zoom2}
	mx, my := cam2.WorldToScreen(320, 300)
	if math.Hypot(mx-cx, my-cy) > 1e-6 {
		t.Fatalf("partner midpoint screened at (%.2f, %.2f), want (%.2f, %.2f)", mx, my, cx, cy)
	}
}

func TestStoryBannerCoverageAndLayout(t *testing.T) {
	for _, p := range presets.All() {
		if PresetRuleBanner(p.ID) == "" {
			t.Fatalf("preset %q missing PresetRuleBanner", p.ID)
		}
	}
	for _, id := range []engine.ModuleID{
		engine.ModuleNatural, engine.ModuleHawkDove, engine.ModuleAltruism, engine.ModulePD,
		engine.ModuleRPS, engine.ModuleMarket, engine.ModuleEpidemic, engine.ModuleSandbox,
	} {
		if ModuleRuleBanner(id) == "" {
			t.Fatalf("module %q missing ModuleRuleBanner", id)
		}
	}

	sched := []engine.ScheduledChange{{Day: 25, Label: "Price ceiling"}}
	got := StoryBannerText(engine.ModuleMarket, "market-ceiling-shock", 25, sched, false, nil, 0)
	if !strings.HasPrefix(got, "Day 25 event: Price ceiling") {
		t.Fatalf("scheduled StoryBannerText = %q", got)
	}

	w := engine.NewWorld(800, 300, engine.NewRNG(2))
	idx := w.AddAgent(engine.Agent{X: 100, Y: 100})
	w.Tick = 10
	w.AddRichEvent(engine.Event{Kind: engine.EventTrade, Outcome: engine.OutcomeTradeDeal, Value: 30, TargetID: w.Agents[idx].ID})
	spotBanner := StoryBannerText(engine.ModuleMarket, "market-ceiling-shock", 1, sched, true, w, w.Agents[idx].ID)
	if spotBanner != "Spotlight: $30" {
		t.Fatalf("spotlight StoryBannerText = %q, want %q", spotBanner, "Spotlight: $30")
	}

	for _, tc := range []struct {
		w, h      int
		collapsed bool
		inspector bool
		wantEmpty bool
	}{
		{1440, 900, false, false, false},
		{1440, 900, false, true, false},
		{1100, 700, false, false, false},
		{1100, 700, true, true, false},
		{1100, 700, false, true, true},
	} {
		lay := computeLayout(tc.w, tc.h, tc.collapsed, false, false, tc.inspector, false)
		stage := lay.Stages[0]
		hud := image.Rect(stage.Min.X+12, stage.Min.Y+26, stage.Min.X+276, stage.Min.Y+102)
		ribbon := dayRibbonRect(stage, 240)
		b := storyBannerRect(stage, hud, lay.Inspector, 320)
		if tc.wantEmpty {
			if !b.Empty() {
				t.Fatalf("%dx%d cramped layout expected empty storyBannerRect, got %v", tc.w, tc.h, b)
			}
			continue
		}
		if b.Empty() {
			t.Fatalf("%dx%d (collapsed=%v inspector=%v) storyBannerRect unexpectedly empty", tc.w, tc.h, tc.collapsed, tc.inspector)
		}
		if !b.In(stage) {
			t.Fatalf("%dx%d storyBannerRect %v outside stage %v", tc.w, tc.h, b, stage)
		}
		if b.Overlaps(hud) || (tc.inspector && b.Overlaps(lay.Inspector)) || b.Overlaps(ribbon) {
			t.Fatalf("%dx%d storyBannerRect %v overlaps hud=%v inspector=%v ribbon=%v", tc.w, tc.h, b, hud, lay.Inspector, ribbon)
		}
	}
}

func TestMuteToggleAndShortcut(t *testing.T) {
	app := NewApp()
	if app.sfx == nil {
		t.Fatal("NewApp().sfx is nil")
	}
	if app.sfx.Unlocked() {
		t.Fatal("NewApp() should keep audio mixer locked until first user gesture")
	}
	if app.sfx.Muted() {
		t.Fatal("NewApp() should start unmuted")
	}

	app.toggleMute()
	if !app.sfx.Muted() {
		t.Fatal("toggleMute() should mute sfx")
	}

	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyM: true}})
	if app.sfx.Muted() {
		t.Fatal("KeyM shortcut should unmute sfx")
	}
}

func TestGodToolShortcutsAndEscape(t *testing.T) {
	app := NewApp()
	if app.tool != engine.ToolInspect {
		t.Fatalf("initial tool = %v, want ToolInspect", app.tool)
	}
	cases := []struct {
		key  ebiten.Key
		want engine.GodTool
	}{
		{ebiten.Key2, engine.ToolDropFood},
		{ebiten.Key3, engine.ToolSpawn},
		{ebiten.Key4, engine.ToolZap},
		{ebiten.Key1, engine.ToolInspect},
	}
	for _, tc := range cases {
		app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{tc.key: true}})
		if app.tool != tc.want {
			t.Fatalf("after key %v: tool = %v, want %v", tc.key, app.tool, tc.want)
		}
	}

	app.inspectorOpen = true
	app.setTool(engine.ToolZap)
	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyEscape: true}})
	if app.tool != engine.ToolInspect {
		t.Fatalf("Esc should return tool to ToolInspect, got %v", app.tool)
	}
	if !app.inspectorOpen {
		t.Fatal("first Esc while non-Inspect tool is active should keep inspectorOpen unchanged")
	}
	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyEscape: true}})
	if app.inspectorOpen {
		t.Fatal("second Esc while already in ToolInspect should close inspector")
	}
}

func TestStartsPausedAndToySettingsEditable(t *testing.T) {
	app := NewApp()
	if app.playing {
		t.Fatal("NewApp() must start paused until the user starts the simulation")
	}
	if app.toy.ToolRadius <= 0 || app.toy.FoodBrushCount < 1 || app.toy.ZapForce <= 0 || app.toy.HerdForce <= 0 {
		t.Fatalf("invalid default ToyConfig: %+v", app.toy)
	}
	if !app.toy.Diorama || app.toy.ShowGrid || !app.toy.AmbientAudio {
		t.Fatalf("unexpected diorama/grid/ambient defaults: %+v", app.toy)
	}
	all := presets.All()
	if len(all) == 0 {
		t.Fatal("no presets found")
	}
	app.playing = true
	app.loadPreset(all[0])
	if app.playing {
		t.Fatal("loadPreset() must leave simulation paused on Day 0")
	}

	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.Key5: true}})
	if app.tool != engine.ToolHerd {
		t.Fatalf("Key5 did not select ToolHerd, got %v", app.tool)
	}
}

func TestDefaultSpeedAcrossScenarioLoads(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	if a.speed != 0.5 {
		t.Fatalf("NewApp() speed = %g, want 0.5", a.speed)
	}

	all := presets.All()
	if len(all) == 0 {
		t.Fatal("presets.All() returned empty slice")
	}
	a.speed = 5
	a.loadPreset(all[0])
	if a.speed != 0.5 {
		t.Fatalf("after loadPreset speed = %g, want 0.5", a.speed)
	}

	a.speed = 20
	tok, err := storage.EncodeShareToken(engine.ModuleNatural, 77, engine.Params{"food_count": 60}, modules.NewNatural().DefaultParams())
	if err != nil {
		t.Fatalf("EncodeShareToken: %v", err)
	}
	if !a.applyShareToken("#s=" + tok) {
		t.Fatal("applyShareToken returned false")
	}
	if a.speed != 0.5 {
		t.Fatalf("after applyShareToken speed = %g, want 0.5", a.speed)
	}

	a.speed = 2
	sc, err := a.buildScenario("default-speed-check")
	if err != nil {
		t.Fatalf("buildScenario: %v", err)
	}
	if err := a.applyScenario(sc); err != nil {
		t.Fatalf("applyScenario: %v", err)
	}
	if a.speed != 0.5 {
		t.Fatalf("after applyScenario speed = %g, want 0.5", a.speed)
	}
}
