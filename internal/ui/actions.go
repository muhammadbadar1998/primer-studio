package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

func (a *App) replaceSide(index int, eng *engine.Engine, label string) {
	a.cancelTurbo()
	a.sides[index] = a.makeSide(eng, label)
	if a.split && a.sides[1] == nil {
		a.split = false
	}
	if a.active > a.sideCount()-1 {
		a.active = a.sideCount() - 1
	}
}

func (a *App) loadPreset(p presets.Preset) {
	engA, err := p.Build(0, 0)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	var engB *engine.Engine
	if p.B != nil {
		engB, err = p.Build(1, 0)
		if err != nil {
			a.toast(err.Error(), true)
			return
		}
	}
	a.cancelTurbo()
	labelA := p.A.Label
	if labelA == "" {
		labelA = "A"
	}
	a.sides[0] = a.makeSide(engA, labelA)
	a.sides[0].presetID = p.ID
	a.split = engB != nil
	if engB != nil {
		a.sides[1] = a.makeSide(engB, presetLabel(p, 1))
		a.sides[1].presetID = p.ID
	} else {
		a.sides[1] = nil
	}
	a.active = 0
	a.playing = false
	a.welcomeDismissed = false
	a.speed = defaultSpeed
	a.analyticsTab = tabPopulation
	a.inspectorOpen = false
	a.modal = modalNone
	a.paramRev++
	a.toast("Loaded "+p.Name, false)
}

func (a *App) loadChallenge(c BuiltinChallenge) {
	loaded := false
	for _, p := range presets.All() {
		if p.ID == c.PresetID {
			a.loadPreset(p)
			loaded = true
			break
		}
	}
	if !loaded {
		a.setModule(c.Module)
	}
	if a.sides[0] != nil {
		a.sides[0].challenge.Start(c.Rule)
	}
	if a.sides[1] != nil {
		a.sides[1].challenge.Clear()
	}
	a.playing = false
	a.toast("Challenge: "+c.Name, false)
}

func presetLabel(p presets.Preset, sideIndex int) string {
	if sideIndex == 1 && p.B != nil && p.B.Label != "" {
		return p.B.Label
	}
	if p.A.Label != "" {
		return p.A.Label
	}
	return "A"
}

func (a *App) setModule(id engine.ModuleID) {
	m, ok := modules.NewModule(id)
	if !ok {
		a.toast("Unknown module "+string(id), true)
		return
	}
	cfg := a.activeSide().eng.Config()
	cfg.ModuleID = id
	eng, err := engine.NewEngine(cfg, m)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.replaceSide(a.active, eng, a.activeSide().label)
	if a.tk != nil && a.tk.scrolls != nil {
		a.tk.scrolls["sidebar"] = 0
	}
	a.playing = false
	a.welcomeDismissed = false
	a.paramRev++
	a.toast("Module: "+m.Info().Name, false)
}

func (a *App) toggleTheme() {
	if a.th == nil {
		a.th = render.DarkTheme()
		return
	}
	a.th = a.th.Toggle()
}

func (a *App) toggleMute() {
	if a.sfx != nil {
		a.sfx.ToggleMute()
	}
}

func (a *App) setTool(t engine.GodTool) {
	a.tool = t
}

func (a *App) setLabMode(open bool) {
	a.labOpen = open
	a.sidebarCollapsed = !open
	if open && a.cinema {
		a.cinema = false
		a.analyticsOpen = a.savedAnalyticsOpen
		a.inspectorOpen = a.savedInspectorOpen
		a.legendOpen = a.savedLegendOpen
		a.debugHUD = a.savedDebugHUD
	}
	for i := 0; i < len(a.sides); i++ {
		if a.sides[i] != nil {
			a.sides[i].fitPending = true
		}
	}
}

func (a *App) toggleCinema() {
	if !a.cinema {
		a.savedSidebarCollapsed = a.sidebarCollapsed
		a.savedAnalyticsOpen = a.analyticsOpen
		a.savedInspectorOpen = a.inspectorOpen
		a.savedLegendOpen = a.legendOpen
		a.savedDebugHUD = a.debugHUD
		a.cinema = true
		a.sidebarCollapsed = true
		a.analyticsOpen = false
		a.inspectorOpen = false
		a.debugHUD = false
	} else {
		a.cinema = false
		a.sidebarCollapsed = a.savedSidebarCollapsed
		a.labOpen = !a.sidebarCollapsed
		a.analyticsOpen = a.savedAnalyticsOpen
		a.inspectorOpen = a.savedInspectorOpen
		a.legendOpen = a.savedLegendOpen
		a.debugHUD = a.savedDebugHUD
	}
	for i := 0; i < len(a.sides); i++ {
		if a.sides[i] != nil {
			a.sides[i].fitPending = true
		}
	}
}

