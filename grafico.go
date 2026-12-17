package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the demo power curve. Deterministic byte for byte.
func GraficoSVG() string {
	r, _ := Simulate(DemoScenario())
	const w, h, pad = 720, 360, 56
	maxP := r.Scenario.RatedKW
	var pts []string
	for _, p := range r.Curve {
		x := pad + (w-2*pad)*p.WindMS/25
		y := h - pad - (h-2*pad)*p.PowerKW/maxP
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h))
	b.WriteString(`<rect width="100%" height="100%" fill="#120a24"/>` + "\n")
	b.WriteString(`<text x="56" y="34" fill="#e9e4ff" font-family="sans-serif" font-size="19" font-weight="bold">ARA 1044 — Power curve (demo turbine, 2000 kW, rotor 82 m)</text>` + "\n")
	for _, v := range []float64{0, 5, 10, 15, 20, 25} {
		x := pad + (w-2*pad)*v/25
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#3b2a63"/><text x="%.1f" y="%d" fill="#b7a8e8" font-family="sans-serif" font-size="12" text-anchor="middle">%.0f m/s</text>`+"\n", x, pad, x, h-pad, x, h-pad+20, v))
	}
	b.WriteString(fmt.Sprintf(`<polyline fill="none" stroke="#a78bfa" stroke-width="3" points="%s"/>`+"\n", strings.Join(pts, " ")))
	dx := pad + (w-2*pad)*r.Scenario.WindMS/25
	dy := h - pad - (h-2*pad)*r.PowerKW/maxP
	b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="6" fill="#f0abfc"/><text x="%.1f" y="%.1f" fill="#f5d0fe" font-family="sans-serif" font-size="14">demo: 8.5 m/s → %.0f kW</text>`+"\n", dx, dy, dx+12, dy-10, r.PowerKW))
	b.WriteString("</svg>\n")
	return b.String()
}
