package adrlint

import (
	"strings"
	"testing"
)

// Verifies: SPEC-016
//
// The length rule warns only *above* the limit: a body of exactly
// maxBodyLines lines is still clean.
func TestCheckLength_atLimitIsClean(t *testing.T) {
	atLimit := document{file: "a.md", body: make([]string, maxBodyLines)}
	if vs := checkLength(atLimit); len(vs) != 0 {
		t.Errorf("body of exactly %d lines must not warn, got %v", maxBodyLines, vs)
	}

	overLimit := document{file: "a.md", body: make([]string, maxBodyLines+1)}
	vs := checkLength(overLimit)
	if len(vs) != 1 || vs[0].Rule != RuleLength || !vs[0].Warning {
		t.Errorf("body of %d lines must warn once, got %v", maxBodyLines+1, vs)
	}
}

// Verifies: SPEC-016
//
// The content rule reports the 1-based line number of the offending line.
func TestCheckContent_reportsOneBasedLineNumber(t *testing.T) {
	doc := document{file: "a.md", body: []string{
		"intro",
		"more prose",
		"CREATE TABLE users (id int);",
	}}
	vs := checkContent(doc)
	if len(vs) != 1 {
		t.Fatalf("want 1 content violation, got %v", vs)
	}
	if !strings.Contains(vs[0].Detail, "line 3:") {
		t.Errorf("detail %q must name line 3 (1-based index of the offending line)", vs[0].Detail)
	}
}

// Verifies: SPEC-016
//
// An opening `---` with no closing `---` is a frontmatter violation, and must
// not scan past the end of the file.
func TestParseDocument_unclosedFrontmatter(t *testing.T) {
	doc, vs := parseDocument("a.md", "---\nphase: current\nlast-validated: 2026-01-01\n")
	if len(vs) != 1 || vs[0].Rule != RuleFrontmatter {
		t.Fatalf("want one frontmatter violation, got %v", vs)
	}
	if !strings.Contains(vs[0].Detail, "not closed") {
		t.Errorf("detail %q must report the unclosed frontmatter", vs[0].Detail)
	}
	if len(doc.frontmatter) != 0 {
		t.Errorf("unclosed frontmatter must not be parsed, got %v", doc.frontmatter)
	}
}

// Verifies: SPEC-016
//
// The body starts after the closing `---`: neither the frontmatter lines nor
// the delimiter itself leak into it.
func TestParseDocument_bodyExcludesFrontmatter(t *testing.T) {
	doc, vs := parseDocument("a.md", "---\nphase: current\n---\n# ADR-0001: Title\n\n## Status\n")
	if len(vs) != 0 {
		t.Fatalf("well-formed frontmatter must lint clean, got %v", vs)
	}
	if len(doc.body) == 0 {
		t.Fatal("body is empty")
	}
	if doc.body[0] != "# ADR-0001: Title" {
		t.Errorf("body[0] = %q, want the first line after the closing delimiter", doc.body[0])
	}
	for _, line := range doc.body {
		if strings.TrimRight(line, " \t") == "---" || strings.HasPrefix(line, "phase:") {
			t.Errorf("frontmatter leaked into body: %q (body=%v)", line, doc.body)
		}
	}
}
