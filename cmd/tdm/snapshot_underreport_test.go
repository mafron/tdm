package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSnapshot_recordsFullViolationCount drives a repo where tdm check reports
// two violations that only the full rule set catches — an ADR-layer
// adr-dangling-enforces and a work-layer planned-without-work. The snapshot used
// to build a partial checker.Options (Root+Links only), so neither fired and the
// recorded violation_count understated reality. It must now match the CLI.
//
// Verifies: SPEC-061
func TestSnapshot_recordsFullViolationCount(t *testing.T) {
	dir := setupProject(t)

	// A planned spec that no work package claims -> planned-without-work
	// (needs a work dir to exist for the rule to fire).
	if err := os.WriteFile(filepath.Join(dir, "docs", "ledger", "specs.yaml"), []byte(`
specs:
  - id: SPEC-001
    title: Test spec
    verify: test
    status: implemented
    requirements: [REQ-F-001]
  - id: SPEC-020
    title: CLI dispatch
    verify: test
    status: implemented
    requirements: [REQ-F-001]
  - id: SPEC-050
    title: Planned spec with no work
    verify: test
    status: planned
    requirements: [REQ-F-001]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "docs", "work"), 0o750); err != nil {
		t.Fatal(err)
	}

	// An ADR that enforces an ID absent from the ledger -> adr-dangling-enforces.
	if err := os.WriteFile(filepath.Join(dir, "docs", "adr", "0002-dangling.md"), []byte(`---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
enforces: [SPEC-999]
---

# ADR-0002: Dangling Decision

## Status
Accepted

## Context
Test context.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | ... | ... |

## Decision
We decided.

## Consequences

### Easier
- Stuff

### Harder / Trade-offs
- Other stuff

## Enforcement
- **Automated**: tests
- **Review**: checklist
`), 0o600); err != nil {
		t.Fatal(err)
	}

	// The CLI (full rule set) sees both layers.
	checkOut, _, _ := runInDir(t, dir, []string{"check"})
	if !strings.Contains(checkOut, "adr-dangling-enforces") {
		t.Fatalf("precondition: tdm check must report adr-dangling-enforces, got: %s", checkOut)
	}
	if !strings.Contains(checkOut, "planned-without-work") {
		t.Fatalf("precondition: tdm check must report planned-without-work, got: %s", checkOut)
	}

	// The snapshot must record the same full count, not a partial one.
	if _, _, code := runInDir(t, dir, []string{"snapshot"}); code != 0 {
		t.Fatalf("snapshot exit = %d", code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "docs", "tdm-metrics.jsonl")) //nolint:gosec // test reads from t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"violation_count":2`) {
		t.Errorf("snapshot must record violation_count=2 (both layers); got: %s", data)
	}
}
