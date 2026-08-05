package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/mafron/tdm/internal/config"
)

// The dashboard counters are only ever rendered, never asserted, so every
// `x++` and every status predicate behind them can be mutated freely. This
// fixture gives each counter a distinct, hand-checkable value:
//
//	requirements: 3 active (2 of them covered by a spec) + 1 deferred + 1 planned
//	specs:        5 total, 3 implemented, 4 verify=test, 2 of those tested
//	designs:      4 total, 2 implemented, 3 verify=test, 1 of those tested
func setupCountProject(t *testing.T) (string, config.Config) {
	t.Helper()
	dir := t.TempDir()

	for _, d := range []string{
		filepath.Join(dir, "docs", "spec"),
		filepath.Join(dir, "docs", "adr"),
		filepath.Join(dir, "docs", "work"),
		filepath.Join(dir, "internal"),
	} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(filepath.Join(dir, "docs", "spec", "requirements.yaml"), `
requirements:
  - {id: REQ-F-001, title: Covered one, status: active, phase: 1}
  - {id: REQ-F-002, title: Covered two, status: active, phase: 1}
  - {id: REQ-F-003, title: Uncovered, status: active, phase: 1}
  - {id: REQ-N-001, title: Deferred, status: deferred, phase: 2}
  - {id: REQ-F-005, title: Planned backlog, status: planned, phase: 2}
`)

	write(filepath.Join(dir, "docs", "spec", "specs.yaml"), `
specs:
  - {id: SPEC-001, title: One, requirements: [REQ-F-001], verify: test, status: implemented}
  - {id: SPEC-002, title: Two, requirements: [REQ-F-002], verify: test, status: implemented}
  - {id: SPEC-003, title: Three, requirements: [REQ-F-002], verify: test, status: planned}
  - {id: SPEC-004, title: Four, requirements: [REQ-F-002], verify: test, status: implemented}
  - {id: SPEC-005, title: Five, requirements: [REQ-F-002], verify: manual, status: planned}
`)

	// 2 implemented and 3 not, so negating the "implemented" predicate yields
	// a different count rather than the same one by coincidence.
	write(filepath.Join(dir, "docs", "spec", "designs.yaml"), `
designs:
  - {id: DES-001, title: D1, spec: SPEC-001, verify: test, status: implemented}
  - {id: DES-002, title: D2, spec: SPEC-001, verify: test, status: implemented}
  - {id: DES-003, title: D3, spec: SPEC-002, verify: test, status: planned}
  - {id: DES-004, title: D4, spec: SPEC-002, verify: manual, status: planned}
  - {id: DES-005, title: D5, spec: SPEC-002, verify: manual, status: planned}
`)

	// Two test functions: SPEC-001 + DES-001 in one, SPEC-002 in the other.
	// So TestedSpecs = {SPEC-001, SPEC-002} = 2 and TestedDesigns = {DES-001} = 1.
	write(filepath.Join(dir, "internal", "a_test.go"), `package a
// Verifies: SPEC-001
// Verifies: DES-001
func TestA(t *testing.T) {}
`)
	write(filepath.Join(dir, "internal", "b_test.go"), `package b
// Verifies: SPEC-002
func TestB(t *testing.T) {}
`)
	// Only DES-001 has implementation evidence.
	write(filepath.Join(dir, "internal", "a.go"), `package a
// Implements: DES-001
func A() {}
`)

	cfg := config.Config{
		LedgerDir:    "docs/spec",
		ADRDir:       "docs/adr",
		WorkDir:      "docs/work",
		SourceDirs:   []string{"internal"},
		TestPatterns: []string{"*_test.go"},
	}
	return dir, cfg
}

func dashboardJSON(t *testing.T) map[string]any {
	t.Helper()
	dir, cfg := setupCountProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", "/?format=json", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, w.Body.String())
	}
	return out
}

// Verifies: SPEC-014
//
// Every dashboard counter carries its exact value: the increments and the
// status predicates that produce them are pinned, not just the page shape.
func TestDashboard_counters(t *testing.T) {
	t.Parallel()
	got := dashboardJSON(t)

	want := map[string]float64{
		"ActiveReqs":      3, // the deferred and planned requirements are not active
		"PlannedReqs":     1, // REQ-F-005 only — planned never dilutes coverage (DES-025)
		"CoveredReqs":     2, // REQ-F-003 has no spec
		"TotalSpecs":      5,
		"ImplSpecs":       3, // 001, 002, 004
		"TestableSpecs":   4, // all but the manual SPEC-005
		"TestedSpecs":     2, // SPEC-001, SPEC-002 carry Verifies
		"TotalDesigns":    5,
		"ImplDesigns":     2, // DES-001, DES-002 (3 are not implemented)
		"TestableDesigns": 3, // all but the manual DES-004/005
		"TestedDesigns":   1, // only DES-001 carries Verifies
	}
	for k, w := range want {
		v, ok := got[k]
		if !ok {
			t.Errorf("dashboard JSON has no %q", k)
			continue
		}
		if v != w {
			t.Errorf("%s = %v, want %v", k, v, w)
		}
	}
}

// Verifies: DES-025
//
// The matrix renders planned requirements alongside active ones; deferred
// and dropped stay hidden.
func TestMatrixView_plannedRowIncluded(t *testing.T) {
	t.Parallel()
	dir, cfg := setupCountProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", "/matrix?format=json", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var rows []struct {
		Req struct{ ID, Status string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, w.Body.String())
	}

	statusByID := map[string]string{}
	for _, r := range rows {
		statusByID[r.Req.ID] = r.Req.Status
	}
	if statusByID["REQ-F-005"] != "planned" {
		t.Errorf("planned requirement must render in the matrix, got rows %v", statusByID)
	}
	if _, ok := statusByID["REQ-N-001"]; ok {
		t.Errorf("deferred requirement must stay hidden, got rows %v", statusByID)
	}
	if len(rows) != 4 {
		t.Errorf("want 3 active + 1 planned rows, got %d: %v", len(rows), statusByID)
	}
}

// Verifies: SPEC-014
//
// The per-requirement view counts its own specs, implementations and tests.
func TestReqView_perRequirementCounts(t *testing.T) {
	t.Parallel()
	dir, cfg := setupCountProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", "/req?format=json", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var rows []struct {
		Req       struct{ ID string }
		SpecCount int
		ImplCount int
		TestCount int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, w.Body.String())
	}

	byID := map[string]struct{ spec, impl, test int }{}
	for _, r := range rows {
		byID[r.Req.ID] = struct{ spec, impl, test int }{r.SpecCount, r.ImplCount, r.TestCount}
	}

	// REQ-F-002 owns SPEC-002/003/004/005: four specs, two implemented
	// (002, 004 — 003 and 005 are planned), one tested (SPEC-002).
	if got := byID["REQ-F-002"]; got.spec != 4 || got.impl != 2 || got.test != 1 {
		t.Errorf("REQ-F-002 = specs %d, impl %d, tested %d; want 4/2/1", got.spec, got.impl, got.test)
	}
	// REQ-F-001 owns only SPEC-001: implemented and tested.
	if got := byID["REQ-F-001"]; got.spec != 1 || got.impl != 1 || got.test != 1 {
		t.Errorf("REQ-F-001 = specs %d, impl %d, tested %d; want 1/1/1", got.spec, got.impl, got.test)
	}
	// REQ-F-003 owns nothing.
	if got := byID["REQ-F-003"]; got.spec != 0 || got.impl != 0 || got.test != 0 {
		t.Errorf("REQ-F-003 = specs %d, impl %d, tested %d; want 0/0/0", got.spec, got.impl, got.test)
	}
}
