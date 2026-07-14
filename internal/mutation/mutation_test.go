package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Real gremlins v0.5.0 output excerpt (package-relative paths).
const report = `Starting...
Gathering coverage... done in 406.208268ms
      KILLED CONDITIONALS_NEGATION at byid.go:32:18
       LIVED CONDITIONALS_BOUNDARY at byid.go:106:63
      KILLED CONDITIONALS_NEGATION at byid.go:106:63
       LIVED CONDITIONALS_BOUNDARY at coverage.go:112:16
      TIMED OUT ARITHMETIC_BASE at coverage.go:28:52

Mutation testing completed in 16 seconds 947 milliseconds
Killed: 41, Lived: 4, Not covered: 0
Timed out: 0, Not viable: 0, Skipped: 0
Test efficacy: 91.11%
`

// Verifies: SPEC-050
func TestParseReport(t *testing.T) {
	mutants, err := ParseReport(strings.NewReader(report))
	if err != nil {
		t.Fatalf("ParseReport: %v", err)
	}
	if len(mutants) != 2 {
		t.Fatalf("want 2 lived mutants, got %d: %+v", len(mutants), mutants)
	}
	want := Mutant{Type: "CONDITIONALS_BOUNDARY", File: "byid.go", Line: 106}
	if mutants[0] != want {
		t.Errorf("mutants[0] = %+v, want %+v", mutants[0], want)
	}
	if mutants[1].File != "coverage.go" || mutants[1].Line != 112 {
		t.Errorf("mutants[1] = %+v, want coverage.go:112", mutants[1])
	}
}

// Verifies: SPEC-050
func TestParseReport_noLived(t *testing.T) {
	mutants, err := ParseReport(strings.NewReader("      KILLED CONDITIONALS_NEGATION at a.go:1:2\n"))
	if err != nil {
		t.Fatalf("ParseReport: %v", err)
	}
	if len(mutants) != 0 {
		t.Errorf("want no lived mutants, got %+v", mutants)
	}
}

