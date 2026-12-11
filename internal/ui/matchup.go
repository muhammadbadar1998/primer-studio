package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/audio"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

// FactionSlice represents one faction's live population and color role in the
// top-center tug-of-war matchup bar.
type FactionSlice struct {
	Key   string
	Label string
	Count int
	Role  engine.Role
}

// MatchupFactions extracts module-specific faction counts from w. Modules without
// distinct competing or epidemiological cohorts return nil.
func MatchupFactions(modID engine.ModuleID, w *engine.World) []FactionSlice {
	if w == nil {
		return nil
	}
	switch modID {
	case engine.ModuleHawkDove:
		var hawks, doves int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			if ag.Strategy == 0 {
				hawks++
			} else {
				doves++
			}
		}
		return []FactionSlice{
			{Key: "hawk", Label: "Hawks", Count: hawks, Role: engine.RoleAlert},
			{Key: "dove", Label: "Doves", Count: doves, Role: engine.RoleSky},
		}

	case engine.ModuleRPS:
		var rock, paper, scissors int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			switch ag.Morph {
			case 0:
				rock++
			case 1:
				paper++
			default:
				scissors++
			}
		}
		return []FactionSlice{
			{Key: "rock", Label: "Rock", Count: rock, Role: engine.RoleSecondary},
			{Key: "paper", Label: "Paper", Count: paper, Role: engine.RoleSky},
			{Key: "scissors", Label: "Scissors", Count: scissors, Role: engine.RoleTertiary},
		}

	case engine.ModuleAltruism:
		var altruists, selfish, fakeBeards int
		hasTag := false
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive || ag.Kind == 1 {
				continue
			}
			if ag.TagGene == 1 {
				hasTag = true
			}
			if ag.AltruismGene == 1 {
				altruists++
			} else if ag.TagGene == 1 {
				fakeBeards++
			} else {
				selfish++
			}
		}
		out := []FactionSlice{
			{Key: "altruist", Label: "Altruists", Count: altruists, Role: engine.RoleTertiary},
			{Key: "selfish", Label: "Selfish", Count: selfish, Role: engine.RoleNeutral},
		}
		if hasTag || fakeBeards > 0 {
			out = append(out, FactionSlice{Key: "fake_beard", Label: "Fake Beards", Count: fakeBeards, Role: engine.RoleSecondary})
		}
		return out

	case engine.ModuleEpidemic:
		var sCnt, eCnt, iCnt, rCnt int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			switch ag.InfectionState {
			case 0:
				sCnt++
			case 1:
				eCnt++
			case 2:
				iCnt++
			case 3:
				rCnt++
			}
		}
		out := []FactionSlice{
			{Key: "s", Label: "S", Count: sCnt, Role: engine.RolePrimary},
		}
		if eCnt > 0 {
			out = append(out, FactionSlice{Key: "e", Label: "E", Count: eCnt, Role: engine.RoleYellow})
		}
		out = append(out,
			FactionSlice{Key: "i", Label: "I", Count: iCnt, Role: engine.RoleAlert},
			FactionSlice{Key: "r", Label: "R", Count: rCnt, Role: engine.RoleTertiary},
		)
		return out

	case engine.ModulePD:
		var coop, def int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			if ag.Strategy == 1 {
				def++
			} else {
				coop++
			}
		}
		return []FactionSlice{
			{Key: "coop", Label: "Cooperators", Count: coop, Role: engine.RoleTertiary},
			{Key: "defect", Label: "Defectors", Count: def, Role: engine.RoleAlert},
		}

	case engine.ModuleMarket:
		var buyers, sellers int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			if ag.Kind == 0 {
				buyers++
			} else {
				sellers++
			}
		}
		return []FactionSlice{
			{Key: "buyer", Label: "Buyers", Count: buyers, Role: engine.RolePrimary},
			{Key: "seller", Label: "Sellers", Count: sellers, Role: engine.RoleSecondary},
		}

	case engine.ModuleSociety:
		var foragers, builders, traders, raiders int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if !ag.Alive {
				continue
			}
			switch ag.Kind {
			case 1:
				builders++
			case 2:
				traders++
			case 3:
				raiders++
			default:
				foragers++
			}
		}
		return []FactionSlice{
			{Key: "forager", Label: "Foragers", Count: foragers, Role: engine.RoleTertiary},
			{Key: "builder", Label: "Builders", Count: builders, Role: engine.RolePrimary},
			{Key: "trader", Label: "Traders", Count: traders, Role: engine.RoleYellow},
			{Key: "raider", Label: "Raiders", Count: raiders, Role: engine.RoleAlert},
		}

	default:
		return nil
	}
}

