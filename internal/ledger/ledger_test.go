package ledger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeYAML(t *testing.T, dir, name, content string) {
	t.Helper()
	_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)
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

// Verifies: DES-024
func TestLoad_plannedReqStatus(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", `
requirements:
  - id: REQ-F-001
    title: Registered backlog item
    status: planned
    phase: 2
`)
	writeYAML(t, dir, "specs.yaml", validSpecs)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("planned requirement status must be accepted, got %v", err)
	}
	if l.Requirements[0].Status != "planned" {
		t.Errorf("Status = %q, want planned", l.Requirements[0].Status)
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

// Verifies: SPEC-053
func TestLoad_descriptionReachesTheModel(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", `
requirements:
  - id: REQ-F-001
    title: Test requirement
    description: >
      The reason this requirement exists.
    status: active
    phase: 1
`)
	writeYAML(t, dir, "specs.yaml", `
specs:
  - id: SPEC-001
    title: Test spec
    description: Why this spec exists.
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`)
	writeYAML(t, dir, "designs.yaml", `
designs:
  - id: DES-001
    title: Test design
    description: Why this design exists.
    spec: SPEC-001
    verify: test
    status: implemented
`)

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	// この3つが空になるのが元のバグ。description は書かれていたが捨てられていた。
	if got := l.Requirements[0].Description; !strings.Contains(got, "The reason this requirement exists.") {
		t.Errorf("requirement description dropped, got %q", got)
	}
	if got := l.Specs[0].Description; got != "Why this spec exists." {
		t.Errorf("spec description dropped, got %q", got)
	}
	if got := l.Designs[0].Description; got != "Why this design exists." {
		t.Errorf("design description dropped, got %q", got)
	}
}

// Verifies: SPEC-054
func TestLoad_unknownKeyIsRejected(t *testing.T) {
	cases := []struct {
		name string
		file string
		body string
		key  string
	}{
		{
			name: "misspelled requirement field",
			file: "requirements.yaml",
			key:  "descriptoin",
			body: `
requirements:
  - id: REQ-F-001
    title: Test requirement
    descriptoin: typo
    status: active
    phase: 1
`,
		},
		{
			name: "unknown spec field",
			file: "specs.yaml",
			key:  "owner",
			body: `
specs:
  - id: SPEC-001
    title: Test spec
    owner: nobody
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`,
		},
		{
			name: "unknown design field",
			file: "designs.yaml",
			key:  "notes",
			body: `
designs:
  - id: DES-001
    title: Test design
    notes: stray
    spec: SPEC-001
    verify: test
    status: implemented
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, "requirements.yaml", validReqs)
			writeYAML(t, dir, "specs.yaml", validSpecs)
			writeYAML(t, dir, tc.file, tc.body)

			_, err := Load(dir)
			if err == nil {
				t.Fatalf("want a load error for unknown key %q, got nil", tc.key)
			}
			// エラーは「どのファイルの」「どのキーか」を名指しできなければ、
			// 黙って捨てるのとさして変わらない (ADR-0019)。
			if !strings.Contains(err.Error(), tc.file) {
				t.Errorf("error must name the file %q, got: %v", tc.file, err)
			}
			if !strings.Contains(err.Error(), tc.key) {
				t.Errorf("error must name the key %q, got: %v", tc.key, err)
			}
		})
	}
}

// Verifies: SPEC-054
func TestLoad_emptyLedgerFileIsNotAnError(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, "requirements.yaml", "")
	writeYAML(t, dir, "specs.yaml", "")

	l, err := Load(dir)
	if err != nil {
		t.Fatalf("an empty ledger file should load as an empty ledger, got: %v", err)
	}
	if len(l.Requirements) != 0 || len(l.Specs) != 0 {
		t.Errorf("want an empty ledger, got %d reqs / %d specs", len(l.Requirements), len(l.Specs))
	}
}
