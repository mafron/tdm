// Package pctutil は割合計算の共有ヘルパーを提供する。
package pctutil

// 呼び出し元 (CLI サマリ・ダッシュボード・メトリクスチャート) の割合計算を担う。
// Implements: DES-001, DES-012, DES-017

// Pct は n/d の百分率を返す。分母が 0 のときは 100 を返す
// (母数のない対象は完全達成として扱う、という各呼び出し元の共通規約)。
// 丸めは行わない。丸めが必要な呼び出し元は結果を math.Round で包む。
func Pct(n, d int) float64 {
	if d == 0 {
		return 100
	}
	return float64(n) / float64(d) * 100
}
