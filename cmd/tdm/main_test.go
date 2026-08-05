package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	_ = os.MkdirAll(filepath.Join(dir, "docs", "ledger"), 0o750)
	_ = os.MkdirAll(filepath.Join(dir, "docs", "adr"), 0o750)
	_ = os.MkdirAll(filepath.Join(dir, ".git"), 0o750)

	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
`), 0o600)

	_ = os.WriteFile(filepath.Join(dir, "docs", "ledger", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
`), 0o600)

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
`), 0o600)

	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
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

	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "designs.yaml"), []byte(`
designs:
  - id: DES-001
    title: Test design
    spec: SPEC-020
    verify: test
    status: implemented
`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: SPEC-020
// Verifies: DES-001
func TestFoo(t *testing.T) {}
`), 0o600); err != nil {
		t.Fatal(err)
	}

	return dir
}

// runInDir は os.Chdir でプロセス全体の作業ディレクトリを移すため、これを呼ぶ
// テストは t.Parallel() を使ってはならない (並列だと互いの cwd を奪い合う)。
func runInDir(t *testing.T, dir string, args []string) (string, string, int) {
	t.Helper()
	orig, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(orig) }()

	var out, errBuf bytes.Buffer
	code := run(args, &out, &errBuf)
	return out.String(), errBuf.String(), code
}

// Verifies: DES-001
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

// Verifies: DES-001
func TestCheck_violation(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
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
`), 0o600)

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") {
		t.Errorf("want FAILED in output, got: %s", out)
	}
}

// Verifies: SPEC-063
func TestCheck_malformedADRSurfaces(t *testing.T) {
	dir := setupProject(t)
	// An ADR with unparseable frontmatter used to load as empty and pass
	// silently; check must now report it and fail.
	_ = os.WriteFile(filepath.Join(dir, "docs", "adr", "0009-broken.md"), []byte(`---
phase: current
enforces: [SPEC-001
---

# ADR-0009: Broken

## Status
Accepted
`), 0o600)

	out, errOut, code := runInDir(t, dir, []string{"check"})
	if code == 0 {
		t.Fatalf("want non-zero exit for malformed ADR, got 0: %s", out)
	}
	if !strings.Contains(errOut, "0009-broken.md") {
		t.Errorf("want error naming the broken ADR on stderr, got: %s", errOut)
	}
}

// Verifies: SPEC-035
func TestCheck_warningOnlyExitsZero(t *testing.T) {
	dir := setupProject(t)
	for _, f := range []struct{ name, spec string }{
		{"a.go", "SPEC-001"},
		{"b.go", "SPEC-001"},
		{"c.go", "SPEC-001"},
		{"d.go", "SPEC-020"},
		{"e.go", "DES-001"}, // keeps fixture DES-001 implemented so only warnings remain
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
	data, _ := os.ReadFile(adrPath) // #nosec G304 -- path inside t.TempDir
	patched := strings.Replace(string(data), "see-also:\n", "see-also:\nenforces: SPEC-999\n", 1)
	_ = os.WriteFile(adrPath, []byte(patched), 0o600) // #nosec G703 -- path inside t.TempDir

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if !strings.Contains(out, "adr-dangling-enforces: ADR-0001") {
		t.Errorf("want adr-dangling-enforces for ADR-0001, got: %s", out)
	}

	patched = strings.Replace(string(data), "see-also:\n", "see-also:\nenforces: SPEC-001\n", 1)
	_ = os.WriteFile(adrPath, []byte(patched), 0o600) // #nosec G703 -- path inside t.TempDir
	out, _, code = runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("valid enforces: want exit 0, got %d: %s", code, out)
	}
}

// Verifies: DES-001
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

// Verifies: DES-007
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

// Verifies: DES-025
func TestReq_plannedFilterAndBadge(t *testing.T) {
	dir := setupMatrixProject(t)
	out, _, code := runInDir(t, dir, []string{"req", "--status", "planned"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "REQ-F-004") || !strings.Contains(out, "[planned]") {
		t.Errorf("want planned requirement with [planned] badge, got: %s", out)
	}
	if strings.Contains(out, "REQ-F-001") {
		t.Errorf("status filter must exclude active requirements, got: %s", out)
	}
}

// Verifies: DES-025
func TestStatus_plannedCount(t *testing.T) {
	dir := setupMatrixProject(t)
	out, _, code := runInDir(t, dir, []string{})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	// planned は別カウント、coverage 分母は active のみ (2 active / 1 planned)。
	if !strings.Contains(out, "2 active, 1 planned") {
		t.Errorf("want planned count in dashboard, got: %s", out)
	}
	if !strings.Contains(out, "1/2 covered") {
		t.Errorf("coverage denominator must stay active-only, got: %s", out)
	}
}

// Verifies: DES-010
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

// Verifies: DES-010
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

// Verifies: DES-010
func TestSpec_detailShowsDesigns(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"spec", "SPEC-020"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "Designs:") || !strings.Contains(out, "DES-001") {
		t.Errorf("want Designs section with DES-001, got: %s", out)
	}

	out, _, code = runInDir(t, dir, []string{"spec", "SPEC-001"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if strings.Contains(out, "Designs:") {
		t.Errorf("spec without designs must not show a Designs section, got: %s", out)
	}
}

// Verifies: DES-018
func TestDes_list(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"des"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "DES-001") {
		t.Errorf("want DES-001 in output, got: %s", out)
	}
	if !strings.Contains(out, "[+T]") {
		t.Errorf("want [+T] mark for implemented+tested design, got: %s", out)
	}
}

// Verifies: DES-018
func TestDes_detail(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, "internal", "des_impl.go"),
		[]byte("package foo\n// Implements: DES-001\n"), 0o600)

	out, _, code := runInDir(t, dir, []string{"des", "DES-001"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	for _, want := range []string{"DES-001", "Test design", "SPEC-020", "CLI dispatch", "TestFoo", "des_impl.go"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in detail output, got: %s", want, out)
		}
	}
}

// Verifies: DES-018
func TestDes_notFound(t *testing.T) {
	dir := setupProject(t)
	_, errOut, code := runInDir(t, dir, []string{"des", "DES-999"})
	if code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
	if !strings.Contains(errOut, "not found") {
		t.Errorf("want 'not found' in stderr, got: %s", errOut)
	}
}

// Verifies: DES-018
func TestDes_noLedger(t *testing.T) {
	dir := setupProject(t)
	_ = os.Remove(filepath.Join(dir, "docs", "ledger", "designs.yaml"))
	out, _, code := runInDir(t, dir, []string{"des"})
	if code != 0 {
		t.Fatalf("want exit 0 without designs.yaml, got %d: %s", code, out)
	}
	if strings.Contains(out, "DES-") {
		t.Errorf("want empty list without designs.yaml, got: %s", out)
	}
}

func writeCoverProfile(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "cover.out")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Verifies: DES-019
func TestCoverage_report(t *testing.T) {
	dir := setupProject(t)
	profile := writeCoverProfile(t, dir, `mode: set
example.com/mod/internal/foo/foo.go:1.1,3.2 4 1
example.com/mod/internal/foo/foo.go:5.1,6.2 1 0
`)

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profile})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "80.0%") || !strings.Contains(out, "internal/foo") {
		t.Errorf("want 80.0%% for internal/foo, got: %s", out)
	}
}

// Verifies: DES-019
func TestCoverage_gate(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_default_floor: 85
coverage_floors:
  internal/low: 60
`), 0o600)
	profile := writeCoverProfile(t, dir, `mode: set
example.com/mod/internal/low/low.go:1.1,3.2 10 7
example.com/mod/internal/high/high.go:1.1,3.2 10 9
`)

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profile, "--gate"})
	if code != 0 {
		t.Fatalf("want exit 0 (70>=60, 90>=85), got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK in gate output, got: %s", out)
	}

	failing := writeCoverProfile(t, dir, `mode: set
example.com/mod/internal/high/high.go:1.1,3.2 5 1
example.com/mod/internal/high/high.go:5.1,7.2 5 0
`)
	out, _, code = runInDir(t, dir, []string{"coverage", "--profile", failing, "--gate"})
	if code != 1 {
		t.Fatalf("want exit 1 (50 < floor 85), got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") {
		t.Errorf("want FAILED in gate output, got: %s", out)
	}
}

