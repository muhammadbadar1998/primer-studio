package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// SimTick is the fixed simulation timestep in seconds.
const SimTick = 1.0 / 60.0

// ModuleID identifies a simulation module.
type ModuleID string

const (
	ModuleNatural  ModuleID = "natural_selection"
	ModuleHawkDove ModuleID = "hawk_dove"
	ModuleAltruism ModuleID = "altruism"
	ModulePD       ModuleID = "repeated_pd"
	ModuleRPS      ModuleID = "rps"
	ModuleMarket   ModuleID = "market"
	ModuleEpidemic ModuleID = "epidemic"
	ModuleSociety  ModuleID = "society"
	ModuleSandbox  ModuleID = "sandbox"
)

// Role is a colour role resolved by the renderer.
type Role uint8

const (
	RolePrimary Role = iota
	RoleSecondary
	RoleTertiary
	RoleAlert
	RoleNeutral
	RoleSky
	RoleYellow
	RolePurple
	RoleCharcoal
)

func (r Role) String() string {
	switch r {
	case RolePrimary:
		return "primary"
	case RoleSecondary:
		return "secondary"
	case RoleTertiary:
		return "tertiary"
	case RoleAlert:
		return "alert"
	case RoleNeutral:
		return "neutral"
	case RoleSky:
		return "sky"
	case RoleYellow:
		return "yellow"
	case RolePurple:
		return "purple"
	default:
		return "charcoal"
	}
}

// Accessory is a small visual marker drawn on a blob.
type Accessory uint8

const (
	AccessoryNone Accessory = iota
	AccessoryCrest
	AccessoryHalo
	AccessoryBeard
	AccessoryCrown
	AccessoryHorns
)

// StatusRing is a ring drawn around a blob.
type StatusRing uint8

const (
	RingNone StatusRing = iota
	RingInfected
	RingQuarantine
	RingSelected
	RingExposed
	RingRecovered
)

// LogKind classifies a structured agent decision-log entry.
type LogKind uint8

const (
	LogNone LogKind = iota
	LogFood
	LogReproduced
	LogFled
	LogWarned
	LogTrade
	LogMutated
	LogInfected
	LogRecovered
	LogDied
	LogContest
	LogCall
)

func (k LogKind) String() string {
	switch k {
	case LogFood:
		return "Food"
	case LogReproduced:
		return "Reproduced"
	case LogFled:
		return "Fled"
	case LogWarned:
		return "Warned"
	case LogTrade:
		return "Trade"
	case LogMutated:
		return "Mutated"
	case LogInfected:
		return "Infected"
	case LogRecovered:
		return "Recovered"
	case LogDied:
		return "Died"
	case LogContest:
		return "Contest"
	case LogCall:
		return "Called"
	default:
		return ""
	}
}

// LogEntry is a fixed-size decision record; the renderer formats the text.
type LogEntry struct {
	Tick  int32
	Kind  LogKind
	Other int32
	Value float32
}

// Agent is a rich value struct. It contains no pointers so snapshots are plain
// struct copies.
type Agent struct {
	ID         int
	ParentID   int
	Generation int
	Lineage    int
	Alive      bool
	Kind       int
	Community  int

	X, Y    float64
	VX, VY  float64
	Size    float64
	Speed   float64
	Sense   float64
	HomeX   float64
	HomeY   float64
	Heading float64

	Energy         float64
	Food           float64
	FoodEatenToday float64
	DailyPayoff    float64
	AgeDays        int
	Offspring      int

	Morph        int
	Strategy     int
	TagGene      int
	AltruismGene int

	InfectionState      int
	InfectedTick        int
	InfectiousUntil     int
	RecoveredTick       int
	Quarantined         bool
	Incubating          bool
	Symptomatic         bool
	WarnedUntil         int
	TravelTarget        int
	Target              int
	Partner             int
	PlayedDay           int
	ClaimFood           int
	LastInteractionTick int
	CallTick            int

	WTP     float64
	MC      float64
	Ask     float64
	Bid     float64
	Surplus float64
	Traded  bool
	Wealth  float64

	LastOpponent  int
	LastOwnAction int
	LastOppAction int
	Grudge        bool
	LastPayoff    float64
	MemoryPartner int

	Log      [8]LogEntry
	LogCount int
}

