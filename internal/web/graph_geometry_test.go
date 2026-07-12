package web

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/adr"
)

// The graph layout is fully determined by the constants in renderADRGraphSVG:
//
//	nodeW=180 nodeH=40 colGap=60 rowGap=30 padX=40 padY=40 perRow=5
//	x(i) = padX + (i%perRow)*(nodeW+colGap) = 40 + col*240
//	y(i) = padY + (i/perRow)*(nodeH+rowGap) = 40 + row*70
//	svgW = padX*2 + maxCol*(nodeW+colGap) - colGap
//	svgH = padY*2 + rows*(nodeH+rowGap)   - rowGap
//
// The existing tests only grep for labels and CSS classes, which leaves every
// one of these expressions free to be mutated. These pin the actual numbers.

func numberedADRs(n int) []adr.ADR {
	out := make([]adr.ADR, n)
	for i := range out {
		out[i] = adr.ADR{Number: i + 1, Title: fmt.Sprintf("T%d", i+1), Status: "Accepted"}
	}
	return out
}

// Verifies: DES-015
//
// Nodes are laid out row-major, 5 per row: column advances by nodeW+colGap
// and the row wraps to the next y band.
func TestRenderADRGraphSVG_nodePositions(t *testing.T) {
	t.Parallel()
	svg := renderADRGraphSVG(numberedADRs(7), nil)

	mustContain(
		t, svg,
		`<g class="node accepted" transform="translate(40,40)">`,   // i=0 col0 row0
		`<g class="node accepted" transform="translate(280,40)">`,  // i=1 col1
		`<g class="node accepted" transform="translate(1000,40)">`, // i=4 col4 (last of row 0)
		`<g class="node accepted" transform="translate(40,110)">`,  // i=5 wraps to row 1
		`<g class="node accepted" transform="translate(280,110)">`, // i=6
		`<rect width="180" height="40"/>`,                          // node box
		`<text x="8" y="16" font-weight="bold">ADR-0001</text>`,    // zero-padded number
		`<text x="8" y="16" font-weight="bold">ADR-0007</text>`,
	)
}

// Verifies: DES-015
//
// The canvas is sized from the occupied columns and rows, with the trailing
// gap trimmed off each axis.
func TestRenderADRGraphSVG_canvasSize(t *testing.T) {
	t.Parallel()

	// 2 ADRs: maxCol=2, rows=1
	//   svgW = 80 + 2*240 - 60 = 500
	//   svgH = 80 + 1*70  - 30 = 120
	two := renderADRGraphSVG(numberedADRs(2), nil)
	mustContain(t, two, `width="500" height="120" viewBox="0 0 500 120"`)

	// 7 ADRs: maxCol=5 (capped by perRow), rows=2
	//   svgW = 80 + 5*240 - 60 = 1220
	//   svgH = 80 + 2*70  - 30 = 190
	seven := renderADRGraphSVG(numberedADRs(7), nil)
	mustContain(t, seven, `width="1220" height="190" viewBox="0 0 1220 190"`)

	// A single ADR still leaves room for one node: 80 + 240 - 60 = 260.
	one := renderADRGraphSVG(numberedADRs(1), nil)
	mustContain(t, one, `width="260" height="120" viewBox="0 0 260 120"`)

	// Exactly perRow ADRs is the discriminating case for the row ceiling:
	// rows = (5 + 5 - 1)/5 = 1, so the canvas is one band tall. Getting the
	// ceiling wrong (+1 instead of -1) gives (5+6)/5 = 2 and a 190-tall
	// canvas. n=7 hides the fault, since (7+4)/5 and (7+6)/5 both floor to 2.
	five := renderADRGraphSVG(numberedADRs(5), nil)
	mustContain(t, five, `width="1220" height="120" viewBox="0 0 1220 120"`)
}

// Verifies: DES-015
//
// An edge runs centre-to-centre, pulled back to each node's boundary along
// the connecting unit vector. For two horizontally adjacent nodes the centres
// are (130,60) and (370,60); pulling back by nodeW/2 = 90 gives x1=220,
// x2=280, and the label sits at the midpoint, 4px above the line.
func TestRenderADRGraphSVG_edgeEndpoints(t *testing.T) {
	t.Parallel()
	svg := renderADRGraphSVG(numberedADRs(2), []adr.Edge{
		{From: 1, To: 2, Relation: "depends-on"},
	})

	mustContain(
		t, svg,
		`<line class="edge depends-on" x1="220" y1="60" x2="280" y2="60" marker-end="url(#arrow)"/>`,
		`<text class="edge-label" x="250" y="56" text-anchor="middle">depends-on</text>`,
	)
}

// Verifies: DES-015
//
// A vertical edge (node 0 to node 5, directly below it) is pulled back by
// nodeH/2 = 20 instead: centres (130,60) and (130,130) become y1=80, y2=110.
func TestRenderADRGraphSVG_verticalEdge(t *testing.T) {
	t.Parallel()
	svg := renderADRGraphSVG(numberedADRs(6), []adr.Edge{
		{From: 1, To: 6, Relation: "supersedes"},
	})

	mustContain(
		t, svg,
		`<line class="edge supersedes" x1="130" y1="80" x2="130" y2="110" marker-end="url(#arrow)"/>`,
		`<text class="edge-label" x="130" y="91" text-anchor="middle">supersedes</text>`,
	)
}

// Verifies: DES-015
//
// Edges referencing an ADR that is not in the set are skipped, and a
// self-edge (zero distance) cannot divide by zero.
func TestRenderADRGraphSVG_degenerateEdges(t *testing.T) {
	t.Parallel()
	svg := renderADRGraphSVG(numberedADRs(2), []adr.Edge{
		{From: 1, To: 99, Relation: "depends-on"}, // unknown target
		{From: 99, To: 2, Relation: "depends-on"}, // unknown source
		{From: 1, To: 1, Relation: "see-also"},    // self-edge: dist == 0
	})

	if strings.Contains(svg, `class="edge`) {
		t.Errorf("no edge should be drawn, got: %s", svg)
	}
	if strings.Contains(svg, "NaN") {
		t.Error("self-edge produced NaN coordinates")
	}
}

// Verifies: DES-015
//
// Titles longer than 20 characters are cut at 17 and ellipsised; a title of
// exactly 20 is left alone.
func TestRenderADRGraphSVG_titleTruncationBoundary(t *testing.T) {
	t.Parallel()
	exactly20 := "12345678901234567890"
	twentyOne := "123456789012345678901"

	svg := renderADRGraphSVG([]adr.ADR{
		{Number: 1, Title: exactly20, Status: "Accepted"},
		{Number: 2, Title: twentyOne, Status: "Accepted"},
	}, nil)

	mustContain(
		t, svg,
		`<text x="8" y="32">`+exactly20+`</text>`,        // untouched at the boundary
		`<text x="8" y="32">12345678901234567...</text>`, // 17 chars + ellipsis
	)
}

// Verifies: DES-015
func TestEscapeXML(t *testing.T) {
	t.Parallel()
	got := escapeXML(`a & b < c > d "e"`)
	want := `a &amp; b &lt; c &gt; d &quot;e&quot;`
	if got != want {
		t.Errorf("escapeXML = %q, want %q", got, want)
	}
}
