package main

import (
	"fmt"
	"sort"
	"strings"
)

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// ChartSVG renders overall risk per line, deterministic byte-for-byte.
func ChartSVG(lines []Line) string {
	s, _ := Assess(lines)
	rs := append([]LineReport(nil), s.Ranking...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].Risk > rs[j].Risk })
	colors := map[string]string{"low": "#22c55e", "moderate": "#facc15", "high": "#ff9f43", "critical": "#ef4444"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 500" role="img" aria-label="Overall risk by line">` + "\n")
	b.WriteString(`<rect width="880" height="500" fill="#140d06"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff3e6">ARA 1068 — Overall risk by line (0–10)</text>` + "\n")
	// threshold lines: scale 0..10 -> x 280..800
	for _, th := range []struct {
		v float64
		l string
	}{{3, "moderate 3"}, {5.5, "high 5.5"}, {7.5, "critical 7.5"}} {
		x := 280 + th.v/10*520
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="440" stroke="#ff9f43" stroke-dasharray="5 5" opacity="0.6"/><text x="%.1f" y="466" font-family="monospace" font-size="13" fill="#ffcf9e">%s</text>`+"\n", x, x, x-34, th.l))
	}
	for i, r := range rs {
		y := 86 + i*58
		w := r.Risk / 10 * 520
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#ffe4c7">%s</text>`, y+22, xmlEscape(r.Line)))
		b.WriteString(fmt.Sprintf(`<rect x="280" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, y, w, colors[r.Level]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.2f %s</text>`+"\n", 292+w, y+22, r.Risk, r.Level))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
