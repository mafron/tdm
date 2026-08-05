package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// Verifies: SPEC-012
func TestCollect(t *testing.T) {
	ledger := &model.Ledger{
		Requirements: []model.Requirement{
			{ID: "REQ-F-001", Status: "active"},
			{ID: "REQ-F-002", Status: "active"},
			{ID: "REQ-F-003", Status: "deferred"},
			{ID: "REQ-F-004", Status: "planned"},
			{ID: "REQ-F-005", Status: "planned"},
		},
		Specs: []model.Spec{
			{ID: "SPEC-001", Verify: "test", Status: "implemented", Requirements: []string{"REQ-F-001"}},
			{ID: "SPEC-002", Verify: "test", Status: "planned", Requirements: []string{"REQ-F-002"}},
			{ID: "SPEC-003", Verify: "manual", Status: "implemented", Requirements: []string{"REQ-F-001"}},
		},
		Designs: []model.Design{
			{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
			{ID: "DES-002", Spec: "SPEC-001", Verify: "test", Status: "planned"},
			{ID: "DES-003", Spec: "SPEC-001", Verify: "manual", Status: "implemented"},
		},
	}
	links := []model.TestLink{
		{File: "foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
		{File: "foo_test.go", Func: "TestDes", SpecIDs: []string{"DES-001"}},
	}
	violations := []model.Violation{
		{Type: "untested-spec", ID: "SPEC-002"},
	}

	s := Collect(ledger, links, violations)

	if s.ReqCount != 5 {
		t.Errorf("ReqCount = %d, want 5", s.ReqCount)
	}
	// planned は別カウントされ、active の分子・分母を薄めない (DES-024)。
	if s.ActiveReqCount != 2 {
		t.Errorf("ActiveReqCount = %d, want 2", s.ActiveReqCount)
	}
	if s.PlannedReqCount != 2 {
		t.Errorf("PlannedReqCount = %d, want 2", s.PlannedReqCount)
	}
	if s.CoveredReqs != 2 {
		t.Errorf("CoveredReqs = %d, want 2", s.CoveredReqs)
	}
	if s.SpecCount != 3 {
		t.Errorf("SpecCount = %d, want 3", s.SpecCount)
	}
	if s.ImplSpecs != 2 {
		t.Errorf("ImplSpecs = %d, want 2", s.ImplSpecs)
	}
	if s.TestableSpecs != 2 {
		t.Errorf("TestableSpecs = %d, want 2", s.TestableSpecs)
	}
	if s.TestedSpecs != 1 {
		t.Errorf("TestedSpecs = %d, want 1", s.TestedSpecs)
	}
	if s.LinkCount != 2 {
		t.Errorf("LinkCount = %d, want 2", s.LinkCount)
	}
	if s.ViolationCount != 1 {
		t.Errorf("ViolationCount = %d, want 1", s.ViolationCount)
	}
	if s.DesignCount != 3 {
		t.Errorf("DesignCount = %d, want 3", s.DesignCount)
	}
	if s.ImplDesigns != 2 {
		t.Errorf("ImplDesigns = %d, want 2", s.ImplDesigns)
	}
	if s.TestableDesigns != 2 {
		t.Errorf("TestableDesigns = %d, want 2", s.TestableDesigns)
	}
	if s.TestedDesigns != 1 {
		t.Errorf("TestedDesigns = %d, want 1", s.TestedDesigns)
	}
}

// Verifies: SPEC-012
func TestLoadAll_linesWithoutDesignFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	old := `{"timestamp":"2026-01-01T00:00:00Z","req_count":5,"active_req_count":5,"covered_reqs":5,` +
		`"spec_count":10,"impl_specs":10,"testable_specs":10,"tested_specs":9,"link_count":20,"violation_count":0}` + "\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadAll(path)
	if err != nil {
		t.Fatalf("LoadAll on pre-design line: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("want 1 snapshot, got %d", len(loaded))
	}
	if loaded[0].SpecCount != 10 {
		t.Errorf("SpecCount = %d, want 10", loaded[0].SpecCount)
	}
	if loaded[0].DesignCount != 0 || loaded[0].TestedDesigns != 0 {
		t.Errorf("design fields must default to 0, got %+v", loaded[0])
	}
	if loaded[0].PlannedReqCount != 0 {
		t.Errorf("planned_req_count must default to 0 on old lines, got %d", loaded[0].PlannedReqCount)
	}
}

// Verifies: SPEC-012
func TestAppendAndLoadAll(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")

	s1 := Snapshot{Timestamp: "2026-01-01T00:00:00Z", ReqCount: 5, SpecCount: 10}
	s2 := Snapshot{Timestamp: "2026-01-02T00:00:00Z", ReqCount: 6, SpecCount: 12}

	if err := Append(path, s1); err != nil {
		t.Fatalf("Append s1: %v", err)
	}
	if err := Append(path, s2); err != nil {
		t.Fatalf("Append s2: %v", err)
	}

	loaded, err := LoadAll(path)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("want 2 snapshots, got %d", len(loaded))
	}
	if loaded[0].Timestamp != "2026-01-01T00:00:00Z" {
		t.Errorf("loaded[0].Timestamp = %q", loaded[0].Timestamp)
	}
	if loaded[1].SpecCount != 12 {
		t.Errorf("loaded[1].SpecCount = %d, want 12", loaded[1].SpecCount)
	}
}

// Verifies: SPEC-012
func TestLoadAll_missingFile(t *testing.T) {
	loaded, err := LoadAll(filepath.Join(t.TempDir(), "nonexistent.jsonl"))
	if err != nil {
		t.Fatalf("LoadAll on missing file: %v", err)
	}
	if len(loaded) != 0 {
		t.Errorf("want empty slice, got %d", len(loaded))
	}
}
