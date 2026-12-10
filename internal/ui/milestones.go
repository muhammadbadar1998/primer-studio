package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

const (
	calloutDuration = 3.2
	calloutQueueMax = 4
)

// Callout is a transient milestone or extinction banner shown without overlap.
type Callout struct {
	Text      string
	Role      engine.Role
	Dramatic  bool
	Remaining float64
	Duration  float64
}

type milestoneTracker struct {
	initialized     bool
	lastTick        int
	leaderKey       string
	everAlive       map[string]bool
	extinct         map[string]bool
	crossed50       map[string]bool
	bestSpeed       float64
	peakInfected    int
	peakInfectedDay int
	peakNotified    bool
	active          *Callout
	queue           []Callout
}

func (t *milestoneTracker) Reset() {
	*t = milestoneTracker{}
}

func (t *milestoneTracker) Enqueue(c Callout) {
	if c.Text == "" {
		return
	}
	if len(t.queue) >= calloutQueueMax && t.active != nil {
		return
	}
	c.Duration = calloutDuration
	c.Remaining = calloutDuration
	t.queue = append(t.queue, c)
}

// Step advances the currently displayed callout timer and promotes the next
// queued callout when ready, returning the newly promoted callout so SFX can trigger.
func (t *milestoneTracker) Step(dt float64) (promoted *Callout) {
	if t.active != nil {
		t.active.Remaining -= dt
		if t.active.Remaining <= 0 {
			t.active = nil
		}
	}
	if t.active == nil && len(t.queue) > 0 {
		next := t.queue[0]
		t.queue = t.queue[1:]
		t.active = &next
		cp := next
		return &cp
	}
	return nil
}

func strictPluralityLeader(factions []FactionSlice) (key, label string) {
	topCount, secondCount := -1, -1
	for _, f := range factions {
		if f.Count > topCount {
			secondCount = topCount
			topCount = f.Count
			key = f.Key
			label = f.Label
		} else if f.Count > secondCount {
			secondCount = f.Count
		}
	}
	if topCount <= 0 || topCount-secondCount < 2 {
		return "", ""
	}
	return key, label
}

