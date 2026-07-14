// Package pathutil は root 配下への封じ込め判定を一箇所に集める。
package pathutil

// Implements: SPEC-058

import (
	"path/filepath"
	"strings"
)

// Contained は rel を root に対して解決し、その結果が root 配下に収まるかを返す。
// full は filepath.Join(root, rel) を畳み込んだ絶対（または root 相対）パス、
// ok は full が root 自身か root/... の内側であるとき true。".." で始まらない
// 参照でも Join が root の外へ畳み込めば ok は false になる。root を跨ぐ判定は
// この一関数に集約し、閉じた集合の要素も参照の解決も同じ規則で検証する
// (ADR-0019, ADR-0021)。
func Contained(root, rel string) (full string, ok bool) {
	full = filepath.Join(root, rel)
	if full != root && !strings.HasPrefix(full, root+string(filepath.Separator)) {
		return "", false
	}
	return full, true
}
