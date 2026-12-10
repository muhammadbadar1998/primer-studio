package engine

import "sort"

const (
	DefaultMaxSnapshots = 500
	DefaultMaxTelemetry = 10000
)

// Snapshot captures the state at the start of a day.
type Snapshot struct {
	Day      int
	World    *World
	Module   Module
	RNGState []byte
	Params   Params
}

func (s Snapshot) Clone() Snapshot {
	out := Snapshot{
		Day:      s.Day,
		RNGState: append([]byte(nil), s.RNGState...),
		Params:   CloneParams(s.Params),
	}
	if s.World != nil {
		out.World = s.World.Clone()
	}
	if s.Module != nil {
		out.Module = s.Module.Clone()
	}
	return out
}

// History stores day-start snapshots and completed-day telemetry.
type History struct {
	Snapshots    []Snapshot
	Telemetry    []Telemetry
	MaxSnapshots int
	MaxTelemetry int
}

func NewHistory() *History {
	return &History{
		MaxSnapshots: DefaultMaxSnapshots,
		MaxTelemetry: DefaultMaxTelemetry,
	}
}

func (h *History) AddSnapshot(s Snapshot) {
	h.Snapshots = append(h.Snapshots, s)
	if h.MaxSnapshots > 0 && len(h.Snapshots) > h.MaxSnapshots {
		oldLen := len(h.Snapshots)
		excess := oldLen - h.MaxSnapshots
		copy(h.Snapshots, h.Snapshots[excess:])
		clear(h.Snapshots[oldLen-excess : oldLen])
		h.Snapshots = h.Snapshots[:oldLen-excess]
	}
}

func (h *History) AddTelemetry(t Telemetry) {
	h.Telemetry = append(h.Telemetry, t)
	if h.MaxTelemetry > 0 && len(h.Telemetry) > h.MaxTelemetry {
		oldLen := len(h.Telemetry)
		excess := oldLen - h.MaxTelemetry
		copy(h.Telemetry, h.Telemetry[excess:])
		clear(h.Telemetry[oldLen-excess : oldLen])
		h.Telemetry = h.Telemetry[:oldLen-excess]
	}
}

func (h *History) SnapshotAt(day int) (Snapshot, bool) {
	i := sort.Search(len(h.Snapshots), func(i int) bool { return h.Snapshots[i].Day >= day })
	if i < len(h.Snapshots) && h.Snapshots[i].Day == day {
		return h.Snapshots[i], true
	}
	return Snapshot{}, false
}

func (h *History) LatestSnapshot() (Snapshot, bool) {
	if len(h.Snapshots) == 0 {
		return Snapshot{}, false
	}
	return h.Snapshots[len(h.Snapshots)-1], true
}

func (h *History) TelemetryAt(day int) (Telemetry, bool) {
	i := sort.Search(len(h.Telemetry), func(i int) bool { return h.Telemetry[i].Day >= day })
	if i < len(h.Telemetry) && h.Telemetry[i].Day == day {
		return h.Telemetry[i], true
	}
	return Telemetry{}, false
}

func (h *History) LatestTelemetry() (Telemetry, bool) {
	if len(h.Telemetry) == 0 {
		return Telemetry{}, false
	}
	return h.Telemetry[len(h.Telemetry)-1], true
}

func (h *History) SnapshotDays() []int {
	out := make([]int, len(h.Snapshots))
	for i := range h.Snapshots {
		out[i] = h.Snapshots[i].Day
	}
	return out
}

func (h *History) TelemetryDays() []int {
	out := make([]int, len(h.Telemetry))
	for i := range h.Telemetry {
		out[i] = h.Telemetry[i].Day
	}
	return out
}

func (h *History) Clone() *History {
	out := &History{
		MaxSnapshots: h.MaxSnapshots,
		MaxTelemetry: h.MaxTelemetry,
	}
	out.Snapshots = make([]Snapshot, len(h.Snapshots))
	for i := range h.Snapshots {
		out.Snapshots[i] = h.Snapshots[i].Clone()
	}
	out.Telemetry = append([]Telemetry(nil), h.Telemetry...)
	return out
}

// Prefix copies history up to and including a branch day. Telemetry is kept
// only for completed days before that day.
func (h *History) Prefix(day int) *History {
	out := &History{MaxSnapshots: h.MaxSnapshots, MaxTelemetry: h.MaxTelemetry}
	for _, s := range h.Snapshots {
		if s.Day <= day {
			out.Snapshots = append(out.Snapshots, s.Clone())
		}
	}
	for _, t := range h.Telemetry {
		if t.Day < day {
			out.Telemetry = append(out.Telemetry, t)
		}
	}
	return out
}
