package web

// Implements: SPEC-014

import (
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/adr"
)

func (s *Server) handleADRGraph(w http.ResponseWriter, r *http.Request) {
	adrs, err := adr.LoadDir(filepath.Join(s.root, s.cfg.ADRDir))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	edges := adr.BuildGraph(adrs)

	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(renderADRGraphSVG(adrs, edges)))
}

func renderADRGraphSVG(adrs []adr.ADR, edges []adr.Edge) string {
	if len(adrs) == 0 {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="50"><text x="10" y="30" font-family="sans-serif" font-size="14">No ADRs found</text></svg>`
	}

	const (
		nodeW    = 180
		nodeH    = 40
		colGap   = 60
		rowGap   = 30
		padX     = 40
		padY     = 40
		perRow   = 5
	)

	numMap := map[int]int{}
	for i, a := range adrs {
		numMap[a.Number] = i
	}

	type pos struct{ x, y float64 }
	positions := make([]pos, len(adrs))
	for i := range adrs {
		col := i % perRow
		row := i / perRow
		positions[i] = pos{
			x: float64(padX + col*(nodeW+colGap)),
			y: float64(padY + row*(nodeH+rowGap)),
		}
	}

	maxCol := min(len(adrs), perRow)
	rows := (len(adrs) + perRow - 1) / perRow
	svgW := padX*2 + maxCol*(nodeW+colGap) - colGap
	svgH := padY*2 + rows*(nodeH+rowGap) - rowGap

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, svgW, svgH, svgW, svgH)
	sb.WriteString(`<style>`)
	sb.WriteString(`.node rect { stroke: #666; stroke-width: 1.5; rx: 6; }`)
	sb.WriteString(`.accepted rect { fill: #d4edda; }`)
	sb.WriteString(`.proposed rect { fill: #fff3cd; }`)
	sb.WriteString(`.superseded rect { fill: #e2e3e5; }`)
	sb.WriteString(`.deprecated rect { fill: #f8d7da; }`)
	sb.WriteString(`.node text { font-family: sans-serif; font-size: 11px; fill: #333; }`)
	sb.WriteString(`.edge { fill: none; stroke-width: 1.5; }`)
	sb.WriteString(`.depends-on { stroke: #007bff; }`)
	sb.WriteString(`.supersedes { stroke: #dc3545; stroke-dasharray: 6 3; }`)
	sb.WriteString(`.see-also { stroke: #6c757d; stroke-dasharray: 3 3; }`)
	sb.WriteString(`.edge-label { font-family: sans-serif; font-size: 9px; fill: #666; }`)
	sb.WriteString(`</style>`)

	sb.WriteString(`<defs>`)
	sb.WriteString(`<marker id="arrow" viewBox="0 0 10 6" refX="10" refY="3" markerWidth="8" markerHeight="6" orient="auto"><path d="M0,0 L10,3 L0,6 Z" fill="#666"/></marker>`)
	sb.WriteString(`</defs>`)

	for _, e := range edges {
		fromIdx, ok1 := numMap[e.From]
		toIdx, ok2 := numMap[e.To]
		if !ok1 || !ok2 {
			continue
		}
		fp := positions[fromIdx]
		tp := positions[toIdx]

		fx := fp.x + nodeW/2
		fy := fp.y + nodeH/2
		tx := tp.x + nodeW/2
		ty := tp.y + nodeH/2

		dx := tx - fx
		dy := ty - fy
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist == 0 {
			continue
		}

		fx += dx / dist * nodeW / 2
		fy += dy / dist * nodeH / 2
		tx -= dx / dist * nodeW / 2
		ty -= dy / dist * nodeH / 2

		mx := (fx + tx) / 2
		my := (fy + ty) / 2

		fmt.Fprintf(&sb, `<line class="edge %s" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" marker-end="url(#arrow)"/>`,
			e.Relation, fx, fy, tx, ty)
		fmt.Fprintf(&sb, `<text class="edge-label" x="%.0f" y="%.0f" text-anchor="middle">%s</text>`,
			mx, my-4, e.Relation)
	}

	for i, a := range adrs {
		p := positions[i]
		class := "proposed"
		switch {
		case strings.HasPrefix(a.Status, "Accepted"):
			class = "accepted"
		case strings.HasPrefix(a.Status, "Superseded"):
			class = "superseded"
		case strings.HasPrefix(a.Status, "Deprecated"):
			class = "deprecated"
		}

		title := a.Title
		if len(title) > 20 {
			title = title[:17] + "..."
		}

		fmt.Fprintf(&sb, `<g class="node %s" transform="translate(%.0f,%.0f)">`, class, p.x, p.y)
		fmt.Fprintf(&sb, `<rect width="%d" height="%d"/>`, nodeW, nodeH)
		fmt.Fprintf(&sb, `<text x="8" y="16" font-weight="bold">ADR-%04d</text>`, a.Number)
		fmt.Fprintf(&sb, `<text x="8" y="32">%s</text>`, escapeXML(title))
		sb.WriteString(`</g>`)
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}

func escapeXML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}
