package ui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

func TestNewAppStartsInCleanPlayMode(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	if app.playing {
		t.Fatal("NewApp() should start paused")
	}
	if app.speed != 0.5 {
		t.Fatalf("NewApp() speed = %g, want 0.5", app.speed)
	}
	if !app.sidebarCollapsed || app.labOpen {
		t.Fatalf("NewApp() should start in clean Play mode (sidebarCollapsed=true, labOpen=false); got collapsed=%v labOpen=%v",
			app.sidebarCollapsed, app.labOpen)
	}
	if app.welcomeDismissed {
		t.Fatal("NewApp() should show the Day-0 welcome brief until dismissed or started")
	}
	if app.legendOpen {
		t.Fatal("NewApp() should start with collapsed KEY legend so the stage is calm")
	}
	if pop := app.activeSide().eng.Population(); pop != 16 {
		t.Fatalf("NewApp() starter population = %d, want 16", pop)
	}
	var foods int
	app.activeSide().eng.View(func(w *engine.World, _ engine.Module) {
		foods = len(w.Foods)
	})
	if foods != 48 {
		t.Fatalf("NewApp() Day-0 food count = %d, want 48", foods)
	}

	app.setLabMode(true)
	if !app.labOpen || app.sidebarCollapsed {
		t.Fatalf("setLabMode(true) failed: labOpen=%v sidebarCollapsed=%v", app.labOpen, app.sidebarCollapsed)
	}
	app.setLabMode(false)
	if app.labOpen || !app.sidebarCollapsed {
		t.Fatalf("setLabMode(false) failed: labOpen=%v sidebarCollapsed=%v", app.labOpen, app.sidebarCollapsed)
	}

	// Pressing Space starts playback and dismisses the welcome brief.
	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeySpace: true}})
	if !app.playing || !app.welcomeDismissed {
		t.Fatalf("Space should start playback and dismiss welcome: playing=%v dismissed=%v", app.playing, app.welcomeDismissed)
	}
}

func TestWelcomeCardRectStaysInStage(t *testing.T) {
	stage := image.Rect(60, 64, 1300, 820)
	toolbar := image.Rect(460, 778, 900, 810)
	r := welcomeCardRect(stage, toolbar)
	if r.Empty() {
		t.Fatal("expected non-empty welcomeCardRect for standard desktop stage")
	}
	if !r.In(stage) {
		t.Fatalf("welcomeCardRect %v escaped stage %v", r, stage)
	}
	if r.Max.Y >= toolbar.Min.Y {
		t.Fatalf("welcomeCardRect bottom %d overlaps toolbar top %d", r.Max.Y, toolbar.Min.Y)
	}

	// Tiny stage degrades cleanly to empty so caller uses compact Start CTA.
	tinyStage := image.Rect(0, 0, 240, 200)
	tinyToolbar := image.Rect(20, 165, 220, 192)
	if !welcomeCardRect(tinyStage, tinyToolbar).Empty() {
		t.Fatal("tiny stage should yield empty welcomeCardRect to trigger compact CTA fallback")
	}
}

func TestPickOverlayTooltipPriorityAndText(t *testing.T) {
	cam := render.Camera{OriginX: 500, OriginY: 150, Zoom: 1.0}
	sxShelter, syShelter := cam.WorldToScreen(200, 200)
	sxGranary, syGranary := cam.WorldToScreen(400, 400)
	sxTree, syTree := cam.WorldToScreen(520, 520)

	// Place an enclosing Plot A circle under Shelter to verify structure takes priority over plot.
	overlays := []engine.Overlay{
		{Kind: engine.OverlayCircle, X: 200, Y: 200, Radius: 110, Label: "Plot A"},
		{Kind: engine.OverlayShelter, X: 200, Y: 200},
		{Kind: engine.OverlayGranary, X: 400, Y: 400, Label: "8/25"},
		{Kind: engine.OverlayTree, X: 520, Y: 520},
	}

	tipShelter := PickOverlayTooltip(overlays, cam, sxShelter, syShelter, engine.ModuleSociety)
	if !strings.Contains(tipShelter, "Shelter") || !strings.Contains(tipShelter, "45%") {
		t.Fatalf("expected Shelter tooltip over enclosing plot, got %q", tipShelter)
	}

	tipGranary := PickOverlayTooltip(overlays, cam, sxGranary, syGranary, engine.ModuleSociety)
	if !strings.Contains(tipGranary, "Granary (8/25)") {
		t.Fatalf("expected Granary (8/25) tooltip, got %q", tipGranary)
	}

	tipTree := PickOverlayTooltip(overlays, cam, sxTree, syTree, engine.ModuleSociety)
	if !strings.Contains(tipTree, "Timber Grove") {
		t.Fatalf("expected Timber Grove tooltip for Society tree, got %q", tipTree)
	}

	// Hover inside Plot A away from Shelter -> falls back to Plot A zone tooltip.
	sxPlot, syPlot := cam.WorldToScreen(255, 200)
	tipPlot := PickOverlayTooltip(overlays, cam, sxPlot, syPlot, engine.ModuleSociety)
	if !strings.Contains(tipPlot, "Plot A") || !strings.Contains(tipPlot, "Private") {
		t.Fatalf("expected Plot A tooltip away from Shelter, got %q", tipPlot)
	}
}

