package coverage

// Implements: SPEC-048

// IDGateResult は台帳エントリ1件のゲート判定結果。
type IDGateResult struct {
	IDCoverage
	Floor float64
	Pass  bool
}

// GateByID は台帳エントリ別カバレッジを floor と比較する。
// overrides は台帳 ID の完全一致のみ (パッケージ floor と違いサフィックス
// 照合はしない)。全エントリが floor 以上なら ok は真。floor 0 は常に
// 通過する (未設定 = ゲート無効のセマンティクス)。
func GateByID(ids []IDCoverage, def float64, overrides map[string]float64) ([]IDGateResult, bool) {
	results := make([]IDGateResult, 0, len(ids))
	ok := true
	for _, c := range ids {
		floor := def
		if v, found := overrides[c.ID]; found {
			floor = v
		}
		pass := c.Percent() >= floor
		if !pass {
			ok = false
		}
		results = append(results, IDGateResult{IDCoverage: c, Floor: floor, Pass: pass})
	}
	return results, ok
}
