package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
	"github.com/muhammadbadar1998/primer-studio/internal/storage"
)

func medalColor(th *render.Theme, tier storage.MedalTier) color.RGBA {
	switch tier {
	case storage.MedalGold:
		return th.Role(engine.RoleYellow)
	case storage.MedalSilver:
		return th.Role(engine.RoleSky)
	case storage.MedalBronze:
		return th.Role(engine.RoleSecondary)
	default:
		return th.Muted
	}
}

// BuiltinChallenge defines a curated playable scenario with an editable goal
// and God-Tool budgets.
type BuiltinChallenge struct {
	ID          string
	Name        string
	Description string
	PresetID    string
	Module      engine.ModuleID
	Rule        storage.ChallengeRule
}

// BuiltinChallenges returns the four playable challenges surfaced in the sidebar.
func BuiltinChallenges() []BuiltinChallenge {
	return []BuiltinChallenge{
		{
			ID:          "save-doves",
			Name:        "Save the Doves",
			Description: "Keep Doves alive through Day 15 against aggressive Hawks using limited food drops & zaps.",
			PresetID:    "hawk-dove-takeover",
			Module:      engine.ModuleHawkDove,
			Rule: storage.ChallengeRule{
				ID:          "save-doves",
				Name:        "Save the Doves",
				GoalKind:    "keep_faction_alive",
				FactionKey:  "dove",
				Threshold:   1,
				TargetDay:   15,
				FoodBudget:  15,
				SpawnBudget: 3,
				ZapBudget:   3,
			},
		},
		{
			ID:          "speed-sprinter",
			Name:        "Speed Sprinter",
			Description: "Evolve a Speed 2.10+ sprinter before Day 15 using food drops and selective zaps.",
			PresetID:    "natural-speed-size",
			Module:      engine.ModuleNatural,
			Rule: storage.ChallengeRule{
				ID:          "speed-sprinter",
				Name:        "Speed Sprinter",
				GoalKind:    "speed_record",
				Threshold:   2.10,
				TargetDay:   15,
				FoodBudget:  20,
				SpawnBudget: 2,
				ZapBudget:   2,
			},
		},
		{
			ID:          "contain-outbreak",
			Name:        "Contain Outbreak",
			Description: "Keep peak infection under 35% through Day 15 by quarantining key spreaders with Zap.",
			PresetID:    "epidemic-endemic-waves",
			Module:      engine.ModuleEpidemic,
			Rule: storage.ChallengeRule{
				ID:          "contain-outbreak",
				Name:        "Contain Outbreak",
				GoalKind:    "keep_infected_below",
				Threshold:   0.35,
				TargetDay:   15,
				FoodBudget:  0,
				SpawnBudget: 0,
				ZapBudget:   8,
			},
		},
		{
			ID:          "coop-majority",
			Name:        "Cooperator Majority",
			Description: "Finish Day 15 with at least 55% Cooperators in Repeated Prisoner's Dilemma.",
			PresetID:    "tit-for-tat",
			Module:      engine.ModulePD,
			Rule: storage.ChallengeRule{
				ID:          "coop-majority",
				Name:        "Cooperator Majority",
				GoalKind:    "faction_majority",
				FactionKey:  "coop",
				Threshold:   0.55,
				TargetDay:   15,
				FoodBudget:  0,
				SpawnBudget: 4,
				ZapBudget:   4,
			},
		},
		{
			ID:          "survive-drought",
			Name:        "Survive the Drought",
			Description: "Keep 28+ citizens alive through Day 25 as severe drought hits on Day 12.",
			PresetID:    "society-drought-granaries",
			Module:      engine.ModuleSociety,
			Rule: storage.ChallengeRule{
				ID:          "survive-drought",
				Name:        "Survive the Drought",
				GoalKind:    "survive_pop",
				Threshold:   28,
				TargetDay:   25,
				FoodBudget:  8,
				SpawnBudget: 4,
				ZapBudget:   4,
			},
		},
	}
}

// ChallengeState tracks active challenge budgets, live progress, and outcome.
type ChallengeState struct {
	Active           bool
	Rule             storage.ChallengeRule
	FoodLeft         int
	SpawnLeft        int
	ZapLeft          int
	Resolved         bool
	Won              bool
	Reason           string
	PeakInfectedFrac float64
	MaxSpeedSeen     float64
}

func (c *ChallengeState) Start(rule storage.ChallengeRule) {
	if rule.TargetDay < 1 {
		rule.TargetDay = 15
	}
	c.Active = true
	c.Rule = rule
	c.FoodLeft = rule.FoodBudget
	c.SpawnLeft = rule.SpawnBudget
	c.ZapLeft = rule.ZapBudget
	c.Resolved = false
	c.Won = false
	c.Reason = ""
	c.PeakInfectedFrac = 0
	c.MaxSpeedSeen = 0
}

func (c *ChallengeState) Clear() {
	*c = ChallengeState{}
}

