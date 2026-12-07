package ui

import (
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/chartmath"
	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/render"
)

func syntheticDays(n int) []engine.Telemetry {
	keys := []struct{ key, label string }{
		{"rock", "Rock"},
		{"paper", "Paper"},
		{"scissors", "Scissors"},
		{"s", "Susceptible"},
		{"i", "Infectious"},
		{"r", "Recovered"},
	}
	days := make([]engine.Telemetry, n)
	for i := range days {
		t := engine.Telemetry{Day: i, Population: 120 + i%40}
		for gi, g := range keys {
			t.AddGroup(g.key, g.label, 20+((i+gi*7)%45))
		}
		t.AddMetric("price", "Price", 20+float64(i%17))
		t.AddMetric("eq_price", "Equilibrium price", 25)
		t.AddMetric("rt", "Rt", 0.5+float64(i%9)/10)
		t.AddTrait("speed", "Speed", 1+float64(i%5)/10)
		days[i] = t
	}
	return days
}

// BenchmarkAnalyticsDataPrep measures the downsample + group-series work the
// analytics drawer repeats every frame for a 3k-row history.
func BenchmarkAnalyticsDataPrep(b *testing.B) {
	days := syntheticDays(3000)
	th := render.LightTheme()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := chartmath.Downsample(len(days), 700)
		ds := pickDays(days, idx)
		series := groupSeries(ds, th)
		_ = stackedMax(series)
		_ = metricSeries(ds, "price")
		_ = dayNumbers(ds)
	}
}

// BenchmarkTelemetryCacheHit proves repeated Draw reads do not copy history.
func BenchmarkTelemetryCacheHit(b *testing.B) {
	e := testEngine(b, engine.ModuleNatural, 5)
	for i := 0; i < 180; i++ {
		e.StepDay()
	}
	a := &App{}
	a.sides[0] = &side{eng: e, label: "A", scrubbed: -1}
	_ = a.telemetryCopy(a.sides[0], -1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got := a.telemetryCopy(a.sides[0], -1)
		if len(got) == 0 {
			b.Fatal("empty telemetry cache")
		}
	}
}
