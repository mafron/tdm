package checker

import (
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// Verifies: SPEC-001
func TestCheckOrphanSpec(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-999"}, Verify: "test", Status: "planned"},
		},
	}
	vs := Check(l, Options{})
	found := false
	for _, v := range vs {
		if v.Type == "orphan-spec" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected orphan-spec violation for SPEC-001")
	}
}

// Verifies: SPEC-002
func TestCheckUncoveredReq(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs:        []model.Spec{},
	}
	vs := Check(l, Options{})
	found := false
	for _, v := range vs {
		if v.Type == "uncovered-req" && v.ID == "REQ-F-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected uncovered-req violation for REQ-F-001")
	}
}

// Verifies: SPEC-003
func TestCheckUntestedSpec(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{Links: nil})
	found := false
	for _, v := range vs {
		if v.Type == "untested-spec" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected untested-spec violation for SPEC-001")
	}
}

// Verifies: SPEC-003
func TestCheckUntestedSpecWithLink(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}}})
	for _, v := range vs {
		if v.Type == "untested-spec" {
			t.Errorf("unexpected untested-spec violation: %v", v)
		}
	}
}

// Verifies: SPEC-005
func TestCheckDuplicateID(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{}, Verify: "test", Status: "planned"},
			{ID: "SPEC-001", Requirements: []string{}, Verify: "test", Status: "planned"},
		},
	}
	vs := Check(l, Options{})
	found := false
	for _, v := range vs {
		if v.Type == "duplicate-id" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected duplicate-id violation for SPEC-001")
	}
}

// Verifies: SPEC-004
func TestCheckDanglingTestRef(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{}, Verify: "test", Status: "planned"},
		},
	}
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-999"}}}
	vs := Check(l, Options{Links: links})
	found := false
	for _, v := range vs {
		if v.Type == "dangling-test-ref" && v.ID == "SPEC-999" {
			found = true
		}
	}
	if !found {
		t.Error("expected dangling-test-ref violation for SPEC-999")
	}
}

// Verifies: SPEC-008
func TestCheckManualWithoutProcedure(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "manual", Status: "implemented"},
		},
	}
	vs := Check(l, Options{})
	found := false
	for _, v := range vs {
		if v.Type == "manual-without-procedure" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected manual-without-procedure violation for SPEC-001")
	}
}

// Verifies: SPEC-006
func TestCheckBadIDFormat(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "BAD-ID", Status: "active"}},
	}
	vs := Check(l, Options{})
	found := false
	for _, v := range vs {
		if v.Type == "bad-id-format" && v.ID == "BAD-ID" {
			found = true
		}
	}
	if !found {
		t.Error("expected bad-id-format violation for BAD-ID")
	}
}

// Verifies: SPEC-003
func TestCheckStrictMode(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "planned"},
		},
	}
	vs := Check(l, Options{Strict: true})
	found := false
	for _, v := range vs {
		if v.Type == "untested-spec" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected untested-spec violation for planned spec in strict mode")
	}
}

// Verifies: SPEC-001, SPEC-002, SPEC-003
func TestCheckCleanLedger(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented", ManualProcedure: ""},
		},
	}
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}}
	vs := Check(l, Options{Links: links})
	for _, v := range vs {
		t.Errorf("unexpected violation: %s: %s: %s", v.Type, v.ID, v.Detail)
	}
}
