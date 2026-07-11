package ledger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeYAML(t *testing.T, dir, name, content string) {
	t.Helper()
	_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
}

const validReqs = `
requirements:
  - id: REQ-F-001
    title: Test requirement
    status: active
    phase: 1
`

const validSpecs = `
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`

// Verifies: SPEC-018
func TestLoad_success(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.Requirements) != 1 {
		t.Errorf("want 1 requirement, got %d", len(l.Requirements))
	}
	if len(l.Specs) != 1 {
		t.Errorf("want 1 spec, got %d", len(l.Specs))
	}
	if l.Requirements[0].ID != "REQ-F-001" {
		t.Errorf("want REQ-F-001, got %s", l.Requirements[0].ID)
	}
}

// Verifies: SPEC-018
func TestLoad_withReviewItems(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)
	writeYAML(t, dir, "review-items.yaml", `
review_items:
  - id: V-01
    status: confirmed
    inferred_summary: Test review
    phase: 1
`)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.ReviewItems) != 1 {
		t.Errorf("want 1 review item, got %d", len(l.ReviewItems))
	}
}

// Verifies: SPEC-018
func TestLoad_missingReviewItems(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.ReviewItems) != 0 {
		t.Errorf("want 0 review items, got %d", len(l.ReviewItems))
	}
}

// Verifies: SPEC-033
func TestLoad_withDesigns(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)
	writeYAML(t, dir, "designs.yaml", `
designs:
  - id: DES-001
    title: Test design
    spec: SPEC-001
    verify: test
    status: implemented
`)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.Designs) != 1 {
		t.Fatalf("want 1 design, got %d", len(l.Designs))
	}
	d := l.Designs[0]
	if d.ID != "DES-001" || d.Spec != "SPEC-001" || d.Verify != "test" || d.Status != "implemented" {
		t.Errorf("unexpected design: %+v", d)
	}
}

// Verifies: SPEC-033
func TestLoad_missingDesigns(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.Designs) != 0 {
		t.Errorf("want 0 designs, got %d", len(l.Designs))
	}
}

// Verifies: SPEC-033
func TestLoad_invalidDesignVerify(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)
	writeYAML(t, dir, "designs.yaml", `
designs:
  - id: DES-001
    title: Test design
    spec: SPEC-001
    verify: none
    status: implemented
`)

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid verify") {
		t.Fatalf("want invalid verify error, got %v", err)
	}
}

// Verifies: SPEC-033
func TestLoad_invalidDesignStatus(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", validSpecs)
	writeYAML(t, dir, "designs.yaml", `
designs:
  - id: DES-001
    title: Test design
    spec: SPEC-001
    verify: test
    status: done
`)

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("want invalid status error, got %v", err)
	}
}

// Verifies: SPEC-018
func TestLoad_missingRequirements(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "specs.yaml", validSpecs)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("want error for missing requirements.yaml")
	}
}

// Verifies: SPEC-018
func TestLoad_invalidReqStatus(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", `
requirements:
  - id: REQ-F-001
    title: Test
    status: invalid
    phase: 1
`)
	writeYAML(t, dir, "specs.yaml", validSpecs)

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("want invalid status error, got %v", err)
	}
}

// Verifies: SPEC-018
func TestLoad_invalidVerify(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", `
specs:
  - id: SPEC-001
    title: Test
    verify: none
    status: implemented
    requirements: [REQ-F-001]
`)

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid verify") {
		t.Fatalf("want invalid verify error, got %v", err)
	}
}

// Verifies: SPEC-018
func TestLoad_invalidSpecStatus(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", validReqs)
	writeYAML(t, dir, "specs.yaml", `
specs:
  - id: SPEC-001
    title: Test
    verify: test
    status: done
    requirements: [REQ-F-001]
`)

	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("want invalid status error, got %v", err)
	}
}

// Verifies: SPEC-018
func TestLoad_invalidYAML(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", "{{invalid yaml")
	writeYAML(t, dir, "specs.yaml", validSpecs)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("want error for invalid YAML")
	}
}