// PushLog appends a decision entry, keeping the newest eight.
func (a *Agent) PushLog(e LogEntry) {
	if a.LogCount < len(a.Log) {
		a.Log[a.LogCount] = e
		a.LogCount++
		return
	}
	copy(a.Log[:], a.Log[1:])
	a.Log[len(a.Log)-1] = e
}

// FoodKind classifies a resource.
type FoodKind uint8

const (
	FoodPellet FoodKind = iota
	FoodPair
	FoodTree
)

// FoodItem is a shared resource. Pair and tree semantics are module-specific.
type FoodItem struct {
	ID         int
	X, Y       float64
	Amount     float64
	Kind       FoodKind
	Group      int
	ClaimA     int
	ClaimB     int
	ClaimTickA int
	ClaimTickB int
	Resolved   bool
}

// Barrier is a solid circular stone post placed on the tabletop to block movement.
type Barrier struct {
	ID     int
	X, Y   float64
	Radius float64
}

// EventKind classifies a transient world event.
type EventKind uint8

const (
	EventFood EventKind = iota
	EventReproduced
	EventFled
	EventWarned
	EventTrade
	EventMutated
	EventInfected
	EventRecovered
	EventDied
	EventContest
	EventCall
)

// EventOutcome distinguishes module-specific interaction results for the renderer
// without allocating strings during simulation ticks.
type EventOutcome uint8

const (
	OutcomeNeutral      EventOutcome = iota
	OutcomeFight                     // Hawk vs Hawk injury clash
	OutcomeSteal                     // Hawk steals from Dove
	OutcomeShare                     // Dove vs Dove peaceful split / lone take
	OutcomeCoopMutual                // PD C/C mutual cooperation
	OutcomeCoopBetrayed              // PD C/D or D/C temptation/sucker
	OutcomeDefectMutual              // PD D/D mutual defection
	OutcomeDominated                 // RPS winner beats loser
	OutcomeTradeDeal                 // Market agreed trade
	OutcomeNoDeal                    // Market rejected / policy-blocked trade
	OutcomePredation                 // Predator kills prey
	OutcomeAlarmCall                 // Altruist alarm sonar wave
	OutcomeInfect                    // Epidemic transmission link
)

// Event is a transient visual event; renderers format the text.
type Event struct {
	ID        int
	X, Y      float64
	X2, Y2    float64
	HasLink   bool
	Radius    float64
	Kind      EventKind
	Outcome   EventOutcome
	Role      Role
	Value     float64
	TargetID  int
	StartTick int
	TTL       int
}

// World is the mutable simulation state shared by a module and the engine.
type World struct {
	Bounds        float64
	TicksPerDay   int
	MaxAgents     int
	Day           int
	Tick          int
	TickInDay     int
	Agents        []Agent
	Foods         []FoodItem
	Barriers      []Barrier
	Events        []Event
	RNG           *RNG
	AgentGrid     *Grid
	FoodGrid      *Grid
	Index         map[int]int
	FoodIndex     map[int]int
	NextAgentID   int
	NextFoodID    int
	NextBarrierID int
	NextEventID   int
	BornToday     int
	DiedToday     int
}

func NewWorld(bounds float64, ticksPerDay int, rng *RNG) *World {
	if bounds <= 0 {
		bounds = 800
	}
	if ticksPerDay <= 0 {
		ticksPerDay = 300
	}
	return &World{
		Bounds:      bounds,
		TicksPerDay: ticksPerDay,
		MaxAgents:   1000,
		RNG:         rng,
		AgentGrid:   NewGrid(bounds, 64),
		FoodGrid:    NewGrid(bounds, 64),
		Index:       make(map[int]int),
		FoodIndex:   make(map[int]int),
	}
}

