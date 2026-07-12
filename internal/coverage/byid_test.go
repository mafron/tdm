package coverage

import (
	"strings"
	"testing"
)

const byFileProfile = `mode: atomic
github.com/x/proj/internal/a/a.go:1.1,5.2 4 3
github.com/x/proj/internal/a/a.go:7.1,9.2 2 0
github.com/x/proj/internal/a/helper.go:1.1,4.2 3 1
github.com/x/proj/internal/b/b.go:1.1,2.2 5 0
`

// Verifies: SPEC-046
func TestParseProfileByFile(t *testing.T) {
	t.Parallel()
	files, err := ParseProfileByFile(writeProfile(t, byFileProfile))
	if err != nil {
		t.Fatalf("ParseProfileByFile: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("files = %v, want 3", files)
	}
	byName := map[string]FileCoverage{}
	for _, f := range files {
		byName[f.File] = f
	}
	a := byName["github.com/x/proj/internal/a/a.go"]
	if a.Statements != 6 || a.Covered != 4 {
		t.Errorf("a.go = %d/%d, want 4/6 covered", a.Covered, a.Statements)
	}
	b := byName["github.com/x/proj/internal/b/b.go"]
	if b.Statements != 5 || b.Covered != 0 {
		t.Errorf("b.go = %d/%d, want 0/5 covered", b.Covered, b.Statements)
	}
}

// Verifies: SPEC-046
func TestParseProfileByFile_duplicateBlocksCountedOnce(t *testing.T) {
	t.Parallel()
	profile := `mode: atomic
github.com/x/proj/internal/a/a.go:1.1,5.2 4 0
github.com/x/proj/internal/a/a.go:1.1,5.2 4 2
`
	files, err := ParseProfileByFile(writeProfile(t, profile))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Statements != 4 || files[0].Covered != 4 {
		t.Errorf("files = %v, want one 4/4 entry (merged profiles dedup)", files)
	}
}

// Verifies: SPEC-046
func TestByID_joinsBySuffixAndAggregates(t *testing.T) {
	t.Parallel()
	files := []FileCoverage{
		{File: "github.com/x/proj/internal/a/a.go", Statements: 6, Covered: 4},
		{File: "github.com/x/proj/internal/a/helper.go", Statements: 3, Covered: 1},
		{File: "github.com/x/proj/internal/b/b.go", Statements: 5, Covered: 0},
		{File: "github.com/x/proj/internal/c/unlinked.go", Statements: 9, Covered: 9},
	}
	links := map[string][]string{
		"internal/a/a.go":      {"DES-001"},
		"internal/a/helper.go": {"DES-001", "SPEC-042"},
		"internal/b/b.go":      {"DES-002"},
	}

	ids := ByID(files, links)
	if len(ids) != 3 {
		t.Fatalf("ids = %v, want DES-001, DES-002, SPEC-042", ids)
	}
	if ids[0].ID != "DES-001" || ids[1].ID != "DES-002" || ids[2].ID != "SPEC-042" {
		t.Fatalf("order = %v, want sorted by ID", ids)
	}
	d1 := ids[0]
	if d1.Statements != 9 || d1.Covered != 5 || d1.Files != 2 {
		t.Errorf("DES-001 = %d/%d over %d files, want 5/9 over 2", d1.Covered, d1.Statements, d1.Files)
	}
	if ids[1].Percent() != 0 {
		t.Errorf("DES-002 percent = %f, want 0", ids[1].Percent())
	}
	s42 := ids[2]
	if s42.Statements != 3 || s42.Covered != 1 {
		t.Errorf("SPEC-042 = %d/%d, want 1/3", s42.Covered, s42.Statements)
	}
}

// Verifies: SPEC-046
func TestByID_noLinks(t *testing.T) {
	t.Parallel()
	ids := ByID([]FileCoverage{{File: "github.com/x/p/a.go", Statements: 1, Covered: 1}}, nil)
	if len(ids) != 0 {
		t.Errorf("ids = %v, want none without impl links", ids)
	}
}

// Verifies: SPEC-046
func TestIDCoveragePercent_exactValues(t *testing.T) {
	t.Parallel()
	cases := []struct {
		covered, statements int
		want                float64
	}{
		{2, 5, 40},
		{5, 5, 100},
		{0, 5, 0},
		{0, 0, 100},
		{3, 4, 75},
	}
	for _, c := range cases {
		got := IDCoverage{Covered: c.covered, Statements: c.statements}.Percent()
		if got != c.want {
			t.Errorf("Percent(%d/%d) = %v, want %v", c.covered, c.statements, got, c.want)
		}
	}
}

// Verifies: SPEC-046
func TestParseProfileByFile_sortedByFile(t *testing.T) {
	t.Parallel()
	files, err := ParseProfileByFile(writeProfile(t, byFileProfile))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"github.com/x/proj/internal/a/a.go",
		"github.com/x/proj/internal/a/helper.go",
		"github.com/x/proj/internal/b/b.go",
	}
	for i, w := range want {
		if files[i].File != w {
			t.Fatalf("files[%d] = %q, want %q (sorted)", i, files[i].File, w)
		}
	}
}

// Verifies: SPEC-046
func TestParseProfileByFile_errorReportsLineNumber(t *testing.T) {
	t.Parallel()
	path := writeProfile(t, "mode: set\ngithub.com/x/p/a.go:1.1,2.2 1 1\nbroken\n")
	_, err := ParseProfileByFile(path)
	if err == nil || !strings.Contains(err.Error(), ":3:") {
		t.Errorf("want line number 3 in error, got: %v", err)
	}
}

// Verifies: SPEC-046
func TestParseProfileByFile_leadingColonLineAccepted(t *testing.T) {
	t.Parallel()
	path := writeProfile(t, "mode: set\n:1.1,3.2 2 1\n")
	if _, err := ParseProfileByFile(path); err != nil {
		t.Errorf("leading-colon line must parse (colon index 0 is valid): %v", err)
	}
}

// Verifies: SPEC-046
func TestByID_filesCounted(t *testing.T) {
	t.Parallel()
	files := []FileCoverage{
		{File: "github.com/x/p/a.go", Statements: 1, Covered: 1},
		{File: "github.com/x/p/b.go", Statements: 1, Covered: 0},
		{File: "github.com/x/p/c.go", Statements: 2, Covered: 2},
	}
	links := map[string][]string{"a.go": {"DES-001"}, "b.go": {"DES-001"}, "c.go": {"DES-001"}}
	ids := ByID(files, links)
	if len(ids) != 1 || ids[0].Files != 3 {
		t.Fatalf("ids = %v, want DES-001 spanning exactly 3 files", ids)
	}
	if got := ids[0].Percent(); got != 75 {
		t.Errorf("Percent = %v, want 75 (3/4)", got)
	}
}
