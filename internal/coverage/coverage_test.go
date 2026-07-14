package coverage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProfile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cover.out")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Verifies: SPEC-037
func TestParseProfile(t *testing.T) {
	path := writeProfile(t, `mode: set
example.com/mod/pkga/a.go:1.1,3.2 2 1
example.com/mod/pkga/a.go:5.1,7.2 3 0
example.com/mod/pkgb/b.go:1.1,2.2 5 4
`)

	pkgs, err := ParseProfile(path)
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}
	if len(pkgs) != 2 {
		t.Fatalf("want 2 packages, got %d: %+v", len(pkgs), pkgs)
	}
	a, b := pkgs[0], pkgs[1]
	if a.Package != "example.com/mod/pkga" || b.Package != "example.com/mod/pkgb" {
		t.Fatalf("want sorted packages pkga, pkgb, got %q, %q", a.Package, b.Package)
	}
	if a.Statements != 5 || a.Covered != 2 {
		t.Errorf("pkga = %d/%d statements covered, want 2/5", a.Covered, a.Statements)
	}
	if pct := a.Percent(); pct != 40 {
		t.Errorf("pkga Percent = %v, want 40", pct)
	}
	if b.Statements != 5 || b.Covered != 5 {
		t.Errorf("pkgb = %d/%d statements covered, want 5/5", b.Covered, b.Statements)
	}
}

// Verifies: SPEC-037
func TestParseProfile_duplicateBlocksCountedOnce(t *testing.T) {
	// Merged profiles repeat blocks; statements must not double, and a block
	// covered in any run counts as covered.
	path := writeProfile(t, `mode: count
example.com/mod/pkga/a.go:1.1,3.2 2 0
example.com/mod/pkga/a.go:1.1,3.2 2 7
`)

	pkgs, err := ParseProfile(path)
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("want 1 package, got %d", len(pkgs))
	}
	if pkgs[0].Statements != 2 || pkgs[0].Covered != 2 {
		t.Errorf("got %d/%d, want 2/2", pkgs[0].Covered, pkgs[0].Statements)
	}
}

// Verifies: SPEC-037
func TestParseProfile_malformedLine(t *testing.T) {
	path := writeProfile(t, `mode: set
not a valid line
`)
	if _, err := ParseProfile(path); err == nil {
		t.Fatal("want error for malformed line")
	}
}

// Verifies: SPEC-037
func TestParseProfile_missingFile(t *testing.T) {
	if _, err := ParseProfile(filepath.Join(t.TempDir(), "nope.out")); err == nil {
		t.Fatal("want error for missing profile")
	}
}

// Verifies: SPEC-037
func TestFloorFor(t *testing.T) {
	overrides := map[string]float64{
		"cmd/tdm":      60,
		"internal/web": 60,
		"web":          70, // shorter suffix must lose to internal/web
	}
	cases := []struct {
		pkg  string
		want float64
	}{
		{"example.com/mod/cmd/tdm", 60},
		{"example.com/mod/internal/web", 60},
		{"example.com/mod/internal/checker", 85},
		{"cmd/tdm", 60}, // exact match without prefix
	}
	for _, c := range cases {
		if got := FloorFor(c.pkg, 85, overrides); got != c.want {
			t.Errorf("FloorFor(%q) = %v, want %v", c.pkg, got, c.want)
		}
	}
}

// Verifies: SPEC-037
func TestGate(t *testing.T) {
	pkgs := []PackageCoverage{
		{Package: "example.com/mod/cmd/tdm", Statements: 100, Covered: 65},
		{Package: "example.com/mod/internal/checker", Statements: 100, Covered: 80},
	}
	results, ok := Gate(pkgs, 85, map[string]float64{"cmd/tdm": 60})
	if ok {
		t.Error("want gate failure: checker 80% is below floor 85%")
	}
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if !results[0].Pass || results[0].Floor != 60 {
		t.Errorf("cmd/tdm: want pass at floor 60, got %+v", results[0])
	}
	if results[1].Pass || results[1].Floor != 85 {
		t.Errorf("checker: want fail at floor 85, got %+v", results[1])
	}

	if _, ok := Gate(pkgs, 0, nil); !ok {
		t.Error("zero floors must pass everything (gate disabled semantics)")
	}
}

// Verifies: SPEC-060
func TestUnmatchedFloors(t *testing.T) {
	pkgs := []PackageCoverage{
		{Package: "example.com/mod/cmd/tdm", Statements: 100, Covered: 90},
		{Package: "example.com/mod/internal/checker", Statements: 100, Covered: 90},
	}

	// A floor keyed to a package absent from the profile is orphaned: the
	// ratchet would silently ignore it. It must be reported.
	got := UnmatchedFloors(pkgs, map[string]float64{
		"cmd/tdm":          78,
		"internal/gone":    90, // no package matches this
		"internal/missing": 80, // nor this
	})
	want := []string{"internal/gone", "internal/missing"}
	if len(got) != len(want) {
		t.Fatalf("UnmatchedFloors = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("UnmatchedFloors = %v, want %v (sorted)", got, want)
		}
	}

	// Every override key matches a package: nothing is orphaned, so a valid
	// config must not produce a false failure.
	if got := UnmatchedFloors(pkgs, map[string]float64{"cmd/tdm": 78, "checker": 80}); len(got) != 0 {
		t.Errorf("all keys matched, want no unmatched floors, got %v", got)
	}

	// The default floor is not an override key and can never be orphaned.
	if got := UnmatchedFloors(pkgs, nil); len(got) != 0 {
		t.Errorf("nil overrides, want no unmatched floors, got %v", got)
	}
}

// Verifies: SPEC-037
func TestParseProfile_realFormat(t *testing.T) {
	// A line copied from a real go test -coverprofile output.
	path := writeProfile(t, `mode: atomic
github.com/mafron/tdm/internal/checker/checker.go:27.68,33.16 5 1
`)
	pkgs, err := ParseProfile(path)
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Package != "github.com/mafron/tdm/internal/checker" {
		t.Fatalf("unexpected result: %+v", pkgs)
	}
	if !strings.HasPrefix(pkgs[0].Package, "github.com/") {
		t.Errorf("package path mangled: %q", pkgs[0].Package)
	}
}

// Verifies: SPEC-037
func TestGate_exactlyAtFloorPasses(t *testing.T) {
	pkgs := []PackageCoverage{
		{Package: "example.com/mod/internal/x", Statements: 100, Covered: 85},
	}
	results, ok := Gate(pkgs, 85, nil)
	if !ok || !results[0].Pass {
		t.Errorf("coverage exactly at floor must pass the gate, got %+v", results[0])
	}
}

// Verifies: SPEC-037
func TestParseProfile_errorReportsLineNumber(t *testing.T) {
	path := writeProfile(t, "mode: set\nexample.com/mod/pkga/a.go:1.1,3.2 2 1\nbroken line\n")
	_, err := ParseProfile(path)
	if err == nil || !strings.Contains(err.Error(), ":3:") {
		t.Errorf("want line number 3 in error, got: %v", err)
	}
}

// Verifies: SPEC-037
func TestParseProfile_leadingColonLineAccepted(t *testing.T) {
	// A pathological but well-formed line whose file part is empty.
	path := writeProfile(t, "mode: set\n:1.1,3.2 2 1\n")
	if _, err := ParseProfile(path); err != nil {
		t.Errorf("leading-colon line must parse (colon index 0 is valid): %v", err)
	}
}