func (a *App) triggerSupplyShock() bool {
	s := a.activeSide()
	if s == nil {
		return false
	}
	if s.scrubbed >= 0 {
		a.toast("Resume live before triggering an intervention", true)
		return false
	}
	if !s.eng.Intervene("supply_shock") {
		a.toast("Supply shock is not supported by this module", true)
		return false
	}
	a.toast("Supply shock triggered", false)
	a.paramRev++
	return true
}

func (a *App) setSplit(on bool) {
	if on == a.split {
		return
	}
	a.cancelTurbo()
	if on {
		src := a.activeSide()
		cfg := src.eng.Config()
		params := src.eng.Params()
		schedule := src.eng.Schedule()

		mA := mustModule(cfg.ModuleID)
		if err := mA.SetParams(params); err != nil {
			a.toast(err.Error(), true)
			return
		}
		engA, err := engine.NewEngine(cfg, mA)
		if err != nil {
			a.toast(err.Error(), true)
			return
		}
		mB := mustModule(cfg.ModuleID)
		if err := mB.SetParams(params); err != nil {
			a.toast(err.Error(), true)
			return
		}
		engB, err := engine.NewEngine(cfg, mB)
		if err != nil {
			a.toast(err.Error(), true)
			return
		}
		if err := engA.SetSchedule(schedule); err != nil {
			a.toast(err.Error(), true)
			return
		}
		if err := engB.SetSchedule(schedule); err != nil {
			a.toast(err.Error(), true)
			return
		}
		a.sides[0] = a.makeSide(engA, "A")
		a.sides[1] = a.makeSide(engB, "B")
		a.split = true
		a.active = 0
		a.toast("A/B split restarted both sides from day 0 with the shared seed", false)
	} else {
		keep := a.sides[a.active]
		keep.label = "A"
		a.sides[0] = keep
		a.sides[1] = nil
		a.split = false
		a.active = 0
		a.toast("A/B split disabled; keeping the active side", false)
	}
	a.playing = false
	a.welcomeDismissed = false
	a.paramRev++
}

func (a *App) applyParamValue(spec engine.ParamSpec, value any) {
	s := a.activeSide()
	if s.scrubbed >= 0 {
		a.toast("Resume live to edit parameters", true)
		return
	}
	params := s.eng.Params()
	params[spec.Key] = value
	if err := s.eng.SetParams(params); err != nil {
		a.toast(err.Error(), true)
		return
	}
	if spec.Apply == engine.ApplyRestart {
		a.playing = false
		s.selectedID = 0
	}
	a.paramRev++
}

func (a *App) applySeed(seed int64) {
	a.cancelTurbo()
	if seed == 0 {
		seed = 1
	}
	for i := 0; i < a.sideCount(); i++ {
		s := a.sides[i]
		s.eng.SetSeed(seed)
		s.scrubbed = -1
		s.selectedID = 0
		s.milestones.Reset()
		s.bet = WinnerBet{}
		s.matchup = matchupState{}
		if s.challenge.Active {
			s.challenge.Start(s.challenge.Rule)
		}
	}
	a.seedText = strconv.FormatInt(seed, 10)
	a.playing = false
	a.welcomeDismissed = false
	a.paramRev++
	a.toast(fmt.Sprintf("Seed set to %d; run restarted", seed), false)
}

func (a *App) randomizeSeed() {
	seed := time.Now().UnixNano()%900000 + 1000
	a.applySeed(seed)
}

func (a *App) branchAt(day int) {
	s := a.activeSide()
	next, err := s.eng.BranchAt(day)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	label := s.label
	a.replaceSide(a.active, next, label)
	a.sides[a.active].scrubbed = -1
	a.playing = false
	a.modal = modalNone
	a.paramRev++
	a.toast(fmt.Sprintf("Branched from day %d; future history discarded", day), false)
}

// rewindDays branches the active simulation back by days using the nearest
// available snapshot while preserving scenario metadata and active challenge rules.
func (a *App) rewindDays(days int) bool {
	if days < 1 {
		days = 1
	}
	s := a.activeSide()
	if s == nil || s.eng == nil {
		return false
	}
	a.cancelTurbo()
	currentDay := s.eng.Day()
	if currentDay <= 0 {
		a.toast("Already at Day 0", false)
		return false
	}
	target := currentDay - days
	if target < 0 {
		target = 0
	}
	var snapDays []int
	s.eng.ViewHistory(func(h *engine.History) {
		snapDays = h.SnapshotDays()
	})
	if len(snapDays) == 0 {
		a.toast("No earlier snapshot available to rewind", true)
		return false
	}
	bestDay := snapDays[0]
	for _, d := range snapDays {
		if d <= target {
			bestDay = d
		}
	}
	wasPreset := s.presetID
	wasChallenge := s.challenge
	next, err := s.eng.BranchAt(bestDay)
	if err != nil {
		a.toast(err.Error(), true)
		return false
	}
	a.replaceSide(a.active, next, s.label)
	ns := a.activeSide()
	ns.presetID = wasPreset
	if wasChallenge.Active {
		ns.challenge.Start(wasChallenge.Rule)
	}
	ns.scrubbed = -1
	ns.trails.Reset()
	ns.weather.Reset()
	ns.milestones.Reset()
	a.playing = false
	a.welcomeDismissed = true
	a.modal = modalNone
	a.paramRev++
	a.toast(fmt.Sprintf("Rewound to Day %d — intervene and press Space!", bestDay), false)
	return true
}

