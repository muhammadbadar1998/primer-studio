package engine

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

// Intervener is an optional module capability for one-shot interventions such
// as a market supply shock.
type Intervener interface {
	Intervene(action string) bool
}

// Engine owns the mutable world. All reads must go through View* and all writes
// through its methods.
type Engine struct {
	mu             sync.RWMutex
	cfg            Config
	module         Module
	world          *World
	history        *History
	schedule       []ScheduledChange
	playing        bool
	speed          int
	accumulator    float64
	begun          bool
	turbo          *Turbo
	lastDaySummary DaySummary
	hasDaySummary  bool
}

// NewEngine builds an engine, initializes its module, and captures the day-0
// snapshot.
func NewEngine(cfg Config, module Module) (*Engine, error) {
	if module == nil {
		return nil, errors.New("engine: nil module")
	}
	cfg = normalizeConfig(cfg, module.ID())
	e := &Engine{cfg: cfg, module: module, speed: 1, history: NewHistory()}
	e.resetLocked()
	return e, nil
}

func normalizeConfig(cfg Config, id ModuleID) Config {
	if cfg.TicksPerDay <= 0 {
		cfg.TicksPerDay = 300
	}
	if cfg.MaxAgents <= 0 {
		cfg.MaxAgents = 1000
	}
	if cfg.Bounds <= 0 {
		cfg.Bounds = 800
	}
	cfg.ModuleID = id
	return cfg
}

func (e *Engine) resetLocked() {
	rng := NewRNG(e.cfg.Seed)
	e.world = NewWorld(e.cfg.Bounds, e.cfg.TicksPerDay, rng)
	e.world.MaxAgents = e.cfg.MaxAgents
	e.world.Day = 0
	e.world.Tick = 0
	e.world.TickInDay = 0
	e.history = NewHistory()
	e.accumulator = 0
	e.playing = false
	e.begun = false
	e.lastDaySummary = DaySummary{}
	e.hasDaySummary = false
	e.module.Init(e.world)
	e.beginDayLocked()
}

func (e *Engine) beginDayLocked() {
	w := e.world
	e.applyScheduleLocked(w.Day)
	w.BornToday = 0
	w.DiedToday = 0
	e.module.BeginDay(w)
	e.history.AddSnapshot(Snapshot{
		Day:      w.Day,
		World:    w.Clone(),
		Module:   e.module.Clone(),
		RNGState: w.RNG.Bytes(),
		Params:   e.module.Params(),
	})
	e.begun = true
}

func (e *Engine) applyScheduleLocked(day int) {
	for _, change := range e.schedule {
		if change.Day == day {
			_ = e.module.SetParams(Merge(e.module.Params(), change.Params))
		}
	}
}

func (e *Engine) stepTickLocked() {
	if !e.begun {
		e.beginDayLocked()
	}
	w := e.world
	e.module.Step(w)
	if len(w.Barriers) > 0 {
		enforceBarriers(w)
	}
	w.Tick++
	w.TickInDay++
	w.AdvanceEvents()
	if w.TickInDay >= w.TicksPerDay {
		completedDay := w.Day
		e.module.EndDay(w)
		tel := e.module.Telemetry(w)
		tel.Day = completedDay
		e.history.AddTelemetry(tel)
		survived := w.AliveCount()
		died := w.DiedToday
		var ghosts []GhostBlob
		for i := range w.Agents {
			ag := &w.Agents[i]
			if ag.Alive {
				continue
			}
			ghosts = append(ghosts, GhostBlob{
				ID:   ag.ID,
				X:    ag.X,
				Y:    ag.Y,
				Size: ag.Size,
				Role: e.module.Visual(w, ag).Role,
			})
			if len(ghosts) >= 120 {
				break
			}
		}
		prevMaxID := w.NextAgentID
		w.CompactDeadAgents()
		w.Day++
		w.TickInDay = 0
		e.beginDayLocked()
		var newbornIDs []int
		for i := range w.Agents {
			ag := &w.Agents[i]
			if ag.Alive && ag.ID > prevMaxID {
				newbornIDs = append(newbornIDs, ag.ID)
				if len(newbornIDs) >= 120 {
					break
				}
			}
		}
		born := w.BornToday
		if born == 0 && len(newbornIDs) > 0 {
			born = len(newbornIDs)
		}
		e.lastDaySummary = DaySummary{
			Day:        completedDay,
			Survived:   survived,
			Born:       born,
			Died:       died,
			Ghosts:     ghosts,
			NewbornIDs: newbornIDs,
		}
		e.hasDaySummary = true
	}
}

