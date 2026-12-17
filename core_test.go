package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestRiskLevel(t *testing.T) {
	cases := []struct {
		v float64
		s string
	}{{0, "low"}, {2.99, "low"}, {3, "moderate"}, {5.49, "moderate"}, {5.5, "high"}, {7.49, "high"}, {7.5, "critical"}, {10, "critical"}}
	for _, c := range cases {
		if RiskLevel(c.v) != c.s {
			t.Errorf("%v: %s != %s", c.v, RiskLevel(c.v), c.s)
		}
	}
}
func TestOverallRiskWeights(t *testing.T) {
	if OverallRisk(Line{Line: "x", Crowding: 10, Maintenance: 10, Safety: 10, Punctuality: 10}) != 10 {
		t.Fatal("all 10 should be 10")
	}
	if OverallRisk(Line{Line: "x", Crowding: 10}) != 3 {
		t.Fatal("crowding weight 0.30")
	}
	if OverallRisk(Line{Line: "x", Safety: 10}) != 2.5 {
		t.Fatal("safety weight 0.25")
	}
	if OverallRisk(Line{Line: "x", Punctuality: 10}) != 1.5 {
		t.Fatal("punctuality weight 0.15")
	}
}
func TestDominantAndActions(t *testing.T) {
	if DominantFactor(Line{Crowding: 9, Maintenance: 1, Safety: 1, Punctuality: 1}) != "crowding" {
		t.Fatal("dominant crowding")
	}
	// tie: safety wins over maintenance/crowding
	if DominantFactor(Line{Crowding: 8, Maintenance: 8, Safety: 8, Punctuality: 8}) != "safety" {
		t.Fatal("tie should resolve to safety")
	}
	for _, d := range []string{"crowding", "maintenance", "safety", "punctuality"} {
		if len(PreventiveActions(d)) != 3 {
			t.Fatalf("%s should have 3 actions", d)
		}
	}
}
func TestAssessDemo(t *testing.T) {
	s, err := Assess(DemoLines())
	if err != nil || s.Count != 6 || s.WorstLine != "Line 5 · Airport Link" || s.HighCriticalCount != 4 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Ranking[0].Level != "critical" || s.Ranking[0].Dominant != "crowding" {
		t.Fatalf("worst: %+v", s.Ranking[0])
	}
	for i := 1; i < len(s.Ranking); i++ {
		if s.Ranking[i-1].Risk < s.Ranking[i].Risk {
			t.Fatal("ranking not descending")
		}
	}
	if s.MeanRisk < 5.9 || s.MeanRisk > 6.05 {
		t.Fatalf("mean risk %v", s.MeanRisk)
	}
	byName := map[string]LineReport{}
	for _, r := range s.Ranking {
		byName[r.Line] = r
	}
	if byName["Line 3 · Harbor"].Dominant != "safety" || byName["Line 2 · North"].Dominant != "maintenance" ||
		byName["Line 6 · Riverside"].Dominant != "punctuality" || byName["Line 4 · University"].Level != "low" {
		t.Fatalf("dominants: %+v", byName)
	}
}
func TestAssessErrors(t *testing.T) {
	bad := [][]Line{
		nil,
		{{Line: "  ", Crowding: 1}},
		{{Line: "x", Crowding: 10.1}},
		{{Line: "x", Safety: -1}},
		{{Line: "x", Maintenance: math.NaN()}},
		{{Line: "x"}, {Line: "x"}},
	}
	for i, lines := range bad {
		if _, err := Assess(lines); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoLines()), ChartSVG(DemoLines())
	if a != b || !strings.Contains(a, "Airport Link") || !strings.Contains(a, "#ff9f43") {
		t.Fatal("chart")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1068-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "matrix", "weights", "plan", "overall", "dominant", "actions",
		"lines", "meanrisk", "highcritical", "worst", "crowding", "maintenance", "safety", "punctuality",
		"low", "moderate", "high", "critical", "try", "tryhint", "assess", "limits", "ok", "err",
		"act_add_capacity", "act_stagger_demand", "act_platform_flow", "act_inspect_fleet",
		"act_schedule_overhaul", "act_spare_vehicles", "act_lighting_cctv", "act_staff_presence",
		"act_incident_review", "act_headway_control", "act_signal_priority", "act_buffer_time"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/logo.svg", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