func (a *App) variantOf(s *side) storage.Variant {
	cfg := s.eng.Config()
	v := storage.Variant{Label: s.label, Module: cfg.ModuleID, Params: s.eng.Params()}
	for _, c := range s.eng.Schedule() {
		v.Schedule = append(v.Schedule, storage.ScheduledChange{Day: c.Day, Label: c.Label, Params: c.Params})
	}
	return v
}

func (a *App) buildScenario(name string) (storage.Scenario, error) {
	name = strings.TrimSpace(strings.TrimSuffix(name, ".json"))
	if name == "" {
		name = strings.TrimSpace(strings.TrimSuffix(a.configName, ".json"))
	}
	if name == "" {
		name = "scenario"
	}
	cfg := a.sides[0].eng.Config()
	sc := storage.Scenario{
		SchemaVersion: storage.SchemaVersion,
		Name:          name,
		Module:        cfg.ModuleID,
		Seed:          cfg.Seed,
		TicksPerDay:   cfg.TicksPerDay,
		Params:        a.sides[0].eng.Params(),
	}
	va := a.variantOf(a.sides[0])
	for _, c := range va.Schedule {
		sc.Schedule = append(sc.Schedule, c)
	}
	if a.split {
		vb := a.variantOf(a.sides[1])
		sc.VariantB = &vb
	}
	if a.sides[0] != nil && a.sides[0].challenge.Active {
		cp := a.sides[0].challenge.Rule
		sc.Challenge = &cp
	}
	if err := sc.Validate(); err != nil {
		return storage.Scenario{}, err
	}
	return sc, nil
}

func (a *App) exportName(ext string) string {
	base := strings.TrimSpace(strings.TrimSuffix(a.configName, ".json"))
	if base == "" {
		base = "primer"
	}
	return base + ext
}

func (a *App) exportTelemetryCSV() {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	s := a.activeSide()
	cfg := s.eng.Config()
	days := a.telemetryCopy(s, -1)
	data, err := storage.ExportTelemetryCSV(cfg.ModuleID, cfg.Seed, days)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	loc, err := a.provider.Export(a.exportName(".csv"), data, "text/csv")
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.toast("Exported "+loc, false)
}

func (a *App) exportTelemetryJSON() {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	s := a.activeSide()
	cfg := s.eng.Config()
	data, err := storage.ExportTelemetryJSON(cfg.ModuleID, cfg.Seed, s.eng.Params(), a.telemetryCopy(s, -1))
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	loc, err := a.provider.Export(a.exportName("-telemetry.json"), data, "application/json")
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.toast("Exported "+loc, false)
}

func (a *App) exportConfigFile() {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	sc, err := a.buildScenario(a.configName)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	data, err := storage.ExportScenarioJSON(sc)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	loc, err := a.provider.Export(a.exportName(".json"), data, "application/json")
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.toast("Exported "+loc, false)
}

func (a *App) saveNamedConfig() {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	sc, err := a.buildScenario(a.configName)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	data, err := sc.Marshal()
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	if err := a.provider.SaveConfig(a.configName, data); err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.refreshConfigs()
	a.toast("Saved config "+sc.Name, false)
}

func (a *App) refreshConfigs() {
	if a.provider == nil {
		a.configErr = a.providerErr
		return
	}
	list, err := a.provider.ListConfigs()
	if err != nil {
		a.configErr = err.Error()
		a.configs = nil
		return
	}
	filtered := list[:0]
	for _, e := range list {
		if strings.HasPrefix(e.Name, "_") {
			continue
		}
		filtered = append(filtered, e)
	}
	a.configErr = ""
	a.configs = filtered
}

func (a *App) loadMedals() {
	if a.provider == nil {
		return
	}
	raw, err := a.provider.LoadConfig("_medals")
	if err != nil {
		return
	}
	a.medals = storage.UnmarshalMedals(raw)
}

