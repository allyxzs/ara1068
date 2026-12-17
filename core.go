package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Line holds risk scores 0..10 per factor (higher = worse).
type Line struct {
	Line        string  `json:"line"`
	Crowding    float64 `json:"crowding"`
	Maintenance float64 `json:"maintenance"`
	Safety      float64 `json:"safety"`
	Punctuality float64 `json:"punctuality"`
}

type LineReport struct {
	Line        string   `json:"line"`
	Crowding    float64  `json:"crowding"`
	Maintenance float64  `json:"maintenance"`
	Safety      float64  `json:"safety"`
	Punctuality float64  `json:"punctuality"`
	Risk        float64  `json:"risk"`
	Level       string   `json:"level"`    // low|moderate|high|critical
	Dominant    string   `json:"dominant"` // crowding|maintenance|safety|punctuality
	Actions     []string `json:"actions"`  // preventive action codes for the dominant factor
}

type Summary struct {
	Agent             string       `json:"agent"`
	Date              string       `json:"date"`
	Count             int          `json:"count"`
	MeanRisk          float64      `json:"mean_risk"`
	HighCriticalCount int          `json:"high_critical_count"`
	WorstLine         string       `json:"worst_line"`
	Ranking           []LineReport `json:"ranking"` // worst first
}

// Weights for the overall risk (sum = 1.00), documented in the READMEs:
// crowding 0.30, maintenance 0.30, safety 0.25, punctuality 0.15.
func OverallRisk(l Line) float64 {
	return round2(0.30*l.Crowding + 0.30*l.Maintenance + 0.25*l.Safety + 0.15*l.Punctuality)
}

// RiskLevel: <3 low, <5.5 moderate, <7.5 high, >=7.5 critical.
func RiskLevel(risk float64) string {
	switch {
	case risk >= 7.5:
		return "critical"
	case risk >= 5.5:
		return "high"
	case risk >= 3:
		return "moderate"
	default:
		return "low"
	}
}

// DominantFactor returns the worst factor; ties resolve safety > maintenance
// > crowding > punctuality (deterministic).
func DominantFactor(l Line) string {
	factors := []struct {
		name  string
		value float64
	}{
		{"safety", l.Safety},
		{"maintenance", l.Maintenance},
		{"crowding", l.Crowding},
		{"punctuality", l.Punctuality},
	}
	best := factors[0]
	for _, f := range factors[1:] {
		if f.value > best.value {
			best = f
		}
	}
	return best.name
}

// PreventiveActions returns action codes per dominant factor (translated in the UI).
func PreventiveActions(dominant string) []string {
	switch dominant {
	case "crowding":
		return []string{"add_capacity", "stagger_demand", "platform_flow"}
	case "maintenance":
		return []string{"inspect_fleet", "schedule_overhaul", "spare_vehicles"}
	case "safety":
		return []string{"lighting_cctv", "staff_presence", "incident_review"}
	case "punctuality":
		return []string{"headway_control", "signal_priority", "buffer_time"}
	default:
		return []string{}
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Assess(lines []Line) (Summary, error) {
	if len(lines) == 0 {
		return Summary{}, fmt.Errorf("no lines")
	}
	s := Summary{Agent: "ara1068", Date: "2026-12-17", Count: len(lines)}
	seen := map[string]bool{}
	var sum float64
	for _, l := range lines {
		name := strings.TrimSpace(l.Line)
		if name == "" {
			return Summary{}, fmt.Errorf("line without name")
		}
		if seen[name] {
			return Summary{}, fmt.Errorf("duplicate line %s", name)
		}
		seen[name] = true
		for _, f := range []struct {
			name  string
			value float64
		}{{"crowding", l.Crowding}, {"maintenance", l.Maintenance}, {"safety", l.Safety}, {"punctuality", l.Punctuality}} {
			if math.IsNaN(f.value) || math.IsInf(f.value, 0) || f.value < 0 || f.value > 10 {
				return Summary{}, fmt.Errorf("%s score out of range 0..10 in %s", f.name, name)
			}
		}
		risk := OverallRisk(l)
		level := RiskLevel(risk)
		dom := DominantFactor(l)
		rep := LineReport{Line: name, Crowding: l.Crowding, Maintenance: l.Maintenance,
			Safety: l.Safety, Punctuality: l.Punctuality, Risk: risk, Level: level,
			Dominant: dom, Actions: PreventiveActions(dom)}
		s.Ranking = append(s.Ranking, rep)
		sum += risk
		if level == "high" || level == "critical" {
			s.HighCriticalCount++
		}
	}
	sort.SliceStable(s.Ranking, func(i, j int) bool { return s.Ranking[i].Risk > s.Ranking[j].Risk })
	s.MeanRisk = round2(sum / float64(len(lines)))
	s.WorstLine = s.Ranking[0].Line
	return s, nil
}

func DemoLines() []Line {
	return []Line{
		{"Line 1 · Central", 8.5, 6.0, 5.5, 7.0},
		{"Line 2 · North", 4.0, 8.8, 6.5, 5.0},
		{"Line 3 · Harbor", 6.0, 5.0, 9.2, 4.0},
		{"Line 4 · University", 3.0, 2.5, 2.0, 3.5},
		{"Line 5 · Airport Link", 9.5, 9.0, 8.5, 9.0},
		{"Line 6 · Riverside", 5.5, 4.5, 4.0, 6.0},
	}
}
