// Package pathutil は root 配下への封じ込め判定を一箇所に集める。
package pathutil

// Implements: SPEC-058

import (
	"path/filepath"
	"strings"
)

// Contained は rel を root に対して解決し、その結果が root 配下に収まるかを返す。
// full は root を絶対パスに正規化した上で rel を畳み込んだ絶対パス、ok は full が
// root 自身か root/... の内側であるとき true。".." で始まらない参照でも Join が
// root の外へ畳み込めば ok は false になる。root は内部で filepath.Abs する —
// 相対 root（例 `tdm serve --root .`）でも判定が壊れないよう、正規化の責務を
// 呼び出し側に押し付けない。root を跨ぐ判定はこの一関数に集約し、閉じた集合の
// 要素も参照の解決も同じ規則で検証する (ADR-0019, ADR-0021)。
func Contained(root, rel string) (full string, ok bool) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	full = filepath.Join(absRoot, rel)
	if full != absRoot && !strings.HasPrefix(full, absRoot+string(filepath.Separator)) {
		return "", false
	}
	return full, true
}
