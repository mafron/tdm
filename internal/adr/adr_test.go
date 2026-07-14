package adr

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeADR(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Verifies: SPEC-019
func TestLoadDir_parsesADR(t *testing.T) {
	dir := t.TempDir()
	writeADR(t, dir, "0001-use-postgres.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-0001: Use PostgreSQL

## Status
Accepted

## Context
We need a database.

## Decision
Use PostgreSQL.

## Consequences

### Easier
- Familiar to team

### Harder / Trade-offs
- Operational burden
`)

	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(adrs) != 1 {
		t.Fatalf("want 1 ADR, got %d", len(adrs))
	}
	a := adrs[0]
	if a.Number != 1 {
		t.Errorf("Number = %d, want 1", a.Number)
	}
	if a.Title != "Use PostgreSQL" {
		t.Errorf("Title = %q, want %q", a.Title, "Use PostgreSQL")
	}
	if a.Status != "Accepted" {
		t.Errorf("Status = %q, want %q", a.Status, "Accepted")
	}
	if a.Phase != "current" {
		t.Errorf("Phase = %q, want %q", a.Phase, "current")
	}
	if a.LastValid != "2026-01-01" {
		t.Errorf("LastValid = %q, want %q", a.LastValid, "2026-01-01")
	}
	if len(a.BodySections) < 3 {
		t.Errorf("want at least 3 body sections, got %d", len(a.BodySections))
	}
}

// Verifies: SPEC-019
func TestLoadDir_skipTemplateAndHidden(t *testing.T) {
	dir := t.TempDir()
	writeADR(t, dir, "template.md", "# template")
	writeADR(t, dir, ".lint-allowlist", "stuff")
	writeADR(t, dir, "0001-real.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-0001: Real Decision

## Status
Accepted
`)

	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(adrs) != 1 {
		t.Fatalf("want 1 ADR (skipping template and hidden), got %d", len(adrs))
	}
	if adrs[0].Title != "Real Decision" {
		t.Errorf("Title = %q", adrs[0].Title)
	}
}

// Verifies: SPEC-019
func TestLoadDir_sorted(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"0003-c.md", "0001-a.md", "0002-b.md"} {
		num := name[:4]
		writeADR(t, dir, name, `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-`+num+`: Title `+num+`

## Status
Accepted
`)
	}

	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(adrs) != 3 {
		t.Fatalf("want 3 ADRs, got %d", len(adrs))
	}
	for i, want := range []int{1, 2, 3} {
		if adrs[i].Number != want {
			t.Errorf("adrs[%d].Number = %d, want %d", i, adrs[i].Number, want)
		}
	}
}

// Verifies: SPEC-019
func TestBuildGraph(t *testing.T) {
	dir := t.TempDir()
	writeADR(t, dir, "0001-base.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-0001: Base

## Status
Accepted
`)
	writeADR(t, dir, "0002-extends.md", `---
last-validated: 2026-01-01
phase: current
depends-on: ADR-0001
supersedes:
see-also:
---

# ADR-0002: Extends

## Status
Accepted
`)
	writeADR(t, dir, "0003-replaces.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes: ADR-0001
see-also: ADR-0002
---

# ADR-0003: Replaces

## Status
Superseded by ADR-0001
`)

	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	edges := BuildGraph(adrs)

	if len(edges) != 3 {
		t.Fatalf("want 3 edges, got %d", len(edges))
	}

	edgeSet := map[string]bool{}
	for _, e := range edges {
		key := fmt.Sprintf("%d->%d:%s", e.From, e.To, e.Relation)
		edgeSet[key] = true
	}
	for _, want := range []string{
		"2->1:depends-on",
		"3->1:supersedes",
		"3->2:see-also",
	} {
		if !edgeSet[want] {
			t.Errorf("missing edge %s", want)
		}
	}
}

// Verifies: SPEC-036
func TestLoadDir_parsesEnforces(t *testing.T) {
	dir := t.TempDir()
	writeADR(t, dir, "0001-scalar.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
enforces: SPEC-001, DES-002
---

# ADR-0001: Scalar Enforces

## Status
Accepted
`)
	writeADR(t, dir, "0002-list.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
enforces:
  - SPEC-003
  - DES-004
---

# ADR-0002: List Enforces

## Status
Accepted
`)
	writeADR(t, dir, "0003-absent.md", `---
last-validated: 2026-01-01
phase: current
depends-on:
supersedes:
see-also:
---

# ADR-0003: No Enforces

## Status
Accepted
`)

	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(adrs) != 3 {
		t.Fatalf("want 3 ADRs, got %d", len(adrs))
	}
	assertIDs := func(got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("Enforces = %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("Enforces[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	}
	assertIDs(adrs[0].Enforces, "SPEC-001", "DES-002")
	assertIDs(adrs[1].Enforces, "SPEC-003", "DES-004")
	if len(adrs[2].Enforces) != 0 {
		t.Errorf("want no Enforces, got %v", adrs[2].Enforces)
	}
}

// Verifies: SPEC-019
func TestLoadDir_emptyDir(t *testing.T) {
	dir := t.TempDir()
	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(adrs) != 0 {
		t.Errorf("want 0 ADRs from empty dir, got %d", len(adrs))
	}
}

// Verifies: SPEC-063
func TestLoadDir_malformedFrontmatterSurfaces(t *testing.T) {
	dir := t.TempDir()
	// Unterminated flow sequence in enforces -> yaml.Unmarshal fails. Before the
	// fix this error was discarded and the ADR loaded with empty frontmatter,
	// silently dropping its enforces/depends-on/phase.
	writeADR(t, dir, "0009-broken.md", `---
phase: current
enforces: [SPEC-001
---

# ADR-0009: Broken

## Status
Accepted
`)

	adrs, err := LoadDir(dir)
	if err == nil {
		t.Fatalf("want error for malformed frontmatter, got nil (adrs=%v)", adrs)
	}
	if !strings.Contains(err.Error(), "0009-broken.md") {
		t.Errorf("want error naming the ADR file, got: %v", err)
	}
	if !strings.Contains(err.Error(), "frontmatter") {
		t.Errorf("want error mentioning frontmatter, got: %v", err)
	}
}