func (w *World) DayProgress() float64 {
	if w.TicksPerDay <= 0 {
		return 0
	}
	return float64(w.TickInDay) / float64(w.TicksPerDay)
}

func (w *World) AddAgent(a Agent) int {
	if a.ID == 0 {
		w.NextAgentID++
		a.ID = w.NextAgentID
	} else if a.ID > w.NextAgentID {
		w.NextAgentID = a.ID
	}
	a.Alive = true
	w.Agents = append(w.Agents, a)
	idx := len(w.Agents) - 1
	w.Index[a.ID] = idx
	return idx
}

func (w *World) AddFood(f FoodItem) int {
	if f.ID == 0 {
		w.NextFoodID++
		f.ID = w.NextFoodID
	}
	w.Foods = append(w.Foods, f)
	idx := len(w.Foods) - 1
	w.FoodIndex[f.ID] = idx
	return idx
}

func (w *World) RebuildFoodIndex() {
	clear(w.FoodIndex)
	for i := range w.Foods {
		w.FoodIndex[w.Foods[i].ID] = i
	}
}

// RebuildIndex rebuilds the agent ID-to-slice-index lookup map.
func (w *World) RebuildIndex() {
	clear(w.Index)
	for i := range w.Agents {
		w.Index[w.Agents[i].ID] = i
	}
}

// CompactDeadAgents removes dead agents in-place while preserving live agent
// order, clears vacated tail slots, and rebuilds w.Index.
func (w *World) CompactDeadAgents() int {
	before := len(w.Agents)
	dst := w.Agents[:0]
	for _, a := range w.Agents {
		if a.Alive {
			dst = append(dst, a)
		}
	}
	removed := before - len(dst)
	if removed == 0 {
		return 0
	}
	clear(w.Agents[len(dst):before])
	if cap(dst) > 256 && len(dst)*4 < cap(dst) {
		shrunk := make([]Agent, len(dst), max(len(dst)*2, 64))
		copy(shrunk, dst)
		dst = shrunk
	}
	w.Agents = dst
	w.RebuildIndex()
	return removed
}

// ClearFood resets the food slice and index, releasing oversized backing arrays.
func (w *World) ClearFood() {
	clear(w.Foods)
	if cap(w.Foods) > 512 {
		w.Foods = nil
	} else {
		w.Foods = w.Foods[:0]
	}
	clear(w.FoodIndex)
}

func (w *World) FindFood(id int) (int, bool) {
	i, ok := w.FoodIndex[id]
	if !ok || i < 0 || i >= len(w.Foods) {
		return 0, false
	}
	return i, true
}

func (w *World) Find(id int) (int, bool) {
	i, ok := w.Index[id]
	if !ok || i < 0 || i >= len(w.Agents) {
		return 0, false
	}
	return i, true
}

func (w *World) Position(id int) (float64, float64) {
	if i, ok := w.Find(id); ok {
		return w.Agents[i].X, w.Agents[i].Y
	}
	return 0, 0
}

func (w *World) AliveCount() int {
	n := 0
	for i := range w.Agents {
		if w.Agents[i].Alive {
			n++
		}
	}
	return n
}

// RebuildGrids reinserts live agents and available food. Modules call it at the
// start of a tick so grids are always in a deterministic rebuild state.
func (w *World) RebuildGrids() {
	w.AgentGrid.Reset(w.Bounds, 64)
	for i := range w.Agents {
		a := &w.Agents[i]
		if a.Alive {
			w.AgentGrid.Insert(a.ID, a.X, a.Y)
		}
	}
	w.FoodGrid.Reset(w.Bounds, 64)
	for i := range w.Foods {
		f := &w.Foods[i]
		if f.Amount > 0 {
			w.FoodGrid.Insert(f.ID, f.X, f.Y)
		}
	}
}

