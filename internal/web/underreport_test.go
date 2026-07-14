package web

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// writeDanglingADR drops an ADR whose enforces target is absent from the ledger.
// tdm check flags this as adr-dangling-enforces; the dashboard must agree.
func writeDanglingADR(t *testing.T, dir string) {
	t.Helper()
	body := `---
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
`
	if err := os.WriteFile(filepath.Join(dir, "docs", "adr", "0002-dangling.md"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func hasViolationType(vs []model.Violation, typ string) bool {
	for _, v := range vs {
		if v.Type == typ {
			return true
		}
	}
	return false
}

// The dashboard used to build a partial checker.Options (no ADRs / works /
// work-dir flag), so adr-dangling-enforces never fired there even though
// tdm check reported it. loadData must now run the full rule set.
//
// Verifies: SPEC-061
func TestLoadData_ReportsADRDanglingEnforces(t *testing.T) {
	dir, cfg := setupTestProject(t)
	writeDanglingADR(t, dir)

	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := srv.loadData()
	if err != nil {
		t.Fatal(err)
	}

	if !hasViolationType(data.Violations, "adr-dangling-enforces") {
		t.Fatalf("dashboard must report adr-dangling-enforces on a repo with a dangling ADR; got %+v", data.Violations)
	}
}
