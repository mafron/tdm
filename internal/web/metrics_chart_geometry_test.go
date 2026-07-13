package web

import (
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/snapshot"
)

// The chart geometry is fully determined by the constants in
// renderMetricsChartSVG:
//
//	chartW=720 chartH=320 padL=50 padR=20 padT=30 padB=60
//	plotW = 720-50-20 = 650   plotH = 320-30-60 = 230
//	x(i)  = padL + i*xStep    y(v)  = padT + plotH*(1 - v/100)
//
// With two snapshots xStep = plotW/(n-1) = 650, so the points land on
// x=50 and x=700, and v=0/50/100 map to y=260/145/30. Asserting those exact
// values pins every coordinate expression; a smoke test that only greps for
// "<svg" leaves all of them free to be mutated.

func twoSnapshots() []snapshot.Snapshot {
	return []snapshot.Snapshot{
		{
			Timestamp:      "2026-07-01T00:00:00Z",
			ActiveReqCount: 10, CoveredReqs: 0, // reqCov   = 0
			SpecCount: 10, ImplSpecs: 5, //         implRate = 50
			TestableSpecs: 10, TestedSpecs: 10, //  testCov  = 100
			ViolationCount: 0, //                   violNorm = 0
		},
		{
			Timestamp:      "2026-07-02T00:00:00Z",
			ActiveReqCount: 10, CoveredReqs: 10, // reqCov   = 100
			SpecCount: 10, ImplSpecs: 10, //         implRate = 100
			TestableSpecs: 10, TestedSpecs: 0, //    testCov  = 0
			ViolationCount: 4, //                    violNorm = 100 (max=4)
		},
	}
}

func mustContain(t *testing.T, svg string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(svg, w) {
			t.Errorf("missing from SVG:\n  %s", w)
		}
	}
}

// Verifies: DES-017
//
// Each series' polyline lands on the exact plotted coordinates, so the
// x-step, the y-scale, and the value-to-percentage mapping are all pinned.
func TestRenderMetricsChartSVG_seriesPaths(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(twoSnapshots())

	mustContain(
		t, svg,
		// Req Coverage: 0 -> 100
		`<path class="line" d="M50.0,260.0 L700.0,30.0" stroke="#28a745"/>`,
		// Impl Rate: 50 -> 100
		`<path class="line" d="M50.0,145.0 L700.0,30.0" stroke="#007bff"/>`,
		// Test Coverage: 100 -> 0
		`<path class="line" d="M50.0,30.0 L700.0,260.0" stroke="#6f42c1"/>`,
		// Violations normalised against max=4: 0 -> 100
		`<path class="line" d="M50.0,260.0 L700.0,30.0" stroke="#dc3545"/>`,
	)
}

// Verifies: DES-017
//
// Dots sit on the same coordinates as the polyline vertices.
func TestRenderMetricsChartSVG_dots(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(twoSnapshots())

	mustContain(
		t, svg,
		`<circle class="dot" cx="50.0" cy="260.0" fill="#28a745"/>`,
		`<circle class="dot" cx="700.0" cy="30.0" fill="#28a745"/>`,
		`<circle class="dot" cx="50.0" cy="145.0" fill="#007bff"/>`,
		`<circle class="dot" cx="50.0" cy="30.0" fill="#6f42c1"/>`,
		`<circle class="dot" cx="700.0" cy="260.0" fill="#6f42c1"/>`,
	)
}