func TestBuildAgentBioAllKeyModules(t *testing.T) {
	w := engine.NewWorld(800, 100, engine.NewRNG(1))
	soc := modules.NewSociety()
	soc.Init(w)
	builder := &engine.Agent{ID: 14, Alive: true, Kind: 1, Surplus: 3.0, Wealth: 8, AgeDays: 4, Offspring: 2, Energy: 85}
	bio := BuildAgentBio(engine.ModuleSociety, w, soc, builder)
	if !strings.Contains(bio.Title, "Builder #14") || !strings.Contains(bio.Tagline, "Hauling") || !strings.Contains(bio.Tagline, "2 children") {
		t.Fatalf("unexpected Society builder bio: %+v", bio)
	}

	nat := modules.NewNatural()
	sprinter := &engine.Agent{ID: 7, Alive: true, Speed: 2.15, Size: 1.05, AgeDays: 5, Offspring: 1, Energy: 90}
	bioNat := BuildAgentBio(engine.ModuleNatural, w, nat, sprinter)
	if !strings.Contains(bioNat.Tagline, "Spd 2.15") || !strings.Contains(bioNat.Tagline, "1 child") {
		t.Fatalf("unexpected Natural bio: %+v", bioNat)
	}
}

func TestSpecialToolMetaAllModules(t *testing.T) {
	for _, info := range modules.AllInfos() {
		lbl, tip := SpecialToolMeta(info.ID)
		if !strings.HasPrefix(lbl, "6 ") || tip == "" {
			t.Fatalf("SpecialToolMeta(%s) = (%q, %q), want '6 ...' and non-empty tip", info.ID, lbl, tip)
		}
	}
	if lbl, _ := SpecialToolMeta(engine.ModuleSociety); lbl != "6 Rain" {
		t.Fatalf("Society special label = %q, want 6 Rain", lbl)
	}
	if lbl, _ := SpecialToolMeta(engine.ModuleEpidemic); lbl != "6 Vaccine" {
		t.Fatalf("Epidemic special label = %q, want 6 Vaccine", lbl)
	}
}

func TestRewindDaysBranchesCleanly(t *testing.T) {
	app := NewApp()
	app.loadChallenge(BuiltinChallenges()[0])
	for i := 0; i < 4; i++ {
		app.activeSide().eng.StepDay()
	}
	if got := app.activeSide().eng.Day(); got != 4 {
		t.Fatalf("setup day = %d, want 4", got)
	}
	app.playing = true
	if !app.rewindDays(2) {
		t.Fatal("rewindDays(2) returned false from Day 4")
	}
	if got := app.activeSide().eng.Day(); got > 2 {
		t.Fatalf("rewound day = %d, want <= 2", got)
	}
	if app.playing {
		t.Fatal("rewindDays should pause playback for intervention")
	}
	if !app.activeSide().challenge.Active {
		t.Fatal("rewindDays should preserve active challenge rules")
	}
}

func TestComputeChallengeMedalTiers(t *testing.T) {
	lost := ChallengeState{Active: true, Resolved: true, Won: false, Rule: storage.ChallengeRule{FoodBudget: 10}, FoodLeft: 10}
	if got := ComputeChallengeMedal(lost); got != storage.MedalNone {
		t.Fatalf("lost challenge medal = %v, want MedalNone", got)
	}

	gold := ChallengeState{Active: true, Resolved: true, Won: true, Rule: storage.ChallengeRule{FoodBudget: 10, ZapBudget: 4}, FoodLeft: 6, ZapLeft: 2}
	if got := ComputeChallengeMedal(gold); got != storage.MedalGold {
		t.Fatalf("8/14 remaining medal = %v, want MedalGold", got)
	}

	silver := ChallengeState{Active: true, Resolved: true, Won: true, Rule: storage.ChallengeRule{FoodBudget: 10}, FoodLeft: 2}
	if got := ComputeChallengeMedal(silver); got != storage.MedalSilver {
		t.Fatalf("2/10 remaining medal = %v, want MedalSilver", got)
	}

	bronze := ChallengeState{Active: true, Resolved: true, Won: true, Rule: storage.ChallengeRule{FoodBudget: 10}, FoodLeft: 0}
	if got := ComputeChallengeMedal(bronze); got != storage.MedalBronze {
		t.Fatalf("0/10 remaining medal = %v, want MedalBronze", got)
	}
}

func TestApplyShareTokenLoadsScenario(t *testing.T) {
	app := NewApp()
	tok, err := storage.EncodeShareToken(engine.ModuleSociety, 991, engine.Params{"property_regime": "private", "tax_rate": 0.28}, modules.NewSociety().DefaultParams())
	if err != nil {
		t.Fatalf("EncodeShareToken: %v", err)
	}
	if !app.applyShareToken("#s=" + tok) {
		t.Fatal("applyShareToken returned false")
	}
	s := app.activeSide()
	if s.eng.Config().ModuleID != engine.ModuleSociety || s.eng.Config().Seed != 991 {
		t.Fatalf("loaded scenario = (%s, %d), want (society, 991)", s.eng.Config().ModuleID, s.eng.Config().Seed)
	}
	if got := engine.Enum(s.eng.Params(), "property_regime", ""); got != "private" {
		t.Fatalf("loaded property_regime = %q, want private", got)
	}
}

func TestStarterBoardHealthyAndUncrowdedOver30Days(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	eng := app.activeSide().eng
	if got := eng.Config().Seed; got != 42 {
		t.Fatalf("starter seed = %d, want 42", got)
	}

	minPop := eng.Population()
	maxPop := minPop
	for day := 0; day < 30; day++ {
		eng.StepDay()
		pop := eng.Population()
		if pop < minPop {
			minPop = pop
		}
		if pop > maxPop {
			maxPop = pop
		}
	}
	finalPop := eng.Population()
	if minPop < 8 || finalPop < 10 || maxPop > 48 {
		t.Fatalf("starter board 30-day population out of bounds: min=%d final=%d max=%d (want min>=8, final>=10, max<=48)", minPop, finalPop, maxPop)
	}
}