// Observe inspects the world and factions for lead changes, 50% crossings,
// extinctions, speed records, epidemic peaks, and winner-bet outcomes.
func (t *milestoneTracker) Observe(modID engine.ModuleID, w *engine.World, factions []FactionSlice, bet *WinnerBet) []Callout {
	if w == nil {
		t.Reset()
		return nil
	}
	if w.Tick < t.lastTick {
		t.Reset()
	}
	t.lastTick = w.Tick

	if t.everAlive == nil {
		t.everAlive = make(map[string]bool)
		t.extinct = make(map[string]bool)
		t.crossed50 = make(map[string]bool)
	}

	totalFactions := 0
	for _, f := range factions {
		totalFactions += f.Count
	}

	if !t.initialized {
		t.initialized = true
		for _, f := range factions {
			if f.Count > 0 {
				t.everAlive[f.Key] = true
			}
			if totalFactions > 0 && f.Count*2 >= totalFactions {
				t.crossed50[f.Key] = true
			}
		}
		t.leaderKey, _ = strictPluralityLeader(factions)
		t.bestSpeed = 1.6
		for i := range w.Agents {
			if w.Agents[i].Alive && w.Agents[i].Speed > t.bestSpeed {
				t.bestSpeed = w.Agents[i].Speed
			}
		}
		return nil
	}

	var emitted []Callout
	emit := func(c Callout) {
		t.Enqueue(c)
		emitted = append(emitted, c)
	}

	if MatchupBetEligible(modID) && len(factions) > 0 {
		for _, f := range factions {
			if f.Count > 0 {
				t.everAlive[f.Key] = true
			} else if t.everAlive[f.Key] && !t.extinct[f.Key] {
				t.extinct[f.Key] = true
				emit(Callout{
					Text:     fmt.Sprintf("%s went extinct on Day %d!", f.Label, w.Day),
					Role:     engine.RoleAlert,
					Dramatic: true,
				})
			}
		}
		if totalFactions >= 6 {
			for _, f := range factions {
				if f.Count*2 >= totalFactions && !t.crossed50[f.Key] {
					t.crossed50[f.Key] = true
					emit(Callout{
						Text: fmt.Sprintf("%s crossed 50%%!", f.Label),
						Role: f.Role,
					})
				}
			}
		}
		if newKey, newLabel := strictPluralityLeader(factions); newKey != "" {
			if t.leaderKey != "" && newKey != t.leaderKey {
				var role engine.Role
				for _, f := range factions {
					if f.Key == newKey {
						role = f.Role
						break
					}
				}
				emit(Callout{
					Text: fmt.Sprintf("%s took the lead!", newLabel),
					Role: role,
				})
			}
			t.leaderKey = newKey
		}
	}

	if modID == engine.ModuleNatural || modID == engine.ModuleSandbox {
		maxSpeed := 0.0
		for i := range w.Agents {
			if w.Agents[i].Alive && w.Agents[i].Speed > maxSpeed {
				maxSpeed = w.Agents[i].Speed
			}
		}
		if maxSpeed >= t.bestSpeed+0.15 {
			t.bestSpeed = maxSpeed
			emit(Callout{
				Text: fmt.Sprintf("New speed record: %.1f!", maxSpeed),
				Role: engine.RoleSky,
			})
		}
	}

	if modID == engine.ModuleEpidemic {
		infected := 0
		alive := 0
		for i := range w.Agents {
			if !w.Agents[i].Alive {
				continue
			}
			alive++
			if w.Agents[i].InfectionState == 2 {
				infected++
			}
		}
		if infected > t.peakInfected {
			t.peakInfected = infected
			t.peakInfectedDay = w.Day
		}
		minPeak := max(10, alive/10)
		if !t.peakNotified && t.peakInfected >= minPeak && infected <= int(float64(t.peakInfected)*0.85) {
			t.peakNotified = true
			emit(Callout{
				Text:     fmt.Sprintf("Epidemic peaked at %d infected (Day %d)!", t.peakInfected, t.peakInfectedDay),
				Role:     engine.RoleAlert,
				Dramatic: true,
			})
		}
	}

	if res, ok := ResolveBet(bet, factions, w.Day); ok {
		emit(res)
	}
	return emitted
}

func (a *App) drawCalloutBanner(dst *ebiten.Image, stage, anchor image.Rectangle, s *side) image.Rectangle {
	if s == nil || s.milestones.active == nil {
		return image.Rectangle{}
	}
	c := s.milestones.active
	if c.Duration <= 0 || c.Remaining <= 0 {
		return image.Rectangle{}
	}
	elapsed := c.Duration - c.Remaining
	alpha := 1.0
	if elapsed < 0.2 {
		alpha = elapsed / 0.2
	} else if c.Remaining < 0.4 {
		alpha = c.Remaining / 0.4
	}
	alpha = clampFloat(alpha, 0, 1)

	tw, _ := a.tk.txt.Measure(c.Text, 11.5, true, false)
	maxW := stage.Dx() - 28
	if maxW < 140 {
		return image.Rectangle{}
	}
	w := min(maxW, max(160, int(math.Ceil(tw))+28))
	x := stage.Min.X + (stage.Dx()-w)/2
	y := stage.Min.Y + 56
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
	r := image.Rect(x, y, x+w, y+26)
	accent := a.th.Role(c.Role)
	text := a.tk.txt.Truncate(c.Text, float64(w-20), 11.5, true, false)

	render.FillRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 11, render.WithAlpha(a.th.Panel, uint8(0xF0*alpha)))
	render.StrokeRoundRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 11, 1.5, render.WithAlpha(accent, uint8(0xE8*alpha)))
	cx := float64(r.Min.X) + float64(r.Dx())/2
	a.tk.txt.DrawCentered(dst, text, cx, float64(r.Min.Y)+5, 11.5, render.WithAlpha(a.th.Text, uint8(0xFF*alpha)), true, false)
	return r
}
