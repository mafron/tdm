package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// setupMatrixProject layers a ledger holding every spec and design state onto
// setupProject, so one fixture drives every mark the matrix can print.
func setupMatrixProject(t *testing.T) string {
	t.Helper()
	dir := setupProject(t)

	write := func(rel, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write("docs/ledger/requirements.yaml", `
requirements:
  - id: REQ-F-001
    title: Requirement carrying every spec state
    status: active
    phase: 1
  - id: REQ-F-002
    title: Requirement with no specs
    status: active
    phase: 2
  - id: REQ-F-003
    title: Dropped requirement
    status: dropped
    phase: 1
  - id: REQ-F-004
    title: Planned backlog requirement
    status: planned
    phase: 1
`)

	write("docs/ledger/specs.yaml", `
specs:
  - id: SPEC-001
    title: Tested spec
    requirements: [REQ-F-001]
    verify: test
    status: implemented
  - id: SPEC-002
    title: Untested spec with a deliberately long title that must be truncated in the matrix
    requirements: [REQ-F-001]
    verify: test
    status: implemented
  - id: SPEC-003
    title: Planned spec
    requirements: [REQ-F-001]
    verify: test
    status: planned
  - id: SPEC-004
    title: Manual spec
    requirements: [REQ-F-001]
    verify: manual
    status: implemented
    manual_procedure: Run it by hand.
  - id: SPEC-005
    title: Spec decomposed into designs
    requirements: [REQ-F-001]
    verify: test
    status: implemented
`)

	write("docs/ledger/designs.yaml", `
designs:
  - id: DES-100
    title: Tested and implemented design
    spec: SPEC-005
    verify: test
    status: implemented
  - id: DES-101
    title: Manual design
    spec: SPEC-005
    verify: manual
    status: implemented
  - id: DES-102
    title: Planned design
    spec: SPEC-003
    verify: test
    status: planned
`)

	// SPEC-005 is never named directly: it may only come out tested through
	// DES-100, which is what testedViaDesigns exists to decide.
	write("internal/foo_test.go", `package foo
// Verifies: SPEC-001
// Verifies: DES-100
func TestFoo(t *testing.T) {}
`)
	write("internal/des_impl.go", `package foo
// Implements: DES-100
`)

	return dir
}

// Verifies: DES-006
func TestMatrix_marksEverySpecState(t *testing.T) {
	dir := setupMatrixProject(t)

	out, errOut, code := runInDir(t, dir, []string{"matrix"})
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}

	want := []string{
		"[++] SPEC-001",
		"[!?] SPEC-002",
		"[..] SPEC-003",
		"[M+] SPEC-004",
		"[++] SPEC-005", // tested only via DES-100
		"[+T] DES-100",
		"[ M] DES-101",
		"[..] DES-102",
		"[!] NO SPECS", // REQ-F-002
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output is missing %q\n---\n%s", w, out)
		}
	}

	if strings.Contains(out, "REQ-F-003") {
		t.Errorf("dropped requirement must not render\n---\n%s", out)
	}
	if !strings.Contains(out, "Untested spec with a deliberately long title that must be...") {
		t.Errorf("long spec title must be truncated to 60\n---\n%s", out)
	}
}

// Verifies: DES-025
func TestMatrix_plannedReqRendered(t *testing.T) {
	dir := setupMatrixProject(t)

	out, errOut, code := runInDir(t, dir, []string{"matrix"})
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}

	if !strings.Contains(out, "REQ-F-004  (phase 1)  [planned]  Planned backlog requirement") {
		t.Errorf("planned requirement must render with a [planned] tag\n---\n%s", out)
	}
	// spec 無し planned はバックログの正常状態: NO SPECS は active (REQ-F-002) の 1 回だけ。
	if n := strings.Count(out, "[!] NO SPECS"); n != 1 {
		t.Errorf("NO SPECS alarm must fire only for the active spec-less requirement, got %d\n---\n%s", n, out)
	}
	// active 行のフォーマットは不変。
	if !strings.Contains(out, "REQ-F-001  (phase 1)  Requirement carrying every spec state") {
		t.Errorf("active requirement line format must be unchanged\n---\n%s", out)
	}
}

// Verifies: DES-006
func TestMatrix_phaseFilter(t *testing.T) {
	dir := setupMatrixProject(t)

	out, errOut, code := runInDir(t, dir, []string{"matrix", "--phase", "2"})
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "REQ-F-002") {
		t.Errorf("phase 2 requirement must render\n---\n%s", out)
	}
	if strings.Contains(out, "REQ-F-001") {
		t.Errorf("phase 1 requirement must be filtered out\n---\n%s", out)
	}
}

// Verifies: DES-006
//
// --untested keeps a requirement only while one of its verify=test specs has
// no test. REQ-F-002 has no specs at all, so it has nothing untested and must
// drop out — the empty-spec list is not an untested list.
func TestMatrix_untestedFilter(t *testing.T) {
	dir := setupMatrixProject(t)

	out, errOut, code := runInDir(t, dir, []string{"matrix", "--untested"})
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "REQ-F-001") {
		t.Errorf("requirement holding untested SPEC-002 must render\n---\n%s", out)
	}
	if strings.Contains(out, "REQ-F-002") {
		t.Errorf("requirement with no specs must not render under --untested\n---\n%s", out)
	}
}

