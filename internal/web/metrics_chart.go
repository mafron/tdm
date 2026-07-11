package web

// Implements: SPEC-014

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/mafron/tdm/internal/snapshot"
)

func (s *Server) handleMetricsChart(w http.ResponseWriter, r *http.Request) {
	snapshots, err := snapshot.LoadAll(s.metricsFile)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(renderMetricsChartSVG(snapshots)))
}

func renderMetricsChartSVG(snapshots []snapshot.Snapshot) string {
	if len(snapshots) == 0 {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="80"><text x="10" y="40" font-family="sans-serif" font-size="14" fill="#666">No snapshots yet. Run tdm snapshot to record metrics.</text></svg>`
	}

	const (
		chartW = 720
		chartH = 320
		padL   = 50
		padR   = 20
		padT   = 30
		padB   = 60
	)

	plotW := float64(chartW - padL - padR)
	plotH := float64(chartH - padT - padB)
	n := len(snapshots)

	type series struct {
		name   string
		color  string
		values []float64
	}

	seriesList := []series{
		{name: "Req Coverage %", color: "#28a745"},
		{name: "Impl Rate %", color: "#007bff"},
		{name: "Test Coverage %", color: "#6f42c1"},
		{name: "Violations", color: "#dc3545"},
	}

	maxViolations := 0.0
	for _, s := range snapshots {
		if float64(s.ViolationCount) > maxViolations {
			maxViolations = float64(s.ViolationCount)
		}
	}
	if maxViolations == 0 {
		maxViolations = 1
	}

	for i, s := range snapshots {
		reqCov := pctVal(s.CoveredReqs, s.ActiveReqCount)
		implRate := pctVal(s.ImplSpecs, s.SpecCount)
		testCov := pctVal(s.TestedSpecs, s.TestableSpecs)
		violNorm := float64(s.ViolationCount) / maxViolations * 100

		for si := range seriesList {
			if seriesList[si].values == nil {
				seriesList[si].values = make([]float64, n)
			}
		}
		seriesList[0].values[i] = reqCov
		seriesList[1].values[i] = implRate
		seriesList[2].values[i] = testCov
		seriesList[3].values[i] = violNorm
	}

	xStep := plotW
	if n > 1 {
		xStep = plotW / float64(n-1)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, chartW, chartH, chartW, chartH)
	sb.WriteString(`<style>`)
	sb.WriteString(`.axis { stroke: #ccc; stroke-width: 1; }`)
	sb.WriteString(`.grid { stroke: #eee; stroke-width: 0.5; }`)
	sb.WriteString(`.label { font-family: sans-serif; font-size: 10px; fill: #666; }`)
	sb.WriteString(`.title { font-family: sans-serif; font-size: 13px; fill: #333; font-weight: bold; }`)
	sb.WriteString(`.legend { font-family: sans-serif; font-size: 10px; fill: #333; }`)
	sb.WriteString(`.line { fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }`)
	sb.WriteString(`.dot { r: 3; }`)
	sb.WriteString(`</style>`)

	fmt.Fprintf(&sb, `<text class="title" x="%d" y="18" text-anchor="middle">Project Health Trend</text>`, chartW/2)

	// Y-axis gridlines and labels (0%, 25%, 50%, 75%, 100%)
	for _, pct := range []int{0, 25, 50, 75, 100} {
		y := float64(padT) + plotH*(1-float64(pct)/100)
		fmt.Fprintf(&sb, `<line class="grid" x1="%d" y1="%.0f" x2="%d" y2="%.0f"/>`, padL, y, chartW-padR, y)
		fmt.Fprintf(&sb, `<text class="label" x="%d" y="%.0f" text-anchor="end">%d%%</text>`, padL-5, y+4, pct)
	}

	// Axes
	fmt.Fprintf(&sb, `<line class="axis" x1="%d" y1="%d" x2="%d" y2="%d"/>`, padL, padT, padL, chartH-padB)
	fmt.Fprintf(&sb, `<line class="axis" x1="%d" y1="%d" x2="%d" y2="%d"/>`, padL, chartH-padB, chartW-padR, chartH-padB)

	// X-axis labels (timestamps)
	maxLabels := 10
	labelStep := 1
	if n > maxLabels {
		labelStep = (n + maxLabels - 1) / maxLabels
	}
	for i, s := range snapshots {
		if i%labelStep != 0 && i != n-1 {
			continue
		}
		x := float64(padL) + float64(i)*xStep
		label := s.Timestamp
		if len(label) >= 10 {
			label = label[:10]
		}
		fmt.Fprintf(&sb, `<text class="label" x="%.0f" y="%d" text-anchor="middle" transform="rotate(-30 %.0f %d)">%s</text>`,
			x, chartH-padB+15, x, chartH-padB+15, escapeXML(label))
	}

	// Plot lines
	for _, ser := range seriesList {
		var path strings.Builder
		for i, v := range ser.values {
			x := float64(padL) + float64(i)*xStep
			y := float64(padT) + plotH*(1-v/100)
			if i == 0 {
				fmt.Fprintf(&path, "M%.1f,%.1f", x, y)
			} else {
				fmt.Fprintf(&path, " L%.1f,%.1f", x, y)
			}
		}
		fmt.Fprintf(&sb, `<path class="line" d="%s" stroke="%s"/>`, path.String(), ser.color)

		for i, v := range ser.values {
			x := float64(padL) + float64(i)*xStep
			y := float64(padT) + plotH*(1-v/100)
			fmt.Fprintf(&sb, `<circle class="dot" cx="%.1f" cy="%.1f" fill="%s"/>`, x, y, ser.color)
		}
	}

	// Legend
	legendY := chartH - 12
	legendX := padL
	for _, ser := range seriesList {
		name := ser.name
		if ser.name == "Violations" && maxViolations > 0 {
			name = fmt.Sprintf("Violations (max=%d)", int(maxViolations))
		}
		fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="12" height="12" fill="%s" rx="2"/>`, legendX, legendY-10, ser.color)
		fmt.Fprintf(&sb, `<text class="legend" x="%d" y="%d">%s</text>`, legendX+16, legendY, escapeXML(name))
		legendX += len(name)*6 + 30
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}

func pctVal(n, d int) float64 {
	if d == 0 {
		return 100
	}
	return math.Round(float64(n) / float64(d) * 100)
}
