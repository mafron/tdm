package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func getJSON(t *testing.T, path string, out any) {
	t.Helper()
	dir, cfg := setupCountProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200", path, w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		t.Fatalf("decode %s: %v (body=%s)", path, err, w.Body.String())
	}
}

// Verifies: SPEC-014
//
// The spec detail view lists exactly the test functions whose Verifies name
// that spec — not every link in the project.
func TestSpecDetail_testsAreFilteredByID(t *testing.T) {
	t.Parallel()
	var detail struct {
		Spec  struct{ ID string }
		Tests []struct{ Func string }
	}
	getJSON(t, "/spec?id=SPEC-001&format=json", &detail)

	if detail.Spec.ID != "SPEC-001" {
		t.Fatalf("spec = %q, want SPEC-001", detail.Spec.ID)
	}
	if len(detail.Tests) != 1 || detail.Tests[0].Func != "TestA" {
		t.Errorf("tests = %+v, want only TestA (TestB verifies SPEC-002)", detail.Tests)
	}
}

// Verifies: SPEC-014
//
// The design detail view filters by design ID the same way, and surfaces the
// files carrying an Implements directive for it.
func TestDesDetail_testsAndImplFiles(t *testing.T) {
	t.Parallel()
	var detail struct {
		Design    struct{ ID string }
		Tests     []struct{ Func string }
		ImplFiles []string
	}
	getJSON(t, "/des?id=DES-001&format=json", &detail)

	if detail.Design.ID != "DES-001" {
		t.Fatalf("design = %q, want DES-001", detail.Design.ID)
	}
	if len(detail.Tests) != 1 || detail.Tests[0].Func != "TestA" {
		t.Errorf("tests = %+v, want only TestA", detail.Tests)
	}
	if len(detail.ImplFiles) != 1 {
		t.Errorf("impl files = %v, want the one file implementing DES-001", detail.ImplFiles)
	}

	// DES-002 has neither a test nor an implementation.
	var other struct {
		Tests     []struct{ Func string }
		ImplFiles []string
	}
	getJSON(t, "/des?id=DES-002&format=json", &other)
	if len(other.Tests) != 0 || len(other.ImplFiles) != 0 {
		t.Errorf("DES-002 = tests %+v, impl %v; want neither", other.Tests, other.ImplFiles)
	}
}

// Verifies: SPEC-014
//
// The design list reports Implemented only for designs that actually have an
// Implements directive behind them.
func TestDesList_implementedFlag(t *testing.T) {
	t.Parallel()
	var rows []struct {
		Design      struct{ ID string }
		Tested      bool
		Implemented bool
	}
	getJSON(t, "/des?format=json", &rows)

	byID := map[string]struct{ tested, impl bool }{}
	for _, r := range rows {
		byID[r.Design.ID] = struct{ tested, impl bool }{r.Tested, r.Implemented}
	}
	if got := byID["DES-001"]; !got.impl || !got.tested {
		t.Errorf("DES-001 = tested %v, implemented %v; want both true", got.tested, got.impl)
	}
	if got := byID["DES-003"]; got.impl || got.tested {
		t.Errorf("DES-003 = tested %v, implemented %v; want both false", got.tested, got.impl)
	}
}

// Verifies: SPEC-012
//
// With no metrics file the endpoint must answer with an empty JSON array, not
// null: the nil slice is normalised before it is encoded.
func TestMetrics_emptyIsArrayNotNull(t *testing.T) {
	t.Parallel()
	dir, cfg := setupCountProject(t) // no docs/tdm-metrics.jsonl written
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", "/metrics?format=json", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var snaps []any
	if err := json.Unmarshal(w.Body.Bytes(), &snaps); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, w.Body.String())
	}
	if snaps == nil {
		t.Errorf("body decoded to nil; want an empty array, got %q", w.Body.String())
	}
}