// Verifies: DES-006
func TestMatrix_errorPaths(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		corrupt bool
	}{
		{name: "unknown flag", args: []string{"matrix", "--nope"}},
		{name: "unreadable ledger", args: []string{"matrix"}, corrupt: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := setupMatrixProject(t)
			if tc.corrupt {
				if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"),
					[]byte("specs: [oh no\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, _, code := runInDir(t, dir, tc.args)
			if code != exitError {
				t.Errorf("exit = %d, want %d", code, exitError)
			}
		})
	}
}

// Verifies: DES-006
func TestMatrixMark(t *testing.T) {
	t.Parallel()
	tested := map[string]bool{"SPEC-001": true, "DES-100": true}

	cases := []struct {
		name    string
		spec    model.Spec
		designs []model.Design
		want    string
	}{
		{
			name: "planned outranks everything",
			spec: model.Spec{ID: "SPEC-003", Verify: "manual", Status: "planned"},
			want: "[..]",
		},
		{
			name: "manual",
			spec: model.Spec{ID: "SPEC-004", Verify: "manual", Status: "implemented"},
			want: "[M+]",
		},
		{
			name: "tested directly",
			spec: model.Spec{ID: "SPEC-001", Verify: "test", Status: "implemented"},
			want: "[++]",
		},
		{
			name:    "tested only through its designs",
			spec:    model.Spec{ID: "SPEC-005", Verify: "test", Status: "implemented"},
			designs: []model.Design{{ID: "DES-100", Verify: "test"}, {ID: "DES-101", Verify: "manual"}},
			want:    "[++]",
		},
		{
			name:    "one untested design sinks the spec",
			spec:    model.Spec{ID: "SPEC-005", Verify: "test", Status: "implemented"},
			designs: []model.Design{{ID: "DES-100", Verify: "test"}, {ID: "DES-999", Verify: "test"}},
			want:    "[!?]",
		},
		{
			name: "untested and undecomposed",
			spec: model.Spec{ID: "SPEC-002", Verify: "test", Status: "implemented"},
			want: "[!?]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matrixMark(tc.spec, tested, tc.designs); got != tc.want {
				t.Errorf("matrixMark(%s) = %q, want %q", tc.spec.ID, got, tc.want)
			}
		})
	}
}

// Verifies: DES-006
//
// A spec with no designs is not vacuously tested: an empty design list must
// come back false, or every undecomposed spec would read as covered.
func TestTestedViaDesigns(t *testing.T) {
	t.Parallel()
	tested := map[string]bool{"DES-100": true}

	cases := []struct {
		name    string
		designs []model.Design
		want    bool
	}{
		{name: "no designs", want: false},
		{name: "every test design tested", designs: []model.Design{{ID: "DES-100", Verify: "test"}}, want: true},
		{name: "manual designs are not required to be tested", designs: []model.Design{{ID: "DES-100", Verify: "test"}, {ID: "DES-101", Verify: "manual"}}, want: true},
		{name: "one untested test design", designs: []model.Design{{ID: "DES-100", Verify: "test"}, {ID: "DES-999", Verify: "test"}}, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := testedViaDesigns(tc.designs, tested); got != tc.want {
				t.Errorf("testedViaDesigns() = %v, want %v", got, tc.want)
			}
		})
	}
}

// Verifies: DES-006
func TestDesMark(t *testing.T) {
	t.Parallel()
	tested := map[string]bool{"DES-100": true}
	impl := map[string]bool{"DES-100": true, "DES-102": true}

	cases := []struct {
		name   string
		design model.Design
		want   string
	}{
		{name: "planned outranks everything", design: model.Design{ID: "DES-102", Verify: "test", Status: "planned"}, want: "[..]"},
		{name: "implemented and tested", design: model.Design{ID: "DES-100", Verify: "test", Status: "implemented"}, want: "[+T]"},
		{name: "manual beats the test map", design: model.Design{ID: "DES-100", Verify: "manual", Status: "implemented"}, want: "[+M]"},
		{name: "neither implemented nor tested", design: model.Design{ID: "DES-999", Verify: "test", Status: "implemented"}, want: "[  ]"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := desMark(tc.design, tested, impl); got != tc.want {
				t.Errorf("desMark(%s) = %q, want %q", tc.design.ID, got, tc.want)
			}
		})
	}
}

// Verifies: DES-006
func TestTruncate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{name: "shorter than the limit is untouched", in: "short", n: 10, want: "short"},
		{name: "exactly the limit is untouched", in: "exactly10!", n: 10, want: "exactly10!"},
		{name: "over the limit keeps n runes including the ellipsis", in: "abcdefghijk", n: 10, want: "abcdefg..."},
		// Newlines are flattened first, or a wrapped title would break the row.
		{name: "newlines are flattened", in: "two\nlines", n: 20, want: "two lines"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncate(tc.in, tc.n); got != tc.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
		})
	}
}