func (a *App) recordMedal(challengeID string, tier storage.MedalTier) bool {
	if challengeID == "" || tier <= storage.MedalNone {
		return false
	}
	if a.medals == nil {
		a.medals = make(map[string]storage.MedalTier)
	}
	if a.medals[challengeID] >= tier {
		return false
	}
	a.medals[challengeID] = tier
	if a.provider != nil {
		if raw, err := storage.MarshalMedals(a.medals); err == nil {
			_ = a.provider.SaveConfig("_medals", raw)
		}
	}
	return true
}

func (a *App) earnedMedalCount() int {
	n := 0
	for _, ch := range BuiltinChallenges() {
		if a.medals[ch.ID] > storage.MedalNone {
			n++
		}
	}
	return n
}

func (a *App) shareActiveScenario() {
	s := a.activeSide()
	if s == nil || s.eng == nil {
		return
	}
	var modID engine.ModuleID
	var seed int64
	var params, defaults engine.Params
	s.eng.View(func(_ *engine.World, m engine.Module) {
		cfg := s.eng.Config()
		modID = cfg.ModuleID
		seed = cfg.Seed
		params = m.Params()
		defaults = m.DefaultParams()
	})
	tok, err := storage.EncodeShareToken(modID, seed, params, defaults)
	if err != nil {
		a.toast("Could not build share link: "+err.Error(), true)
		return
	}
	out := publishShareToken(tok)
	if strings.HasPrefix(out, "#s=") {
		a.toast("Share token: "+out, false)
	} else {
		a.toast("Share link copied to URL & clipboard!", false)
	}
}

func (a *App) applyShareToken(token string) bool {
	p, err := storage.DecodeShareToken(token)
	if err != nil {
		return false
	}
	mod, ok := modules.NewModule(p.Module)
	if !ok {
		return false
	}
	if len(p.Params) > 0 {
		if err := mod.SetParams(p.Params); err != nil {
			return false
		}
	}
	eng, err := engine.NewEngine(engine.Config{
		Seed:        p.Seed,
		TicksPerDay: 300,
		ModuleID:    p.Module,
		Name:        mod.Info().Name,
	}, mod)
	if err != nil {
		return false
	}
	a.cancelTurbo()
	a.sides[0] = a.makeSide(eng, "A")
	a.sides[1] = nil
	a.split = false
	a.active = 0
	a.playing = false
	a.welcomeDismissed = false
	a.speed = defaultSpeed
	a.analyticsTab = tabPopulation
	a.inspectorOpen = false
	a.seedText = strconv.FormatInt(p.Seed, 10)
	a.paramRev++
	a.toast("Loaded shared "+mod.Info().Name+" scenario", false)
	return true
}

func (a *App) applyScenario(sc storage.Scenario) error {
	engA, err := sc.BuildEngine(0, 0)
	if err != nil {
		return err
	}
	var engB *engine.Engine
	if sc.VariantB != nil {
		engB, err = sc.BuildEngine(1, 0)
		if err != nil {
			return err
		}
	}
	a.cancelTurbo()
	a.sides[0] = a.makeSide(engA, "A")
	a.split = engB != nil
	if engB != nil {
		labelB := "B"
		if sc.VariantB != nil && sc.VariantB.Label != "" {
			labelB = sc.VariantB.Label
		}
		a.sides[1] = a.makeSide(engB, labelB)
	} else {
		a.sides[1] = nil
	}
	a.active = 0
	a.playing = false
	a.welcomeDismissed = false
	a.speed = defaultSpeed
	a.analyticsTab = tabPopulation
	a.inspectorOpen = false
	a.seedText = strconv.FormatInt(sc.Seed, 10)
	a.configName = sc.Name
	if sc.Challenge != nil && a.sides[0] != nil {
		a.sides[0].challenge.Start(*sc.Challenge)
	}
	a.paramRev++
	return nil
}

func (a *App) loadNamedConfig(name string) {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	data, err := a.provider.LoadConfig(name)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	sc, err := storage.Unmarshal(data)
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	if err := a.applyScenario(sc); err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.toast("Loaded "+sc.Name, false)
}

func (a *App) deleteNamedConfig(name string) {
	if a.provider == nil {
		return
	}
	if err := a.provider.DeleteConfig(name); err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.refreshConfigs()
	a.toast("Deleted "+name, false)
}

func (a *App) importConfigFile() {
	if a.provider == nil {
		a.toast("No storage provider: "+a.providerErr, true)
		return
	}
	name, data, err := a.provider.ImportJSON()
	if err != nil {
		a.toast(err.Error(), true)
		return
	}
	sc, err := storage.Unmarshal(data)
	if err != nil {
		a.modalMsg = err.Error()
		a.modal = modalImportError
		return
	}
	if err := a.applyScenario(sc); err != nil {
		a.toast(err.Error(), true)
		return
	}
	a.toast("Imported "+name, false)
}
