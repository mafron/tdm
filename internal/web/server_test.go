package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/model"
)

func setupTestProject(t *testing.T) (string, config.Config) {
	t.Helper()
	dir := t.TempDir()

	for _, d := range []string{
		filepath.Join(dir, "docs", "spec"),
		filepath.Join(dir, "docs", "adr"),
		filepath.Join(dir, "internal"),
	} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	writeFile := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	writeFile(filepath.Join(dir, "docs", "spec", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
`))

	writeFile(filepath.Join(dir, "docs", "spec", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`))

	writeFile(filepath.Join(dir, "docs", "adr", "0001-test.md"), []byte(`---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-0001: Test Decision

## Status
Accepted

## Context
Test context.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | ... | ... |

## Decision
We decided.

## Consequences

### Easier
- Stuff

### Harder / Trade-offs
- Other stuff

## Enforcement
- **Automated**: tests
- **Review**: checklist
`))

	if err := os.MkdirAll(filepath.Join(dir, "docs", "work", "bootstrap"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(filepath.Join(dir, "docs", "work", "bootstrap", "plan.md"), []byte(`## Tasks
- T-0.0: Setup
`))
	writeFile(filepath.Join(dir, "docs", "work", "bootstrap", "status.yaml"), []byte(`status: completed
branch: feature/bootstrap
completed: [T-0.0]
`))

	writeFile(filepath.Join(dir, "docs", "spec", "designs.yaml"), []byte(`
designs:
  - id: DES-001
    title: Test design
    spec: SPEC-001
    verify: test
    status: implemented
`))

	writeFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: SPEC-014
// Verifies: DES-001
func TestFoo(t *testing.T) {}
`))

	cfg := config.Config{
		LedgerDir:    "docs/spec",
		ADRDir:       "docs/adr",
		WorkDir:      "docs/work",
		SourceDirs:   []string{"internal"},
		TestPatterns: []string{"*_test.go"},
	}

	return dir, cfg
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	dir, cfg := setupTestProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return srv
}

// Verifies: DES-013, DES-014
func TestDashboard_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "Dashboard") {
		t.Error("want Dashboard in body")
	}
	if !strings.Contains(body, "Design Coverage") {
		t.Error("want Design Coverage card in body")
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
}

// Verifies: DES-013
func TestDashboard_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q, want application/json", w.Header().Get("Content-Type"))
	}
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, ok := data["ActiveReqs"]; !ok {
		t.Error("want ActiveReqs key in JSON")
	}
	if v, ok := data["TotalDesigns"]; !ok || v.(float64) != 1 {
		t.Errorf("want TotalDesigns = 1 in JSON, got %v", v)
	}
}

// Verifies: DES-013
func TestReq_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/req", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "REQ-F-001") {
		t.Error("want REQ-F-001 in body")
	}
}

// Verifies: DES-013
func TestReq_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/req?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var data []any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(data) == 0 {
		t.Error("want non-empty requirements array")
	}
}

// Verifies: DES-013
func TestSpec_List(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/spec", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "SPEC-001") {
		t.Error("want SPEC-001 in body")
	}
}

// Verifies: DES-013
func TestSpec_Detail(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/spec?id=SPEC-001", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "SPEC-001") {
		t.Error("want SPEC-001 in detail body")
	}
	if !strings.Contains(body, "REQ-F-001") {
		t.Error("want linked requirement in detail body")
	}
	if !strings.Contains(body, "DES-001") {
		t.Error("want DES-001 in spec detail designs section")
	}
}

// Verifies: DES-013
func TestSpec_NotFound(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/spec?id=SPEC-999", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// Verifies: DES-012, DES-013, DES-014
func TestDes_List(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/des", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "DES-001") {
		t.Error("want DES-001 in body")
	}
}

// Verifies: DES-013, DES-014
func TestDes_Detail(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/des?id=DES-001", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"DES-001", "Test design", "SPEC-001", "TestFoo"} {
		if !strings.Contains(body, want) {
			t.Errorf("want %q in detail body", want)
		}
	}
}

// Verifies: DES-013
func TestDes_NotFound(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/des?id=DES-999", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// Verifies: DES-013
func TestDes_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/des?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var views []struct {
		Design model.Design `json:"Design"`
		Tested bool         `json:"Tested"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &views); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(views) != 1 || views[0].Design.ID != "DES-001" || !views[0].Tested {
		t.Errorf("want one tested DES-001 view, got %+v", views)
	}
}

// Verifies: DES-013
func TestADR_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/adr", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "0001") {
		t.Error("want ADR 0001 in body")
	}
	if !strings.Contains(w.Body.String(), "Test Decision") {
		t.Error("want ADR title in body")
	}
}

