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

// setupProseProject は散文と参照を持つ台帳を組む。source / design_ref は
// 本番の台帳では未使用なので、ここで初めて実地に通す。
func setupProseProject(t *testing.T) (string, config.Config) {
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

	write(filepath.Join(dir, "docs", "rationale.md"), "# Rationale\n\n## Why\n\nbecause it matters\n\n## Other\n\nunrelated\n")

	write(filepath.Join(dir, "docs", "spec", "requirements.yaml"), `
requirements:
  - id: REQ-F-001
    title: Prose requirement
    description: the reason this exists
    status: active
    phase: 1
    source: [docs/rationale.md#Why]
`)
	write(filepath.Join(dir, "docs", "spec", "specs.yaml"), `
specs:
  - id: SPEC-001
    title: Prose spec
    description: why this spec exists
    requirements: [REQ-F-001]
    verify: test
    status: implemented
    design_ref: [docs/rationale.md#Why]
`)
	write(filepath.Join(dir, "docs", "spec", "designs.yaml"), `
designs:
  - id: DES-001
    title: Prose design
    description: why this design exists
    spec: SPEC-001
    verify: test
    status: implemented
`)

	write(filepath.Join(dir, "internal", "a_test.go"), `package a
// Verifies: SPEC-001
// Verifies: DES-001
func TestA(t *testing.T) {}
`)
	write(filepath.Join(dir, "internal", "a.go"), `package a
// Implements: DES-001
func A() {}
`)
	// スキャナが紐づけないファイル。リポジトリ内に実在するが /source では開けない。
	write(filepath.Join(dir, "internal", "secret.txt"), "not linked to anything\n")

	cfg := config.Config{
		LedgerDir:    "docs/spec",
		ADRDir:       "docs/adr",
		WorkDir:      "docs/work",
		SourceDirs:   []string{"internal"},
		TestPatterns: []string{"*_test.go"},
	}
	return dir, cfg
}

func proseServer(t *testing.T) *Server {
	t.Helper()
	dir, cfg := setupProseProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv
}

func get(t *testing.T, srv *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

// Verifies: SPEC-057
//
// 要求は詳細ビューを持たない唯一の台帳エンティティで、description は
// 表示されないまま捨てられていた (ADR-0019)。
func TestReqDetail_rendersProseAndSpecs(t *testing.T) {
	t.Parallel()
	srv := proseServer(t)

	var detail struct {
		Req struct {
			ID          string
			Description string
		}
		Specs []struct {
			Spec struct{ ID string }
		}
		Sections []struct {
			Ref  string
			File string
			Body string
		}
	}
	w := get(t, srv, "/req?id=REQ-F-001&format=json")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, w.Body)
	}

	if detail.Req.Description != "the reason this exists" {
		t.Errorf("description = %q, want the prose from the ledger", detail.Req.Description)
	}
	if len(detail.Specs) != 1 || detail.Specs[0].Spec.ID != "SPEC-001" {
		t.Errorf("specs = %+v, want just SPEC-001", detail.Specs)
	}
	// 参照は「存在する」ではなく「何が書いてあるか」を返さねば意味がない。
	if len(detail.Sections) != 1 {
		t.Fatalf("sections = %+v, want the one source ref resolved", detail.Sections)
	}
	if detail.Sections[0].Body != "because it matters" {
		t.Errorf("section body = %q, want the prose under the referenced heading", detail.Sections[0].Body)
	}
	if detail.Sections[0].File != "docs/rationale.md" {
		t.Errorf("section file = %q, want the path stripped of its fragment", detail.Sections[0].File)
	}
}

// Verifies: SPEC-057
func TestReqDetail_unknownIDIs404(t *testing.T) {
	t.Parallel()
	if w := get(t, proseServer(t), "/req?id=REQ-F-999"); w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

// Verifies: SPEC-057
//
// The rendered page — not just the JSON — must carry the prose, or a template
// that silently stops printing it would pass CI (ADR-0019 enforcement).
func TestDetailViews_renderProseInHTML(t *testing.T) {
	t.Parallel()
	srv := proseServer(t)

	cases := []struct{ name, path, want string }{
		{"requirement", "/req?id=REQ-F-001", "the reason this exists"},
		{"spec", "/spec?id=SPEC-001", "why this spec exists"},
		{"design", "/des?id=DES-001", "why this design exists"},
		{"spec reference section", "/spec?id=SPEC-001", "because it matters"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := get(t, srv, tc.path)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			if !strings.Contains(w.Body.String(), tc.want) {
				t.Errorf("GET %s does not render %q", tc.path, tc.want)
			}
		})
	}
}

// Verifies: SPEC-058
//
// 閲覧可否は containment ではなく membership で決まる。リポジトリ内に実在しても
// TDM が紐づけていないファイルは、リポジトリ外のファイルと同じく開けない。
func TestSource_onlyServesLedgerOrScannerPaths(t *testing.T) {
	t.Parallel()
	srv := proseServer(t)

	cases := []struct {
		name string
		file string
		want int
	}{
		{"file the scanner linked via Verifies", "internal/a_test.go", http.StatusOK},
		{"file the scanner linked via Implements", "internal/a.go", http.StatusOK},
		{"document the ledger points at", "docs/rationale.md", http.StatusOK},
		{"inside the repo but linked to nothing", "internal/secret.txt", http.StatusNotFound},
		{"the ledger file itself", "docs/spec/specs.yaml", http.StatusNotFound},
		{"traversal out of the repo", "../../../etc/passwd", http.StatusNotFound},
		{"absolute path", "/etc/passwd", http.StatusNotFound},
		{"empty", "", http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := get(t, srv, "/source?file="+tc.file)
			if w.Code != tc.want {
				t.Errorf("GET /source?file=%s: status = %d, want %d", tc.file, w.Code, tc.want)
			}
		})
	}
}

// Verifies: SPEC-058
func TestSource_marksDirectiveLines(t *testing.T) {
	t.Parallel()
	var detail struct {
		File  string
		Lines []struct {
			N      int
			Text   string
			Linked bool
		}
	}
	w := get(t, proseServer(t), "/source?file=internal/a.go&format=json")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var linked []string
	for _, l := range detail.Lines {
		if l.Linked {
			linked = append(linked, l.Text)
		}
	}
	if len(linked) != 1 || !strings.Contains(linked[0], "Implements: DES-001") {
		t.Errorf("linked lines = %q, want only the Implements directive", linked)
	}
	if detail.Lines[0].N != 1 {
		t.Errorf("line numbering starts at %d, want 1", detail.Lines[0].N)
	}
}

// Verifies: SPEC-058
//
// スキャナは絶対パスを返す。ダッシュボードに運用者のホームディレクトリを
// 出さないため、表示されるパスはリポジトリ相対でなければならない。
func TestSpecDetail_pathsAreRepositoryRelative(t *testing.T) {
	t.Parallel()
	var detail struct {
		Tests []struct{ File string }
	}
	w := get(t, proseServer(t), "/spec?id=SPEC-001&format=json")
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(detail.Tests) != 1 {
		t.Fatalf("tests = %+v, want one", detail.Tests)
	}
	if got := detail.Tests[0].File; got != "internal/a_test.go" {
		t.Errorf("test file = %q, want the repository-relative path", got)
	}
}