func (w *World) AddEvent(kind EventKind, x, y, value float64, targetID int) {
	w.AddRichEvent(Event{
		X:        x,
		Y:        y,
		Kind:     kind,
		Value:    value,
		TargetID: targetID,
	})
}

// AddRichEvent appends a transient visual event with optional link coordinates
// and semantic outcome, preserving the 160-event ring buffer cap.
func (w *World) AddRichEvent(ev Event) {
	w.NextEventID++
	ev.ID = w.NextEventID
	ev.StartTick = w.Tick
	if ev.TTL <= 0 {
		ev.TTL = 60
	}
	w.Events = append(w.Events, ev)
	if len(w.Events) > 160 {
		w.Events = append(w.Events[:0], w.Events[len(w.Events)-120:]...)
	}
}

func (w *World) AdvanceEvents() {
	if len(w.Events) == 0 {
		return
	}
	dst := w.Events[:0]
	for _, e := range w.Events {
		e.TTL--
		if e.TTL > 0 {
			dst = append(dst, e)
		}
	}
	w.Events = dst
}

// Clone deep-copies the world. Grids are reset and RNG is cloned.
func (w *World) Clone() *World {
	out := NewWorld(w.Bounds, w.TicksPerDay, nil)
	out.Day = w.Day
	out.Tick = w.Tick
	out.TickInDay = w.TickInDay
	out.MaxAgents = w.MaxAgents
	out.Agents = append([]Agent(nil), w.Agents...)
	out.Foods = append([]FoodItem(nil), w.Foods...)
	out.Barriers = append([]Barrier(nil), w.Barriers...)
	out.Events = append([]Event(nil), w.Events...)
	out.Index = make(map[int]int, len(w.Index))
	for k, v := range w.Index {
		out.Index[k] = v
	}
	out.FoodIndex = make(map[int]int, len(w.FoodIndex))
	for k, v := range w.FoodIndex {
		out.FoodIndex[k] = v
	}
	out.NextAgentID = w.NextAgentID
	out.NextFoodID = w.NextFoodID
	out.NextBarrierID = w.NextBarrierID
	out.NextEventID = w.NextEventID
	out.BornToday = w.BornToday
	out.DiedToday = w.DiedToday
	if w.RNG != nil {
		out.RNG = w.RNG.Clone()
	}
	return out
}

