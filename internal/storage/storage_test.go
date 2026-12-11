package storage

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/primer-studio/internal/engine"
	"github.com/muhammadbadar1998/primer-studio/internal/presets"
)

func presetScenario(t *testing.T, id string) Scenario {
	t.Helper()
	p, ok := presets.Find(id)
	if !ok {
		t.Fatalf("missing preset %s", id)
	}
	s := Scenario{
		SchemaVersion: SchemaVersion, Name: p.Name, Module: p.A.Module,
		Seed: p.Seed, TicksPerDay: p.TicksPerDay, Params: p.A.Params,
	}
	for _, c := range p.A.Schedule {
		s.Schedule = append(s.Schedule, ScheduledChange{Day: c.Day, Label: c.Label, Params: c.Params})
	}
	if p.B != nil {
		s.VariantB = &Variant{Label: p.B.Label, Module: p.B.Module, Params: p.B.Params}
	}
	return s
}

func TestScenarioRoundTripAndBuild(t *testing.T) {
	s := presetScenario(t, "rps-spatial-vs-mixed")
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := s.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.Name != s.Name || back.Seed != s.Seed || back.VariantB == nil {
		t.Fatal("roundtrip lost fields")
	}
	eng, err := back.BuildEngine(1, 30)
	if err != nil {
		t.Fatal(err)
	}
	if eng.Params()["mode"] != "spatial" {
		t.Fatal("B variant not built")
	}
}

func TestScenarioRejectsBadDocuments(t *testing.T) {
	good := presetScenario(t, "hawk-dove-balanced")
	badSchema := good
	badSchema.SchemaVersion = 99
	if err := badSchema.Validate(); err == nil {
		t.Fatal("bad schema accepted")
	}
	badParam := good
	badParam.Params = engine.Params{"bogus": 1}
	if err := badParam.Validate(); err == nil {
		t.Fatal("unknown parameter accepted")
	}
	badSchedule := good
	badSchedule.Schedule = []ScheduledChange{{Day: 1, Label: "restart", Params: engine.Params{"starting_population": 20}}}
	if err := badSchedule.Validate(); err == nil {
		t.Fatal("restart-only schedule accepted")
	}
	unknown := []byte(`{"schemaVersion":1,"name":"x","module":"natural_selection","seed":1,"ticksPerDay":10,"params":{},"schedule":[],"extra":true}`)
	if _, err := Unmarshal(unknown); err == nil {
		t.Fatal("unknown JSON field accepted")
	}
}

func TestNativeProviderRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "configs")
	dl := filepath.Join(dir, "downloads")
	p := NewNativeProviderAt(cfg, dl)
	payload := []byte(`{"schemaVersion":1}`)
	if err := p.SaveConfig("My Scenario", payload); err != nil {
		t.Fatal(err)
	}
	got, err := p.LoadConfig("My Scenario")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatal("payload mismatch")
	}
	list, err := p.ListConfigs()
	if err != nil || len(list) != 1 || list[0].Name != "My Scenario.json" {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	name, data, err := p.ImportJSON()
	if err != nil || name != "My Scenario.json" || string(data) != string(payload) {
		t.Fatalf("import = %q %q %v", name, data, err)
	}
	path, err := p.Export("telemetry.csv", []byte("a,b\n1,2\n"), "text/csv")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dl {
		t.Fatalf("export path %s not in downloads", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if err := p.DeleteConfig("My Scenario"); err != nil {
		t.Fatal(err)
	}
	if list, _ := p.ListConfigs(); len(list) != 0 {
		t.Fatal("delete did not remove config")
	}
}

func TestNativeProviderRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	p := NewNativeProviderAt(filepath.Join(dir, "configs"), "")
	if err := p.SaveConfig("../../escape.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "escape.json")); err == nil {
		t.Fatal("file escaped the config directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "configs", "escape.json")); err != nil {
		t.Fatal("sanitized file missing from config directory")
	}
}

func TestTelemetryCSVStableColumns(t *testing.T) {
	days := []engine.Telemetry{
		{Day: 0, Population: 2, Groups: []engine.GroupCount{{Key: "b", Count: 1}, {Key: "a", Count: 1}}, Metrics: []engine.Metric{{Key: "z", Value: 1.5}, {Key: "m", Value: 2}}, Traits: []engine.Metric{{Key: "t", Value: 0.25}}},
	}
	data, err := ExportTelemetryCSV(engine.ModuleNatural, 42, days)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("rows = %d", len(records))
	}
	want := []string{"schemaVersion", "module", "seed", "day", "population", "group:a", "group:b", "metric:m", "metric:z", "trait:t"}
	if strings.Join(records[0], ",") != strings.Join(want, ",") {
		t.Fatalf("header = %v", records[0])
	}
	if records[1][6] != "1" || records[1][8] != "1.5" || records[1][9] != "0.25" {
		t.Fatalf("values = %v", records[1])
	}
}

func TestTelemetryJSON(t *testing.T) {
	days := []engine.Telemetry{{Day: 3, Population: 7, Groups: []engine.GroupCount{{Key: "alive", Count: 7}}, Metrics: []engine.Metric{{Key: "x", Value: 2.5}}}}
	data, err := ExportTelemetryJSON(engine.ModuleHawkDove, 9, engine.Params{"v": 2.0}, days)
	if err != nil {
		t.Fatal(err)
	}
	var doc TelemetryDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SchemaVersion != SchemaVersion || doc.Module != "hawk_dove" || doc.Seed != 9 {
		t.Fatalf("metadata = %+v", doc)
	}
	if len(doc.Days) != 1 || doc.Days[0].Groups["alive"] != 7 || doc.Days[0].Metrics["x"] != 2.5 {
		t.Fatalf("days = %+v", doc.Days)
	}
}

func TestScenarioChallengeRoundTrip(t *testing.T) {
	sc := Scenario{
		SchemaVersion: SchemaVersion,
		Name:          "dove-challenge",
		Module:        engine.ModuleHawkDove,
		Seed:          77,
		TicksPerDay:   300,
		Challenge: &ChallengeRule{
			ID:          "save-doves",
			Name:        "Save the Doves",
			GoalKind:    "keep_faction_alive",
			FactionKey:  "dove",
			Threshold:   1,
			TargetDay:   20,
			FoodBudget:  12,
			SpawnBudget: 3,
			ZapBudget:   -1,
		},
	}
	raw, err := sc.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	back, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Challenge == nil || back.Challenge.TargetDay != 20 || back.Challenge.ZapBudget != -1 {
		t.Fatalf("challenge roundtrip lost fields: %+v", back.Challenge)
	}

	sc.Challenge.TargetDay = 0
	if err := sc.Validate(); err == nil {
		t.Fatal("expected Validate error for Challenge.TargetDay == 0")
	}
}

func TestShareTokenRoundTripAndDiff(t *testing.T) {
	defaults := engine.Params{"starting_population": 48, "tax_rate": 0.12, "property_regime": "commons"}
	cur := engine.Params{"starting_population": 48, "tax_rate": 0.25, "property_regime": "private"}

	tok, err := EncodeShareToken(engine.ModuleSociety, 802, cur, defaults)
	if err != nil {
		t.Fatalf("EncodeShareToken: %v", err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}

	got, err := DecodeShareToken("#s=" + tok)
	if err != nil {
		t.Fatalf("DecodeShareToken: %v", err)
	}
	if got.Module != engine.ModuleSociety || got.Seed != 802 {
		t.Fatalf("decoded identity = (%q, %d), want (society, 802)", got.Module, got.Seed)
	}
	if _, hasDefault := got.Params["starting_population"]; hasDefault {
		t.Fatal("expected unchanged default starting_population to be omitted from diff payload")
	}
	if got.Params["property_regime"] != "private" || got.Params["tax_rate"] != 0.25 {
		t.Fatalf("decoded params = %+v", got.Params)
	}
	if _, err := DecodeShareToken("not-valid!!!"); err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestMedalMarshalUnmarshal(t *testing.T) {
	in := map[string]MedalTier{
		"save-doves":      MedalGold,
		"survive-drought": MedalSilver,
		"coop-majority":   MedalBronze,
	}
	raw, err := MarshalMedals(in)
	if err != nil {
		t.Fatalf("MarshalMedals: %v", err)
	}
	out := UnmarshalMedals(raw)
	if len(out) != 3 || out["save-doves"] != MedalGold || out["survive-drought"] != MedalSilver || out["coop-majority"] != MedalBronze {
		t.Fatalf("medal roundtrip = %+v, want %+v", out, in)
	}
}