// CanSpend reports whether tool has remaining budget under the active challenge.
func (c *ChallengeState) CanSpend(tool engine.GodTool) bool {
	if !c.Active {
		return true
	}
	switch tool {
	case engine.ToolDropFood:
		return c.FoodLeft != 0
	case engine.ToolSpawn:
		return c.SpawnLeft != 0
	case engine.ToolZap:
		return c.ZapLeft != 0
	default:
		return true
	}
}

// TrySpend consumes one charge of tool if budgeted, returning false when empty.
func (c *ChallengeState) TrySpend(tool engine.GodTool) bool {
	if !c.Active {
		return true
	}
	switch tool {
	case engine.ToolDropFood:
		if c.FoodLeft < 0 {
			return true
		}
		if c.FoodLeft == 0 {
			return false
		}
		c.FoodLeft--
		return true
	case engine.ToolSpawn:
		if c.SpawnLeft < 0 {
			return true
		}
		if c.SpawnLeft == 0 {
			return false
		}
		c.SpawnLeft--
		return true
	case engine.ToolZap:
		if c.ZapLeft < 0 {
			return true
		}
		if c.ZapLeft == 0 {
			return false
		}
		c.ZapLeft--
		return true
	default:
		return true
	}
}

// Evaluate checks whether the active challenge has been won or lost.
func (c *ChallengeState) Evaluate(w *engine.World, factions []FactionSlice) (resolved, won bool, reason string) {
	if !c.Active || c.Resolved || w == nil || w.Tick == 0 {
		return false, false, ""
	}
	alive := 0
	infected := 0
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		alive++
		if ag.Speed > c.MaxSpeedSeen {
			c.MaxSpeedSeen = ag.Speed
		}
		if ag.InfectionState == 2 {
			infected++
		}
	}
	if alive > 0 {
		frac := float64(infected) / float64(alive)
		if frac > c.PeakInfectedFrac {
			c.PeakInfectedFrac = frac
		}
	}

	resolve := func(win bool, msg string) (bool, bool, string) {
		c.Resolved = true
		c.Won = win
		c.Reason = msg
		return true, win, msg
	}

	switch c.Rule.GoalKind {
	case "keep_faction_alive":
		cnt, lbl, ok := findFactionCount(factions, c.Rule.FactionKey)
		if ok && cnt == 0 {
			return resolve(false, fmt.Sprintf("%s went extinct on Day %d", lbl, w.Day))
		}
		if w.Day >= c.Rule.TargetDay && ok && cnt >= int(math.Max(1, c.Rule.Threshold)) {
			return resolve(true, fmt.Sprintf("%s survived through Day %d!", lbl, w.Day))
		}

	case "faction_majority":
		cnt, lbl, ok := findFactionCount(factions, c.Rule.FactionKey)
		total := totalFactionCount(factions)
		if ok && cnt == 0 {
			return resolve(false, fmt.Sprintf("%s went extinct on Day %d", lbl, w.Day))
		}
		if w.Day >= c.Rule.TargetDay && total > 0 {
			share := float64(cnt) / float64(total)
			if share >= c.Rule.Threshold {
				return resolve(true, fmt.Sprintf("%s finished at %.0f%% on Day %d!", lbl, share*100, w.Day))
			}
			return resolve(false, fmt.Sprintf("Reached %.0f%% %s (needed %.0f%%)", share*100, lbl, c.Rule.Threshold*100))
		}

	case "speed_record":
		if c.MaxSpeedSeen >= c.Rule.Threshold {
			return resolve(true, fmt.Sprintf("Evolved speed %.2f on Day %d!", c.MaxSpeedSeen, w.Day))
		}
		if w.Day >= c.Rule.TargetDay {
			return resolve(false, fmt.Sprintf("Best speed %.2f (needed %.2f)", c.MaxSpeedSeen, c.Rule.Threshold))
		}

	case "keep_infected_below":
		if c.PeakInfectedFrac > c.Rule.Threshold {
			return resolve(false, fmt.Sprintf("Infected peaked at %.0f%% (limit %.0f%%)", c.PeakInfectedFrac*100, c.Rule.Threshold*100))
		}
		if w.Day >= c.Rule.TargetDay {
			return resolve(true, fmt.Sprintf("Contained outbreak below %.0f%% through Day %d!", c.Rule.Threshold*100, w.Day))
		}

	case "survive_pop":
		if alive == 0 {
			return resolve(false, fmt.Sprintf("Population collapsed on Day %d", w.Day))
		}
		if w.Day >= c.Rule.TargetDay {
			if float64(alive) >= c.Rule.Threshold {
				return resolve(true, fmt.Sprintf("Reached %d blobs on Day %d!", alive, w.Day))
			}
			return resolve(false, fmt.Sprintf("Ended at %d blobs (needed %.0f)", alive, c.Rule.Threshold))
		}
	}
	return false, false, ""
}

