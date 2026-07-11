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
)

func setupTestProject(t *testing.T) (string, config.Config) {
	t.Helper()
	dir := t.TempDir()

	os.MkdirAll(filepath.Join(dir, "docs", "spec"), 0o755)
	os.MkdirAll(filepath.Join(dir, "docs", "adr"), 0o755)
	os.MkdirAll(filepath.Join(dir, "internal"), 0o755)

	os.WriteFile(filepath.Join(dir, "docs", "spec", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
`), 0o644)

	os.WriteFile(filepath.Join(dir, "docs", "spec", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`), 0o644)

	os.WriteFile(filepath.Join(dir, "docs", "adr", "0001-test.md"), []byte(`---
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
`), 0o644)

	os.MkdirAll(filepath.Join(dir, "docs", "work", "bootstrap"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs", "work", "bootstrap", "plan.md"), []byte(`## Tasks
- T-0.0: Setup
`), 0o644)
	os.WriteFile(filepath.Join(dir, "docs", "work", "bootstrap", "status.yaml"), []byte(`status: completed
branch: feature/bootstrap
completed: [T-0.0]
`), 0o644)

	os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: SPEC-014
func TestFoo(t *testing.T) {}
`), 0o644)

	cfg := config.Config{
		SpecDir:      "docs/spec",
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

// Verifies: SPEC-014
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
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
}

// Verifies: SPEC-014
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
}

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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
}

// Verifies: SPEC-014
func TestSpec_NotFound(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/spec?id=SPEC-999", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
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

// Verifies: SPEC-014
func Test404(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}
