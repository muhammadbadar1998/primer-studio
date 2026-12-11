package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

func TestMatchupFactionsAllModules(t *testing.T) {
	w := engine.NewWorld(800, 300, engine.NewRNG(1))
	w.AddAgent(engine.Agent{Alive: true, Strategy: 0, Morph: 0, Kind: 0, AltruismGene: 1, TagGene: 1, InfectionState: 0})
	w.AddAgent(engine.Agent{Alive: true, Strategy: 1, Morph: 1, Kind: 0, AltruismGene: 0, TagGene: 1, InfectionState: 1})
	w.AddAgent(engine.Agent{Alive: true, Strategy: 1, Morph: 2, Kind: 0, AltruismGene: 0, TagGene: 0, InfectionState: 2})
	w.AddAgent(engine.Agent{Alive: true, Strategy: 0, Morph: 0, Kind: 1, AltruismGene: 0, TagGene: 0, InfectionState: 3})

	hd := MatchupFactions(engine.ModuleHawkDove, w)
	if len(hd) != 2 || hd[0].Count != 2 || hd[1].Count != 2 {
		t.Fatalf("HawkDove factions = %+v, want Hawks=2, Doves=2", hd)
	}

	rps := MatchupFactions(engine.ModuleRPS, w)
	if len(rps) != 3 || rps[0].Count != 2 || rps[1].Count != 1 || rps[2].Count != 1 {
		t.Fatalf("RPS factions = %+v, want Rock=2, Paper=1, Scissors=1", rps)
	}

	// Kind==1 predator is excluded from Altruism prey factions; Fake Beard included via TagGene==1.
	alt := MatchupFactions(engine.ModuleAltruism, w)
	if len(alt) != 3 || alt[0].Count != 1 || alt[1].Count != 1 || alt[2].Count != 1 {
		t.Fatalf("Altruism factions = %+v, want Altruist=1, Selfish=1, FakeBeard=1", alt)
	}

	epi := MatchupFactions(engine.ModuleEpidemic, w)
	if len(epi) != 4 || epi[0].Count != 1 || epi[1].Count != 1 || epi[2].Count != 1 || epi[3].Count != 1 {
		t.Fatalf("Epidemic factions = %+v, want S=1, E=1, I=1, R=1", epi)
	}

	pd := MatchupFactions(engine.ModulePD, w)
	if len(pd) != 2 || pd[0].Count != 2 || pd[1].Count != 2 {
		t.Fatalf("PD factions = %+v, want Coop=2, Defect=2", pd)
	}

	mkt := MatchupFactions(engine.ModuleMarket, w)
	if len(mkt) != 2 || mkt[0].Count != 3 || mkt[1].Count != 1 {
		t.Fatalf("Market factions = %+v, want Buyers=3, Sellers=1", mkt)
	}

	if got := MatchupFactions(engine.ModuleNatural, w); got != nil {
		t.Fatalf("Natural factions = %+v, want nil", got)
	}

	wSoc := engine.NewWorld(800, 300, engine.NewRNG(2))
	wSoc.AddAgent(engine.Agent{Alive: true, Kind: 0})
	wSoc.AddAgent(engine.Agent{Alive: true, Kind: 1})
	wSoc.AddAgent(engine.Agent{Alive: true, Kind: 2})
	wSoc.AddAgent(engine.Agent{Alive: true, Kind: 3})
	soc := MatchupFactions(engine.ModuleSociety, wSoc)
	if len(soc) != 4 || soc[0].Count != 1 || soc[1].Count != 1 || soc[2].Count != 1 || soc[3].Count != 1 {
		t.Fatalf("Society factions = %+v, want 1 each across 4 roles", soc)
	}
}

func TestMatchupStateSmoothInterpolation(t *testing.T) {
	var st matchupState
	f1 := []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 5},
		{Key: "dove", Label: "Doves", Count: 5},
	}
	st.Update(f1, 1.0/60.0)
	if math.Abs(st.shares[0]-0.5) > 1e-9 || math.Abs(st.shares[1]-0.5) > 1e-9 {
		t.Fatalf("initial shares = %v, want [0.5, 0.5]", st.shares)
	}

	f2 := []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 9},
		{Key: "dove", Label: "Doves", Count: 1},
	}
	st.Update(f2, 1.0/60.0)
	if st.shares[0] <= 0.5 || st.shares[0] >= 0.9 {
		t.Fatalf("first interpolation step should glide between 0.5 and 0.9, got %v", st.shares[0])
	}
	for i := 0; i < 60; i++ {
		st.Update(f2, 1.0/60.0)
	}
	if math.Abs(st.shares[0]-0.9) > 0.01 || math.IsNaN(st.shares[0]) {
		t.Fatalf("shares did not converge smoothly to 0.9: %v", st.shares)
	}
}

