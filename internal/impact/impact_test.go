package impact

import (
	"sort"
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// Verifies: SPEC-011
func TestAnalyze_directMatch(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{ID: "REQ-F-001", Title: "Req 1", Status: "active"},
		},
		Specs: []model.Spec{
			{ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented", Requirements: []string{"REQ-F-001"}},
		},
	}
	links := []model.TestLink{
		{File: "internal/foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
	}

	r := Analyze("internal/foo_test.go", links, ledger)
	if len(r.Specs) != 1 || r.Specs[0].ID != "SPEC-001" {
		t.Errorf("want SPEC-001, got %v", r.Specs)
	}
	if len(r.Reqs) != 1 || r.Reqs[0].ID != "REQ-F-001" {
		t.Errorf("want REQ-F-001, got %v", r.Reqs)
	}
}

// Verifies: SPEC-011
func TestAnalyze_noMatch(t *testing.T) {
	ledger := &model.Ledger{
		Specs: []model.Spec{
			{ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented"},
		},
	}
	links := []model.TestLink{
		{File: "internal/foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
	}

	r := Analyze("cmd/main.go", links, ledger)
	if len(r.Specs) != 0 {
		t.Errorf("want no specs, got %v", r.Specs)
	}
}

// Verifies: SPEC-011
func TestAnalyze_proximity(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{ID: "REQ-F-001", Title: "Req 1", Status: "active"},
		},
		Specs: []model.Spec{
			{ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented", Requirements: []string{"REQ-F-001"}},
		},
	}
	links := []model.TestLink{
		{File: "internal/foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
	}

	r := Analyze("internal/bar.go", links, ledger)
	if len(r.Specs) != 1 || r.Specs[0].ID != "SPEC-001" {
		t.Errorf("want SPEC-001 via proximity, got %v", r.Specs)
	}
}

// Verifies: SPEC-011
func TestAnalyze_designRef(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{ID: "REQ-F-001", Title: "Req 1", Status: "active"},
		},
		Specs: []model.Spec{
			{
				ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented",
				Requirements: []string{"REQ-F-001"},
				DesignRef:    model.RefList{"docs/design/arch.md#Overview"},
			},
		},
	}

	r := Analyze("docs/design/arch.md", nil, ledger)
	if len(r.Specs) != 1 || r.Specs[0].ID != "SPEC-001" {
		t.Errorf("want SPEC-001 via design ref, got %v", r.Specs)
	}
}

// Verifies: SPEC-011
func TestAnalyze_reqSourceReverse(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{
				ID: "REQ-F-001", Title: "Req 1", Status: "active",
				Source: model.RefList{"docs/design/plan.md#Phase 1"},
			},
		},
		Specs: []model.Spec{
			{
				ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented",
				Requirements: []string{"REQ-F-001"},
			},
			{
				ID: "SPEC-002", Title: "Spec 2", Verify: "test", Status: "implemented",
				Requirements: []string{"REQ-F-001"},
			},
		},
	}

	r := Analyze("docs/design/plan.md", nil, ledger)
	if len(r.Specs) != 2 {
		t.Fatalf("want 2 specs via req source reverse, got %d", len(r.Specs))
	}
	ids := []string{r.Specs[0].ID, r.Specs[1].ID}
	sort.Strings(ids)
	if ids[0] != "SPEC-001" || ids[1] != "SPEC-002" {
		t.Errorf("want SPEC-001 and SPEC-002, got %v", ids)
	}
}

// Verifies: SPEC-011
func TestAnalyze_dedup(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{ID: "REQ-F-001", Title: "Req 1", Status: "active"},
		},
		Specs: []model.Spec{
			{
				ID: "SPEC-001", Title: "Spec 1", Verify: "test", Status: "implemented",
				Requirements: []string{"REQ-F-001"},
				DesignRef:    model.RefList{"internal/foo.go"},
			},
		},
	}
	links := []model.TestLink{
		{File: "internal/foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
	}

	// foo.go matches both proximity (same dir as foo_test.go) and design ref
	r := Analyze("internal/foo.go", links, ledger)
	if len(r.Specs) != 1 {
		t.Errorf("want exactly 1 spec (deduped), got %d", len(r.Specs))
	}
}

// Verifies: SPEC-011
func TestIsTestFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"internal/foo_test.go", true},
		{"test_helper.py", true},
		{"app.test.ts", true},
		{"app.spec.ts", true},
		{"handler_test.py", true},
		{"user_spec.rb", true},
		{"main.go", false},
		{"testdata/fixture.go", false},
		{"testing.go", false},
	}
	for _, tt := range tests {
		if got := IsTestFile(tt.path); got != tt.want {
			t.Errorf("IsTestFile(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}
