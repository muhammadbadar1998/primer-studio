package storage

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
)

type TelemetryRow struct {
	Day        int                       `json:"day"`
	Population int                       `json:"population"`
	Groups     map[string]int            `json:"groups,omitempty"`
	Metrics    map[string]float64        `json:"metrics,omitempty"`
	Traits     map[string]float64        `json:"traits,omitempty"`
	Histograms []engine.Histogram        `json:"histograms,omitempty"`
	Market     *engine.MarketTelemetry   `json:"market,omitempty"`
	Epidemic   *engine.EpidemicTelemetry `json:"epidemic,omitempty"`
	Altruism   *engine.AltruismTelemetry `json:"altruism,omitempty"`
}

type TelemetryDocument struct {
	SchemaVersion int            `json:"schemaVersion"`
	Module        string         `json:"module"`
	Seed          int64          `json:"seed"`
	Params        engine.Params  `json:"params,omitempty"`
	Days          []TelemetryRow `json:"days"`
}

func rowsOf(days []engine.Telemetry) []TelemetryRow {
	out := make([]TelemetryRow, len(days))
	for i, t := range days {
		r := TelemetryRow{Day: t.Day, Population: t.Population}
		for _, g := range t.Groups {
			if r.Groups == nil {
				r.Groups = make(map[string]int)
			}
			r.Groups[g.Key] = g.Count
		}
		for _, m := range t.Metrics {
			if r.Metrics == nil {
				r.Metrics = make(map[string]float64)
			}
			r.Metrics[m.Key] = m.Value
		}
		for _, m := range t.Traits {
			if r.Traits == nil {
				r.Traits = make(map[string]float64)
			}
			r.Traits[m.Key] = m.Value
		}
		r.Histograms = t.Histograms
		r.Market = t.Market
		r.Epidemic = t.Epidemic
		r.Altruism = t.Altruism
		out[i] = r
	}
	return out
}

// ExportTelemetryCSV writes one row per day with stable sorted columns.
func ExportTelemetryCSV(module engine.ModuleID, seed int64, days []engine.Telemetry) ([]byte, error) {
	rows := rowsOf(days)
	groupSet, metricSet, traitSet := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		for k := range r.Groups {
			groupSet[k] = true
		}
		for k := range r.Metrics {
			metricSet[k] = true
		}
		for k := range r.Traits {
			traitSet[k] = true
		}
	}
	groupKeys := make([]string, 0, len(groupSet))
	for k := range groupSet {
		groupKeys = append(groupKeys, k)
	}
	sort.Strings(groupKeys)
	metricKeys := make([]string, 0, len(metricSet))
	for k := range metricSet {
		metricKeys = append(metricKeys, k)
	}
	sort.Strings(metricKeys)
	traitKeys := make([]string, 0, len(traitSet))
	for k := range traitSet {
		traitKeys = append(traitKeys, k)
	}
	sort.Strings(traitKeys)

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{"schemaVersion", "module", "seed", "day", "population"}
	for _, k := range groupKeys {
		header = append(header, "group:"+k)
	}
	for _, k := range metricKeys {
		header = append(header, "metric:"+k)
	}
	for _, k := range traitKeys {
		header = append(header, "trait:"+k)
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, r := range rows {
		line := []string{
			strconv.Itoa(SchemaVersion), string(module), strconv.FormatInt(seed, 10),
			strconv.Itoa(r.Day), strconv.Itoa(r.Population),
		}
		for _, k := range groupKeys {
			line = append(line, strconv.Itoa(r.Groups[k]))
		}
		for _, k := range metricKeys {
			line = append(line, formatFloat(r.Metrics[k]))
		}
		for _, k := range traitKeys {
			line = append(line, formatFloat(r.Traits[k]))
		}
		if err := w.Write(line); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// ExportTelemetryJSON writes schema version, module, seed, params, and days.
func ExportTelemetryJSON(module engine.ModuleID, seed int64, params engine.Params, days []engine.Telemetry) ([]byte, error) {
	doc := TelemetryDocument{
		SchemaVersion: SchemaVersion,
		Module:        string(module),
		Seed:          seed,
		Params:        engine.CloneParams(params),
		Days:          rowsOf(days),
	}
	return json.MarshalIndent(doc, "", "  ")
}

// ExportScenarioJSON serializes a validated scenario.
func ExportScenarioJSON(s Scenario) ([]byte, error) {
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("scenario: %w", err)
	}
	return json.MarshalIndent(s, "", "  ")
}
