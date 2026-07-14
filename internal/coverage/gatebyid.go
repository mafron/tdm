package coverage

// Implements: SPEC-048, SPEC-060

import "sort"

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

// UnmatchedFloorsByID は overrides のうち ids のどのエントリにも一致しない
// キーを昇順で返す。by-design floor は完全一致のみ (パッケージ floor と違い
// サフィックス照合はしない) なので、キーはエントリ ID と等しいときだけ一致する。
// 一致しないキーはカバレッジを出さない台帳エントリに対する floor であり、
// GateByID はそれを黙って無視してしまう — ゲートはこれを失敗として扱う。
func UnmatchedFloorsByID(ids []IDCoverage, overrides map[string]float64) []string {
	var unmatched []string
	for key := range overrides {
		matched := false
		for _, c := range ids {
			if c.ID == key {
				matched = true
				break
			}
		}
		if !matched {
			unmatched = append(unmatched, key)
		}
	}
	sort.Strings(unmatched)
	return unmatched
}
