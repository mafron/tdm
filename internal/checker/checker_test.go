package checker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/work"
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

// Verifies: DES-024
func TestCheckUncoveredReq_plannedExempt(t *testing.T) {
	// planned は登録済み未着手のバックログ状態であり、spec を持たなくても
	// uncovered-req を発火させない (ADR-0023)。--strict でも同様。
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "planned"}},
		Specs:        []model.Spec{},
	}
	for _, strict := range []bool{false, true} {
		for _, v := range Check(l, Options{Strict: strict}) {
			if v.Type == "uncovered-req" {
				t.Errorf("strict=%v: planned requirement must be exempt from uncovered-req, got %+v", strict, v)
			}
		}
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
	implLinks := []model.ImplLink{{File: "internal/foo.go", SpecIDs: []string{"SPEC-001"}}}
	vs := Check(l, Options{
		Links:       links,
		ImplLinks:   implLinks,
		SourceFiles: []string{"internal/foo.go"},
	})
	for _, v := range vs {
		t.Errorf("unexpected violation: %s: %s: %s", v.Type, v.ID, v.Detail)
	}
}

// Verifies: SPEC-031
func TestCheckDanglingImplRef(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{}, Verify: "test", Status: "planned"},
		},
	}
	implLinks := []model.ImplLink{{File: "foo.go", SpecIDs: []string{"SPEC-999"}}}
	vs := Check(l, Options{ImplLinks: implLinks})
	found := false
	for _, v := range vs {
		if v.Type == "dangling-impl-ref" && v.ID == "SPEC-999" {
			found = true
		}
	}
	if !found {
		t.Error("expected dangling-impl-ref violation for SPEC-999")
	}
}

// Verifies: SPEC-030
func TestCheckUnimplementedSpec(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{
		Links:       []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
		ImplLinks:   nil,
		SourceFiles: []string{"foo.go"},
	})
	found := false
	for _, v := range vs {
		if v.Type == "unimplemented-spec" && v.ID == "SPEC-001" {
			found = true
		}
	}
	if !found {
		t.Error("expected unimplemented-spec violation for SPEC-001")
	}
}

// Verifies: SPEC-030
func TestCheckUnimplementedSpecWithLink(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{
		Links:       []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
		ImplLinks:   []model.ImplLink{{File: "foo.go", SpecIDs: []string{"SPEC-001"}}},
		SourceFiles: []string{"foo.go"},
	})
	for _, v := range vs {
		if v.Type == "unimplemented-spec" {
			t.Errorf("unexpected unimplemented-spec violation: %v", v)
		}
	}
}

// Verifies: SPEC-029
func TestCheckUnlinkedSource(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "planned"},
		},
	}
	vs := Check(l, Options{
		ImplLinks:   []model.ImplLink{{File: "linked.go", SpecIDs: []string{"SPEC-001"}}},
		SourceFiles: []string{"linked.go", "unlinked.go"},
	})
	found := false
	for _, v := range vs {
		if v.Type == "unlinked-source" && v.ID == "unlinked.go" {
			found = true
		}
	}
	if !found {
		t.Error("expected unlinked-source violation for unlinked.go")
	}
}

// Verifies: SPEC-029
func TestCheckUnlinkedSourceAllLinked(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "planned"},
		},
	}
	vs := Check(l, Options{
		ImplLinks:   []model.ImplLink{{File: "foo.go", SpecIDs: []string{"SPEC-001"}}},
		SourceFiles: []string{"foo.go"},
	})
	for _, v := range vs {
		if v.Type == "unlinked-source" {
			t.Errorf("unexpected unlinked-source violation: %v", v)
		}
	}
}

// designLedger は設計層テスト用の最小台帳を返す。
func designLedger(designs ...model.Design) *model.Ledger {
	return &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
		Designs: designs,
	}
}

func hasViolation(vs []model.Violation, typ, id string) bool {
	for _, v := range vs {
		if v.Type == typ && v.ID == id {
			return true
		}
	}
	return false
}

// Verifies: SPEC-034
func TestCheckBadIDFormatDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-1", Spec: "SPEC-001", Verify: "test", Status: "planned"},
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	vs := Check(l, Options{})
	if !hasViolation(vs, "bad-id-format", "DES-1") {
		t.Error("expected bad-id-format violation for DES-1")
	}
	if hasViolation(vs, "bad-id-format", "DES-001") {
		t.Error("unexpected bad-id-format violation for DES-001")
	}
}

