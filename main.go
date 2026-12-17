package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1068 — Public Transport Guardian (demo, 2026-12-17)",
		"pt": "ARA 1068 — Guardião de Transporte Público (demo, 2026-12-17)",
		"es": "ARA 1068 — Guardián de Transporte Público (demo, 2026-12-17)",
	}
	labels := map[string][3]string{
		"en": {"risk", "dominant", "mean risk"},
		"pt": {"risco", "dominante", "risco médio"},
		"es": {"riesgo", "dominante", "riesgo medio"},
	}
	fmt.Println(titles[lang])
	for _, r := range s.Ranking {
		fmt.Printf("- %-22s %s %5.2f  %-8s %s %-11s [%s]\n",
			r.Line, labels[lang][0], r.Risk, r.Level, labels[lang][1], r.Dominant, strings.Join(r.Actions, ", "))
	}
	fmt.Printf("%s %.2f · high/critical %d/%d · worst %s\n",
		labels[lang][2], s.MeanRisk, s.HighCriticalCount, s.Count, s.WorstLine)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func positional(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func main() {
	args := positional(os.Args[1:])
	lang := langArg(os.Args[1:])
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1068 1.0.0")
	case "demo":
		s, err := Assess(DemoLines())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "assess", "avaliar", "evaluar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1068 assess exemplo/linhas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req assessRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Assess(req.Lines)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoLines())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | assess <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
