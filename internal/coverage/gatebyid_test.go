package coverage

import "testing"

// Verifies: SPEC-048
func TestGateByID(t *testing.T) {
	ids := []IDCoverage{
		{ID: "DES-001", Statements: 100, Covered: 65, Files: 1},
		{ID: "DES-002", Statements: 100, Covered: 70, Files: 1},
		{ID: "SPEC-046", Statements: 100, Covered: 90, Files: 2},
	}
	results, ok := GateByID(ids, 70, nil)
	if ok {
		t.Error("want gate failure: DES-001 65% is below floor 70%")
	}
	if len(results) != 3 {
		t.Fatalf("want 3 results, got %d", len(results))
	}
	if results[0].Pass || results[0].Floor != 70 {
		t.Errorf("DES-001: want fail at floor 70, got %+v", results[0])
	}
	if !results[1].Pass { // exactly at floor
		t.Errorf("DES-002: coverage exactly at floor must pass, got %+v", results[1])
	}
	if !results[2].Pass {
		t.Errorf("SPEC-046: want pass above floor, got %+v", results[2])
	}
}

// Verifies: SPEC-048
func TestGateByID_overrideExactMatch(t *testing.T) {
	ids := []IDCoverage{
		{ID: "DES-017", Statements: 100, Covered: 75, Files: 1},
	}
	// Unlike package floors there is no suffix matching: "DES-01"
	// must not apply to "DES-017".
	results, ok := GateByID(ids, 70, map[string]float64{"DES-01": 90})
	if !ok || !results[0].Pass || results[0].Floor != 70 {
		t.Errorf("partial key must not match DES-017, got %+v", results[0])
	}

	results, ok = GateByID(ids, 70, map[string]float64{"DES-017": 90})
	if ok || results[0].Pass || results[0].Floor != 90 {
		t.Errorf("exact override must apply, got %+v", results[0])
	}
}

// Verifies: SPEC-048
func TestGateByID_zeroFloorPasses(t *testing.T) {
	ids := []IDCoverage{
		{ID: "DES-001", Statements: 100, Covered: 10, Files: 1},
		{ID: "DES-002", Statements: 100, Covered: 10, Files: 1},
	}
	// Default 0 gates only overridden IDs.
	results, ok := GateByID(ids, 0, map[string]float64{"DES-002": 50})
	if ok {
		t.Error("want failure: DES-002 10% is below its override 50%")
	}
	if !results[0].Pass {
		t.Errorf("DES-001: zero default floor must pass, got %+v", results[0])
	}
	if results[1].Pass {
		t.Errorf("DES-002: want fail at override 50, got %+v", results[1])
	}

	// An override of 0 exempts an entry from a nonzero default.
	results, ok = GateByID(ids, 80, map[string]float64{"DES-001": 0, "DES-002": 0})
	if !ok || !results[0].Pass || !results[1].Pass {
		t.Errorf("zero override must exempt entries, got %+v", results)
	}
}

// Verifies: SPEC-060
func TestUnmatchedFloorsByID(t *testing.T) {
	ids := []IDCoverage{
		{ID: "DES-001", Statements: 100, Covered: 90, Files: 1},
		{ID: "SPEC-046", Statements: 100, Covered: 90, Files: 2},
	}

	// By-design floors are exact-match (no suffix rule), so a key for an
	// entry with no coverage is orphaned and must be reported.
	got := UnmatchedFloorsByID(ids, map[string]float64{
		"DES-001":  80,
		"DES-999":  90, // no entry matches
		"SPEC-046": 90,
	})
	if len(got) != 1 || got[0] != "DES-999" {
		t.Fatalf("UnmatchedFloorsByID = %v, want [DES-999]", got)
	}

	if got := UnmatchedFloorsByID(ids, map[string]float64{"DES-001": 80}); len(got) != 0 {
		t.Errorf("all keys matched, want no unmatched floors, got %v", got)
	}
	if got := UnmatchedFloorsByID(ids, nil); len(got) != 0 {
		t.Errorf("nil overrides, want no unmatched floors, got %v", got)
	}
}

// Verifies: SPEC-048
func TestGateByID_zeroStatementsPass(t *testing.T) {
	ids := []IDCoverage{
		{ID: "DES-016", Statements: 0, Covered: 0, Files: 1},
	}
	results, ok := GateByID(ids, 100, nil)
	if !ok || !results[0].Pass {
		t.Errorf("zero-statement entry (Percent()==100) must pass any floor, got %+v", results[0])
	}
}