// StepTick advances exactly one fixed tick.
func (e *Engine) StepTick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stepTickLocked()
}

// StepDay advances one full simulated day.
func (e *Engine) StepDay() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := 0; i < e.world.TicksPerDay; i++ {
		e.stepTickLocked()
	}
}

// Advance consumes wall-clock time and executes whole fixed ticks. It returns
// the number of ticks executed.
func (e *Engine) Advance(dtSeconds float64, speed int) int {
	if dtSeconds <= 0 {
		return 0
	}
	if speed < 1 {
		speed = 1
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.accumulator += dtSeconds * float64(speed)
	ticks := int(e.accumulator / SimTick)
	if ticks <= 0 {
		return 0
	}
	e.accumulator -= float64(ticks) * SimTick
	if ticks > e.world.TicksPerDay*4 {
		ticks = e.world.TicksPerDay * 4
		e.accumulator = 0
	}
	for i := 0; i < ticks; i++ {
		e.stepTickLocked()
	}
	return ticks
}

func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.resetLocked()
}

func (e *Engine) SetSeed(seed int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cfg.Seed == seed {
		return
	}
	e.cfg.Seed = seed
	e.resetLocked()
}

func (e *Engine) SetPlaying(v bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.playing = v
	if !v {
		e.accumulator = 0
	}
}

func (e *Engine) Playing() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.playing
}

func (e *Engine) SetSpeed(s int) {
	if s < 1 {
		s = 1
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.speed = s
}

func (e *Engine) Speed() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.speed
}

func (e *Engine) Params() Params {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.module.Params()
}

func sameParam(a, b any) bool {
	af, aok := a.(float64)
	bf, bok := b.(float64)
	if aok && bok {
		return af == bf
	}
	return fmt.Sprint(a) == fmt.Sprint(b)
}

// SetParams validates and applies parameters. Restart-only changes reinitialize
// the world from day 0 with the current module parameters.
func (e *Engine) SetParams(p Params) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	specs := e.module.ParamSpecs()
	if err := ValidateParams(specs, p); err != nil {
		return err
	}
	old := e.module.Params()
	restart := false
	for k, v := range p {
		for _, s := range specs {
			if s.Key == k && s.Apply == ApplyRestart && !sameParam(old[k], v) {
				restart = true
			}
		}
	}
	if err := e.module.SetParams(p); err != nil {
		return err
	}
	if restart {
		e.resetLocked()
	}
	return nil
}

// SetModule replaces the module and restarts from day 0.
func (e *Engine) SetModule(m Module) error {
	if m == nil {
		return errors.New("engine: nil module")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.module = m
	e.cfg.ModuleID = m.ID()
	e.resetLocked()
	return nil
}

func (e *Engine) View(fn func(*World, Module)) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	fn(e.world, e.module)
}

func (e *Engine) ViewHistory(fn func(*History)) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	fn(e.history)
}

// ViewAll exposes the current world, module, and history under one read lock.
func (e *Engine) ViewAll(fn func(*World, Module, *History)) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	fn(e.world, e.module, e.history)
}

func (e *Engine) Telemetry() Telemetry {
	e.mu.RLock()
	defer e.mu.RUnlock()
	t, _ := e.history.LatestTelemetry()
	return t
}

func (e *Engine) Config() Config {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg
}

func (e *Engine) ModuleInfo() ModuleInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.module.Info()
}