// Verifies: SPEC-034
func TestCheckDuplicateIDDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	vs := Check(l, Options{})
	if !hasViolation(vs, "duplicate-id", "DES-001") {
		t.Error("expected duplicate-id violation for DES-001")
	}
}

// Verifies: SPEC-034
func TestCheckOrphanDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-999", Verify: "test", Status: "planned"},
		model.Design{ID: "DES-002", Spec: "", Verify: "test", Status: "planned"},
		model.Design{ID: "DES-003", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	vs := Check(l, Options{})
	if !hasViolation(vs, "orphan-design", "DES-001") {
		t.Error("expected orphan-design violation for DES-001 (unknown spec)")
	}
	if !hasViolation(vs, "orphan-design", "DES-002") {
		t.Error("expected orphan-design violation for DES-002 (empty spec)")
	}
	if hasViolation(vs, "orphan-design", "DES-003") {
		t.Error("unexpected orphan-design violation for DES-003")
	}
}

// Verifies: SPEC-034
func TestCheckUntestedDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
		model.Design{ID: "DES-002", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
		model.Design{ID: "DES-003", Spec: "SPEC-001", Verify: "manual", Status: "implemented"},
		model.Design{ID: "DES-004", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"DES-002", "SPEC-001"}}}
	vs := Check(l, Options{Links: links})
	if !hasViolation(vs, "untested-design", "DES-001") {
		t.Error("expected untested-design violation for DES-001")
	}
	for _, id := range []string{"DES-002", "DES-003", "DES-004"} {
		if hasViolation(vs, "untested-design", id) {
			t.Errorf("unexpected untested-design violation for %s", id)
		}
	}
}

// Verifies: SPEC-034
func TestCheckUntestedDesignStrict(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}}
	if vs := Check(l, Options{Links: links}); hasViolation(vs, "untested-design", "DES-001") {
		t.Error("planned design must not violate without strict")
	}
	if vs := Check(l, Options{Links: links, Strict: true}); !hasViolation(vs, "untested-design", "DES-001") {
		t.Error("expected untested-design violation for planned design in strict mode")
	}
}

// Verifies: SPEC-034
func TestCheckUnimplementedDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
		model.Design{ID: "DES-002", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
		model.Design{ID: "DES-003", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	vs := Check(l, Options{
		ImplLinks:   []model.ImplLink{{File: "a.go", SpecIDs: []string{"DES-002", "SPEC-001"}}},
		SourceFiles: []string{"a.go"},
	})
	if !hasViolation(vs, "unimplemented-design", "DES-001") {
		t.Error("expected unimplemented-design violation for DES-001")
	}
	for _, id := range []string{"DES-002", "DES-003"} {
		if hasViolation(vs, "unimplemented-design", id) {
			t.Errorf("unexpected unimplemented-design violation for %s", id)
		}
	}
}

// Verifies: SPEC-034
func TestCheckUnimplementedDesignSkippedWithoutScan(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001", "DES-001"}}}
	if vs := Check(l, Options{Links: links}); hasViolation(vs, "unimplemented-design", "DES-001") {
		t.Error("unimplemented-design must be skipped when no impl scan data is present")
	}
}

// Verifies: SPEC-034
func TestCheckDanglingTestRefAcceptsDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"DES-001", "DES-999"}}}
	vs := Check(l, Options{Links: links})
	if hasViolation(vs, "dangling-test-ref", "DES-001") {
		t.Error("DES-001 is defined; must not be a dangling test ref")
	}
	if !hasViolation(vs, "dangling-test-ref", "DES-999") {
		t.Error("expected dangling-test-ref violation for DES-999")
	}
}

// Verifies: SPEC-034
func TestCheckDanglingImplRefAcceptsDesign(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	vs := Check(l, Options{
		ImplLinks:   []model.ImplLink{{File: "a.go", SpecIDs: []string{"DES-001", "DES-999"}}},
		SourceFiles: []string{"a.go"},
	})
	if hasViolation(vs, "dangling-impl-ref", "DES-001") {
		t.Error("DES-001 is defined; must not be a dangling impl ref")
	}
	if !hasViolation(vs, "dangling-impl-ref", "DES-999") {
		t.Error("expected dangling-impl-ref violation for DES-999")
	}
}

// Verifies: SPEC-034
func TestCheckUntestedSpecSatisfiedViaDesigns(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	links := []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"DES-001"}}}
	vs := Check(l, Options{Links: links})
	if hasViolation(vs, "untested-spec", "SPEC-001") {
		t.Error("spec with designs must delegate its test obligation to its designs")
	}
}