// Verifies: SPEC-060
func TestCoverage_gateFloorMatchesNoPackage(t *testing.T) {
	dir := setupProject(t)
	// internal/gone has a floor but emits no coverage: the ratchet would
	// silently ignore it, so the gate must fail and name the orphaned key.
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_default_floor: 50
coverage_floors:
  internal/gone: 90
`), 0o600)
	profile := writeCoverProfile(t, dir, `mode: set
example.com/mod/internal/high/high.go:1.1,3.2 10 9
`)

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profile, "--gate"})
	if code != exitViolations {
		t.Fatalf("want exit %d for orphaned floor, got %d: %s", exitViolations, code, out)
	}
	if !strings.Contains(out, `floor set for "internal/gone" but no package matched it`) {
		t.Errorf("want orphaned-floor message naming internal/gone, got: %s", out)
	}

	// Control: with the floor keyed to a present package, the same profile
	// passes — no false failure.
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_default_floor: 50
coverage_floors:
  internal/high: 80
`), 0o600)
	out, _, code = runInDir(t, dir, []string{"coverage", "--profile", profile, "--gate"})
	if code != exitOK {
		t.Fatalf("want exit 0 when every floor matches a package, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK, got: %s", out)
	}
}

// Verifies: DES-019
func TestCoverage_gateWithoutFloors(t *testing.T) {
	dir := setupProject(t)
	profile := writeCoverProfile(t, dir, `mode: set
example.com/mod/internal/foo/foo.go:1.1,3.2 4 1
`)
	_, errOut, code := runInDir(t, dir, []string{"coverage", "--profile", profile, "--gate"})
	if code != 2 {
		t.Fatalf("want exit 2 when no floors configured, got %d", code)
	}
	if !strings.Contains(errOut, "no coverage floors") {
		t.Errorf("want floor config error, got: %s", errOut)
	}
}

// Verifies: DES-019
func TestCoverage_missingProfile(t *testing.T) {
	dir := setupProject(t)
	_, errOut, code := runInDir(t, dir, []string{"coverage"})
	if code != 2 {
		t.Fatalf("want exit 2 without --profile, got %d", code)
	}
	if !strings.Contains(errOut, "--profile") {
		t.Errorf("want --profile usage error, got: %s", errOut)
	}
}

// Verifies: DES-002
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

// Verifies: DES-006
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

// Verifies: DES-006
func TestMatrix_designRows(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, "internal", "des_impl.go"),
		[]byte("package foo\n// Implements: DES-001\n"), 0o600)

	out, _, code := runInDir(t, dir, []string{"matrix"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "    [+T] DES-001") {
		t.Errorf("want indented DES-001 row with impl+test marks under SPEC-020, got: %s", out)
	}
	// SPEC-001 has no designs: its row must not be followed by a DES line.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "DES-") && !strings.Contains(line, "DES-001") {
			t.Errorf("unexpected DES row %q", line)
		}
	}
}

// Verifies: DES-006
func TestMatrix_specTestedViaDesigns(t *testing.T) {
	dir := setupProject(t)
	// SPEC-020 loses its direct test link but keeps DES-001 tested:
	// the matrix must mark it [++], matching the checker's untested-spec rule.
	_ = os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: DES-001
func TestFoo(t *testing.T) {}
`), 0o600)

	out, _, code := runInDir(t, dir, []string{"matrix"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "[++] SPEC-020") {
		t.Errorf("want SPEC-020 marked tested via its designs, got: %s", out)
	}
}

// Verifies: SPEC-062
//
// The --untested filter must honor tested-via-designs exactly as the [++] mark
// does: a spec decomposed into a tested design is satisfied and must not be
// listed, while a genuinely untested spec must be.
func TestMatrix_untestedHonorsDesigns(t *testing.T) {
	dir := setupProject(t)

	// REQ-F-001 owns SPEC-001 (direct test) and SPEC-020 (tested only via
	// DES-001), so its whole block is satisfied. REQ-F-002 owns SPEC-099,
	// which is genuinely untested.
	_ = os.WriteFile(filepath.Join(dir, "docs", "ledger", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
  - id: REQ-F-002
    title: Second requirement
    status: active
    phase: 1
`), 0o600)

	_ = os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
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
  - id: SPEC-099
    title: Genuinely untested spec
    verify: test
    status: implemented
    requirements: [REQ-F-002]
`), 0o600)

	// SPEC-020 keeps DES-001 (tested) but loses its direct test link.
	_ = os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(`package foo