// Verifies: DES-013
func TestMatrix_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/matrix", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "REQ-F-001") {
		t.Error("want REQ-F-001 in matrix")
	}
	if !strings.Contains(body, "SPEC-001") {
		t.Error("want SPEC-001 in matrix")
	}
}

// Verifies: SPEC-062
//
// A spec whose only coverage is a tested design must render on the dashboard
// matrix with the tested class, not untested — matching the checker's
// untested-spec rule and the CLI's [++] mark.
func TestMatrix_marksSpecTestedViaDesigns(t *testing.T) {
	dir, cfg := setupTestProject(t)

	// SPEC-001's only coverage is DES-001 (still tested); drop its direct link.
	if err := os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: DES-001
func TestFoo(t *testing.T) {}
`), 0o600); err != nil {
		t.Fatal(err)
	}

	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/matrix", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `mark-tested" title="SPEC-001`) {
		t.Errorf("SPEC-001 tested via DES-001 must render with the tested class, got: %s", body)
	}
	if strings.Contains(body, `mark-untested" title="SPEC-001`) {
		t.Error("SPEC-001 tested via its designs must not render as untested")
	}
}

// Verifies: DES-013
func TestWork_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/work", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "bootstrap") {
		t.Error("want bootstrap work package in body")
	}
}

// Verifies: DES-013
func TestImpact_Form(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/impact", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Impact") {
		t.Error("want Impact in body")
	}
}

// Verifies: DES-013
func TestImpact_WithFile(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/impact?file=foo_test.go&format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if data["File"] != "foo_test.go" {
		t.Errorf("File = %v, want foo_test.go", data["File"])
	}
}

// Verifies: DES-015
func TestADRGraph_SVG(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/adr/graph.svg", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "image/svg+xml") {
		t.Errorf("Content-Type = %q, want image/svg+xml", ct)
	}
	if !strings.Contains(w.Body.String(), "<svg") {
		t.Error("want SVG content in body")
	}
}

// Verifies: DES-016
func TestCSS(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/style.css", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
}

// Verifies: DES-013
func TestMetrics_HTML(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Metrics") {
		t.Error("want Metrics in body")
	}
}

// Verifies: DES-013
func TestMetrics_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/metrics?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q, want application/json", w.Header().Get("Content-Type"))
	}
}

// Verifies: DES-017
func TestMetricsChart_SVG(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/metrics/chart.svg", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "image/svg+xml") {
		t.Errorf("Content-Type = %q, want image/svg+xml", ct)
	}
	if !strings.Contains(w.Body.String(), "<svg") {
		t.Error("want SVG content in body")
	}
}

// Verifies: DES-012
func Test404(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// Verifies: SPEC-026
func TestCache_reusesData(t *testing.T) {
	srv := newTestServer(t)

	// First request loads data
	req1 := httptest.NewRequest("GET", "/?format=json", nil)
	w1 := httptest.NewRecorder()
	srv.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w1.Code)
	}

	// Second request within TTL should return the same cached data
	req2 := httptest.NewRequest("GET", "/?format=json", nil)
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w2.Code)
	}

	if w1.Body.String() != w2.Body.String() {
		t.Error("expected identical cached responses within TTL")
	}
}

// Verifies: SPEC-026
func TestCache_expiresAfterTTL(t *testing.T) {
	srv := newTestServer(t)
	srv.CacheTTL = 0 // expire immediately

	req1 := httptest.NewRequest("GET", "/?format=json", nil)
	w1 := httptest.NewRecorder()
	srv.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w1.Code)
	}

	// With TTL=0, cache should be invalidated on next request
	req2 := httptest.NewRequest("GET", "/?format=json", nil)
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w2.Code)
	}
}

// Verifies: DES-013
func TestSpec_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/spec?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var data []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(data) == 0 {
		t.Error("want non-empty specs array")
	}
	spec, ok := data[0]["Spec"].(map[string]any)
	if !ok {
		t.Fatal("want Spec object in spec JSON element")
	}
	if _, ok := spec["id"]; !ok {
		t.Error("want id field in Spec object")
	}
}

// Verifies: DES-013
func TestMatrix_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/matrix?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q, want application/json", w.Header().Get("Content-Type"))
	}
}

// Verifies: DES-013
func TestWork_JSON(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/work?format=json", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("Content-Type = %q, want application/json", w.Header().Get("Content-Type"))
	}
}
