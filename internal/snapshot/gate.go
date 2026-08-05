package snapshot

// Implements: SPEC-066

// Delta はゲート対象メトリクス1件の baseline から現在値への変化。
type Delta struct {
	Name      string // JSON フィールド名（例 "covered_reqs"）
	Baseline  int
	Current   int
	Regressed bool
}

// gatedMetrics はゲート対象メトリクスの固定表示順。shrinkBad は
// 減少を後退とみなす（false は増加を後退とみなす）。
var gatedMetrics = []struct {
	name      string
	get       func(Snapshot) int
	shrinkBad bool
}{
	{"covered_reqs", func(s Snapshot) int { return s.CoveredReqs }, true},
	{"impl_specs", func(s Snapshot) int { return s.ImplSpecs }, true},
	{"tested_specs", func(s Snapshot) int { return s.TestedSpecs }, true},
	{"impl_designs", func(s Snapshot) int { return s.ImplDesigns }, true},
	{"tested_designs", func(s Snapshot) int { return s.TestedDesigns }, true},
	{"violation_count", func(s Snapshot) int { return s.ViolationCount }, false},
}

// GatedDeltas は current を baseline と比較し、単調メトリクスの変化を
// 固定順で返す。baseline に無いメトリクスはゼロ値で比較される
// (ゼロは下限なので旧 baseline が後退を報告することはない)。
func GatedDeltas(baseline, current Snapshot) []Delta {
	deltas := make([]Delta, 0, len(gatedMetrics))
	for _, m := range gatedMetrics {
		b, c := m.get(baseline), m.get(current)
		regressed := c < b
		if !m.shrinkBad {
			regressed = c > b
		}
		deltas = append(deltas, Delta{Name: m.name, Baseline: b, Current: c, Regressed: regressed})
	}
	return deltas
}
