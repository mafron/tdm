package coverage

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Verifies: SPEC-051
//
// FloorFor returns the override of a longest suffix-matching key, or the
// default when no key matches. The property replicates only the match
// predicate (the function's contract) and checks the longest-wins and
// default-fallback behaviour, tolerant of equal-length ties.
func TestFloorForLongestSuffixProperty(t *testing.T) {
	segPool := []string{"a", "b", "c", "d"}
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 4).Draw(rt, "segments")
		segs := make([]string, n)
		for i := range segs {
			segs[i] = rapid.SampledFrom(segPool).Draw(rt, fmt.Sprintf("seg%d", i))
		}
		pkg := strings.Join(segs, "/")

		// Candidate override keys: every trailing suffix of pkg (which the
		// function matches) plus noise keys that never match.
		var cand []string
		for i := range segs {
			cand = append(cand, strings.Join(segs[i:], "/"))
		}
		cand = append(cand, "z", "a/z", "q/r/s")

		def := rapid.Float64Range(0, 100).Draw(rt, "def")
		keys := rapid.SliceOf(rapid.SampledFrom(cand)).Draw(rt, "keys")
		overrides := map[string]float64{}
		for i, k := range keys {
			overrides[k] = rapid.Float64Range(0, 100).Draw(rt, fmt.Sprintf("floor%d", i))
		}

		got := FloorFor(pkg, def, overrides)

		bestLen := -1
		var cands []float64
		for k, v := range overrides {
			if pkg == k || strings.HasSuffix(pkg, "/"+k) {
				switch {
				case len(k) > bestLen:
					bestLen = len(k)
					cands = []float64{v}
				case len(k) == bestLen:
					cands = append(cands, v)
				}
			}
		}

		if bestLen == -1 {
			if got != def {
				rt.Fatalf("no match: got %v want default %v (pkg=%q overrides=%v)", got, def, pkg, overrides)
			}
			return
		}
		found := false
		for _, c := range cands {
			if got == c {
				found = true
				break
			}
		}
		if !found {
			rt.Fatalf("got %v not among longest-match floors %v (pkg=%q overrides=%v)", got, cands, pkg, overrides)
		}
	})
}