// Verifies: DES-017
//
// Axes, gridlines and their labels are placed from the padding constants.
// Only the gridlines whose y is exact (0/50/100%) are asserted; 25% and 75%
// land on .5 and would depend on the formatter's rounding mode.
func TestRenderMetricsChartSVG_axesAndGrid(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(twoSnapshots())

	mustContain(
		t, svg,
		// y-axis: padL, padT -> padL, chartH-padB
		`<line class="axis" x1="50" y1="30" x2="50" y2="260"/>`,
		// x-axis: padL, chartH-padB -> chartW-padR, chartH-padB
		`<line class="axis" x1="50" y1="260" x2="700" y2="260"/>`,
		// gridlines span padL .. chartW-padR
		`<line class="grid" x1="50" y1="260" x2="700" y2="260"/>`,
		`<line class="grid" x1="50" y1="145" x2="700" y2="145"/>`,
		`<line class="grid" x1="50" y1="30" x2="700" y2="30"/>`,
		// labels sit at padL-5, y+4, right-aligned
		`<text class="label" x="45" y="264" text-anchor="end">0%</text>`,
		`<text class="label" x="45" y="149" text-anchor="end">50%</text>`,
		`<text class="label" x="45" y="34" text-anchor="end">100%</text>`,
		// title is centred on chartW/2
		`<text class="title" x="360" y="18" text-anchor="middle">Project Health Trend</text>`,
	)
}

// Verifies: DES-017
//
// X labels are the first 10 characters of the timestamp, placed on the
// point's x and rotated about that same point.
func TestRenderMetricsChartSVG_xLabels(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(twoSnapshots())

	mustContain(
		t, svg,
		`<text class="label" x="50" y="275" text-anchor="middle" transform="rotate(-30 50 275)">2026-07-01</text>`,
		`<text class="label" x="700" y="275" text-anchor="middle" transform="rotate(-30 700 275)">2026-07-02</text>`,
	)
}

// Verifies: DES-017
//
// The legend advances by len(name)*6 + 30 per entry, and the Violations entry
// carries the normalisation maximum.
func TestRenderMetricsChartSVG_legend(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG(twoSnapshots())

	// legendY = chartH-12 = 308; rects sit at legendY-10 = 298.
	// x advances: 50 -> 50+len("Req Coverage %")*6+30 = 164
	//                -> 164+len("Impl Rate %")*6+30    = 260
	//                -> 260+len("Test Coverage %")*6+30 = 380
	mustContain(
		t, svg,
		`<rect x="50" y="298" width="12" height="12" fill="#28a745" rx="2"/>`,
		`<rect x="164" y="298" width="12" height="12" fill="#007bff" rx="2"/>`,
		`<rect x="260" y="298" width="12" height="12" fill="#6f42c1" rx="2"/>`,
		`<rect x="380" y="298" width="12" height="12" fill="#dc3545" rx="2"/>`,
		`<text class="legend" x="66" y="308">Req Coverage %</text>`,
		`<text class="legend" x="396" y="308">Violations (max=4)</text>`,
	)
}

// Verifies: DES-017
//
// A single snapshot cannot divide by n-1: the step falls back to the full
// plot width and the sole point sits on the y-axis.
func TestRenderMetricsChartSVG_singleSnapshotGeometry(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG([]snapshot.Snapshot{{
		Timestamp:      "2026-07-01T00:00:00Z",
		ActiveReqCount: 4, CoveredReqs: 2, // reqCov = 50
		SpecCount: 1, ImplSpecs: 1,
		TestableSpecs: 1, TestedSpecs: 1,
		ViolationCount: 0,
	}})

	mustContain(
		t, svg,
		`<path class="line" d="M50.0,145.0" stroke="#28a745"/>`,
		`<circle class="dot" cx="50.0" cy="145.0" fill="#28a745"/>`,
	)
}

// Verifies: DES-017
//
// With no violations the normalisation divisor is forced to 1, so the series
// is flat at zero rather than NaN.
func TestRenderMetricsChartSVG_zeroViolations(t *testing.T) {
	t.Parallel()
	svg := renderMetricsChartSVG([]snapshot.Snapshot{
		{Timestamp: "2026-07-01", ActiveReqCount: 1, CoveredReqs: 1, SpecCount: 1, ImplSpecs: 1, TestableSpecs: 1, TestedSpecs: 1},
		{Timestamp: "2026-07-02", ActiveReqCount: 1, CoveredReqs: 1, SpecCount: 1, ImplSpecs: 1, TestableSpecs: 1, TestedSpecs: 1},
	})

	// violNorm = 0/1*100 = 0 for both points -> flat at y(0) = 260.
	mustContain(t, svg, `<path class="line" d="M50.0,260.0 L700.0,260.0" stroke="#dc3545"/>`)
	if strings.Contains(svg, "NaN") {
		t.Error("SVG contains NaN")
	}
	// maxViolations was forced to 1, and that is what the legend reports.
	mustContain(t, svg, `Violations (max=1)`)
}

