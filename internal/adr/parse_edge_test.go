package adr

import (
	"strings"
	"testing"
)

func loadOne(t *testing.T, name, content string) ADR {
	t.Helper()
	dir := t.TempDir()
	writeADR(t, dir, name, content)
	adrs, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(adrs) != 1 {
		t.Fatalf("want 1 ADR, got %d", len(adrs))
	}
	return adrs[0]
}

func sectionContent(a ADR, heading string) (string, bool) {
	for _, s := range a.BodySections {
		if s.Heading == heading {
			return s.Content, true
		}
	}
	return "", false
}

// Verifies: SPEC-019
//
// An ADR with no frontmatter must parse from its first line: the sentinel
// fmEnd stays negative, so no lines are consumed as frontmatter.
func TestLoadDir_noFrontmatter(t *testing.T) {
	a := loadOne(t, "0001-no-frontmatter.md", `# ADR-0001: No frontmatter

## Status
Accepted

## Context
Body text.
`)
	if a.Title != "No frontmatter" {
		t.Errorf("title = %q, want the title from the heading on line 1", a.Title)
	}
	if got, ok := sectionContent(a, "## Status"); !ok || got != "Accepted" {
		t.Errorf("Status section = %q (found=%v), want %q", got, ok, "Accepted")
	}
	if got, ok := sectionContent(a, "## Context"); !ok || got != "Body text." {
		t.Errorf("Context section = %q (found=%v), want %q", got, ok, "Body text.")
	}
}

// Verifies: SPEC-019
//
// An opening `---` with no closing `---` must not consume the body or index
// past the end of the file; the document is parsed as if it had no
// frontmatter.
func TestLoadDir_unterminatedFrontmatter(t *testing.T) {
	a := loadOne(t, "0002-unterminated.md", `---
phase: current
last-validated: 2026-01-01

# ADR-0002: Unterminated

## Status
Proposed
`)
	if a.Phase != "" {
		t.Errorf("phase = %q, want empty (frontmatter was never closed)", a.Phase)
	}
	if got, ok := sectionContent(a, "## Status"); !ok || got != "Proposed" {
		t.Errorf("Status section = %q (found=%v), want %q", got, ok, "Proposed")
	}
}

// Verifies: SPEC-019
//
// The final section is flushed after the loop ends, so the last heading in
// the file carries its content like any other.
func TestLoadDir_finalSectionFlushed(t *testing.T) {
	a := loadOne(t, "0003-final-section.md", `---
phase: current
---

# ADR-0003: Final section

## Status
Accepted

## Enforcement
Last section content.
`)
	got, ok := sectionContent(a, "## Enforcement")
	if !ok {
		t.Fatalf("final section missing; sections = %v", a.BodySections)
	}
	if got != "Last section content." {
		t.Errorf("final section content = %q, want %q", got, "Last section content.")
	}
	for _, s := range a.BodySections {
		if strings.TrimSpace(s.Heading) == "" {
			t.Errorf("empty heading section emitted: %+v", s)
		}
	}
}
