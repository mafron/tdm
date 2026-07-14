package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/config"
)

// setupEscapingRefProject は、台帳の source 参照が root の外を指す状況を組む。
// 参照 "docs/../../ESCAPED.txt" は ".." で始まらないため素朴な prefix ガードを
// 通り抜けるが、filepath.Join が root の外へ畳み込む。
func setupEscapingRefProject(t *testing.T) (root, escaped string, cfg config.Config) {
	t.Helper()
	base := t.TempDir()
	root = filepath.Join(base, "repo")

	for _, d := range []string{
		filepath.Join(root, "docs", "spec"),
		filepath.Join(root, "docs", "adr"),
		filepath.Join(root, "docs", "work"),
		filepath.Join(root, "internal"),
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

	// root の外、しかし root/docs/../../ESCAPED.txt が指す先。ガードが無ければ
	// os.ReadFile はこのファイルを読み切り、本文を返す — よってこのテストは
	// ガードの有無を確実に見分ける。
	escaped = filepath.Join(base, "ESCAPED.txt")
	write(escaped, "secret outside the repository root\n")

	// 参照は "docs/" で始まるので strings.HasPrefix(rel, "..") のガードを通る。
	write(filepath.Join(root, "docs", "spec", "requirements.yaml"), `
requirements:
  - id: REQ-F-001
    title: Escaping requirement
    description: points outside the root
    status: active
    phase: 1
    source: [docs/../../ESCAPED.txt]
`)
	write(filepath.Join(root, "docs", "spec", "specs.yaml"), `
specs:
  - id: SPEC-001
    title: A spec
    description: why
    requirements: [REQ-F-001]
    verify: test
    status: implemented
`)

	cfg = config.Config{
		LedgerDir:    "docs/spec",
		ADRDir:       "docs/adr",
		WorkDir:      "docs/work",
		SourceDirs:   []string{"internal"},
		TestPatterns: []string{"*_test.go"},
	}
	return root, escaped, cfg
}

// Verifies: SPEC-058
//
// 閉じた集合は、その要素が root 配下に収まっているときにだけ閉じている。
// addViewable が要素を containment 検証しなければ、".." で始まらないのに
// root を脱出する台帳参照が集合に紛れ、/source がそれを配信してしまう。
func TestSource_refuseEscapingRefAtSetConstruction(t *testing.T) {
	t.Parallel()
	root, escaped, cfg := setupEscapingRefProject(t)

	// テストが正しい理由で通ることを担保する: 脱出先は実在して読める。
	if _, err := os.ReadFile(escaped); err != nil { // #nosec G304 -- test fixture path
		t.Fatalf("fixture must be readable, got %v", err)
	}

	srv, err := NewServer(root, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	w := get(t, srv, "/source?file=docs/../../ESCAPED.txt")
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET /source for an escaping ref: status = %d, want 404 (served %q)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret outside the repository root") {
		t.Errorf("/source leaked the contents of a file outside the root")
	}
}

// Verifies: SPEC-058
//
// containment 判定は相対 root でも成立しなければならない。`tdm serve --root .`
// のように resolveConfig が相対パスをそのまま渡すと、正規化しない封じ込めは
// root 配下の実在ファイルまで 404 にしてしまう (supported-path 退行)。os.Chdir を
// 使うため t.Parallel() は付けない。
func TestSource_relativeRootStillServesInRootFile(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{
		filepath.Join(root, "docs", "spec"),
		filepath.Join(root, "docs", "adr"),
		filepath.Join(root, "docs", "work"),
		filepath.Join(root, "internal"),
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
	write(filepath.Join(root, "docs", "rationale.md"), "# Rationale\n\n## Why\n\nbecause it matters\n")
	write(filepath.Join(root, "docs", "spec", "requirements.yaml"), `
requirements:
  - id: REQ-F-001
    title: A requirement
    description: has a prose source
    status: active
    phase: 1
    source: [docs/rationale.md#Why]
`)
	write(filepath.Join(root, "docs", "spec", "specs.yaml"), `
specs:
  - id: SPEC-001
    title: A spec
    description: why
    requirements: [REQ-F-001]
    verify: test
    status: implemented
`)
	cfg := config.Config{
		LedgerDir:    "docs/spec",
		ADRDir:       "docs/adr",
		WorkDir:      "docs/work",
		SourceDirs:   []string{"internal"},
		TestPatterns: []string{"*_test.go"},
	}

	// resolveConfig が相対 root を渡す状況を再現する: root に chdir し "." を渡す。
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()

	srv, err := NewServer(".", cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	w := get(t, srv, "/source?file=docs/rationale.md")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /source for an in-root file under a relative root: status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "because it matters") {
		t.Errorf("/source did not serve the in-root file's contents under a relative root")
	}
}
