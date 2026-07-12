package worklint

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-013
func TestLintWorkDir_valid(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "bootstrap")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte(`# Bootstrap

## Scope
Bootstrap the project.

## Specs
- SPEC-001

## Tasks
- T-0.1: Setup
`), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("want 0 violations, got %v", vs)
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_missingSpec(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "empty-work"), 0o750)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 1 || vs[0].Rule != RuleExists {
		t.Errorf("want 1 exists violation, got %v", vs)
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_missingSections(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "incomplete")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte(`# Incomplete

## Scope
Something.
`), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 2 {
		t.Fatalf("want 2 violations (Specs, Tasks missing), got %d: %v", len(vs), vs)
	}
	for _, v := range vs {
		if v.Rule != RuleSection {
			t.Errorf("want rule %q, got %q", RuleSection, v.Rule)
		}
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_planSections(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "with-plan")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte("## Scope\n## Specs\n## Tasks\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "plan.md"), []byte("# Plan\n\nSome content.\n"), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	planVs := 0
	for _, v := range vs {
		if v.File == "with-plan/plan.md" {
			planVs++
		}
	}
	if planVs != 2 {
		t.Errorf("want 2 plan violations (Background, Approach), got %d: %v", planVs, vs)
	}
}

// Verifies: SPEC-013
func TestLintWork_single(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "target")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte("## Scope\n## Specs\n## Tasks\n"), 0o600)

	vs, err := LintWork(dir, "target", Context{})
	if err != nil {
		t.Fatalf("LintWork: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("want 0 violations, got %v", vs)
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_taskIDConsistency(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "feature")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte("## Scope\n## Specs\n## Tasks\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "plan.md"), []byte("## Background\n## Approach\n## Tasks\n- T-1: Do A\n- T-2: Do B\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "status.yaml"), []byte("status: in-progress\ncompleted: [T-1, T-99]\n"), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	taskVs := 0
	for _, v := range vs {
		if v.Rule == RuleTaskID {
			taskVs++
		}
	}
	if taskVs != 1 {
		t.Errorf("want 1 task-id violation (T-99), got %d: %v", taskVs, vs)
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_taskIDConsistency_allValid(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "clean")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte("## Scope\n## Specs\n## Tasks\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "plan.md"), []byte("## Background\n## Approach\n## Tasks\n- T-1: Do A\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "status.yaml"), []byte("status: completed\ncompleted: [T-1]\n"), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	for _, v := range vs {
		if v.Rule == RuleTaskID {
			t.Errorf("unexpected task-id violation: %v", v)
		}
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_skipsDotDirs(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, ".hidden"), 0o750)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatalf("LintWorkDir: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("want 0 violations (hidden dir skipped), got %v", vs)
	}
}

// Verifies: SPEC-013
func TestLintWorkDir_taskIDConsistency_emptyPlanTasks(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "legacy-pkg")
	_ = os.MkdirAll(work, 0o750)
	_ = os.WriteFile(filepath.Join(work, "spec.md"), []byte("## Scope\n## Specs\n## Tasks\n"), 0o600)
	// Tasks section present but no parseable "- T-N: title" bullets:
	// the guard must suppress task-id violations entirely.
	_ = os.WriteFile(filepath.Join(work, "plan.md"), []byte("## Background\n## Approach\n## Tasks\nTBD\n"), 0o600)
	_ = os.WriteFile(filepath.Join(work, "status.yaml"), []byte("status: in-progress\ncompleted: [T-1]\n"), 0o600)

	vs, err := LintWorkDir(dir, Context{})
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 0 {
		t.Errorf("empty plan task list must suppress task-id checks, got %v", vs)
	}
}