// Signature hashes agent and food state for determinism tests.
func (w *World) Signature() [32]byte {
	h := sha256.New()
	var buf [8]byte
	writeU64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}
	writeF := func(v float64) { writeU64(math.Float64bits(v)) }
	for i := range w.Agents {
		a := &w.Agents[i]
		writeU64(uint64(a.ID))
		if a.Alive {
			writeU64(1)
		} else {
			writeU64(0)
		}
		writeU64(uint64(a.ParentID))
		writeU64(uint64(uint32(a.Generation)))
		writeF(a.X)
		writeF(a.Y)
		writeF(a.Size)
		writeF(a.Speed)
		writeF(a.Sense)
		writeF(a.Energy)
		writeF(a.Food)
		writeF(a.WTP)
		writeF(a.MC)
		writeU64(uint64(uint32(a.Strategy)))
		writeU64(uint64(uint32(a.Morph)))
		writeU64(uint64(uint32(a.TagGene)))
		writeU64(uint64(uint32(a.InfectionState)))
	}
	for i := range w.Foods {
		f := &w.Foods[i]
		writeU64(uint64(f.ID))
		writeF(f.X)
		writeF(f.Y)
		writeF(f.Amount)
	}
	for i := range w.Barriers {
		b := &w.Barriers[i]
		writeU64(uint64(b.ID))
		writeF(b.X)
		writeF(b.Y)
		writeF(b.Radius)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// ChartKind identifies a chart renderer.
type ChartKind uint8

const (
	ChartPopulation ChartKind = iota
	ChartTraits
	ChartScatter
	ChartFormulas
	ChartSimplex
	ChartMarket
	ChartEpidemic
	ChartAltruism
	ChartHawkDove
	ChartSociety
)

type ChartSpec struct {
	Kind   ChartKind
	Title  string
	XLabel string
	YLabel string
}

type FormulaLine struct {
	Label      string
	Expression string
}

type InfoField struct {
	Label string
	Value string
}

type AgentInfo struct {
	Title  string
	Fields []InfoField
	Log    []string
}

type AgentVisual struct {
	Role      Role
	Accessory Accessory
	Ring      StatusRing
	Label     string
	Alpha     float32
}

// LegendSwatch classifies the miniature icon drawn beside a stage legend row.
type LegendSwatch uint8

const (
	SwatchBlob LegendSwatch = iota
	SwatchFoodPellet
	SwatchFoodPair
	SwatchFoodTree
	SwatchRing
)

// LegendItem is one row in the on-stage visual key.
type LegendItem struct {
	Label     string
	Detail    string
	Role      Role
	Accessory Accessory
	Ring      StatusRing
	Swatch    LegendSwatch
	Count     int
	HasCount  bool
}

// StageStory describes the current simulation phase, a concise live summary,
// and the visual legend matching what is rendered on the arena.
type StageStory struct {
	Phase   string
	Summary string
	Legend  []LegendItem
}

// Storyteller is an optional module capability providing on-stage legend,
// phase storytelling, and per-agent hover labels.
type Storyteller interface {
	Story(*World) StageStory
	BriefLabel(*World, *Agent) string
}

type OverlayKind uint8

const (
	OverlayCircle OverlayKind = iota
	OverlayLine
	OverlayRect
	OverlayLabel
	OverlayTree
	OverlayPlaza
	OverlayBridge
	OverlayQuarantine
	OverlayRoundDots
	OverlayShelter
	OverlayGranary
)

type Overlay struct {
	Kind   OverlayKind
	X, Y   float64
	X2, Y2 float64
	Radius float64
	Color  Role
	Label  string
	Count  int // filled pips for OverlayRoundDots
	Total  int // total pips for OverlayRoundDots
}

// ModuleInfo is static module metadata.
type ModuleInfo struct {
	ID          ModuleID
	Name        string
	Short       string
	Description string
}

// Module is the contract implemented by every simulation and the sandbox.
type Module interface {
	ID() ModuleID
	Info() ModuleInfo
	ParamSpecs() []ParamSpec
	DefaultParams() Params
	Params() Params
	SetParams(Params) error
	Clone() Module
	Init(*World)
	BeginDay(*World)
	Step(*World)
	EndDay(*World)
	Telemetry(*World) Telemetry
	Charts() []ChartSpec
	Formulas() []FormulaLine
	DescribeAgent(*World, *Agent) AgentInfo
	Visual(*World, *Agent) AgentVisual
	Overlays(*World) []Overlay
}

// Config is the engine-level configuration shared by all modules.
type Config struct {
	Seed        int64
	TicksPerDay int
	MaxAgents   int
	Bounds      float64
	ModuleID    ModuleID
	Name        string
}

// ScheduledChange applies parameters at the start of a day.
type ScheduledChange struct {
	Day    int
	Label  string
	Params Params
}

// GhostBlob records a recently died agent for day-end ghost rendering.
type GhostBlob struct {
	ID   int
	X, Y float64
	Size float64
	Role Role
}

// DaySummary holds read-only accounting totals and visual cues for the most
// recently completed day. It never affects simulation state or RNG.
type DaySummary struct {
	Day        int
	Survived   int
	Born       int
	Died       int
	Ghosts     []GhostBlob
	NewbornIDs []int
}
