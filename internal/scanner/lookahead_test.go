package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-009
//
// Benchmarks (*testing.B) and fuzz targets (*testing.F) are test functions
// too: a Verifies directive on either must produce a link, not just on
// *testing.T.
func TestCollectTestLinksGo_benchmarkAndFuzz(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `package foo

// Verifies: SPEC-100
func TestUnit(t *testing.T) {}

// Verifies: SPEC-101
func BenchmarkUnit(b *testing.B) {}

// Verifies: SPEC-102
func FuzzUnit(f *testing.F) {}
`
	if err := os.WriteFile(filepath.Join(dir, "foo_test.go"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	byFunc := map[string][]string{}
	for _, l := range links {
		byFunc[l.Func] = l.SpecIDs
	}
	for _, c := range []struct{ fn, spec string }{
		{"TestUnit", "SPEC-100"},
		{"BenchmarkUnit", "SPEC-101"},
		{"FuzzUnit", "SPEC-102"},
	} {
		ids, ok := byFunc[c.fn]
		if !ok {
			t.Errorf("no link collected for %s (funcs: %v)", c.fn, byFunc)
			continue
		}
		if len(ids) != 1 || ids[0] != c.spec {
			t.Errorf("%s: spec IDs = %v, want [%s]", c.fn, ids, c.spec)
		}
	}
}

// Verifies: SPEC-024
//
// The lookahead window is bounded at 10 lines: a function further away than
// that is not attributed to the directive, even when only decorator lines
// sit in between.
func TestFindNextFunc_windowIsBounded(t *testing.T) {
	t.Parallel()
	lines := []string{"# Verifies: SPEC-001"}
	for i := 0; i < 12; i++ {
		lines = append(lines, "# decorator") // decorator lines never trip the scan budget
	}
	lines = append(lines, "def test_far():")

	if got := findNextFunc(lines, 1); got != "line:1" {
		t.Errorf("findNextFunc = %q, want %q — a function 13 lines away is outside the window", got, "line:1")
	}

	// The same function inside the window is attributed.
	near := []string{"# Verifies: SPEC-001", "# decorator", "def test_near():"}
	if got := findNextFunc(near, 1); got != "test_near" {
		t.Errorf("findNextFunc = %q, want %q", got, "test_near")
	}
}

// Verifies: SPEC-024
//
// A directive at the end of the file has nothing to attach to: the scan must
// stop at the last line rather than index past it.
func TestFindNextFunc_atEndOfFile(t *testing.T) {
	t.Parallel()
	lines := []string{"def test_a():", "    pass", "# Verifies: SPEC-001"}
	if got := findNextFunc(lines, 3); got != "line:3" {
		t.Errorf("findNextFunc = %q, want %q", got, "line:3")
	}
}

// Verifies: SPEC-024
//
// The scan budget stops after five non-decorator lines, so a function buried
// behind unrelated code is not attributed to the directive.
func TestFindNextFunc_scanBudgetStops(t *testing.T) {
	t.Parallel()
	lines := []string{
		"# Verifies: SPEC-001",
		"x = 1", "x = 2", "x = 3", "x = 4", "x = 5", // five non-decorator lines
		"def test_late():",
	}
	if got := findNextFunc(lines, 1); got != "line:1" {
		t.Errorf("findNextFunc = %q, want %q — the scan budget must stop before the function", got, "line:1")
	}

	// Four non-decorator lines stay within budget.
	within := []string{
		"# Verifies: SPEC-001",
		"x = 1", "x = 2", "x = 3", "x = 4",
		"def test_ok():",
	}
	if got := findNextFunc(within, 1); got != "test_ok" {
		t.Errorf("findNextFunc = %q, want %q", got, "test_ok")
	}
}
