package web

import (
	"bytes"
	"log"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/progress"
)

// The template helpers used to be closures inside NewServer, reachable only
// through a rendered page, so their arithmetic and boundaries were never
// asserted. Pulling them out lets each be pinned directly.

func funcAs[T any](t *testing.T, name string) T {
	t.Helper()
	fn, ok := templateFuncs()[name]
	if !ok {
		t.Fatalf("template func %q not registered", name)
	}
	typed, ok := fn.(T)
	if !ok {
		t.Fatalf("template func %q has unexpected signature %T", name, fn)
	}
	return typed
}

// Verifies: SPEC-014
func TestTemplateFunc_pct(t *testing.T) {
	t.Parallel()
	pct := funcAs[func(n, d int) float64](t, "pct")

	cases := []struct {
		n, d int
		want float64
	}{
		{0, 0, 100}, // an empty denominator is vacuously complete
		{7, 0, 100},
		{0, 4, 0},
		{1, 4, 25},
		{3, 4, 75},
		{4, 4, 100},
	}
	for _, c := range cases {
		if got := pct(c.n, c.d); got != c.want {
			t.Errorf("pct(%d, %d) = %v, want %v", c.n, c.d, got, c.want)
		}
	}
}

// Verifies: SPEC-014
func TestTemplateFunc_sub(t *testing.T) {
	t.Parallel()
	sub := funcAs[func(a, b int) int](t, "sub")

	if got := sub(7, 3); got != 4 {
		t.Errorf("sub(7, 3) = %d, want 4", got)
	}
	if got := sub(3, 7); got != -4 {
		t.Errorf("sub(3, 7) = %d, want -4", got)
	}
}

// Verifies: SPEC-014
//
// progressPct is integer arithmetic: completed*100/total, truncating, with an
// empty task list treated as complete.
func TestTemplateFunc_progressPct(t *testing.T) {
	t.Parallel()
	progressPct := funcAs[func(progress.WorkPackage) int](t, "progressPct")

	// progress normalises work.yaml's todo/done into its display vocabulary
	// (pending/completed) before the view layer sees it.
	pkg := func(total, done int) progress.WorkPackage {
		w := progress.WorkPackage{}
		for i := 0; i < total; i++ {
			status := "pending"
			if i < done {
				status = "completed"
			}
			w.Tasks = append(w.Tasks, progress.Task{ID: "T-1", Status: status})
		}
		return w
	}

	if got := progressPct(pkg(0, 0)); got != 100 {
		t.Errorf("empty package = %d, want 100", got)
	}
	if got := progressPct(pkg(4, 0)); got != 0 {
		t.Errorf("0 of 4 = %d, want 0", got)
	}
	if got := progressPct(pkg(4, 1)); got != 25 {
		t.Errorf("1 of 4 = %d, want 25", got)
	}
	if got := progressPct(pkg(4, 4)); got != 100 {
		t.Errorf("4 of 4 = %d, want 100", got)
	}
	if got := progressPct(pkg(3, 2)); got != 66 {
		t.Errorf("2 of 3 = %d, want 66 (integer truncation)", got)
	}
}

// Verifies: SPEC-014
//
// matrixMark ranks its checks: planned wins over verify=manual, which wins
// over the tested set.
func TestTemplateFunc_matrixMark(t *testing.T) {
	t.Parallel()
	matrixMark := funcAs[func(model.Spec, map[string]bool, map[string][]model.Design) string](t, "matrixMark")

	tested := map[string]bool{"SPEC-001": true}
	cases := []struct {
		name string
		spec model.Spec
		want string
	}{
		{"planned beats everything", model.Spec{ID: "SPEC-001", Status: "planned", Verify: "test"}, "planned"},
		{"manual beats tested", model.Spec{ID: "SPEC-001", Status: "implemented", Verify: "manual"}, "manual"},
		{"implemented + tested", model.Spec{ID: "SPEC-001", Status: "implemented", Verify: "test"}, "tested"},
		{"implemented, no test link", model.Spec{ID: "SPEC-002", Status: "implemented", Verify: "test"}, "untested"},
	}
	for _, c := range cases {
		if got := matrixMark(c.spec, tested, nil); got != c.want {
			t.Errorf("%s: matrixMark = %q, want %q", c.name, got, c.want)
		}
	}
}

