// Package textutil は文字列整形の共有ヘルパーを提供する。
package textutil

// 呼び出し元 (matrix コマンド・ADR グラフ描画) のルーン安全な切り詰めを担う。
// Implements: DES-006, DES-015

// Truncate は s を最大 limit 文字に切り詰める。切り詰める場合は末尾を "..." に
// 置き換え、全体を limit 文字に収める。バイトではなくルーン単位で数えるため、
// マルチバイト文字 (em-dash や日本語など) が途中で分割されることはなく、
// 戻り値は常に妥当な UTF-8 になる。
func Truncate(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	if limit <= 3 {
		return string(r[:limit])
	}
	return string(r[:limit-3]) + "..."
}