// Verifies: SPEC-050
func TestDiff(t *testing.T) {
	lived := []Mutant{
		{Type: "CONDITIONALS_BOUNDARY", File: "byid.go", Line: 106},
		{Type: "CONDITIONALS_BOUNDARY", File: "coverage.go", Line: 112},
	}
	base := Baseline{Accepted: []BaselineEntry{
		// Baseline paths are repo-relative; reports are package-relative.
		{File: "internal/coverage/byid.go", Line: 106, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
		{File: "internal/coverage/gone.go", Line: 9, Type: "ARITHMETIC_BASE", Reason: "stale"},
	}}
	d := Diff(lived, base)
	if len(d.New) != 1 || d.New[0].File != "coverage.go" {
		t.Errorf("want coverage.go:112 as new, got %+v", d.New)
	}
	if len(d.Known) != 1 || d.Known[0].File != "byid.go" {
		t.Errorf("want byid.go:106 as known, got %+v", d.Known)
	}
	if len(d.Stale) != 1 || d.Stale[0].File != "internal/coverage/gone.go" {
		t.Errorf("want gone.go entry as stale, got %+v", d.Stale)
	}
}

// Verifies: SPEC-050
//
// When a report path equals a baseline path exactly, the suffix branch of
// the match is false ("a.go" is not a suffix of "/a.go"), so classification
// rests solely on the e.File == m.File equality.
func TestDiff_exactFileMatch(t *testing.T) {
	lived := []Mutant{{Type: "CONDITIONALS_BOUNDARY", File: "a.go", Line: 5}}
	base := Baseline{Accepted: []BaselineEntry{
		{File: "a.go", Line: 5, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
	}}
	d := Diff(lived, base)
	if len(d.Known) != 1 || len(d.New) != 0 {
		t.Errorf("exact file match must be known, got New=%+v Known=%+v", d.New, d.Known)
	}
}

// Verifies: SPEC-050
func TestDiff_typeAndLineMustMatch(t *testing.T) {
	lived := []Mutant{{Type: "CONDITIONALS_NEGATION", File: "byid.go", Line: 106}}
	base := Baseline{Accepted: []BaselineEntry{
		{File: "internal/coverage/byid.go", Line: 106, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
	}}
	d := Diff(lived, base)
	if len(d.New) != 1 || len(d.Known) != 0 {
		t.Errorf("different mutant type on the same line must be new, got %+v", d)
	}
}

// Verifies: SPEC-065
//
// gremlins reports a package-relative path (often a bare basename), so a
// basename that suffix-matches TWO distinct baseline files at the same
// Type+Line is ambiguous: the diff cannot prove the lived mutant is one of
// the accepted ones. It must fail closed and classify the mutant New — the
// false-negative this guard exists to prevent (REQ-N-006's inverse facet).
func TestDiff_ambiguousBasenameCollisionIsNew(t *testing.T) {
	lived := []Mutant{{Type: "CONDITIONALS_BOUNDARY", File: "handlers.go", Line: 10}}
	base := Baseline{Accepted: []BaselineEntry{
		{File: "internal/web/handlers.go", Line: 10, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
		{File: "internal/webapi/handlers.go", Line: 10, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
	}}
	d := Diff(lived, base)
	if len(d.New) != 1 || len(d.Known) != 0 {
		t.Errorf("colliding basename must be New (fail closed), got New=%+v Known=%+v", d.New, d.Known)
	}
}

// Verifies: SPEC-065
//
// A basename that suffix-matches exactly one distinct baseline file is
// unambiguous and stays Known, even when another baseline file shares the
// basename but differs in line (so it is not a candidate).
func TestDiff_uniqueSuffixMatchIsKnown(t *testing.T) {
	lived := []Mutant{{Type: "CONDITIONALS_BOUNDARY", File: "handlers.go", Line: 10}}
	base := Baseline{Accepted: []BaselineEntry{
		{File: "internal/web/handlers.go", Line: 10, Type: "CONDITIONALS_BOUNDARY", Reason: "equivalent"},
		{File: "internal/webapi/handlers.go", Line: 20, Type: "CONDITIONALS_BOUNDARY", Reason: "different line"},
	}}
	d := Diff(lived, base)
	if len(d.Known) != 1 || len(d.New) != 0 {
		t.Errorf("unique suffix match must be Known, got New=%+v Known=%+v", d.New, d.Known)
	}
}

// Verifies: SPEC-065
//
// An exact path match is always unambiguous and stays Known, even when a
// second baseline file collides on the basename at the same Type+Line.
func TestDiff_exactMatchWinsOverCollision(t *testing.T) {
	lived := []Mutant{{Type: "CONDITIONALS_BOUNDARY", File: "handlers.go", Line: 10}}
	base := Baseline{Accepted: []BaselineEntry{
		{File: "handlers.go", Line: 10, Type: "CONDITIONALS_BOUNDARY", Reason: "exact"},
		{File: "internal/web/handlers.go", Line: 10, Type: "CONDITIONALS_BOUNDARY", Reason: "suffix collision"},
	}}
	d := Diff(lived, base)
	if len(d.Known) != 1 || len(d.New) != 0 {
		t.Errorf("exact match must be Known despite a basename collision, got New=%+v Known=%+v", d.New, d.Known)
	}
}

// Verifies: SPEC-050
func TestLoadBaseline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mutation-baseline.yaml")
	_ = os.WriteFile(path, []byte(`
accepted:
  - file: internal/coverage/byid.go
    line: 106
    type: CONDITIONALS_BOUNDARY
    reason: sort comparator boundary over distinct keys
`), 0o600)

	base, err := LoadBaseline(path)
	if err != nil {
		t.Fatalf("LoadBaseline: %v", err)
	}
	if len(base.Accepted) != 1 || base.Accepted[0].Line != 106 || base.Accepted[0].Reason == "" {
		t.Errorf("unexpected baseline: %+v", base)
	}
}

// Verifies: SPEC-050
func TestLoadBaseline_missingReason(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mutation-baseline.yaml")
	_ = os.WriteFile(path, []byte(`
accepted:
  - file: internal/coverage/byid.go
    line: 106
    type: CONDITIONALS_BOUNDARY
`), 0o600)

	if _, err := LoadBaseline(path); err == nil {
		t.Error("want error for baseline entry without reason (ADR-0014 mandatory)")
	}
}