func flatSnapshots(n int) []snapshot.Snapshot {
	snaps := make([]snapshot.Snapshot, n)
	for i := range snaps {
		snaps[i] = snapshot.Snapshot{
			Timestamp:      "2026-07-01T00:00:00Z",
			ActiveReqCount: 1, CoveredReqs: 1,
			SpecCount: 1, ImplSpecs: 1,
			TestableSpecs: 1, TestedSpecs: 1,
		}
	}
	return snaps
}

// Verifies: DES-017
//
// The exact number of surviving x labels pins the thinning arithmetic:
// labelStep = ceil(n/maxLabels) = (n + maxLabels - 1) / maxLabels.
//
// n=20 is the discriminating case. The correct step is (20+9)/10 = 2, so the
// labels are i=0,2,..,18 plus the final i=19 — eleven of them. Getting the
// ceiling wrong (e.g. +1 instead of -1) gives a step of 3 and only eight, and
// dropping the "last index" escape hatch loses i=19, which is not a multiple
// of the step. n=25 hides both faults, because there (25+9)/10 and (25+11)/10
// both floor to 3 and the last index happens to be a multiple of it.
func TestRenderMetricsChartSVG_labelCount(t *testing.T) {
	t.Parallel()

	svg := renderMetricsChartSVG(flatSnapshots(20))
	if got := strings.Count(svg, `transform="rotate(-30`); got != 11 {
		t.Errorf("x-axis labels for n=20 = %d, want 11 (every 2nd, plus the last)", got)
	}

	// i = 0,3,..,24 -> 9; i=24 is both a multiple of 3 and the last index, so
	// it is not emitted twice.
	svg25 := renderMetricsChartSVG(flatSnapshots(25))
	if got := strings.Count(svg25, `transform="rotate(-30`); got != 9 {
		t.Errorf("x-axis labels for n=25 = %d, want 9", got)
	}

	// At exactly maxLabels every point keeps its label.
	svg10 := renderMetricsChartSVG(flatSnapshots(10))
	if got := strings.Count(svg10, `transform="rotate(-30`); got != 10 {
		t.Errorf("x-axis labels for n=10 = %d, want 10 (no thinning at the limit)", got)
	}
}

// Verifies: DES-017
//
// xStep divides the plot width by n-1. With three points the step is 650/2 =
// 325, which multiplication or an off-by-one in the divisor would not
// reproduce — unlike the two-point case, where n-1 == 1 hides both.
func TestRenderMetricsChartSVG_threePointStep(t *testing.T) {
	t.Parallel()
	snaps := []snapshot.Snapshot{
		{Timestamp: "2026-07-01", ActiveReqCount: 10, CoveredReqs: 0, SpecCount: 1, ImplSpecs: 1, TestableSpecs: 1, TestedSpecs: 1},
		{Timestamp: "2026-07-02", ActiveReqCount: 10, CoveredReqs: 0, SpecCount: 1, ImplSpecs: 1, TestableSpecs: 1, TestedSpecs: 1},
		{Timestamp: "2026-07-03", ActiveReqCount: 10, CoveredReqs: 0, SpecCount: 1, ImplSpecs: 1, TestableSpecs: 1, TestedSpecs: 1},
	}
	svg := renderMetricsChartSVG(snaps)

	// Req coverage is 0 throughout -> y = 260 for every point; x steps 50,
	// 375, 700.
	mustContain(t, svg, `<path class="line" d="M50.0,260.0 L375.0,260.0 L700.0,260.0" stroke="#28a745"/>`)
}