// MatchupBetEligible reports whether a module supports the pre-Day-0 "Pick Your Winner" chip.
func MatchupBetEligible(modID engine.ModuleID) bool {
	switch modID {
	case engine.ModuleHawkDove, engine.ModuleRPS, engine.ModuleAltruism, engine.ModulePD, engine.ModuleSociety:
		return true
	default:
		return false
	}
}

type matchupState struct {
	keys   []string
	shares []float64
}

func (m *matchupState) sameKeys(factions []FactionSlice) bool {
	if len(m.keys) != len(factions) {
		return false
	}
	for i := range factions {
		if m.keys[i] != factions[i].Key {
			return false
		}
	}
	return true
}

// Update smoothly animates displayed bar proportions toward live faction shares.
func (m *matchupState) Update(factions []FactionSlice, dt float64) {
	if len(factions) == 0 {
		m.keys = m.keys[:0]
		m.shares = m.shares[:0]
		return
	}
	total := 0
	for _, f := range factions {
		total += f.Count
	}
	snap := !m.sameKeys(factions)
	if snap {
		m.keys = make([]string, len(factions))
		m.shares = make([]float64, len(factions))
		for i, f := range factions {
			m.keys[i] = f.Key
		}
	}
	alpha := clampFloat(dt*8.0, 0.08, 0.35)
	if snap || dt <= 0 {
		alpha = 1.0
	}
	sum := 0.0
	for i, f := range factions {
		target := 0.0
		if total > 0 {
			target = float64(f.Count) / float64(total)
		} else {
			target = 1.0 / float64(len(factions))
		}
		m.shares[i] += (target - m.shares[i]) * alpha
		if m.shares[i] < 0 {
			m.shares[i] = 0
		}
		sum += m.shares[i]
	}
	if sum > 0 {
		inv := 1.0 / sum
		for i := range m.shares {
			m.shares[i] *= inv
		}
	}
}

// WinnerBet tracks an optional pre-Day-0 prediction on competitive matchup runs.
type WinnerBet struct {
	PickedKey   string
	PickedLabel string
	PickedRole  engine.Role
	Resolved    bool
	Won         bool
	ResultText  string
}

// ResolveBet resolves a user's Pick Your Winner prediction on extinction, total
// victory, or Day 30.
func ResolveBet(bet *WinnerBet, factions []FactionSlice, day int) (Callout, bool) {
	if bet == nil || bet.PickedKey == "" || bet.Resolved || len(factions) < 2 || day < 1 {
		return Callout{}, false
	}
	pickedIdx := -1
	pickedCount := 0
	othersAlive := 0
	maxCount := -1
	leaderIdx := -1
	tieForLead := false
	for i, f := range factions {
		if f.Key == bet.PickedKey {
			pickedIdx = i
			pickedCount = f.Count
		} else if f.Count > 0 {
			othersAlive++
		}
		if f.Count > maxCount {
			maxCount = f.Count
			leaderIdx = i
			tieForLead = false
		} else if f.Count == maxCount {
			tieForLead = true
		}
	}
	if pickedIdx < 0 {
		return Callout{}, false
	}
	if pickedCount == 0 {
		bet.Resolved = true
		bet.Won = false
		bet.ResultText = fmt.Sprintf("Bet lost — %s went extinct on Day %d!", bet.PickedLabel, day)
		return Callout{Text: bet.ResultText, Role: engine.RoleAlert, Dramatic: true}, true
	}
	if othersAlive == 0 {
		bet.Resolved = true
		bet.Won = true
		bet.ResultText = fmt.Sprintf("You called it! %s won on Day %d!", bet.PickedLabel, day)
		return Callout{Text: bet.ResultText, Role: factions[pickedIdx].Role}, true
	}
	if day >= 30 {
		bet.Resolved = true
		if pickedCount == maxCount && !tieForLead {
			bet.Won = true
			bet.ResultText = fmt.Sprintf("You called it! %s won Day 30!", bet.PickedLabel)
			return Callout{Text: bet.ResultText, Role: factions[pickedIdx].Role}, true
		}
		if pickedCount == maxCount && tieForLead {
			bet.Won = true
			bet.ResultText = fmt.Sprintf("Day 30 tie — %s shared the lead!", bet.PickedLabel)
			return Callout{Text: bet.ResultText, Role: factions[pickedIdx].Role}, true
		}
		bet.Won = false
		bet.ResultText = fmt.Sprintf("Day 30 result: %s beat your %s pick!", factions[leaderIdx].Label, bet.PickedLabel)
		return Callout{Text: bet.ResultText, Role: engine.RoleAlert, Dramatic: true}, true
	}
	return Callout{}, false
}