func TestMilestoneTrackerLeadChange50ExtinctionSpeedAndPeak(t *testing.T) {
	var tr milestoneTracker
	w := engine.NewWorld(800, 300, engine.NewRNG(2))

	// Seed Day 0 with Doves ahead (6 vs 4).
	fDay0 := []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 4, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 6, Role: engine.RoleSky},
	}
	if got := tr.Observe(engine.ModuleHawkDove, w, fDay0, nil); len(got) != 0 {
		t.Fatalf("initial Observe emitted unexpected callouts: %+v", got)
	}

	// Hawks flip lead and cross 50% (7 vs 3).
	w.Day = 3
	w.Tick = 900
	fFlip := []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 7, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 3, Role: engine.RoleSky},
	}
	emitted := tr.Observe(engine.ModuleHawkDove, w, fFlip, nil)
	if len(emitted) < 2 {
		t.Fatalf("expected 50%% crossing and lead change callouts, got %+v", emitted)
	}
	// Non-overlapping queue promotion: first promoted immediately, second waits until duration expires.
	p1 := tr.Step(0.016)
	if p1 == nil {
		t.Fatal("expected first callout promoted immediately")
	}
	if pMid := tr.Step(1.0); pMid != nil {
		t.Fatalf("second callout promoted prematurely while first still active: %+v", pMid)
	}
	p2 := tr.Step(2.5)
	if p2 == nil || p2.Text == p1.Text {
		t.Fatalf("expected second distinct callout after expiry, got %+v", p2)
	}

	// Doves go extinct on Day 9.
	w.Day = 9
	w.Tick = 2700
	fExt := []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 10, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 0, Role: engine.RoleSky},
	}
	ext := tr.Observe(engine.ModuleHawkDove, w, fExt, nil)
	foundExt := false
	for _, c := range ext {
		if strings.Contains(c.Text, "Doves went extinct on Day 9") && c.Dramatic {
			foundExt = true
		}
	}
	if !foundExt {
		t.Fatalf("expected dramatic extinction callout, got %+v", ext)
	}

	// Natural selection speed record.
	var trNat milestoneTracker
	wNat := engine.NewWorld(800, 300, engine.NewRNG(3))
	wNat.AddAgent(engine.Agent{Alive: true, Speed: 1.4})
	trNat.Observe(engine.ModuleNatural, wNat, nil, nil)
	wNat.Tick = 100
	wNat.Agents[0].Speed = 2.2
	rec := trNat.Observe(engine.ModuleNatural, wNat, nil, nil)
	if len(rec) != 1 || !strings.Contains(rec[0].Text, "2.2") {
		t.Fatalf("expected speed record 2.2 callout, got %+v", rec)
	}

	// Epidemic wave peak callout after decline >= 15%.
	var trEpi milestoneTracker
	wEpi := engine.NewWorld(800, 300, engine.NewRNG(4))
	for i := 0; i < 20; i++ {
		st := 0
		if i < 12 {
			st = 2
		}
		wEpi.AddAgent(engine.Agent{Alive: true, InfectionState: st})
	}
	trEpi.Observe(engine.ModuleEpidemic, wEpi, nil, nil)
	wEpi.Day = 5
	wEpi.Tick = 1500
	// Peak rises to 14 on Day 5.
	wEpi.Agents[12].InfectionState = 2
	wEpi.Agents[13].InfectionState = 2
	trEpi.Observe(engine.ModuleEpidemic, wEpi, nil, nil)
	// Declines to 10 (<= 14 * 0.85 = 11.9) on Day 8 -> fires peak callout.
	wEpi.Day = 8
	wEpi.Tick = 2400
	for i := 10; i < 14; i++ {
		wEpi.Agents[i].InfectionState = 3
	}
	peakCallouts := trEpi.Observe(engine.ModuleEpidemic, wEpi, nil, nil)
	if len(peakCallouts) != 1 || !strings.Contains(peakCallouts[0].Text, "peaked at 14 infected (Day 5)") {
		t.Fatalf("expected epidemic peak callout, got %+v", peakCallouts)
	}
}

func TestPickYourWinnerBetResolution(t *testing.T) {
	// Total victory win.
	bWin := WinnerBet{PickedKey: "hawk", PickedLabel: "Hawks"}
	c, ok := ResolveBet(&bWin, []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 12, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 0, Role: engine.RoleSky},
	}, 14)
	if !ok || !bWin.Resolved || !bWin.Won || c.Dramatic {
		t.Fatalf("victory resolution unexpected: bet=%+v callout=%+v ok=%v", bWin, c, ok)
	}
	// Already resolved -> idempotent no-op.
	if _, again := ResolveBet(&bWin, []FactionSlice{{Key: "hawk", Count: 12}, {Key: "dove", Count: 0}}, 15); again {
		t.Fatal("ResolveBet re-resolved an already resolved bet")
	}

	// Picked extinction loss.
	bExt := WinnerBet{PickedKey: "dove", PickedLabel: "Doves"}
	cExt, okExt := ResolveBet(&bExt, []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 12, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 0, Role: engine.RoleSky},
	}, 11)
	if !okExt || !bExt.Resolved || bExt.Won || !cExt.Dramatic {
		t.Fatalf("extinction loss resolution unexpected: bet=%+v callout=%+v", bExt, cExt)
	}

	// Day 30 loss when trailing.
	b30 := WinnerBet{PickedKey: "dove", PickedLabel: "Doves"}
	c30, ok30 := ResolveBet(&b30, []FactionSlice{
		{Key: "hawk", Label: "Hawks", Count: 15, Role: engine.RoleAlert},
		{Key: "dove", Label: "Doves", Count: 9, Role: engine.RoleSky},
	}, 30)
	if !ok30 || !b30.Resolved || b30.Won || !strings.Contains(c30.Text, "Day 30 result") {
		t.Fatalf("Day 30 loss unexpected: bet=%+v callout=%+v", b30, c30)
	}
}