func (e *Engine) Day() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.world.Day
}

func (e *Engine) Tick() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.world.Tick
}

func (e *Engine) Population() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.world.AliveCount()
}

// BranchAt clones the day-start snapshot, truncates the future, and returns a
// paused engine. The caller may apply parameter edits afterwards.
func (e *Engine) BranchAt(day int) (*Engine, error) {
	e.mu.RLock()
	snap, ok := e.history.SnapshotAt(day)
	prefix := e.history.Prefix(day)
	cfg := e.cfg
	speed := e.speed
	schedule := append([]ScheduledChange(nil), e.schedule...)
	e.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("engine: no snapshot for day %d", day)
	}
	if snap.Module == nil || snap.World == nil {
		return nil, errors.New("engine: snapshot is incomplete")
	}
	world := snap.World.Clone()
	rng := NewRNG(0)
	if len(snap.RNGState) > 0 {
		if err := rng.Restore(snap.RNGState); err != nil {
			return nil, err
		}
	}
	world.RNG = rng
	world.Day = day
	world.TickInDay = 0
	m := snap.Module.Clone()
	cfg.ModuleID = m.ID()
	next := &Engine{
		cfg:      cfg,
		module:   m,
		world:    world,
		history:  prefix,
		schedule: schedule,
		playing:  false,
		speed:    speed,
		begun:    true,
	}
	return next, nil
}

func (e *Engine) SetSchedule(changes []ScheduledChange) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := ValidateSchedule(e.module.ParamSpecs(), changes); err != nil {
		return err
	}
	e.schedule = append([]ScheduledChange(nil), changes...)
	return nil
}

func (e *Engine) Schedule() []ScheduledChange {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]ScheduledChange, len(e.schedule))
	for i, c := range e.schedule {
		out[i] = ScheduledChange{Day: c.Day, Label: c.Label, Params: CloneParams(c.Params)}
	}
	return out
}

// NextScheduledDay returns the first scheduled day strictly after after.
func (e *Engine) NextScheduledDay(after int) (int, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	best := -1
	for _, c := range e.schedule {
		if c.Day > after && (best < 0 || c.Day < best) {
			best = c.Day
		}
	}
	return best, best >= 0
}

func (e *Engine) Intervene(action string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if m, ok := e.module.(Intervener); ok {
		return m.Intervene(action)
	}
	return false
}

// LastDaySummary returns read-only accounting totals and visual cues for the
// most recently completed day.
func (e *Engine) LastDaySummary() (DaySummary, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if !e.hasDaySummary {
		return DaySummary{}, false
	}
	out := e.lastDaySummary
	if len(out.Ghosts) > 0 {
		out.Ghosts = append([]GhostBlob(nil), out.Ghosts...)
	}
	if len(out.NewbornIDs) > 0 {
		out.NewbornIDs = append([]int(nil), out.NewbornIDs...)
	}
	return out, true
}

func enforceBarriers(w *World) {
	if w == nil || len(w.Barriers) == 0 {
		return
	}
	for i := range w.Agents {
		ag := &w.Agents[i]
		if !ag.Alive {
			continue
		}
		agentPad := 7.0 + ag.Size*3.0
		for j := range w.Barriers {
			b := &w.Barriers[j]
			dx := ag.X - b.X
			dy := ag.Y - b.Y
			minDist := b.Radius + agentPad
			d2 := dx*dx + dy*dy
			if d2 >= minDist*minDist {
				continue
			}
			d := math.Sqrt(d2)
			nx, ny := 1.0, 0.0
			if d > 1e-4 {
				nx, ny = dx/d, dy/d
			}
			ag.X = clampCoord(b.X+nx*minDist, 4, w.Bounds)
			ag.Y = clampCoord(b.Y+ny*minDist, 4, w.Bounds)
			dot := ag.VX*nx + ag.VY*ny
			if dot < 0 {
				ag.VX -= 1.5 * dot * nx
				ag.VY -= 1.5 * dot * ny
			}
		}
	}
}