// Verifies: SPEC-034
func TestCheckUnimplementedSpecSatisfiedViaDesigns(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	vs := Check(l, Options{
		ImplLinks:   []model.ImplLink{{File: "a.go", SpecIDs: []string{"DES-001"}}},
		SourceFiles: []string{"a.go"},
	})
	if hasViolation(vs, "unimplemented-spec", "SPEC-001") {
		t.Error("spec with designs must delegate its impl obligation to its designs")
	}
}

// Verifies: SPEC-035
func TestCheckGranularityGap(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
			{ID: "SPEC-002", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{
		ImplLinks: []model.ImplLink{
			{File: "a.go", SpecIDs: []string{"SPEC-001"}},
			{File: "b.go", SpecIDs: []string{"SPEC-001"}},
			{File: "c.go", SpecIDs: []string{"SPEC-001"}},
			{File: "d.go", SpecIDs: []string{"SPEC-002"}},
		},
		SourceFiles: []string{"a.go", "b.go", "c.go", "d.go"},
	})
	if !hasViolation(vs, "granularity-gap", "SPEC-001") {
		t.Error("expected granularity-gap violation for SPEC-001 (3 impl files, no designs)")
	}
	if hasViolation(vs, "granularity-gap", "SPEC-002") {
		t.Error("unexpected granularity-gap violation for SPEC-002 (1 impl file)")
	}
	for _, v := range vs {
		if v.Type == "granularity-gap" && v.Severity != model.SeverityWarning {
			t.Errorf("granularity-gap must be a warning, got severity %q", v.Severity)
		}
	}
}

// Verifies: SPEC-035
func TestCheckGranularityGapSatisfiedByDesigns(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	vs := Check(l, Options{
		ImplLinks: []model.ImplLink{
			{File: "a.go", SpecIDs: []string{"SPEC-001"}},
			{File: "b.go", SpecIDs: []string{"SPEC-001"}},
			{File: "c.go", SpecIDs: []string{"SPEC-001"}},
		},
		SourceFiles: []string{"a.go", "b.go", "c.go"},
	})
	if hasViolation(vs, "granularity-gap", "SPEC-001") {
		t.Error("spec with designs must not report a granularity gap")
	}
}

// Verifies: SPEC-035
func TestCheckDesignBypass(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	opts := Options{
		ImplLinks: []model.ImplLink{
			{File: "direct.go", SpecIDs: []string{"SPEC-001"}},
			{File: "via.go", SpecIDs: []string{"DES-001"}},
		},
		SourceFiles: []string{"direct.go", "via.go"},
	}
	found := false
	for _, v := range Check(l, opts) {
		if v.Type == "design-bypass" && v.ID == "SPEC-001" {
			found = true
			if v.Severity != model.SeverityWarning {
				t.Errorf("design-bypass without strict must be a warning, got severity %q", v.Severity)
			}
			if !strings.Contains(v.Detail, "direct.go") {
				t.Errorf("design-bypass detail should name the bypassing file, got %q", v.Detail)
			}
		}
	}
	if !found {
		t.Error("expected design-bypass warning for SPEC-001 without strict")
	}

	opts.Strict = true
	found = false
	for _, v := range Check(l, opts) {
		if v.Type == "design-bypass" && v.ID == "SPEC-001" {
			found = true
			if v.Severity != "" {
				t.Errorf("design-bypass under strict must be an error, got severity %q", v.Severity)
			}
		}
	}
	if !found {
		t.Error("expected design-bypass violation for SPEC-001 in strict mode")
	}
}

// Verifies: SPEC-036
func TestCheckADRDanglingEnforces(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
	)
	adrs := []adr.ADR{
		{Number: 1, Enforces: []string{"SPEC-001", "DES-001"}},
		{Number: 2, Enforces: []string{"SPEC-999"}},
	}
	vs := Check(l, Options{ADRs: adrs})
	if !hasViolation(vs, "adr-dangling-enforces", "ADR-0002") {
		t.Error("expected adr-dangling-enforces violation for ADR-0002")
	}
	if hasViolation(vs, "adr-dangling-enforces", "ADR-0001") {
		t.Error("unexpected adr-dangling-enforces violation for ADR-0001")
	}
}

