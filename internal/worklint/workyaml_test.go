package worklint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
)

func v2Context() Context {
	return Context{
		Ledger: &model.Ledger{
			Specs: []model.Spec{
				{ID: "SPEC-001", Status: "implemented"},
				{ID: "SPEC-002", Status: "planned"},
			},
			Designs: []model.Design{
				{ID: "DES-001", Spec: "SPEC-001", Status: "implemented"},
				{ID: "DES-002", Spec: "SPEC-001", Status: "planned"},
			},
		},
		ADRs: []adr.ADR{
			{Number: 1, Status: "Accepted"},
			{Number: 2, Status: "Proposed"},
		},
	}
}

func writeV2Pkg(t *testing.T, workDir, name, manifest string) {
	t.Helper()
	dir := filepath.Join(workDir, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "work.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rulesOf(vs []Violation) []string {
	rules := make([]string, len(vs))
	for i, v := range vs {
		rules[i] = v.Rule
	}
	return rules
}

func hasRule(vs []Violation, rule string) bool {
	for _, v := range vs {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

// Verifies: DES-021
func TestLintWorkV2_valid(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "my-work", `id: my-work
branch: feature/my-work
status: in-progress
specs: [SPEC-001, SPEC-002]
designs: [DES-002]
adrs: [ADR-0002]
tasks:
  - {id: T-1, title: first, status: done}
  - {id: T-2, title: second, status: todo}
notes: |
  Background.
`)

	vs, err := LintWorkDir(dir, v2Context())
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none (v2 dir must not require spec.md)", vs)
	}
}

// Verifies: DES-021
func TestLintWorkV2_parseFailure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "bad", "id: [unclosed\n")

	vs, err := LintWorkDir(dir, v2Context())
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 1 || vs[0].Rule != RuleParse {
		t.Errorf("violations = %v, want one %q", vs, RuleParse)
	}
}

// Verifies: DES-021
func TestLintWorkV2_fieldViolations(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: other-name
status: doing
tasks:
  - {id: "", title: no id, status: todo}
  - {id: T-2, title: bad status, status: waiting}
`)

	vs, err := LintWork(dir, "pkg", v2Context())
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if n := len(vs); n != 4 {
		t.Fatalf("violations = %v, want 4 field violations", vs)
	}
	for _, v := range vs {
		if v.Rule != RuleField {
			t.Errorf("rule = %q, want %q (%s)", v.Rule, RuleField, v.Detail)
		}
	}
}

// Verifies: DES-021
func TestLintWorkV2_duplicateTaskID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: pkg
status: in-progress
tasks:
  - {id: T-1, title: a, status: done}
  - {id: T-1, title: b, status: todo}
`)

	vs, err := LintWork(dir, "pkg", v2Context())
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if len(vs) != 1 || vs[0].Rule != RuleTaskID {
		t.Errorf("violations = %v, want one %q", vs, RuleTaskID)
	}
}

// Verifies: DES-021
func TestLintWorkV2_unknownRefs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: pkg
status: in-progress
specs: [SPEC-999]
designs: [DES-999]
adrs: [ADR-9999]
`)

	vs, err := LintWork(dir, "pkg", v2Context())
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if len(vs) != 3 {
		t.Fatalf("violations = %v, want 3 unknown-ref", vs)
	}
	for _, v := range vs {
		if v.Rule != RuleUnknownRef {
			t.Errorf("rule = %q, want %q (%s)", v.Rule, RuleUnknownRef, v.Detail)
		}
	}
}

// Verifies: DES-021
func TestLintWorkV2_statusConsistency(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: pkg
status: completed
specs: [SPEC-002]
designs: [DES-002]
adrs: [ADR-0002]
tasks:
  - {id: T-1, title: unfinished, status: todo}
`)

	vs, err := LintWork(dir, "pkg", v2Context())
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	// planned SPEC-002, planned DES-002, Proposed ADR-0002, todo T-1
	if len(vs) != 4 {
		t.Fatalf("violations = %v (%v), want 4 status-consistency", vs, rulesOf(vs))
	}
	for _, v := range vs {
		if v.Rule != RuleStatusConsistency {
			t.Errorf("rule = %q, want %q (%s)", v.Rule, RuleStatusConsistency, v.Detail)
		}
	}
}

// Verifies: DES-021
func TestLintWorkV2_completedConsistent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: pkg
status: completed
specs: [SPEC-001]
designs: [DES-001]
adrs: [ADR-0001]
tasks:
  - {id: T-1, title: finished, status: done}
`)

	vs, err := LintWork(dir, "pkg", v2Context())
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none", vs)
	}
}

// Verifies: DES-021
func TestLintWorkV2_nilContextSkipsRefChecks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", `id: pkg
status: completed
specs: [SPEC-999]
adrs: [ADR-9999]
`)

	vs, err := LintWork(dir, "pkg", Context{})
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if hasRule(vs, RuleUnknownRef) || hasRule(vs, RuleStatusConsistency) {
		t.Errorf("violations = %v, want ref checks skipped without ledger/ADR context", vs)
	}
}

// Verifies: DES-021
func TestLintWorkV2_legacyFilesIgnoredInV2Dir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeV2Pkg(t, dir, "pkg", "id: pkg\nstatus: in-progress\n")
	// Leftover archival prose must not be linted under legacy rules.
	if err := os.WriteFile(filepath.Join(dir, "pkg", "spec.md"), []byte("# no sections\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	vs, err := LintWorkDir(dir, v2Context())
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none", vs)
	}
}
