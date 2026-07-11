package snapshot

import (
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
		},
		Specs: []model.Spec{
			{ID: "SPEC-001", Verify: "test", Status: "implemented", Requirements: []string{"REQ-F-001"}},
			{ID: "SPEC-002", Verify: "test", Status: "planned", Requirements: []string{"REQ-F-002"}},
			{ID: "SPEC-003", Verify: "manual", Status: "implemented", Requirements: []string{"REQ-F-001"}},
		},
	}
	links := []model.TestLink{
		{File: "foo_test.go", Func: "TestFoo", SpecIDs: []string{"SPEC-001"}},
	}
	violations := []model.Violation{
		{Type: "untested-spec", ID: "SPEC-002"},
	}

	s := Collect(ledger, links, violations)

	if s.ReqCount != 3 {
		t.Errorf("ReqCount = %d, want 3", s.ReqCount)
	}
	if s.ActiveReqCount != 2 {
		t.Errorf("ActiveReqCount = %d, want 2", s.ActiveReqCount)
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
	if s.LinkCount != 1 {
		t.Errorf("LinkCount = %d, want 1", s.LinkCount)
	}
	if s.ViolationCount != 1 {
		t.Errorf("ViolationCount = %d, want 1", s.ViolationCount)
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
