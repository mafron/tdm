package progress

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-017
func TestLoadFromWorkDir_missingDir(t *testing.T) {
	p, err := LoadFromWorkDir("/nonexistent/path")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 0 {
		t.Errorf("want 0 works for missing dir, got %d", len(p.Works))
	}
}

// Verifies: SPEC-017
func TestLoadFromWorkDir_valid(t *testing.T) {
	dir := t.TempDir()

	w1 := filepath.Join(dir, "bootstrap")
	_ = os.MkdirAll(w1, 0o750)
	_ = os.WriteFile(filepath.Join(w1, "plan.md"), []byte(`## Background
...

## Approach
...

## Tasks
- T-0.0: Setup
- T-0.1: Skeleton
- T-0.2: Not done
`), 0o600)
	_ = os.WriteFile(filepath.Join(w1, "status.yaml"), []byte(`status: merged
branch: feature/bootstrap
completed: [T-0.0, T-0.1]
`), 0o600)

	w2 := filepath.Join(dir, "phase2")
	_ = os.MkdirAll(w2, 0o750)
	_ = os.WriteFile(filepath.Join(w2, "plan.md"), []byte(`## Tasks
- T-1.0: Design
- T-1.1: Implement
`), 0o600)
	_ = os.WriteFile(filepath.Join(w2, "status.yaml"), []byte(`status: in-progress
branch: feature/phase2
completed: [T-1.0]
`), 0o600)

	p, err := LoadFromWorkDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 2 {
		t.Fatalf("want 2 works, got %d", len(p.Works))
	}

	w := p.Works[0]
	if w.Name != "bootstrap" {
		t.Errorf("Name = %q", w.Name)
	}
	if w.Status != "merged" {
		t.Errorf("Status = %q", w.Status)
	}
	if w.CompletedTasks() != 2 {
		t.Errorf("CompletedTasks = %d, want 2", w.CompletedTasks())
	}
	if len(w.Tasks) != 3 {
		t.Errorf("len(Tasks) = %d, want 3", len(w.Tasks))
	}

	w2p := p.Works[1]
	if w2p.CompletedTasks() != 1 {
		t.Errorf("phase2 CompletedTasks = %d, want 1", w2p.CompletedTasks())
	}
}

// Verifies: SPEC-017
func TestLoadFromWorkDir_noStatusFile(t *testing.T) {
	dir := t.TempDir()
	w1 := filepath.Join(dir, "minimal")
	_ = os.MkdirAll(w1, 0o750)
	_ = os.WriteFile(filepath.Join(w1, "plan.md"), []byte(`## Tasks
- T-1: Do thing
`), 0o600)

	p, err := LoadFromWorkDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 1 {
		t.Fatalf("want 1 work, got %d", len(p.Works))
	}
	if p.Works[0].Status != "" {
		t.Errorf("Status = %q, want empty", p.Works[0].Status)
	}
	if p.Works[0].CompletedTasks() != 0 {
		t.Errorf("CompletedTasks = %d, want 0", p.Works[0].CompletedTasks())
	}
}

// Verifies: SPEC-017
func TestLoadFromWorkDir_noPlanFile(t *testing.T) {
	dir := t.TempDir()
	w1 := filepath.Join(dir, "statusonly")
	_ = os.MkdirAll(w1, 0o750)
	_ = os.WriteFile(filepath.Join(w1, "status.yaml"), []byte(`status: completed
branch: main
completed: [T-1]
`), 0o600)

	p, err := LoadFromWorkDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 1 {
		t.Fatalf("want 1 work, got %d", len(p.Works))
	}
	if p.Works[0].Status != "completed" {
		t.Errorf("Status = %q, want completed", p.Works[0].Status)
	}
	if len(p.Works[0].Tasks) != 0 {
		t.Errorf("len(Tasks) = %d, want 0 (no plan.md)", len(p.Works[0].Tasks))
	}
}

// Verifies: SPEC-017
func TestLoadFromWorkDir_invalidStatusYAML(t *testing.T) {
	dir := t.TempDir()
	w1 := filepath.Join(dir, "bad")
	_ = os.MkdirAll(w1, 0o750)
	_ = os.WriteFile(filepath.Join(w1, "status.yaml"), []byte("{{invalid"), 0o600)

	_, err := LoadFromWorkDir(dir)
	if err == nil {
		t.Fatal("want error for invalid YAML")
	}
}

// Verifies: SPEC-017
func TestLoadFromWorkDir_skipsDotDirs(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, ".hidden"), 0o750)
	_ = os.MkdirAll(filepath.Join(dir, "visible"), 0o750)
	_ = os.WriteFile(filepath.Join(dir, "visible", "status.yaml"), []byte("status: planned\n"), 0o600)

	p, err := LoadFromWorkDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 1 {
		t.Fatalf("want 1 work (skip .hidden), got %d", len(p.Works))
	}
}

// Verifies: SPEC-017
func TestCompletedTasks_allPending(t *testing.T) {
	w := WorkPackage{
		Tasks: []Task{
			{ID: "T-0", Status: "pending"},
			{ID: "T-1", Status: ""},
		},
	}
	if w.CompletedTasks() != 0 {
		t.Errorf("want 0, got %d", w.CompletedTasks())
	}
}

// Verifies: SPEC-017
func TestCompletedTasks_noTasks(t *testing.T) {
	w := WorkPackage{}
	if w.CompletedTasks() != 0 {
		t.Errorf("want 0, got %d", w.CompletedTasks())
	}
}
