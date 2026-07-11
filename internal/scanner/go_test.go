package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// Verifies: SPEC-009
func TestScanGoFileAST_basic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

// Verifies: SPEC-001
func TestFoo(t *testing.T) {}

// Verifies: SPEC-002, SPEC-003
func TestBar(t *testing.T) {}
`), 0o644)

	links, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("scanGoFileAST: %v", err)
	}
	if len(links) != 2 {
		t.Fatalf("want 2 links, got %d", len(links))
	}
	if links[0].Func != "TestFoo" || len(links[0].SpecIDs) != 1 || links[0].SpecIDs[0] != "SPEC-001" {
		t.Errorf("link[0] = %+v", links[0])
	}
	if links[1].Func != "TestBar" || len(links[1].SpecIDs) != 2 {
		t.Errorf("link[1] = %+v", links[1])
	}
}

// Verifies: SPEC-009
func TestScanGoFileAST_skipsHelpers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

// Verifies: SPEC-001
func TestReal(t *testing.T) {}

// Verifies: SPEC-002
func helperNotATest() {}

// Verifies: SPEC-003
func setupProject(t *testing.T) string { return "" }
`), 0o644)

	links, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("scanGoFileAST: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("want 1 link (only TestReal), got %d: %+v", len(links), links)
	}
	if links[0].Func != "TestReal" {
		t.Errorf("want TestReal, got %s", links[0].Func)
	}
}

// Verifies: SPEC-009
func TestScanGoFileAST_subtests(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

// Verifies: SPEC-001
func TestWithSubs(t *testing.T) {
	t.Run("case_a", func(t *testing.T) {})
	t.Run("case_b", func(t *testing.T) {})
}
`), 0o644)

	links, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("scanGoFileAST: %v", err)
	}
	if len(links) != 3 {
		t.Fatalf("want 3 links (parent + 2 subs), got %d: %+v", len(links), links)
	}
	funcs := []string{links[0].Func, links[1].Func, links[2].Func}
	sort.Strings(funcs)
	if funcs[0] != "TestWithSubs" || funcs[1] != "TestWithSubs/case_a" || funcs[2] != "TestWithSubs/case_b" {
		t.Errorf("got funcs %v", funcs)
	}
}

// Verifies: SPEC-009
func TestScanGoFileAST_noVerifies(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

func TestNoDirective(t *testing.T) {}
`), 0o644)

	links, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("scanGoFileAST: %v", err)
	}
	if len(links) != 0 {
		t.Errorf("want 0 links for test without directive, got %d", len(links))
	}
}

// Verifies: SPEC-009
func TestScanGoFileAST_distantComment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

// Verifies: SPEC-001

// This comment is separated by a blank line from TestFoo
func TestFoo(t *testing.T) {}
`), 0o644)

	links, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("scanGoFileAST: %v", err)
	}
	// The Verifies comment is NOT the doc comment of TestFoo (blank line separates)
	if len(links) != 0 {
		t.Errorf("want 0 links (distant comment not associated), got %d: %+v", len(links), links)
	}
}

// Verifies: SPEC-009, SPEC-010
func TestAST_matchesRegex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo_test.go")
	os.WriteFile(path, []byte(`package foo

import "testing"

// Verifies: SPEC-001
func TestFoo(t *testing.T) {}

// Verifies: SPEC-002
func TestBar(t *testing.T) {}
`), 0o644)

	astLinks, err := scanGoFileAST(path)
	if err != nil {
		t.Fatalf("AST: %v", err)
	}
	regexLinks, err := scanFile(path)
	if err != nil {
		t.Fatalf("regex: %v", err)
	}

	if len(astLinks) != len(regexLinks) {
		t.Fatalf("AST found %d links, regex found %d", len(astLinks), len(regexLinks))
	}
	for i := range astLinks {
		if astLinks[i].Func != regexLinks[i].Func {
			t.Errorf("link[%d]: AST func=%q, regex func=%q", i, astLinks[i].Func, regexLinks[i].Func)
		}
		if len(astLinks[i].SpecIDs) != len(regexLinks[i].SpecIDs) {
			t.Errorf("link[%d]: AST specIDs=%v, regex specIDs=%v", i, astLinks[i].SpecIDs, regexLinks[i].SpecIDs)
		}
	}
}