func findFactionCount(factions []FactionSlice, key string) (count int, label string, found bool) {
	for _, f := range factions {
		if f.Key == key {
			return f.Count, f.Label, true
		}
	}
	return 0, key, false
}

func totalFactionCount(factions []FactionSlice) int {
	total := 0
	for _, f := range factions {
		total += f.Count
	}
	return total
}

// MVPStats describes the highest-performing live blob at the end of a run.
type MVPStats struct {
	ID        int
	AgeDays   int
	Offspring int
	Speed     float64
	Size      float64
	Found     bool
}

// ComputeMVP selects the standout live agent deterministically by age, offspring,
// and speed, tie-breaking by smaller ID.
func ComputeMVP(w *engine.World) MVPStats {
	if w == nil {
		return MVPStats{}
	}
	var best *engine.Agent
	bestScore := -1.0
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		score := float64(ag.AgeDays*2+ag.Offspring*4) + ag.Speed*2.0
		if best == nil || score > bestScore || (score == bestScore && ag.ID < best.ID) {
			best = ag
			bestScore = score
		}
	}
	if best == nil {
		return MVPStats{}
	}
	return MVPStats{
		ID:        best.ID,
		AgeDays:   best.AgeDays,
		Offspring: best.Offspring,
		Speed:     best.Speed,
		Size:      best.Size,
		Found:     true,
	}
}

// RunSummary captures the end-of-run outcome, medal tier, and MVP highlight for modalSummary.
type RunSummary struct {
	Title      string
	Subtitle   string
	BetNote    string
	Won        bool
	Day        int
	Population int
	Medal      storage.MedalTier
	MVP        MVPStats
}

// ComputeChallengeMedal awards Bronze/Silver/Gold based on budget conservation on a won challenge.
func ComputeChallengeMedal(cs ChallengeState) storage.MedalTier {
	if !cs.Resolved || !cs.Won {
		return storage.MedalNone
	}
	total := 0
	left := 0
	if cs.Rule.FoodBudget > 0 {
		total += cs.Rule.FoodBudget
		if cs.FoodLeft > 0 {
			left += cs.FoodLeft
		}
	}
	if cs.Rule.SpawnBudget > 0 {
		total += cs.Rule.SpawnBudget
		if cs.SpawnLeft > 0 {
			left += cs.SpawnLeft
		}
	}
	if cs.Rule.ZapBudget > 0 {
		total += cs.Rule.ZapBudget
		if cs.ZapLeft > 0 {
			left += cs.ZapLeft
		}
	}
	if total == 0 || left*2 >= total {
		return storage.MedalGold
	}
	if left > 0 {
		return storage.MedalSilver
	}
	return storage.MedalBronze
}

func budgetStr(v int) string {
	if v < 0 {
		return "unlim"
	}
	return strconv.Itoa(v)
}

// FormatChallengeHUD formats a compact 1-line objective and budget summary.
func FormatChallengeHUD(cs ChallengeState, day int) string {
	if !cs.Active {
		return ""
	}
	name := cs.Rule.Name
	if name == "" {
		name = "Challenge"
	}
	return fmt.Sprintf("%s (Day %d/%d) · Food %s · Spawn %s · Zap %s",
		name, day, cs.Rule.TargetDay, budgetStr(cs.FoodLeft), budgetStr(cs.SpawnLeft), budgetStr(cs.ZapLeft))
}

func (a *App) drawChallengeHUD(dst *ebiten.Image, stage, anchor image.Rectangle, s *side, day int) image.Rectangle {
	if s == nil || !s.challenge.Active {
		return image.Rectangle{}
	}
	text := FormatChallengeHUD(s.challenge, day)
	tw, _ := a.tk.txt.Measure(text, 10, true, false)
	maxW := stage.Dx() - 24
	if maxW < 150 {
		return image.Rectangle{}
	}
	w := min(maxW, max(160, int(math.Ceil(tw))+22))
	x := stage.Min.X + (stage.Dx()-w)/2
	y := stage.Min.Y + 34
	if !anchor.Empty() {
		x = anchor.Min.X + (anchor.Dx()-w)/2
		if x < stage.Min.X+12 {
			x = stage.Min.X + 12
		}
		if x+w > stage.Max.X-12 {
			x = stage.Max.X - 12 - w
		}
		y = anchor.Max.Y + 6
	}
	r := image.Rect(x, y, x+w, y+22)
	border := a.th.Accent
	if s.challenge.Resolved {
		if s.challenge.Won {
			border = a.th.Role(engine.RoleTertiary)
		} else {
			border = a.th.Role(engine.RoleAlert)
		}
	}
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 8, render.WithAlpha(a.th.PanelAlt, 0xEC))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 8, 1, render.WithAlpha(border, 0xD0))
	text = a.tk.txt.Truncate(text, float64(w-14), 10, true, false)
	a.tk.txt.DrawCentered(dst, text, float64(r.Min.X)+float64(r.Dx())/2, float64(r.Min.Y)+4, 10, a.th.Text, true, false)
	return r
}