// Verifies: SPEC-033
func TestCheckCleanLedgerWithDesigns(t *testing.T) {
	t.Parallel()
	l := designLedger(
		model.Design{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "implemented"},
	)
	vs := Check(l, Options{
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"DES-001"}}},
		ImplLinks: []model.ImplLink{
			{File: "a.go", SpecIDs: []string{"DES-001"}},
		},
		SourceFiles: []string{"a.go"},
	})
	if len(vs) != 0 {
		t.Errorf("clean ledger with designs: expected no violations, got %v", vs)
	}
}

func plannedEntryLedger() *model.Ledger {
	return &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Title: "Req", Status: "active", Phase: 1}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Title: "Done", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
			{ID: "SPEC-002", Title: "Pre-work", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "planned"},
		},
		Designs: []model.Design{
			{ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned"},
		},
	}
}

// Verifies: SPEC-040
func TestCheckStrictExemption_inProgressWork(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	l.Designs[0].Status = "planned"
	works := []work.Package{{
		ID:      "my-work",
		Status:  work.StatusInProgress,
		Specs:   []string{"SPEC-002"},
		Designs: []string{"DES-001"},
	}}
	vs := Check(l, Options{
		Strict: true, Works: works,
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if hasViolation(vs, "untested-spec", "SPEC-002") {
		t.Error("planned SPEC-002 claimed by in-progress work must be exempt from strict untested-spec")
	}
	if hasViolation(vs, "untested-design", "DES-001") {
		t.Error("planned DES-001 claimed by in-progress work must be exempt from strict untested-design")
	}
}

// Verifies: SPEC-040
func TestCheckStrictExemption_plannedWorkNotExempt(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	works := []work.Package{{
		ID:      "queued-work",
		Status:  work.StatusPlanned,
		Specs:   []string{"SPEC-002"},
		Designs: []string{"DES-001"},
	}}
	vs := Check(l, Options{
		Strict: true, Works: works,
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if !hasViolation(vs, "untested-spec", "SPEC-002") {
		t.Error("planned work grants no strict exemption: expected untested-spec for SPEC-002")
	}
	if !hasViolation(vs, "untested-design", "DES-001") {
		t.Error("planned work grants no strict exemption: expected untested-design for DES-001")
	}
}

// Verifies: SPEC-040
func TestCheckStrictExemption_nonStrictUnchanged(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	vs := Check(l, Options{
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if hasViolation(vs, "untested-spec", "SPEC-002") || hasViolation(vs, "untested-design", "DES-001") {
		t.Errorf("non-strict mode must not flag planned entries: %v", vs)
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_unclaimed(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	vs := Check(l, Options{
		HasWorkDir: true,
		Links:      []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if !hasViolation(vs, "planned-without-work", "SPEC-002") {
		t.Error("expected planned-without-work for unclaimed planned SPEC-002")
	}
	if !hasViolation(vs, "planned-without-work", "DES-001") {
		t.Error("expected planned-without-work for unclaimed planned DES-001")
	}
	for _, v := range vs {
		if v.Type == "planned-without-work" && v.Severity != model.SeverityWarning {
			t.Errorf("non-strict severity = %q, want warning", v.Severity)
		}
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_strictSeverity(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	works := []work.Package{{ID: "w", Status: work.StatusInProgress, Designs: []string{"DES-001"}}}
	vs := Check(l, Options{
		Strict: true, HasWorkDir: true, Works: works,
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	found := false
	for _, v := range vs {
		if v.Type == "planned-without-work" && v.ID == "SPEC-002" {
			found = true
			if v.Severity != "" {
				t.Errorf("strict severity = %q, want error (empty)", v.Severity)
			}
		}
	}
	if !found {
		t.Error("expected planned-without-work for SPEC-002 under strict")
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_claimedByPlannedOrInProgress(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	works := []work.Package{
		{ID: "queued", Status: work.StatusPlanned, Specs: []string{"SPEC-002"}},
		{ID: "active", Status: work.StatusInProgress, Designs: []string{"DES-001"}},
	}
	vs := Check(l, Options{
		HasWorkDir: true, Works: works,
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if hasViolation(vs, "planned-without-work", "SPEC-002") {
		t.Error("planned work package must claim SPEC-002 (queued work is not noise)")
	}
	if hasViolation(vs, "planned-without-work", "DES-001") {
		t.Error("in-progress work package must claim DES-001")
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_completedWorkDoesNotClaim(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	works := []work.Package{{ID: "done", Status: work.StatusCompleted, Specs: []string{"SPEC-002"}, Designs: []string{"DES-001"}}}
	vs := Check(l, Options{
		HasWorkDir: true, Works: works,
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	if !hasViolation(vs, "planned-without-work", "SPEC-002") {
		t.Error("completed work must not claim planned SPEC-002")
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_noWorkDirSilent(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	vs := Check(l, Options{
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	for _, v := range vs {
		if v.Type == "planned-without-work" {
			t.Errorf("rule must be silent without a work dir: %v", v)
		}
	}
}

// Verifies: SPEC-041
func TestCheckPlannedWithoutWork_implementedNotFlagged(t *testing.T) {
	t.Parallel()
	l := plannedEntryLedger()
	l.Specs[1].Status = "implemented"
	l.Designs[0].Status = "implemented"
	vs := Check(l, Options{
		HasWorkDir: true,
		Links:      []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001", "SPEC-002", "DES-001"}}},
	})
	for _, v := range vs {
		if v.Type == "planned-without-work" {
			t.Errorf("implemented entries must not be flagged: %v", v)
		}
	}
}

// Verifies: SPEC-030
func TestCheckUnimplementedSpecSkipsManual(t *testing.T) {
	t.Parallel()
	// A manual-verified spec may be implemented by a process or build
	// artifact (e.g. a Makefile target) that the scanner never sees;
	// unimplemented-spec must not demand an Implements directive for it.
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{
				ID: "SPEC-001", Requirements: []string{"REQ-F-001"},
				Verify: "manual", ManualProcedure: "run the target and review",
				Status: "implemented",
			},
		},
	}
	vs := Check(l, Options{SourceFiles: []string{"foo.go"}})
	if hasViolation(vs, "unimplemented-spec", "SPEC-001") {
		t.Error("manual spec without code must not trigger unimplemented-spec")
	}
}

// Verifies: SPEC-007
func TestCheckBrokenDesignRef(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "design.md"),
		[]byte("# Overview\n\n## API Design\n\ncontent\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	l := &model.Ledger{
		Requirements: []model.Requirement{{
			ID: "REQ-F-001", Status: "active",
			Source: model.RefList{"missing.md#Nope"},
		}},
		Specs: []model.Spec{{
			ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "planned",
			DesignRef: model.RefList{"design.md#API Design"},
		}},
		Designs: []model.Design{{
			ID: "DES-001", Spec: "SPEC-001", Verify: "test", Status: "planned",
			DesignRef: model.RefList{"design.md#No Such Heading"},
		}},
	}

	vs := Check(l, Options{Root: root})
	if !hasViolation(vs, "broken-design-ref", "REQ-F-001") {
		t.Error("missing file: expected broken-design-ref for REQ-F-001 source")
	}
	if hasViolation(vs, "broken-design-ref", "SPEC-001") {
		t.Error("valid path#heading must not be flagged for SPEC-001")
	}
	if !hasViolation(vs, "broken-design-ref", "DES-001") {
		t.Error("missing heading: expected broken-design-ref for DES-001")
	}
}

// Verifies: SPEC-007
func TestCheckBrokenDesignRef_disabledWithoutRoot(t *testing.T) {
	t.Parallel()
	l := &model.Ledger{
		Requirements: []model.Requirement{{
			ID: "REQ-F-001", Status: "active",
			Source: model.RefList{"missing.md#Nope"},
		}},
	}
	vs := Check(l, Options{Root: ""})
	for _, v := range vs {
		if v.Type == "broken-design-ref" {
			t.Errorf("rule must be silent without Root: %v", v)
		}
	}
}

// Verifies: SPEC-030
func TestCheckUnimplementedSpecSkippedWithoutScan(t *testing.T) {
	t.Parallel()
	// No impl links AND no source files: the scan produced nothing, so
	// unimplemented-spec must not fire (early-return guard).
	l := &model.Ledger{
		Requirements: []model.Requirement{{ID: "REQ-F-001", Status: "active"}},
		Specs: []model.Spec{
			{ID: "SPEC-001", Requirements: []string{"REQ-F-001"}, Verify: "test", Status: "implemented"},
		},
	}
	vs := Check(l, Options{
		Links: []model.TestLink{{File: "x_test.go", Func: "TestX", SpecIDs: []string{"SPEC-001"}}},
	})
	for _, v := range vs {
		if v.Type == "unimplemented-spec" {
			t.Errorf("guard must suppress unimplemented-spec without scan data: %v", v)
		}
	}
}
