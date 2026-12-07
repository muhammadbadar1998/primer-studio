package modules_test

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/modules"
)

func benchmarkEngine(b *testing.B, id engine.ModuleID) *engine.Engine {
	b.Helper()
	m, ok := modules.NewModule(id)
	if !ok {
		b.Fatalf("unknown module %s", id)
	}
	e, err := engine.NewEngine(engine.Config{
		Seed:        99,
		TicksPerDay: 120,
		ModuleID:    id,
	}, m)
	if err != nil {
		b.Fatalf("NewEngine: %v", err)
	}
	return e
}

// BenchmarkStepDay measures one simulated day (120 ticks) per module,
// including snapshot, history, and telemetry overhead.
func BenchmarkStepDay(b *testing.B) {
	for _, id := range modules.IDs() {
		id := id
		b.Run(string(id), func(b *testing.B) {
			e := benchmarkEngine(b, id)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e.StepDay()
			}
			b.StopTimer()
			if elapsed := b.Elapsed().Seconds(); elapsed > 0 {
				b.ReportMetric(float64(b.N)/elapsed, "days/s")
			}
		})
	}
}

// BenchmarkAdvanceFrame measures the per-tick cost paid by the play loop.
func BenchmarkAdvanceFrame(b *testing.B) {
	for _, id := range modules.IDs() {
		id := id
		b.Run(string(id), func(b *testing.B) {
			e := benchmarkEngine(b, id)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e.Advance(engine.SimTick, 1)
			}
			b.StopTimer()
			if elapsed := b.Elapsed().Seconds(); elapsed > 0 {
				b.ReportMetric(float64(b.N)/elapsed, "ticks/s")
			}
		})
	}
}
