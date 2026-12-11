package engine

import "math"

type GroupCount struct {
	Key   string
	Label string
	Count int
}

type Metric struct {
	Key   string
	Label string
	Value float64
}

type Histogram struct {
	Key   string
	Label string
	Min   float64
	Max   float64
	Bins  []float64
}

type MarketTelemetry struct {
	Volume              float64
	Price               float64
	EquilibriumPrice    float64
	EquilibriumQuantity float64
	ConsumerSurplus     float64
	ProducerSurplus     float64
	TaxRevenue          float64
	DeadweightLoss      float64
	Revenue             float64
	GovernmentCost      float64
}

type EpidemicTelemetry struct {
	S, E, I, R, D int
	R0            float64
	Rt            float64
	PeakInfected  float64
	Cumulative    int
}

type AltruismTelemetry struct {
	Altruists       int
	Selfish         int
	Beards          int
	Fakes           int
	Calls           int
	PredationDeaths int
	AvgRelatedness  float64
	Benefit         float64
	Cost            float64
	Hamilton        float64
}

type SocietyTelemetry struct {
	Foragers    int
	Builders    int
	Traders     int
	Raiders     int
	Shelters    int
	Granaries   int
	FoodStock   float64
	GranaryFood float64
	Materials   float64
	Treasury    float64
	Gini        float64
	Drought     float64
}

// Telemetry is one day of derived analytics.
type Telemetry struct {
	Day        int
	Population int
	Groups     []GroupCount
	Metrics    []Metric
	Traits     []Metric
	Histograms []Histogram
	Market     *MarketTelemetry
	Epidemic   *EpidemicTelemetry
	Altruism   *AltruismTelemetry
	Society    *SocietyTelemetry
}

func (t *Telemetry) AddGroup(key, label string, count int) {
	t.Groups = append(t.Groups, GroupCount{Key: key, Label: label, Count: count})
}

func (t *Telemetry) AddMetric(key, label string, value float64) {
	t.Metrics = append(t.Metrics, Metric{Key: key, Label: label, Value: value})
}

func (t *Telemetry) AddTrait(key, label string, value float64) {
	t.Traits = append(t.Traits, Metric{Key: key, Label: label, Value: value})
}

func (t Telemetry) Value(key string) (float64, bool) {
	for _, m := range t.Metrics {
		if m.Key == key {
			return m.Value, true
		}
	}
	for _, m := range t.Traits {
		if m.Key == key {
			return m.Value, true
		}
	}
	return 0, false
}

func (t Telemetry) Group(key string) int {
	for _, g := range t.Groups {
		if g.Key == key {
			return g.Count
		}
	}
	return 0
}

// HistogramOf builds a normalized histogram with bins counts.
func HistogramOf(key, label string, values []float64, bins int) Histogram {
	if bins < 2 {
		bins = 2
	}
	h := Histogram{Key: key, Label: label, Bins: make([]float64, bins)}
	if len(values) == 0 {
		return h
	}
	min, max := values[0], values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if max <= min {
		max = min + 1
	}
	h.Min = min
	h.Max = max
	scale := float64(bins) / (max - min)
	for _, v := range values {
		i := int((v - min) * scale)
		if i < 0 {
			i = 0
		}
		if i >= bins {
			i = bins - 1
		}
		h.Bins[i]++
	}
	for i := range h.Bins {
		h.Bins[i] /= float64(len(values))
	}
	return h
}

// MeanStd computes the mean and population standard deviation.
func MeanStd(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	var2 := 0.0
	for _, v := range values {
		d := v - mean
		var2 += d * d
	}
	return mean, math.Sqrt(var2 / float64(len(values)))
}
