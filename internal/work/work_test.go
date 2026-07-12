package work

import (
	"os"
	"path/filepath"
	"testing"
)

const fullManifest = `id: sample-work
branch: feature/sample-work
status: in-progress
specs: [SPEC-039, SPEC-040]
designs: [DES-020]
adrs: [ADR-0010]
tasks:
  - {id: T-1, title: scaffold, status: done}
  - {id: T-2, title: implement, status: todo}
notes: |
  Irreducible background only.
`

// Verifies: DES-020
func TestLoad_fullManifest(t *testing.T) {
	t.Parallel()
	path := writeFile(t, t.TempDir(), "work.yaml", fullManifest)

	p, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.ID != "sample-work" || p.Branch != "feature/sample-work" || p.Status != StatusInProgress {
		t.Errorf("header fields = %q %q %q", p.ID, p.Branch, p.Status)
	}
	if len(p.Specs) != 2 || p.Specs[0] != "SPEC-039" {
		t.Errorf("Specs = %v", p.Specs)
	}
	if len(p.Designs) != 1 || p.Designs[0] != "DES-020" {
		t.Errorf("Designs = %v", p.Designs)
	}
	if len(p.ADRs) != 1 || p.ADRs[0] != "ADR-0010" {
		t.Errorf("ADRs = %v", p.ADRs)
	}
	if len(p.Tasks) != 2 || p.Tasks[0].ID != "T-1" || p.Tasks[0].Status != TaskDone ||
		p.Tasks[1].Title != "implement" || p.Tasks[1].Status != TaskTodo {
		t.Errorf("Tasks = %v", p.Tasks)
	}
	if p.Notes == "" {
		t.Error("Notes is empty")
	}
}

// Verifies: DES-020
func TestLoad_unknownFieldRejected(t *testing.T) {
	t.Parallel()
	path := writeFile(t, t.TempDir(), "work.yaml", "id: x\nstatus: planned\nowner: someone\n")

	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted unknown field 'owner'")
	}
}

// Verifies: DES-020
func TestLoad_malformedYAML(t *testing.T) {
	t.Parallel()
	path := writeFile(t, t.TempDir(), "work.yaml", "id: [unclosed\n")

	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted malformed YAML")
	}
}

// Verifies: DES-020
func TestLoad_missingFile(t *testing.T) {
	t.Parallel()
	if _, err := Load(filepath.Join(t.TempDir(), "work.yaml")); err == nil {
		t.Fatal("Load accepted missing file")
	}
}

// Verifies: DES-020
func TestLoad_noEnumValidation(t *testing.T) {
	t.Parallel()
	path := writeFile(t, t.TempDir(), "work.yaml", "id: x\nstatus: bogus\ntasks:\n  - {id: T-1, title: a, status: weird}\n")

	p, err := Load(path)
	if err != nil {
		t.Fatalf("Load rejected invalid enum values (lint-work owns enum validation): %v", err)
	}
	if p.Status != "bogus" || p.Tasks[0].Status != "weird" {
		t.Errorf("enum values not preserved: %q %q", p.Status, p.Tasks[0].Status)
	}
}

// Verifies: DES-020
func TestLoadDir_selectsManifestDirs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	v2 := filepath.Join(dir, "v2-pkg")
	mustMkdir(t, v2)
	writeFile(t, v2, "work.yaml", "id: v2-pkg\nstatus: in-progress\n")

	legacy := filepath.Join(dir, "legacy-pkg")
	mustMkdir(t, legacy)
	writeFile(t, legacy, "spec.md", "# Legacy\n")

	dot := filepath.Join(dir, ".hidden")
	mustMkdir(t, dot)
	writeFile(t, dot, "work.yaml", "id: .hidden\nstatus: planned\n")

	writeFile(t, dir, "README.md", "not a package dir\n")

	pkgs, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("LoadDir returned %d packages, want 1: %v", len(pkgs), pkgs)
	}
	if pkgs[0].ID != "v2-pkg" || pkgs[0].Dir != "v2-pkg" {
		t.Errorf("pkg = ID %q Dir %q", pkgs[0].ID, pkgs[0].Dir)
	}
}

// Verifies: DES-020
func TestLoadDir_missingDir(t *testing.T) {
	t.Parallel()
	if _, err := LoadDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("LoadDir accepted missing directory")
	}
}

// Verifies: DES-020
func TestLoadDir_parseFailure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad-pkg")
	mustMkdir(t, bad)
	writeFile(t, bad, "work.yaml", "id: [unclosed\n")

	if _, err := LoadDir(dir); err == nil {
		t.Fatal("LoadDir ignored a parse failure")
	}
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.Mkdir(path, 0o750); err != nil {
		t.Fatal(err)
	}
}