// Verifies: SPEC-001
// Verifies: DES-001
func TestFoo(t *testing.T) {}
`), 0o600)

	out, _, code := runInDir(t, dir, []string{"matrix", "--untested"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if strings.Contains(out, "SPEC-020") {
		t.Errorf("SPEC-020 is tested via its designs and must not be listed as untested, got: %s", out)
	}
	if !strings.Contains(out, "SPEC-099") {
		t.Errorf("genuinely untested SPEC-099 must appear under --untested, got: %s", out)
	}
}

// Verifies: DES-001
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
	if !strings.Contains(out, "Designs:") {
		t.Errorf("want Designs line in output, got: %s", out)
	}
	if !strings.Contains(out, "1/1 tested") {
		t.Errorf("want design coverage 1/1 tested, got: %s", out)
	}
}

// Verifies: DES-001, SPEC-032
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

// Verifies: DES-001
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

// Verifies: DES-001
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

// Verifies: DES-001
func TestCheck_invalidRoot(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--root", "/nonexistent/path/xyz"}, &out, &errBuf)
	if code != exitError {
		t.Fatalf("want exit %d for invalid root, got %d", exitError, code)
	}
}

// Verifies: DES-001
func TestCheck_strict(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"check", "--strict"})
	if code != 0 {
		t.Fatalf("want exit 0 with --strict, got %d: %s", code, out)
	}
}

// Verifies: SPEC-040
func TestCheck_strictExemptsInProgressWork(t *testing.T) {
	dir := setupProject(t)
	// Planned spec with no test: fails --strict unless an in-progress
	// work package claims it.
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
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
  - id: SPEC-002
    title: Pre-work spec
    verify: test
    status: planned
    requirements: [REQ-F-001]
`), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"check", "--strict"})
	if code == 0 {
		t.Fatalf("unclaimed planned spec: want strict failure, got exit 0: %s", out)
	}

	pkg := filepath.Join(dir, "docs", "work", "my-work")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := "id: my-work\nstatus: in-progress\nspecs: [SPEC-002]\n"
	if err := os.WriteFile(filepath.Join(pkg, "work.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code = runInDir(t, dir, []string{"check", "--strict"})
	if code != 0 {
		t.Fatalf("claimed planned spec: want exit 0 under --strict, got %d: %s", code, out)
	}
}

// Verifies: SPEC-041
func TestCheck_plannedWithoutWork(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs", "work"), 0o750); err != nil {
		t.Fatal(err)
	}
	// Planned but tested spec: only planned-without-work applies.
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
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
  - id: SPEC-002
    title: Unclaimed planned spec
    verify: test
    status: planned
    requirements: [REQ-F-001]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "bar_test.go"), []byte(`package foo
// Verifies: SPEC-002
func TestBar(t *testing.T) {}
`), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("non-strict: want exit 0 (warning only), got %d: %s", code, out)
	}
	if !strings.Contains(out, "warning: planned-without-work: SPEC-002") {
		t.Errorf("want planned-without-work warning, got: %s", out)
	}

	out, _, code = runInDir(t, dir, []string{"check", "--strict"})
	if code != exitViolations {
		t.Fatalf("strict: want exit %d, got %d: %s", exitViolations, code, out)
	}
}

// Verifies: SPEC-038
func TestCheck_legacySpecDirLayout(t *testing.T) {
	// Legacy project: ledger under docs/spec and no .tdm.yaml at all.
	dir := setupProject(t)
	_ = os.Remove(filepath.Join(dir, ".tdm.yaml"))
	if err := os.Rename(filepath.Join(dir, "docs", "ledger"), filepath.Join(dir, "docs", "spec")); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("legacy layout: want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK for legacy docs/spec fallback, got: %s", out)
	}
}

// Verifies: DES-003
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

// Verifies: SPEC-064
func TestImpact_outsideRoot(t *testing.T) {
	dir := setupProject(t)
	// A path that escapes the repository root must be rejected, not analyzed as
	// an unmatched in-root path and printed as "No specs affected" (clean).
	out, errOut, code := runInDir(t, dir, []string{"impact", "../outside.go"})
	if code == 0 {
		t.Fatalf("want non-zero exit for out-of-root path, got 0: %s", out)
	}
	if strings.Contains(out, "No specs affected") {
		t.Errorf("out-of-root path reported as clean: %s", out)
	}
	if !strings.Contains(errOut, "outside the repository root") {
		t.Errorf("want out-of-root error on stderr, got: %s", errOut)
	}
}

// Verifies: DES-003
func TestImpact_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"impact", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-003
func TestImpact_missingFileArg(t *testing.T) {
	dir := setupProject(t)
	_, errOut, code := runInDir(t, dir, []string{"impact"})
	if code != exitError {
		t.Fatalf("want exit %d without a file arg, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "file path required") {
		t.Errorf("want file-required error, got: %s", errOut)
	}
}

// Verifies: DES-003
func TestImpact_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"impact", "internal/foo_test.go"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm impact:") {
		t.Errorf("want impact config error, got: %s", errOut)
	}
}

// Verifies: DES-003
func TestImpact_badLedger(t *testing.T) {
	dir := setupProject(t)
	writeBadLedger(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"impact", "internal/foo_test.go"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed ledger, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm impact:") {
		t.Errorf("want impact ledger error, got: %s", errOut)
	}
}

// Verifies: DES-003
func TestImpact_badTestScan(t *testing.T) {
	dir := setupProject(t)
	writeBadTestGo(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"impact", "internal/foo_test.go"})
	if code != exitError {
		t.Fatalf("want exit %d for unparseable test file, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm impact:") {
		t.Errorf("want impact scan error, got: %s", errOut)
	}
}

// Verifies: DES-003
func TestImpact_noSpecsAffected(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"impact", "README.md"})
	if code != 0 {
		t.Fatalf("want exit 0 for an unlinked file, got %d: %s", code, out)
	}
	if !strings.Contains(out, "No specs affected") {
		t.Errorf("want no-specs-affected message, got: %s", out)
	}
}

