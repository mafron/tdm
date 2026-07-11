package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_missingFile(t *testing.T) {
	p, err := Load("/nonexistent/path/progress.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Works) != 0 {
		t.Errorf("want 0 works for missing file, got %d", len(p.Works))
	}
}

func TestLoad_validJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "progress.json")

	data := `{
  "works": [
    {
      "name": "bootstrap",
      "branch": "feature/bootstrap",
      "status": "merged",
      "tasks": [
        {"id": "T-0.0", "title": "Setup", "status": "completed"},
        {"id": "T-0.1", "title": "Skeleton", "status": "completed"},
        {"id": "T-0.2", "title": "Not done", "status": "pending"}
      ]
    },
    {
      "name": "phase2",
      "branch": "feature/phase2",
      "status": "in_progress",
      "tasks": [
        {"id": "T-1.0", "title": "Design", "status": "completed"},
        {"id": "T-1.1", "title": "Implement", "status": ""}
      ]
    }
  ]
}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := Load(path)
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

	w2 := p.Works[1]
	if w2.CompletedTasks() != 1 {
		t.Errorf("phase2 CompletedTasks = %d, want 1", w2.CompletedTasks())
	}
}

func TestLoad_invalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "progress.json")
	if err := os.WriteFile(path, []byte("{invalid}"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("want error for invalid JSON")
	}
}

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

func TestCompletedTasks_noTasks(t *testing.T) {
	w := WorkPackage{}
	if w.CompletedTasks() != 0 {
		t.Errorf("want 0, got %d", w.CompletedTasks())
	}
}
