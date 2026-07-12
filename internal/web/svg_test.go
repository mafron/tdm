package web

import (
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/snapshot"
)

// Verifies: DES-015
func TestRenderADRGraphSVG_empty(t *testing.T) {
	t.Parallel()
	svg := renderADRGraphSVG(nil, nil)
	if !strings.Contains(svg, "No ADRs found") {
		t.Errorf("want empty-state stub, got: %s", svg)
	}
}

// Verifies: DES-015
func TestRenderADRGraphSVG_nodesAndStatusClasses(t *testing.T) {
	t.Parallel()
	adrs := []adr.ADR{
		{Number: 1, Title: "First", Status: "Accepted"},
		{Number: 2, Title: "Second", Status: "Proposed"},
		{Number: 3, Title: "Third", Status: "Superseded by ADR-0004"},
		{Number: 4, Title: "Fourth", Status: "Deprecated"},
	}
	svg := renderADRGraphSVG(adrs, nil)
	for _, want := range []string{
		"ADR-0001", "ADR-0002", "ADR-0003", "ADR-0004",
		`class="node accepted"`, `class="node proposed"`,
		`class="node superseded"`, `class="node deprecated"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("want %q in SVG", want)
		}
	}
}

// Verifies: DES-015
func TestRenderADRGraphSVG_edges(t *testing.T) {
	t.Parallel()
	adrs := []adr.ADR{
		{Number: 1, Title: "First", Status: "Accepted"},
		{Number: 2, Title: "Second", Status: "Proposed", DependsOn: []string{"ADR-0001"}},
	}
	edges := adr.BuildGraph(adrs)
	if len(edges) == 0 {
		t.Fatal("fixture must produce at least one edge")
	}
	svg := renderADRGraphSVG(adrs, edges)
	if !strings.Contains(svg, `class="edge depends-on"`) {
		t.Errorf("want depends-on edge line in SVG, got: %s", svg)
	}
	if !strings.Contains(svg, `class="edge-label"`) {
		t.Error("want edge relation label in SVG")
	}
}

// Verifies: DES-015
func TestRenderADRGraphSVG_titleTruncationAndEscape(t *testing.T) {
	t.Parallel()
	adrs := []adr.ADR{
		{Number: 1, Title: "A very long decision title that overflows", Status: "Accepted"},
		{Number: 2, Title: `<angle> & "quote"`, Status: "Accepted"},
	}
	svg := renderADRGraphSVG(adrs, nil)
	if !strings.Contains(svg, "A very long decis...") {
		t.Errorf("want >20 char title truncated to 17+ellipsis, got: %s", svg)
	}
	if strings.Contains(svg, "<angle>") {
		t.Error("raw XML metacharacters must be escaped")
	}
	if !strings.Contains(svg, `&lt;angle&gt; &amp; &quot;quote&quot;`) {
		t.Errorf("want escaped title text in SVG, got: %s", svg)
	}
}

// Verifies: DES-017
func TestRenderMetricsChartSVG_empty(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(nil)
	if !strings.Contains(svg, "No snapshots yet") {
		t.Errorf("want empty-state stub, got: %s", svg)
	}
}

func chartSnapshot(ts string, covered, active, impl, specs, tested, testable, violations int) snapshot.Snapshot {
	return snapshot.Snapshot{
		Timestamp: ts, CoveredReqs: covered, ActiveReqCount: active,
		ImplSpecs: impl, SpecCount: specs, TestedSpecs: tested,
		TestableSpecs: testable, ViolationCount: violations,
	}
}

// Verifies: DES-017
func TestRenderMetricsChartSVG_seriesAndLegend(t *testing.T) {
	t.Parallel()
	snaps := []snapshot.Snapshot{
		chartSnapshot("2026-07-01T10:00:00Z", 5, 10, 8, 10, 9, 10, 4),
		chartSnapshot("2026-07-02T10:00:00Z", 10, 10, 10, 10, 10, 10, 0),
	}
	svg := renderMetricsChartSVG(snaps)
	for _, want := range []string{
		"Project Health Trend",
		"Req Coverage %", "Impl Rate %", "Test Coverage %",
		"Violations (max=4)", // violations normalized against the max
		`class="grid"`, `class="line"`, `class="dot"`,
		"2026-07-01", "2026-07-02", // timestamps truncated to date
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("want %q in SVG", want)
		}
	}
	if strings.Contains(svg, "2026-07-01T10") {
		t.Error("timestamp labels must be truncated to 10 chars")
	}
	// Four series: four path elements.
	if got := strings.Count(svg, `<path class="line"`); got != 4 {
		t.Errorf("path count = %d, want 4 series", got)
	}
}

// Verifies: DES-017
func TestRenderMetricsChartSVG_singleSnapshot(t *testing.T) {
	t.Parallel()
	// n == 1 takes the xStep = plotW branch; the chart must still render.
	svg := renderMetricsChartSVG([]snapshot.Snapshot{
		chartSnapshot("2026-07-01T10:00:00Z", 1, 2, 1, 2, 1, 2, 0),
	})
	if !strings.Contains(svg, `<path class="line"`) || !strings.Contains(svg, "2026-07-01") {
		t.Errorf("single snapshot must render lines and its label, got: %s", svg)
	}
}

// Verifies: DES-017
func TestRenderMetricsChartSVG_labelThinning(t *testing.T) {
	t.Parallel()
	// 25 snapshots with maxLabels=10 -> labelStep 3: only every 3rd label
	// (plus the last) appears.
	var snaps []snapshot.Snapshot
	for i := 0; i < 25; i++ {
		snaps = append(snaps, chartSnapshot(
			"2026-06-"+string(rune('0'+i/10))+string(rune('0'+i%10))+"T00:00:00Z",
			i, 25, i, 25, i, 25, 0,
		))
	}
	svg := renderMetricsChartSVG(snaps)
	if strings.Contains(svg, ">2026-06-01<") {
		t.Error("label for index 1 must be thinned out (labelStep 3)")
	}
	for _, want := range []string{">2026-06-00<", ">2026-06-03<", ">2026-06-24<"} {
		if !strings.Contains(svg, want) {
			t.Errorf("want kept label %q", want)
		}
	}
}

// Verifies: DES-017
func TestPctVal(t *testing.T) {
	t.Parallel()
	cases := []struct {
		n, d int
		want float64
	}{
		{1, 2, 50},
		{2, 3, 67}, // rounded
		{0, 5, 0},
		{7, 0, 100}, // zero denominator convention
	}
	for _, c := range cases {
		if got := pctVal(c.n, c.d); got != c.want {
			t.Errorf("pctVal(%d,%d) = %v, want %v", c.n, c.d, got, c.want)
		}
	}
}