// Verifies: DES-009
func TestSnapshot(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	out, _, code := runInDir(t, dir, []string{"snapshot"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if !strings.Contains(out, "Designs: 1 total") {
		t.Errorf("want Designs summary line, got: %s", out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Error("snapshot file should not be empty")
	}
	if !strings.Contains(string(data), `"design_count":1`) {
		t.Errorf("want design_count in JSONL, got: %s", data)
	}
}

// Verifies: DES-009
func TestSnapshot_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"snapshot", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-009
func TestSnapshot_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"snapshot"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm snapshot:") {
		t.Errorf("want snapshot config error, got: %s", errOut)
	}
}

// Verifies: DES-009
func TestSnapshot_badLedger(t *testing.T) {
	dir := setupProject(t)
	writeBadLedger(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"snapshot"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed ledger, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm snapshot:") {
		t.Errorf("want snapshot ledger error, got: %s", errOut)
	}
}

// Verifies: DES-009
func TestSnapshot_badTestScan(t *testing.T) {
	dir := setupProject(t)
	writeBadTestGo(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"snapshot"})
	if code != exitError {
		t.Fatalf("want exit %d for unparseable test file, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm snapshot:") {
		t.Errorf("want snapshot scan error, got: %s", errOut)
	}
}

// Verifies: DES-009
func TestSnapshot_unwritablePath(t *testing.T) {
	// A --file whose parent directory does not exist makes snapshot.Append fail.
	dir := setupProject(t)
	bad := filepath.Join(dir, "no", "such", "dir", "metrics.jsonl")
	_, errOut, code := runInDir(t, dir, []string{"snapshot", "--file", bad})
	if code != exitError {
		t.Fatalf("want exit %d for unwritable output path, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm snapshot:") {
		t.Errorf("want snapshot write error, got: %s", errOut)
	}
}

// Verifies: SPEC-066
func TestSnapshotGate_skipWithoutBaseline(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	out, _, code := runInDir(t, dir, []string{"snapshot", "--gate"})
	if code != 0 {
		t.Fatalf("want exit 0 without a baseline, got %d: %s", code, out)
	}
	if !strings.Contains(out, "tdm snapshot SKIP") {
		t.Errorf("want SKIP line, got: %s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "tdm-metrics.jsonl")); !os.IsNotExist(err) {
		t.Error("gate mode must not create the metrics file")
	}
}

// Verifies: SPEC-066
func TestSnapshotGate_ok(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, _, code := runInDir(t, dir, []string{"snapshot"}); code != 0 {
		t.Fatalf("baseline snapshot failed with exit %d", code)
	}
	out, _, code := runInDir(t, dir, []string{"snapshot", "--gate"})
	if code != 0 {
		t.Fatalf("want exit 0 for unchanged metrics, got %d: %s", code, out)
	}
	if !strings.Contains(out, "tdm snapshot OK") {
		t.Errorf("want OK line, got: %s", out)
	}
	if !strings.Contains(out, "covered_reqs") {
		t.Errorf("want per-metric delta line, got: %s", out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "\n"); n != 1 {
		t.Errorf("gate mode must not append: want 1 JSONL line, got %d", n)
	}
}

// Verifies: SPEC-066
func TestSnapshotGate_regression(t *testing.T) {
	// 手書き baseline で covered_reqs と tested_specs を到達不能な値に
	// 膨らませ、現在値との比較が後退として検出されることを確認する。
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	baseline := `{"timestamp":"2026-01-01T00:00:00Z","covered_reqs":999,"tested_specs":999}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl"), []byte(baseline), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, code := runInDir(t, dir, []string{"snapshot", "--gate"})
	if code != exitViolations {
		t.Fatalf("want exit %d for regression, got %d: %s", exitViolations, code, out)
	}
	if !strings.Contains(out, "REGRESS") {
		t.Errorf("want REGRESS marker, got: %s", out)
	}
	if !strings.Contains(out, "tdm snapshot FAILED: 2 metric(s) regressed") {
		t.Errorf("want FAILED line with count, got: %s", out)
	}
	if !strings.Contains(out, "2026-01-01T00:00:00Z") {
		t.Errorf("want baseline timestamp in output, got: %s", out)
	}
}

// Verifies: SPEC-066
func TestSnapshotGate_corruptBaseline(t *testing.T) {
	dir := setupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl"), []byte("not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runInDir(t, dir, []string{"snapshot", "--gate"})
	if code != exitError {
		t.Fatalf("want exit %d for corrupt baseline, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm snapshot:") {
		t.Errorf("want snapshot parse error, got: %s", errOut)
	}
}

// Verifies: DES-005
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

// Verifies: DES-021
func TestLintWork_v2Manifest(t *testing.T) {
	dir := setupProject(t)
	pkg := filepath.Join(dir, "docs", "work", "my-work")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `id: my-work
branch: feature/my-work
status: in-progress
specs: [SPEC-001]
designs: [DES-001]
adrs: [ADR-0001]
tasks:
  - {id: T-1, title: do it, status: todo}
`
	if err := os.WriteFile(filepath.Join(pkg, "work.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"lint-work"})
	if code != 0 {
		t.Fatalf("valid v2 manifest: want exit 0, got %d: %s", code, out)
	}
}

// Verifies: DES-021
func TestLintWork_v2UnknownRef(t *testing.T) {
	dir := setupProject(t)
	pkg := filepath.Join(dir, "docs", "work", "my-work")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "work.yaml"), []byte("id: my-work\nstatus: in-progress\nspecs: [SPEC-999]\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"lint-work"})
	if code != exitViolations {
		t.Fatalf("unknown ref: want exit %d, got %d: %s", exitViolations, code, out)
	}
	if !strings.Contains(out, "unknown-ref") {
		t.Errorf("want unknown-ref violation, got: %s", out)
	}
}

// Verifies: DES-004
func TestInit_createsFiles(t *testing.T) {
	dir := t.TempDir()
	out, _, code := runInDir(t, dir, []string{"init"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "Initialized TDM at level 2") {
		t.Errorf("want level 2 init message, got: %s", out)
	}
	for _, f := range []string{".tdm.yaml", "docs/adr/template.md", "docs/ledger/requirements.yaml", "docs/ledger/specs.yaml", "docs/ledger/designs.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("want %s to exist: %v", f, err)
		}
	}
	if !strings.Contains(out, "DES") {
		t.Errorf("want DES mention in Next steps, got: %s", out)
	}

	adrTpl, err := os.ReadFile(filepath.Join(dir, "docs", "adr", "template.md")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(adrTpl), "enforces:") {
		t.Error("scaffolded ADR template must include the enforces frontmatter key (SPEC-036)")
	}

	tdmYML, err := os.ReadFile(filepath.Join(dir, ".tdm.yaml")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tdmYML), "coverage_default_floor") {
		t.Error("scaffolded .tdm.yaml must mention the coverage gate fields (ADR-0008)")
	}

	out, _, code = runInDir(t, dir, []string{"init"})
	if code != 0 {
		t.Fatalf("re-init: want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "skip .tdm.yaml") {
		t.Errorf("re-init must skip existing files, got: %s", out)
	}
}

// Verifies: DES-004
func TestInit_invalidLevel(t *testing.T) {
	dir := t.TempDir()
	_, errOut, code := runInDir(t, dir, []string{"init", "--level", "9"})
	if code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
	if !strings.Contains(errOut, "level must be 0-4") {
		t.Errorf("want level error, got: %s", errOut)
	}
}

// Verifies: DES-004
func TestInit_badFlag(t *testing.T) {
	dir := t.TempDir()
	_, _, code := runInDir(t, dir, []string{"init", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-004
func TestInit_lowLevelsNextSteps(t *testing.T) {
	for _, level := range []string{"0", "1"} {
		dir := t.TempDir()
		out, _, code := runInDir(t, dir, []string{"init", "-level", level})
		if code != 0 {
			t.Fatalf("level %s: want exit 0, got %d: %s", level, code, out)
		}
		if !strings.Contains(out, "tdm lint-adr") {
			t.Errorf("level %s: want lint-adr next step, got: %s", level, out)
		}
		// Levels <=1 must not scaffold the ledger.
		if _, err := os.Stat(filepath.Join(dir, "docs", "ledger", "specs.yaml")); !os.IsNotExist(err) {
			t.Errorf("level %s must not scaffold the ledger", level)
		}
	}
}

// Verifies: DES-004
func TestLevelName(t *testing.T) {
	cases := map[int]string{
		0: "Foundation",
		1: "Decisions",
		2: "Specifications",
		3: "Work Packages",
		4: "Full Process",
		9: "Unknown",
	}
	for level, want := range cases {
		if got := levelName(level); got != want {
			t.Errorf("levelName(%d) = %q, want %q", level, got, want)
		}
	}
}

func setupWorkPackage(t *testing.T, dir string) {
	t.Helper()
	wp := filepath.Join(dir, "docs", "work", "sample")
	if err := os.MkdirAll(wp, 0o750); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(wp, "plan.md"), []byte(`## Tasks

- T-1: First task
- T-2: Second task
`), 0o600)
	_ = os.WriteFile(filepath.Join(wp, "status.yaml"), []byte(`status: in-progress
branch: feature/sample
completed: [T-1]
`), 0o600)
}

// Verifies: DES-011
func TestWork_list(t *testing.T) {
	dir := setupProject(t)
	setupWorkPackage(t, dir)
	out, _, code := runInDir(t, dir, []string{"work"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "sample") || !strings.Contains(out, "1/2") {
		t.Errorf("want sample package with 1/2 tasks, got: %s", out)
	}
}

// Verifies: DES-011
func TestWork_detail(t *testing.T) {
	dir := setupProject(t)
	setupWorkPackage(t, dir)
	out, _, code := runInDir(t, dir, []string{"work", "sample"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	for _, want := range []string{"feature/sample", "[x] T-1", "[ ] T-2"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in detail output, got: %s", want, out)
		}
	}
}

// Verifies: DES-011
func TestWork_notFound(t *testing.T) {
	dir := setupProject(t)
	setupWorkPackage(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"work", "missing"})
	if code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
	if !strings.Contains(errOut, "not found") {
		t.Errorf("want not-found error, got: %s", errOut)
	}
}

// Verifies: DES-008
func TestServe_invalidPort(t *testing.T) {
	dir := setupProject(t)
	out, errOut, code := runInDir(t, dir, []string{"serve", "--port", "-1"})
	if code != 2 {
		t.Fatalf("want exit 2 for invalid port, got %d: %s", code, out)
	}
	if !strings.Contains(errOut, "tdm serve") {
		t.Errorf("want serve error message, got: %s", errOut)
	}
}

// Verifies: DES-008
func TestServe_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"serve", "--nope"})
	if code != 2 {
		t.Fatalf("want exit 2 for unknown flag, got %d", code)
	}
}

func gitAvailable(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...) // #nosec G204 -- fixed binary, args from test code
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func setupCommitProject(t *testing.T, pattern string) string {
	t.Helper()
	dir := setupProject(t)
	_ = os.RemoveAll(filepath.Join(dir, ".git"))
	if pattern != "" {
		cfg := "ledger_dir: docs/ledger\nadr_dir: docs/adr\ntest_patterns: [\"*_test.go\"]\n" +
			"work_dir: docs/work\ncommit_trailer_pattern: '" + pattern + "'\n"
		if err := os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(cfg), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pkg := filepath.Join(dir, "docs", "work", "my-work")
	if err := os.MkdirAll(pkg, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := "id: my-work\nstatus: in-progress\ntasks:\n  - {id: T-1, title: a, status: todo}\n"
	if err := os.WriteFile(filepath.Join(pkg, "work.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-b", "main")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-m", "chore: bootstrap [spec:my-work task:T-1]")
	gitIn(t, dir, "checkout", "-b", "feature/my-work")
	return dir
}

// Verifies: SPEC-042
func TestLintCommits_skipWithoutPattern(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"lint-commits"})
	if code != 0 {
		t.Fatalf("want exit 0 without pattern, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SKIP") {
		t.Errorf("want SKIP message, got: %s", out)
	}
}

// Verifies: SPEC-042
func TestLintCommits_validRange(t *testing.T) {
	gitAvailable(t)
	dir := setupCommitProject(t, `\[spec:(\S+)\s+task:(\S+)\]`)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-m", "feat(a): add a [spec:my-work task:T-1]")

	out, _, code := runInDir(t, dir, []string{"lint-commits"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK (1 commits)") {
		t.Errorf("want 1 linted commit, got: %s", out)
	}
}

// Verifies: SPEC-042
func TestLintCommits_violations(t *testing.T) {
	gitAvailable(t)
	dir := setupCommitProject(t, `\[spec:(\S+)\s+task:(\S+)\]`)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "a.txt")
	gitIn(t, dir, "commit", "-m", "fix stuff without trailer")
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "b.txt")
	gitIn(t, dir, "commit", "-m", "feat(b): add b [spec:my-work task:T-99]")

	out, _, code := runInDir(t, dir, []string{"lint-commits"})
	if code != exitViolations {
		t.Fatalf("want exit %d, got %d: %s", exitViolations, code, out)
	}
	if !strings.Contains(out, "commit-trailer") || !strings.Contains(out, "commit-task") {
		t.Errorf("want commit-trailer and commit-task violations, got: %s", out)
	}
}

// Verifies: SPEC-042
func TestLintCommits_badRange(t *testing.T) {
	gitAvailable(t)
	dir := setupCommitProject(t, `\[spec:(\S+)\s+task:(\S+)\]`)
	_, _, code := runInDir(t, dir, []string{"lint-commits", "--range", "nonexistent..HEAD"})
	if code != exitError {
		t.Fatalf("want exit %d for bad range, got %d", exitError, code)
	}
}

// Verifies: SPEC-044
func TestInit_level3ScaffoldsWorkReadme(t *testing.T) {
	dir := t.TempDir()
	out, _, code := runInDir(t, dir, []string{"init", "-level", "3"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "work", "README.md")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatalf("want docs/work/README.md scaffolded at level 3: %v", err)
	}
	if !strings.Contains(string(data), "work.yaml") {
		t.Errorf("README must document the work.yaml manifest, got: %s", data)
	}
	if !strings.Contains(out, "work.yaml") {
		t.Errorf("next steps must mention work.yaml, got: %s", out)
	}
}

// Verifies: SPEC-044
func TestInit_level2NoWorkReadme(t *testing.T) {
	dir := t.TempDir()
	_, _, code := runInDir(t, dir, []string{"init", "-level", "2"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "work")); !os.IsNotExist(err) {
		t.Error("level 2 must not scaffold docs/work")
	}
}

// Verifies: SPEC-045
func TestInit_level4ScaffoldsWorkflowAssets(t *testing.T) {
	dir := t.TempDir()
	out, _, code := runInDir(t, dir, []string{"init", "-level", "4"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	for _, f := range []string{
		".claude/skills/tdm-work/SKILL.md",
		".claude/skills/tdd-workflow/SKILL.md",
		"CLAUDE.md",
		"docs/work/README.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("want %s scaffolded at level 4: %v", f, err)
		}
	}
	if !strings.Contains(out, "Full Process") {
		t.Errorf("want Full Process level name, got: %s", out)
	}
}

// Verifies: SPEC-045
func TestInit_level3NoWorkflowAssets(t *testing.T) {
	dir := t.TempDir()
	_, _, code := runInDir(t, dir, []string{"init", "-level", "3"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
	for _, f := range []string{".claude", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); !os.IsNotExist(err) {
			t.Errorf("level 3 must not scaffold %s", f)
		}
	}
}

// Verifies: SPEC-046
func TestCoverage_byDesign(t *testing.T) {
	dir := setupProject(t)
	if err := os.WriteFile(filepath.Join(dir, "internal", "foo.go"), []byte(`package foo
// Implements: DES-001
func Foo() {}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	profile := "mode: atomic\n" +
		"example.com/proj/internal/foo.go:1.1,5.2 4 3\n" +
		"example.com/proj/internal/foo.go:7.1,9.2 4 0\n"
	profilePath := filepath.Join(dir, "cover.out")
	if err := os.WriteFile(profilePath, []byte(profile), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "DES-001") || !strings.Contains(out, "50.0%") {
		t.Errorf("want DES-001 at 50.0%%, got: %s", out)
	}
	if !strings.Contains(out, "Test design") {
		t.Errorf("want ledger title in output, got: %s", out)
	}
}

// Verifies: SPEC-046
func TestCoverage_byDesignNoLinks(t *testing.T) {
	dir := setupProject(t)
	profilePath := filepath.Join(dir, "cover.out")
	if err := os.WriteFile(profilePath, []byte("mode: atomic\nexample.com/proj/internal/foo.go:1.1,5.2 4 3\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "no Implements-linked coverage") {
		t.Errorf("want empty-state message, got: %s", out)
	}
}

// writeCLIReferenceDoc writes a doc whose CLI Reference fence lists the
// given commands.
func writeCLIReferenceDoc(t *testing.T, dir, name string, commands []string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("# Tool\n\n## CLI Reference\n\n```\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "tdm %s   summary\n", c)
	}
	b.WriteString("```\n")
	if err := os.WriteFile(filepath.Join(dir, name), []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Verifies: SPEC-049
func TestLintDocs_skip(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"lint-docs"})
	if code != 0 {
		t.Fatalf("want exit 0 when not configured, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SKIP") {
		t.Errorf("want SKIP without cli_reference_docs, got: %s", out)
	}
}

// Verifies: SPEC-049
func TestLintDocs_ok(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
cli_reference_docs: [REFERENCE.md]
`), 0o600)
	writeCLIReferenceDoc(t, dir, "REFERENCE.md", visibleCommandNames())

	out, _, code := runInDir(t, dir, []string{"lint-docs"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK, got: %s", out)
	}
}

// Verifies: SPEC-049
func TestLintDocs_undocumentedCommand(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
cli_reference_docs: [REFERENCE.md]
`), 0o600)
	commands := visibleCommandNames()
	writeCLIReferenceDoc(t, dir, "REFERENCE.md", commands[1:]) // drop one

	out, _, code := runInDir(t, dir, []string{"lint-docs"})
	if code != 1 {
		t.Fatalf("want exit 1 for undocumented command, got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") || !strings.Contains(out, "undocumented-command") ||
		!strings.Contains(out, commands[0]) {
		t.Errorf("want undocumented-command violation for %q, got: %s", commands[0], out)
	}
}

// Verifies: SPEC-049
func TestLintDocs_unknownDocumentedCommand(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
cli_reference_docs: [REFERENCE.md]
`), 0o600)
	writeCLIReferenceDoc(t, dir, "REFERENCE.md", append(visibleCommandNames(), "bogus"))

	out, _, code := runInDir(t, dir, []string{"lint-docs"})
	if code != 1 {
		t.Fatalf("want exit 1 for unknown documented command, got %d: %s", code, out)
	}
	if !strings.Contains(out, "unknown-command-doc") || !strings.Contains(out, "bogus") {
		t.Errorf("want unknown-command-doc violation for bogus, got: %s", out)
	}
}

// Verifies: SPEC-049
func TestLintDocs_missingFile(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
cli_reference_docs: [NOPE.md]
`), 0o600)

	_, errOut, code := runInDir(t, dir, []string{"lint-docs"})
	if code != 2 {
		t.Fatalf("want exit 2 for unreadable file, got %d", code)
	}
	if !strings.Contains(errOut, "NOPE.md") {
		t.Errorf("want file name in error, got: %s", errOut)
	}
}

// Verifies: SPEC-049
func TestUsage_listsEveryRegisteredCommand(t *testing.T) {
	var buf strings.Builder
	printUsage(&buf)
	for _, c := range cliCommands() {
		if !strings.Contains(buf.String(), c.name) {
			t.Errorf("usage output must list %q", c.name)
		}
	}
	if !strings.Contains(buf.String(), "(no command)") {
		t.Error("usage output must keep the dashboard line")
	}
}

const gremlinsReport = `Starting...
Gathering coverage... done in 406ms
      KILLED CONDITIONALS_NEGATION at byid.go:32:18
       LIVED CONDITIONALS_BOUNDARY at byid.go:106:63
Mutation testing completed in 16 seconds
Killed: 41, Lived: 1, Not covered: 0
`

func setupMutationProject(t *testing.T, baseline string) string {
	t.Helper()
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
mutation_baseline: mutation-baseline.yaml
`), 0o600)
	if err := os.WriteFile(filepath.Join(dir, "mutation-baseline.yaml"), []byte(baseline), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.log"), []byte(gremlinsReport), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Verifies: SPEC-050
func TestMutationDiff_skip(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"mutation-diff"})
	if code != 0 {
		t.Fatalf("want exit 0 when not configured, got %d: %s", code, out)
	}
	if !strings.Contains(out, "SKIP") {
		t.Errorf("want SKIP without mutation_baseline, got: %s", out)
	}
}

// Verifies: SPEC-050
func TestMutationDiff_allAccepted(t *testing.T) {
	dir := setupMutationProject(t, `
accepted:
  - file: internal/coverage/byid.go
    line: 106
    type: CONDITIONALS_BOUNDARY
    reason: sort comparator boundary, equivalent mutant
`)
	out, _, code := runInDir(t, dir, []string{"mutation-diff", filepath.Join(dir, "report.log")})
	if code != 0 {
		t.Fatalf("want exit 0 with all lived accepted, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") || !strings.Contains(out, "known") {
		t.Errorf("want OK with known line, got: %s", out)
	}
}

// Verifies: SPEC-050
func TestMutationDiff_newLivedMutant(t *testing.T) {
	dir := setupMutationProject(t, `
accepted:
  - file: internal/coverage/other.go
    line: 9
    type: ARITHMETIC_BASE
    reason: some other package's mutant
`)
	out, _, code := runInDir(t, dir, []string{"mutation-diff", filepath.Join(dir, "report.log")})
	if code != 1 {
		t.Fatalf("want exit 1 for new lived mutant, got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") || !strings.Contains(out, "NEW") ||
		!strings.Contains(out, "byid.go:106") {
		t.Errorf("want NEW + FAILED for byid.go:106, got: %s", out)
	}
	// The unmatched entry is informational, never a failure by itself.
	if !strings.Contains(out, "stale") {
		t.Errorf("want stale listing for unmatched baseline entry, got: %s", out)
	}
}

// Verifies: SPEC-050
func TestMutationDiff_invalidBaseline(t *testing.T) {
	dir := setupMutationProject(t, `
accepted:
  - file: internal/coverage/byid.go
    line: 106
    type: CONDITIONALS_BOUNDARY
`)
	_, errOut, code := runInDir(t, dir, []string{"mutation-diff", filepath.Join(dir, "report.log")})
	if code != 2 {
		t.Fatalf("want exit 2 for baseline entry without reason, got %d", code)
	}
	if !strings.Contains(errOut, "reason") {
		t.Errorf("want reason requirement in error, got: %s", errOut)
	}
}

// Verifies: SPEC-050
func TestMutationDiff_missingReport(t *testing.T) {
	dir := setupMutationProject(t, "accepted: []\n")
	_, errOut, code := runInDir(t, dir, []string{"mutation-diff", filepath.Join(dir, "nope.log")})
	if code != 2 {
		t.Fatalf("want exit 2 for missing report file, got %d", code)
	}
	if !strings.Contains(errOut, "nope.log") {
		t.Errorf("want file name in error, got: %s", errOut)
	}
}

// Verifies: SPEC-048
func TestCoverage_byDesignGate(t *testing.T) {
	dir := setupProject(t)
	// Phase 1: default floor only. An override for an entry with no coverage
	// would be an orphaned floor and fail the gate (SPEC-060), so it is added
	// only in phase 2 where DES-002 exists.
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_by_design_floor: 40
`), 0o600)
	if err := os.WriteFile(filepath.Join(dir, "internal", "foo.go"), []byte(`package foo
// Implements: DES-001
func Foo() {}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	profilePath := writeCoverProfile(t, dir, `mode: atomic
example.com/proj/internal/foo.go:1.1,5.2 4 3
example.com/proj/internal/foo.go:7.1,9.2 4 0
`)

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design", "--gate"})
	if code != 0 {
		t.Fatalf("want exit 0 (50 >= floor 40), got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") || !strings.Contains(out, "ok  ") {
		t.Errorf("want OK and ok line in gate output, got: %s", out)
	}

	// Phase 2: per-ID override raises the floor above DES-002's measured
	// coverage. DES-002 now has a linked file, so the override is matched.
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_by_design_floor: 40
coverage_by_design_floors:
  DES-002: 80
`), 0o600)
	if err := os.WriteFile(filepath.Join(dir, "internal", "bar.go"), []byte(`package foo
// Implements: DES-002
func Bar() {}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	profilePath = writeCoverProfile(t, dir, `mode: atomic
example.com/proj/internal/foo.go:1.1,5.2 4 3
example.com/proj/internal/bar.go:1.1,5.2 4 2
example.com/proj/internal/bar.go:7.1,9.2 4 0
`)
	out, _, code = runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design", "--gate"})
	if code != 1 {
		t.Fatalf("want exit 1 (DES-002 50 < override 80), got %d: %s", code, out)
	}
	if !strings.Contains(out, "FAILED") || !strings.Contains(out, "LOW ") || !strings.Contains(out, "DES-002") {
		t.Errorf("want FAILED with LOW line for DES-002, got: %s", out)
	}
}

// Verifies: SPEC-048
func TestCoverage_byDesignGateWithoutFloors(t *testing.T) {
	dir := setupProject(t)
	// Package floors alone must not satisfy the by-design gate.
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_default_floor: 85
`), 0o600)
	profilePath := writeCoverProfile(t, dir, `mode: atomic
example.com/proj/internal/foo.go:1.1,5.2 4 3
`)

	_, errOut, code := runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design", "--gate"})
	if code != 2 {
		t.Fatalf("want exit 2 when no by-design floors configured, got %d", code)
	}
	if !strings.Contains(errOut, "no by-design coverage floors") {
		t.Errorf("want by-design floor config error, got: %s", errOut)
	}
}

// Verifies: SPEC-048
func TestCoverage_byDesignGateNoLinks(t *testing.T) {
	dir := setupProject(t)
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: docs/ledger
adr_dir: docs/adr
test_patterns: ["*_test.go"]
coverage_by_design_floor: 70
`), 0o600)
	profilePath := writeCoverProfile(t, dir, `mode: atomic
example.com/proj/internal/foo.go:1.1,5.2 4 3
`)

	out, _, code := runInDir(t, dir, []string{"coverage", "--profile", profilePath, "--by-design", "--gate"})
	if code != 0 {
		t.Fatalf("want exit 0 with nothing to gate, got %d: %s", code, out)
	}
	if !strings.Contains(out, "no Implements-linked coverage") {
		t.Errorf("want empty-state message, got: %s", out)
	}
}

func writeSecondADR(t *testing.T, dir string) {
	t.Helper()
	adr2 := `---
last-validated: 2026-01-02
phase: current
depends-on: ADR-0001
supersedes:
see-also:
---

# ADR-0002: Second Decision

## Status
Proposed

## Context
Builds on the first.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | ... | ... |

## Decision
We decided again.

## Consequences

### Easier
- Stuff

### Harder / Trade-offs
- Other stuff

## Enforcement
- **Automated**: tests
- **Review**: checklist
`
	if err := os.WriteFile(filepath.Join(dir, "docs", "adr", "0002-second.md"), []byte(adr2), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Verifies: DES-002
func TestADR_detail(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"adr", "1"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "ADR-0001") || !strings.Contains(out, "Test Decision") {
		t.Errorf("want ADR-0001 header in detail, got: %s", out)
	}
	if !strings.Contains(out, "Accepted") {
		t.Errorf("want status in detail, got: %s", out)
	}
}

// Verifies: DES-002
func TestADR_detailNotFound(t *testing.T) {
	dir := setupProject(t)
	_, errOut, code := runInDir(t, dir, []string{"adr", "999"})
	if code != exitError {
		t.Fatalf("want exit %d for missing ADR, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "not found") {
		t.Errorf("want 'not found' on stderr, got: %s", errOut)
	}
}

// Verifies: DES-002
func TestADR_detailBadNumber(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"adr", "abc"})
	if code != exitError {
		t.Fatalf("want exit %d for non-integer arg, got %d", exitError, code)
	}
}

// Verifies: DES-002
func TestADR_graph(t *testing.T) {
	dir := setupProject(t)
	writeSecondADR(t, dir)

	out, _, code := runInDir(t, dir, []string{"adr", "--graph"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if !strings.Contains(out, "ADR Dependency Graph") {
		t.Errorf("want graph header, got: %s", out)
	}
	if !strings.Contains(out, "depends-on") || !strings.Contains(out, "ADR-0001") {
		t.Errorf("want a depends-on edge to ADR-0001, got: %s", out)
	}
}

// Verifies: DES-002
func TestADR_graphNoEdges(t *testing.T) {
	dir := setupProject(t)
	out, _, code := runInDir(t, dir, []string{"adr", "--graph"})
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s", code, out)
	}
	if strings.Contains(out, "-->") {
		t.Errorf("single ADR without relations must render no edges, got: %s", out)
	}
}

// writeBadTestGo drops a *_test.go file that fails to parse, forcing
// scanner.CollectTestLinks to return an error.
func writeBadTestGo(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "internal", "broken_test.go"),
		[]byte("package foo\nfunc {\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// writeBadLedger overwrites specs.yaml with malformed YAML so ledger.Load fails.
func writeBadLedger(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"),
		[]byte("specs: [oops"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// writeBadConfig overwrites .tdm.yaml with malformed YAML so resolveConfig fails.
func writeBadConfig(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".tdm.yaml"),
		[]byte("ledger_dir: [oops"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Verifies: DES-001
func TestFindRoot_walksToParent(t *testing.T) {
	// From a subdirectory with no marker, findRoot must climb to the
	// project root that holds .git.
	dir := setupProject(t)
	out, _, code := runInDir(t, filepath.Join(dir, "internal"), []string{"check"})
	if code != 0 {
		t.Fatalf("want exit 0 from subdir, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK from subdir-resolved root, got: %s", out)
	}
}

// Verifies: DES-001
func TestFindRoot_noMarkerFallsBackToCwd(t *testing.T) {
	// A bare directory with no .git/.tdm.yaml exercises findRoot's
	// walk-to-filesystem-root fallback; ledger.Load then fails.
	dir := t.TempDir()
	_, errOut, code := runInDir(t, dir, []string{"check"})
	if code != exitError {
		t.Fatalf("want exit %d without a ledger, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm check:") {
		t.Errorf("want check error on stderr, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestCheck_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"check", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-001
func TestCheck_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"check"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm check:") {
		t.Errorf("want check config error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestCheck_badLedger(t *testing.T) {
	dir := setupProject(t)
	writeBadLedger(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"check"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed ledger, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm check:") {
		t.Errorf("want check ledger error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestCheck_badTestScan(t *testing.T) {
	dir := setupProject(t)
	writeBadTestGo(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"check"})
	if code != exitError {
		t.Fatalf("want exit %d for unparseable test file, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm check:") {
		t.Errorf("want check scan error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestCheck_missingADRDirStillRuns(t *testing.T) {
	// loadADRs must swallow a missing ADR directory and let check proceed.
	dir := setupProject(t)
	if err := os.RemoveAll(filepath.Join(dir, "docs", "adr")); err != nil {
		t.Fatal(err)
	}
	out, _, code := runInDir(t, dir, []string{"check"})
	if code != 0 {
		t.Fatalf("want exit 0 without docs/adr, got %d: %s", code, out)
	}
	if !strings.Contains(out, "OK") {
		t.Errorf("want OK without docs/adr, got: %s", out)
	}
}

// Verifies: DES-001
func TestLintADR_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"lint-adr", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-001
func TestLintADR_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"lint-adr"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm lint-adr:") {
		t.Errorf("want lint-adr config error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestLintADR_missingDir(t *testing.T) {
	dir := setupProject(t)
	if err := os.RemoveAll(filepath.Join(dir, "docs", "adr")); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runInDir(t, dir, []string{"lint-adr"})
	if code != exitError {
		t.Fatalf("want exit %d when ADR dir missing, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm lint-adr:") {
		t.Errorf("want lint-adr dir error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestLintADR_reportsViolations(t *testing.T) {
	dir := setupProject(t)
	// An ADR missing all required sections/frontmatter yields errors.
	if err := os.WriteFile(filepath.Join(dir, "docs", "adr", "0002-bad.md"),
		[]byte("# ADR-0002: Bad\n\nno frontmatter, no sections\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, code := runInDir(t, dir, []string{"lint-adr"})
	if code != exitViolations {
		t.Fatalf("want exit %d for malformed ADR, got %d: %s", exitViolations, code, out)
	}
	if !strings.Contains(out, "FAILED") {
		t.Errorf("want FAILED in lint-adr output, got: %s", out)
	}
}

// Verifies: DES-001
func TestJSON_badFlag(t *testing.T) {
	dir := setupProject(t)
	_, _, code := runInDir(t, dir, []string{"json", "-nope"})
	if code != exitError {
		t.Fatalf("want exit %d for unknown flag, got %d", exitError, code)
	}
}

// Verifies: DES-001
func TestJSON_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"json"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm json:") {
		t.Errorf("want json config error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestJSON_badLedger(t *testing.T) {
	dir := setupProject(t)
	writeBadLedger(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"json"})
	if code != exitError {
		t.Fatalf("want exit %d for malformed ledger, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm json:") {
		t.Errorf("want json ledger error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestJSON_badTestScan(t *testing.T) {
	dir := setupProject(t)
	writeBadTestGo(t, dir)
	_, errOut, code := runInDir(t, dir, []string{"json"})
	if code != exitError {
		t.Fatalf("want exit %d for unparseable test file, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm json:") {
		t.Errorf("want json scan error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestDashboard_badConfig(t *testing.T) {
	dir := setupProject(t)
	writeBadConfig(t, dir)
	_, errOut, code := runInDir(t, dir, nil)
	if code != exitError {
		t.Fatalf("want exit %d for malformed .tdm.yaml, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm:") {
		t.Errorf("want dashboard config error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestDashboard_badTestScan(t *testing.T) {
	dir := setupProject(t)
	writeBadTestGo(t, dir)
	_, errOut, code := runInDir(t, dir, nil)
	if code != exitError {
		t.Fatalf("want exit %d for unparseable test file, got %d", exitError, code)
	}
	if !strings.Contains(errOut, "tdm:") {
		t.Errorf("want dashboard scan error, got: %s", errOut)
	}
}

// Verifies: DES-001
func TestDashboard_zeroDenominatorPercentages(t *testing.T) {
	// No active requirements and no testable specs/designs drives every
	// pct() call through its divide-by-zero (100%) branch.
	dir := setupProject(t)
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "requirements.yaml"), []byte(`
requirements:
  - id: REQ-F-001
    title: Deferred requirement
    status: deferred
    phase: 1
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Manual spec
    verify: manual
    status: implemented
    requirements: [REQ-F-001]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "designs.yaml"), []byte(`
designs:
  - id: DES-001
    title: Manual design
    spec: SPEC-001
    verify: manual
    status: implemented
`), 0o600); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runInDir(t, dir, nil)
	if code != 0 {
		t.Fatalf("want exit 0, got %d: %s / %s", code, out, errOut)
	}
	if !strings.Contains(out, "(100%)") {
		t.Errorf("want 100%% for zero-denominator coverage, got: %s", out)
	}
}
