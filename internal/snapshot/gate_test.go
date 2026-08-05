package snapshot

import "testing"

// full は全ゲート対象メトリクスに値を持つ Snapshot を返す。
func full(covered, implSpecs, testedSpecs, implDesigns, testedDesigns, violations int) Snapshot {
	return Snapshot{
		CoveredReqs:    covered,
		ImplSpecs:      implSpecs,
		TestedSpecs:    testedSpecs,
		ImplDesigns:    implDesigns,
		TestedDesigns:  testedDesigns,
		ViolationCount: violations,
	}
}

func TestGatedDeltas_orderAndNoRegression(t *testing.T) {
	// Verifies: SPEC-066
	t.Parallel()
	base := full(10, 20, 18, 5, 4, 2)
	curr := full(11, 20, 19, 6, 4, 1) // 改善と横ばいのみ

	ds := GatedDeltas(base, curr)

	wantNames := []string{
		"covered_reqs", "impl_specs", "tested_specs",
		"impl_designs", "tested_designs", "violation_count",
	}
	if len(ds) != len(wantNames) {
		t.Fatalf("len(deltas) = %d, want %d", len(ds), len(wantNames))
	}
	for i, d := range ds {
		if d.Name != wantNames[i] {
			t.Errorf("deltas[%d].Name = %q, want %q", i, d.Name, wantNames[i])
		}
		if d.Regressed {
			t.Errorf("deltas[%d] (%s) regressed: %d→%d", i, d.Name, d.Baseline, d.Current)
		}
	}
	if ds[0].Baseline != 10 || ds[0].Current != 11 {
		t.Errorf("covered_reqs delta = %d→%d, want 10→11", ds[0].Baseline, ds[0].Current)
	}
}

func TestGatedDeltas_shrinkRegresses(t *testing.T) {
	// Verifies: SPEC-066
	t.Parallel()
	base := full(10, 20, 18, 5, 4, 0)
	cases := []struct {
		name string
		curr Snapshot
	}{
		{"covered_reqs", full(9, 20, 18, 5, 4, 0)},
		{"impl_specs", full(10, 19, 18, 5, 4, 0)},
		{"tested_specs", full(10, 20, 17, 5, 4, 0)},
		{"impl_designs", full(10, 20, 18, 4, 4, 0)},
		{"tested_designs", full(10, 20, 18, 5, 3, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ds := GatedDeltas(base, tc.curr)
			regressed := map[string]bool{}
			for _, d := range ds {
				if d.Regressed {
					regressed[d.Name] = true
				}
			}
			if !regressed[tc.name] {
				t.Errorf("%s shrink not flagged as regression", tc.name)
			}
			if len(regressed) != 1 {
				t.Errorf("regressed = %v, want only %s", regressed, tc.name)
			}
		})
	}
}

func TestGatedDeltas_violationDirection(t *testing.T) {
	// Verifies: SPEC-066
	t.Parallel()
	base := full(0, 0, 0, 0, 0, 2)

	for _, d := range GatedDeltas(base, full(0, 0, 0, 0, 0, 3)) {
		if d.Name == "violation_count" && !d.Regressed {
			t.Error("violation_count growth not flagged as regression")
		}
	}
	for _, d := range GatedDeltas(base, full(0, 0, 0, 0, 0, 1)) {
		if d.Regressed {
			t.Errorf("%s flagged on violation_count decrease", d.Name)
		}
	}
}

func TestGatedDeltas_zeroDesignBaseline(t *testing.T) {
	// Verifies: SPEC-066
	// 設計層導入前の JSONL 行は design 系フィールドがゼロ値で decode される。
	// ゼロは下限なので旧 baseline が誤検知を起こしてはならない。
	t.Parallel()
	base := full(10, 20, 18, 0, 0, 1)
	curr := full(10, 20, 18, 7, 6, 1)
	for _, d := range GatedDeltas(base, curr) {
		if d.Regressed {
			t.Errorf("%s regressed against zero-design baseline: %d→%d", d.Name, d.Baseline, d.Current)
		}
	}
}