// Verifies: SPEC-062
//
// A spec whose only coverage is a tested design is satisfied on the dashboard
// exactly as it is by the checker and the CLI [++] mark: matrixMark falls back
// to its designs when no direct test link exists.
func TestTemplateFunc_matrixMark_testedViaDesigns(t *testing.T) {
	t.Parallel()
	matrixMark := funcAs[func(model.Spec, map[string]bool, map[string][]model.Design) string](t, "matrixMark")

	spec := model.Spec{ID: "SPEC-100", Status: "implemented", Verify: "test"}
	tested := map[string]bool{"DES-001": true}
	designs := map[string][]model.Design{
		"SPEC-100": {{ID: "DES-001", Spec: "SPEC-100", Verify: "test"}},
	}

	if got := matrixMark(spec, tested, designs); got != "tested" {
		t.Errorf("tested via designs: matrixMark = %q, want %q", got, "tested")
	}

	// An untested design leaves the spec untested.
	untestedDesigns := map[string][]model.Design{
		"SPEC-100": {{ID: "DES-002", Spec: "SPEC-100", Verify: "test"}},
	}
	if got := matrixMark(spec, map[string]bool{}, untestedDesigns); got != "untested" {
		t.Errorf("untested design: matrixMark = %q, want %q", got, "untested")
	}
}

// Verifies: SPEC-014
func TestTemplateFunc_statusClassAndADRMark(t *testing.T) {
	t.Parallel()
	statusClass := funcAs[func(string) string](t, "statusClass")
	adrMark := funcAs[func(string) string](t, "adrStatusMark")

	for in, want := range map[string]string{
		"implemented": "status-impl",
		"planned":     "status-planned",
		"other":       "",
	} {
		if got := statusClass(in); got != want {
			t.Errorf("statusClass(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"Accepted":               "+",
		"Proposed":               "?",
		"Superseded by ADR-0002": "S",
		"Deprecated":             "D",
		"Something else":         " ",
	} {
		if got := adrMark(in); got != want {
			t.Errorf("adrStatusMark(%q) = %q, want %q", in, got, want)
		}
	}
}

// Verifies: SPEC-014
//
// The `map` helper pairs its arguments; a trailing odd argument is dropped
// rather than read past the end of the slice.
func TestTemplateFunc_map(t *testing.T) {
	t.Parallel()
	mapFn := funcAs[func(...any) map[string]any](t, "map")

	got := mapFn("a", 1, "b", 2)
	if len(got) != 2 || got["a"] != 1 || got["b"] != 2 {
		t.Errorf("map = %v, want {a:1 b:2}", got)
	}

	// Odd argument count: the dangling key has no value and is skipped.
	odd := mapFn("a", 1, "dangling")
	if len(odd) != 1 || odd["a"] != 1 {
		t.Errorf("odd map = %v, want {a:1}", odd)
	}

	// A non-string key is skipped, not coerced.
	if got := mapFn(42, "v"); len(got) != 0 {
		t.Errorf("non-string key map = %v, want empty", got)
	}
}

// Verifies: SPEC-026
//
// loadData serves from cache inside the TTL and reloads once it lapses, so
// both the nil check and the TTL comparison are pinned.
func TestLoadData_cacheTTL(t *testing.T) {
	t.Parallel()
	dir, cfg := setupCountProject(t)
	srv, err := NewServer(dir, cfg)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	first, err := srv.loadData()
	if err != nil {
		t.Fatalf("loadData: %v", err)
	}
	second, err := srv.loadData()
	if err != nil {
		t.Fatalf("loadData: %v", err)
	}
	if first != second {
		t.Error("a second call inside the TTL must return the cached data, not reload")
	}

	// Once the TTL lapses the data is rebuilt.
	srv.CacheTTL = time.Nanosecond
	time.Sleep(time.Millisecond)
	third, err := srv.loadData()
	if err != nil {
		t.Fatalf("loadData: %v", err)
	}
	if third == second {
		t.Error("an expired cache must be reloaded, not reused")
	}
}

// Verifies: SPEC-014
//
// A value the encoder cannot handle is logged rather than silently dropped.
func TestRespondJSON_encodeErrorIsLogged(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(nil)

	srv := &Server{}
	w := httptest.NewRecorder()
	srv.respondJSON(w, make(chan int)) // channels are not encodable

	if !bytes.Contains(buf.Bytes(), []byte("respondJSON")) {
		t.Errorf("encode failure must be logged, got log: %q", buf.String())
	}
}