func TestCinemaModeViewportAreaAndToggle(t *testing.T) {
	lay := computeLayoutCinema(1600, 960, false)
	if !lay.Sidebar.Empty() || !lay.Timeline.Empty() || !lay.Analytics.Empty() || !lay.Inspector.Empty() {
		t.Fatalf("cinema layout left non-empty chrome: %+v", lay)
	}
	stageArea := float64(lay.Stage.Dx() * lay.Stage.Dy())
	viewportArea := 1600.0 * 960.0
	if ratio := stageArea / viewportArea; ratio < 0.88 {
		t.Fatalf("cinema stage ratio = %.3f, want >= 0.88 (~90%%)", ratio)
	}

	app := NewApp()
	app.sidebarCollapsed = false
	app.analyticsOpen = true
	app.inspectorOpen = true
	app.debugHUD = true

	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyH: true}})
	if !app.cinema || !app.sidebarCollapsed || app.analyticsOpen || app.inspectorOpen || app.debugHUD {
		t.Fatalf("KeyH did not enter cinema cleanly: cinema=%v side=%v ana=%v insp=%v hud=%v",
			app.cinema, app.sidebarCollapsed, app.analyticsOpen, app.inspectorOpen, app.debugHUD)
	}

	app.handleShortcuts(Input{JustKeys: map[ebiten.Key]bool{ebiten.KeyH: true}})
	if app.cinema || app.sidebarCollapsed || !app.analyticsOpen || !app.inspectorOpen || !app.debugHUD {
		t.Fatalf("second KeyH did not restore workspace panels: cinema=%v side=%v ana=%v insp=%v hud=%v",
			app.cinema, app.sidebarCollapsed, app.analyticsOpen, app.inspectorOpen, app.debugHUD)
	}
}

func TestInspectorCardRectActivePaneAndAutoHeight(t *testing.T) {
	lay := computeLayout(1440, 900, false, false, false, true, true)
	r0 := inspectorCardRect(lay, 0, 4, 2, true)
	if r0.Empty() || !r0.In(lay.Stages[0]) {
		t.Fatalf("active=0 inspector rect %v escaped Stages[0] %v", r0, lay.Stages[0])
	}
	if r0.Overlaps(lay.Stages[1]) {
		t.Fatalf("active=0 inspector rect %v overlapped Stages[1] %v", r0, lay.Stages[1])
	}
	if r0.Dy() >= lay.Inspector.Dy() {
		t.Fatalf("auto-sized inspector height %d should shrink below full %d", r0.Dy(), lay.Inspector.Dy())
	}

	rDead := inspectorCardRect(lay, 1, 0, 0, false)
	if rDead.Empty() || !rDead.In(lay.Stages[1]) || rDead.Dy() != 92 {
		t.Fatalf("dead-agent inspector rect = %v, want inside Stages[1] height 92", rDead)
	}
}

func TestToastBaseYClearsTimeline(t *testing.T) {
	lay := computeLayout(1440, 900, false, false, false, false, false)
	y := toastBaseY(lay)
	if y+32 >= float64(lay.Timeline.Min.Y) {
		t.Fatalf("toast bottom %.1f overlaps timeline top %d", y+32, lay.Timeline.Min.Y)
	}

	cine := computeLayoutCinema(1440, 900, false)
	if got := toastBaseY(cine); got != cine.H-44 {
		t.Fatalf("cinema toastBaseY = %v, want %v", got, cine.H-44)
	}
}

func TestTooltipSuppressedDuringMenuOrClick(t *testing.T) {
	tk := newToolkit(nil)
	tk.hoverTooltip = "Switch themes"
	if !tk.shouldDrawTooltip() {
		t.Fatal("expected tooltip visible when idle with no menu/click")
	}
	tk.menuID = "module"
	if tk.shouldDrawTooltip() {
		t.Fatal("expected tooltip suppressed while dropdown menu is open")
	}
	tk.menuID = ""
	tk.in.JustDown = true
	if tk.shouldDrawTooltip() {
		t.Fatal("expected tooltip suppressed on JustDown")
	}
	tk.in.JustDown = false
	tk.in.Down = true
	if tk.shouldDrawTooltip() {
		t.Fatal("expected tooltip suppressed while mouse is Down")
	}
}