func matchupBarRect(stage, hud, inspector image.Rectangle, cinema bool) image.Rectangle {
	left := stage.Min.X + 12
	if !hud.Empty() {
		left = hud.Max.X + 10
	}
	right := stage.Max.X - 12
	if !inspector.Empty() && inspector.Min.X > stage.Min.X && inspector.Min.X < stage.Max.X {
		right = min(right, inspector.Min.X-10)
	}
	avail := right - left
	if avail < 180 {
		return image.Rectangle{}
	}
	w := min(avail, 420)
	x := left + (avail-w)/2
	y := stage.Min.Y + 26
	if cinema {
		y = stage.Min.Y + 10
	}
	return image.Rect(x, y, x+w, y+38)
}

func (a *App) drawMatchupBar(dst *ebiten.Image, stage, hud, inspector image.Rectangle, s *side, factions []FactionSlice) image.Rectangle {
	if len(factions) == 0 {
		return image.Rectangle{}
	}
	rect := matchupBarRect(stage, hud, inspector, a.cinema)
	if rect.Empty() {
		return image.Rectangle{}
	}
	render.FillRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 8, render.WithAlpha(a.th.PanelAlt, 0xEC))
	render.StrokeRoundRect(dst, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 8, 1, render.WithAlpha(a.th.Border, 0xD0))

	// Top row: faction chips with color dot + live count.
	fontSize := 10.0
	innerPad := 10
	if rect.Dx() < 260 {
		fontSize = 9.5
		innerPad = 6
	}
	innerW := float64(rect.Dx() - innerPad*2)
	segW := innerW / float64(len(factions))
	labelY := float64(rect.Min.Y) + 5
	for i, f := range factions {
		clr := a.th.Role(f.Role)
		txtStr := fmt.Sprintf("%s %d", f.Label, f.Count)
		maxItemW := math.Max(26, segW-12)
		txtStr = a.tk.txt.Truncate(txtStr, maxItemW, fontSize, true, false)
		tw, _ := a.tk.txt.Measure(txtStr, fontSize, true, false)
		cx := float64(rect.Min.X+innerPad) + float64(i)*segW + segW*0.5
		dotX := cx - tw*0.5 - 4
		if dotX < float64(rect.Min.X+innerPad+3) {
			dotX = float64(rect.Min.X + innerPad + 3)
		}
		render.FillRoundRect(dst, float32(dotX)-3, float32(labelY)+3, 6, 6, 3, clr)
		a.tk.txt.Draw(dst, txtStr, dotX+6, labelY, fontSize, a.th.Text, true, true)
	}

	// Bottom row: smooth proportional tug-of-war bar.
	barX := float32(rect.Min.X + 10)
	barY := float32(rect.Min.Y + 23)
	barW := float32(rect.Dx() - 20)
	const barH = float32(9)
	render.FillRoundRect(dst, barX, barY, barW, barH, 4, a.th.Panel)

	shares := s.matchup.shares
	if len(shares) != len(factions) {
		shares = make([]float64, len(factions))
		total := 0
		for _, f := range factions {
			total += f.Count
		}
		for i, f := range factions {
			if total > 0 {
				shares[i] = float64(f.Count) / float64(total)
			} else {
				shares[i] = 1.0 / float64(len(factions))
			}
		}
	}
	curX := barX
	for i, f := range factions {
		w := float32(shares[i]) * barW
		if i == len(factions)-1 {
			w = barX + barW - curX
		}
		if w > 0.5 {
			r := float32(0)
			if i == 0 || i == len(factions)-1 {
				r = 3
			}
			render.FillRoundRect(dst, curX, barY, w, barH, r, a.th.Role(f.Role))
		}
		curX += w
	}
	return rect
}

