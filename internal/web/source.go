package web

// Implements: SPEC-058

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

// relPath はスキャナが返す絶対パスをリポジトリ相対に直す。root の外にある
// ファイルは相対化せずそのまま返す — 表示はできても /source では開けない。
func (s *Server) relPath(file string) string {
	rel, err := filepath.Rel(s.root, file)
	if err != nil || strings.HasPrefix(rel, "..") {
		return file
	}
	return filepath.ToSlash(rel)
}

// addViewable はリポジトリ相対パスを、ディスク上の絶対パスへの対応として登録する。
// 値を先に確定させておくことで、/source が読むパスはクエリ文字列由来ではなく
// TDM 自身が組み立てたものになる。
func addViewable(set map[string]string, root, rel string) {
	if rel == "" || strings.HasPrefix(rel, "..") {
		return
	}
	set[rel] = filepath.Join(root, filepath.FromSlash(rel))
}

// addRefTargets は "path#heading" 参照のパス部分を閲覧可能集合に加える。
func addRefTargets(set map[string]string, root string, list model.RefList) {
	for _, ref := range list {
		path, _, _ := strings.Cut(ref, "#")
		addViewable(set, root, path)
	}
}

// sourceLine は原文ビューアの1行。
type sourceLine struct {
	N       int
	Text    string
	Linked  bool // Verifies: / Implements: ディレクティブを含む行
	Heading bool // Markdown 見出し (参照先ドキュメントの節を見つけやすくする)
}

// handleSource は台帳かスキャナが既に知っているファイルだけを表示する (SPEC-058)。
//
// file パラメータはパスとして解釈されない。Viewable 集合の鍵として引かれるだけで、
// 集合の要素でなければ 404 になる。よって "../../etc/passwd" も、リポジトリ内に
// 実在するが TDM が紐づけていないファイルも、等しく開けない。traversal を濾すのでは
// なく、辿れる先を TDM 自身が導いた集合に閉じることで防ぐ (ADR-0019)。
func (s *Server) handleSource(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	file := r.URL.Query().Get("file")
	full, ok := d.Viewable[file]
	if !ok {
		http.NotFound(w, r)
		return
	}

	// full は Viewable の値であり、クエリ文字列ではない。読む対象は TDM が
	// 台帳とスキャナから導いたパスに限られる。
	data, err := os.ReadFile(full) // #nosec G304
	if err != nil {
		http.NotFound(w, r)
		return
	}

	raw := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	lines := make([]sourceLine, len(raw))
	for i, text := range raw {
		trimmed := strings.TrimSpace(text)
		lines[i] = sourceLine{
			N:       i + 1,
			Text:    text,
			Linked:  strings.Contains(text, "Verifies:") || strings.Contains(text, "Implements:"),
			Heading: strings.HasPrefix(trimmed, "#") && strings.HasSuffix(file, ".md"),
		}
	}

	detail := struct {
		File  string
		Lines []sourceLine
	}{File: file, Lines: lines}

	if isJSON(r) {
		s.respondJSON(w, detail)
		return
	}
	s.renderTemplate(w, "source", detail)
}
