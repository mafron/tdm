package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	_ = os.MkdirAll(filepath.Join(dir, "docs", "spec"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "docs", "adr"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, ".git"), 0o755)

	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: docs/spec
adr_dir: docs/adr
test_patterns: ["*_test.go"]
`), 0o644)

	_ = os.WriteFile(filepath.Join(dir, "docs", "spec", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
`), 0o644)

	_ = os.WriteFile(filepath.Join(dir, "docs", "adr", "0001-test.md"), []byte(`---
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

	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "spec", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
  - id: SPEC-020
    title: CLI dispatch
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: SPEC-020
func TestFoo(t *testing.T) {}
`), 0o600); err != nil {
		t.Fatal(err)
	}

	return dir
}

func runInDir(t *testing.T, dir string, args []string) (string, string, int) {
	t.Helper()
	orig, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(orig) }()

	var out, errBuf bytes.Buffer
	code := run(args, &out, &errBuf)
	return out.String(), errBuf.String(), code
}

// Verifies: SPEC-020
func TestCheck_clean(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestCheck_violation(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, "docs", "spec", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
  - id: SPEC-002
    title: Orphan spec
    verify: test
    status: implemented
    requirements: [REQ-F-999]
`), 0o644)

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") {
		t.Errorf("want FAILED in output, got: %s", out)
	}
}

// Verifies: SPEC-035
func TestCheck_warningOnlyExitsZero(t *testing.T) {
	dir := setupProject(t)
	for _, f := range []struct{ name, spec string }{
		{"a.go", "SPEC-001"}, {"b.go", "SPEC-001"}, {"c.go", "SPEC-001"}, {"d.go", "SPEC-020"},
	} {
		_ = os.WriteFile(filepath.Join(dir, "internal", f.name),
			[]byte("package foo\n// Implements: "+f.spec+"\n"), 0o600)
	}

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("warnings only: want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "warning: granularity-gap: SPEC-001") {
		t.Errorf("want granularity-gap warning for SPEC-001, got: %s", out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK in output, got: %s", out)
	}
}

// Verifies: SPEC-036
func TestCheck_adrDanglingEnforces(t *testing.T) {
	dir := setupProject(t)
	adrPath := filepath.Join(dir, "docs", "adr", "0001-test.md")
	data, _ := os.ReadFile(adrPath)
	patched := strings.Replace(string(data), "see-also:\n", "see-also:\nenforces: SPEC-999\n", 1)
	_ = os.WriteFile(adrPath, []byte(patched), 0o600)

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if !strings.Contains(out, "adr-dangling-enforces: ADR-0001") {
		t.Errorf("want adr-dangling-enforces for ADR-0001, got: %s", out)
	}

	patched = strings.Replace(string(data), "see-also:\n", "see-also:\nenforces: SPEC-001\n", 1)
	_ = os.WriteFile(adrPath, []byte(patched), 0o600)
	out, _, code = runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("valid enforces: want exit 0, got %d: %s", code, out)
	}
}

// Verifies: SPEC-020
func TestLintADR_clean(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"lint-adr"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestReq(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"req"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "REQ-F-001") {
		t.Errorf("want REQ-F-001 in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestSpec_list(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"spec"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SPEC-001") {
		t.Errorf("want SPEC-001 in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestSpec_detail(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"spec", "SPEC-001"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SPEC-001") {
		t.Errorf("want SPEC-001 in output, got: %s", out)
	}
	if !strings.Contains(out, "REQ-F-001") {
		t.Errorf("want linked requirement in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestADR_list(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"adr"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "ADR-0001") {
		t.Errorf("want ADR-0001 in output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestMatrix(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"matrix"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "REQ-F-001") {
		t.Errorf("want REQ-F-001 in matrix, got: %s", out)
	}
	if !strings.Contains(out, "SPEC-001") {
		t.Errorf("want SPEC-001 in matrix, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestDashboard(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, nil)
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "Dashboard") {
		t.Errorf("want Dashboard in output, got: %s", out)
	}
	if !strings.Contains(out, "Requirements") {
		t.Errorf("want Requirements in output, got: %s", out)
	}
}

// Verifies: SPEC-020, SPEC-032
func TestJSON(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"json"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, `"requirements"`) {
		t.Errorf("want JSON with requirements key, got: %s", out)
	}
}

// Verifies: SPEC-025
func TestVersion(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"version"}, &out, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if !strings.Contains(out.String(), "tdm") {
		t.Errorf("want tdm in version output, got: %s", out.String())
	}
	if !strings.Contains(out.String(), version) {
		t.Errorf("want version variable %q in output, got: %s", version, out.String())
	}
}

// Verifies: SPEC-020
func TestHelp(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"help"}, &out, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if !strings.Contains(out.String(), "Commands:") {
		t.Errorf("want Commands in help output, got: %s", out.String())
	}
}

// Verifies: SPEC-020
func TestUnknownCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"nonexistent"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "unknown command") {
		t.Errorf("want 'unknown command' in stderr, got: %s", errBuf.String())
	}
}

// Verifies: SPEC-020
func TestCheck_invalidRoot(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--root", "/nonexistent/path/xyz"}, &out, &errBuf)
	if code != exitError {
		t.Fatalf("want exit %d for invalid root, got %d", exitError, code)
	}
}

// Verifies: SPEC-020
func TestCheck_strict(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"check", "--strict"})
	if code != 0 {
		t.Fatalf("want exit 0 with --strict, got %d: %s", code, out)
	}
}

// Verifies: SPEC-020
func TestImpact(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"impact", "internal/foo_test.go"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SPEC-001") {
		t.Errorf("want SPEC-001 in impact output, got: %s", out)
	}
}

// Verifies: SPEC-020
func TestSnapshot(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	_, _, code := runInDir(t, dir, []string{"snapshot"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Error("snapshot file should not be empty")
	}
}

// Verifies: SPEC-020
func TestLintWork_emptyWorkDir(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs", "work"), 0o750); err != nil {
		t.Fatal(err)
	}
	_, _, code := runInDir(t, dir, []string{"lint-work"})
	if code != 0 {
		t.Fatalf("want exit 0 (empty work dir = OK), got %d", code)
	}
}