func (a *App) drawPickWinnerChips(dst *ebiten.Image, stage, anchor image.Rectangle, s *side, modID engine.ModuleID, day int, factions []FactionSlice, index int) image.Rectangle {
	if !MatchupBetEligible(modID) || s.scrubbed >= 0 || len(factions) < 2 || anchor.Empty() {
		return image.Rectangle{}
	}
	if s.bet.PickedKey != "" {
		if s.bet.Resolved {
			return image.Rectangle{}
		}
		clr := a.th.Role(s.bet.PickedRole)
		txt := "Pick: " + s.bet.PickedLabel
		tw, _ := a.tk.txt.Measure(txt, 10, true, false)
		w := min(stage.Dx()-24, int(math.Ceil(tw))+28)
		x := anchor.Min.X + (anchor.Dx()-w)/2
		y := anchor.Max.Y + 6
		r := image.Rect(x, y, x+w, y+22)
		render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, render.WithAlpha(a.th.PanelAlt, 0xEC))
		render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, 1.3, render.WithAlpha(clr, 0xD8))
		render.FillRoundRect(dst, float32(r.Min.X)+8, float32(r.Min.Y)+8, 6, 6, 3, clr)
		a.tk.txt.Draw(dst, txt, float64(r.Min.X)+18, float64(r.Min.Y)+4, 10, a.th.Text, true, false)
		return r
	}
	if day != 0 {
		return image.Rectangle{}
	}
	const prompt = "Pick winner:"
	pw, _ := a.tk.txt.Measure(prompt, 10, true, false)
	btnWs := make([]int, len(factions))
	const gap = 4
	const pad = 6
	totalBtns := 0
	for i, f := range factions {
		lw, _ := a.tk.txt.Measure(f.Label, 10, true, false)
		w := max(52, int(math.Ceil(lw))+14)
		btnWs[i] = w
		totalBtns += w + gap
	}
	totalW := int(math.Ceil(pw)) + pad*2 + totalBtns + 4
	maxW := stage.Dx() - 24
	if totalW > maxW {
		// Fit split/narrow stages cleanly by shrinking proportionally before dropping.
		availBtns := maxW - (int(math.Ceil(pw)) + pad*2 + 4 + len(factions)*gap)
		if availBtns < len(factions)*40 {
			return image.Rectangle{}
		}
		scale := float64(availBtns) / float64(max(1, totalBtns-len(factions)*gap))
		totalBtns = 0
		for i := range btnWs {
			btnWs[i] = max(40, int(math.Floor(float64(btnWs[i])*scale)))
			totalBtns += btnWs[i] + gap
		}
		totalW = int(math.Ceil(pw)) + pad*2 + totalBtns + 4
	}
	x := anchor.Min.X + (anchor.Dx()-totalW)/2
	if x < stage.Min.X+12 {
		x = stage.Min.X + 12
	}
	y := anchor.Max.Y + 6
	r := image.Rect(x, y, x+totalW, y+26)
	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, render.WithAlpha(a.th.PanelAlt, 0xEA))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 9, 1, render.WithAlpha(a.th.Border, 0xD0))
	a.tk.txt.Draw(dst, prompt, float64(r.Min.X+pad), float64(r.Min.Y+7), 10, a.th.Muted, true, false)

	bx := r.Min.X + pad + int(math.Ceil(pw)) + 6
	for fi, f := range factions {
		bw := btnWs[fi]
		br := image.Rect(bx, r.Min.Y+3, bx+bw, r.Min.Y+23)
		label := a.tk.txt.Truncate(f.Label, float64(bw-8), 10, true, false)
		if a.tk.button(dst, fmt.Sprintf("bet-%d-%d", index, fi), br, label, buttonGhost) {
			s.bet = WinnerBet{PickedKey: f.Key, PickedLabel: f.Label, PickedRole: f.Role}
			if a.sfx != nil {
				a.sfx.Play(audio.SoundTrade, a.speed, a.turbo != nil, s.scrubbed)
			}
		}
		if a.tk.hover(br) {
			a.tk.noteTooltip("Predict " + f.Label + " will win this run (resolves on victory, extinction, or Day 30).")
		}
		bx += bw + gap
	}
	return r
}
