package mutation

import (
	"testing"

	"pgregory.net/rapid"
)

// Small domains so lived mutants and baseline entries actually collide.
var (
	typeGen = rapid.SampledFrom([]string{"CONDITIONALS_BOUNDARY", "INVERT_NEGATIVES", "ARITHMETIC_BASE"})
	fileGen = rapid.SampledFrom([]string{"a.go", "b.go", "sub/c.go"})
	lineGen = rapid.IntRange(1, 8)
)

func mutantGen() *rapid.Generator[Mutant] {
	return rapid.Custom(func(rt *rapid.T) Mutant {
		return Mutant{
			Type: typeGen.Draw(rt, "type"),
			File: fileGen.Draw(rt, "file"),
			Line: lineGen.Draw(rt, "line"),
		}
	})
}

func baselineGen() *rapid.Generator[Baseline] {
	entry := rapid.Custom(func(rt *rapid.T) BaselineEntry {
		return BaselineEntry{
			Type:   typeGen.Draw(rt, "type"),
			File:   fileGen.Draw(rt, "file"),
			Line:   lineGen.Draw(rt, "line"),
			Reason: "equivalent",
		}
	})
	return rapid.Custom(func(rt *rapid.T) Baseline {
		return Baseline{Accepted: rapid.SliceOf(entry).Draw(rt, "accepted")}
	})
}

func mutantKey(m Mutant) [3]any { return [3]any{m.Type, m.File, m.Line} }

// Verifies: SPEC-051
//
// Diff partitions the lived mutants: New and Known together are a
// permutation of the input, with no mutant lost or invented.
func TestDiffPartitionProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		lived := rapid.SliceOf(mutantGen()).Draw(rt, "lived")
		base := baselineGen().Draw(rt, "base")

		d := Diff(lived, base)

		if len(d.New)+len(d.Known) != len(lived) {
			rt.Fatalf("partition count: New=%d Known=%d lived=%d", len(d.New), len(d.Known), len(lived))
		}

		want := map[[3]any]int{}
		for _, m := range lived {
			want[mutantKey(m)]++
		}
		got := map[[3]any]int{}
		for _, m := range d.New {
			got[mutantKey(m)]++
		}
		for _, m := range d.Known {
			got[mutantKey(m)]++
		}
		if len(want) != len(got) {
			rt.Fatalf("multiset key count: got %d want %d", len(got), len(want))
		}
		for k, n := range want {
			if got[k] != n {
				rt.Fatalf("multiset %v: got %d want %d", k, got[k], n)
			}
		}
	})
}

// Verifies: SPEC-051
//
// With an empty baseline every lived mutant is New, and both Known and
// Stale are empty.
func TestDiffEmptyBaselineProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		lived := rapid.SliceOf(mutantGen()).Draw(rt, "lived")

		d := Diff(lived, Baseline{})

		if len(d.New) != len(lived) {
			rt.Fatalf("New=%d want %d", len(d.New), len(lived))
		}
		if len(d.Known) != 0 || len(d.Stale) != 0 {
			rt.Fatalf("Known=%d Stale=%d want 0/0", len(d.Known), len(d.Stale))
		}
	})
}

// Verifies: SPEC-051
//
// Every Stale entry is one of the baseline's accepted entries: Diff never
// invents a stale record.
func TestDiffStaleSubsetProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		lived := rapid.SliceOf(mutantGen()).Draw(rt, "lived")
		base := baselineGen().Draw(rt, "base")

		d := Diff(lived, base)

		accepted := map[BaselineEntry]int{}
		for _, e := range base.Accepted {
			accepted[e]++
		}
		if len(d.Stale) > len(base.Accepted) {
			rt.Fatalf("Stale=%d exceeds Accepted=%d", len(d.Stale), len(base.Accepted))
		}
		for _, s := range d.Stale {
			if accepted[s] == 0 {
				rt.Fatalf("stale entry %+v not in baseline", s)
			}
		}
	})
}
