package pathutil

import (
	"path/filepath"
	"testing"
)

// Verifies: SPEC-058
func TestContained(t *testing.T) {
	t.Parallel()
	root := filepath.FromSlash("/home/u/repo")

	cases := []struct {
		name    string
		rel     string
		wantOK  bool
		wantAbs string // relative to root, in slash form; only checked when wantOK
	}{
		{"nested file", "docs/spec/a.yaml", true, "docs/spec/a.yaml"},
		{"top-level file", "README.md", true, "README.md"},
		{"root itself via dot", ".", true, ""},
		{"root itself via empty", "", true, ""},
		{"leading dotdot escapes", "../secret.txt", false, ""},
		// ".." で始まらないのに Join が root の外へ畳み込む台帳参照。素朴な
		// prefix ガードが見逃す本命のケース。
		{"embedded dotdot escapes", "docs/../../secret.txt", false, ""},
		{"deep embedded dotdot escapes", "a/b/../../../secret.txt", false, ""},
		// root の中へ畳み込む .. は封じ込めを破らない。
		{"embedded dotdot staying inside", "docs/../README.md", true, "README.md"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			full, ok := Contained(root, tc.rel)
			if ok != tc.wantOK {
				t.Fatalf("Contained(%q, %q) ok = %v, want %v (full=%q)", root, tc.rel, ok, tc.wantOK, full)
			}
			if !ok {
				if full != "" {
					t.Errorf("rejected ref must return empty full, got %q", full)
				}
				return
			}
			want := root
			if tc.wantAbs != "" {
				want = filepath.Join(root, filepath.FromSlash(tc.wantAbs))
			}
			if full != want {
				t.Errorf("Contained(%q, %q) full = %q, want %q", root, tc.rel, full, want)
			}
		})
	}
}

// Verifies: SPEC-058
//
// root の接頭辞に一致するが別ディレクトリ (root-sibling) を、封じ込め済みと
// 誤認してはならない。root+Separator を要求することでこの取り違えを防ぐ。
func TestContained_siblingPrefixIsNotContained(t *testing.T) {
	t.Parallel()
	root := filepath.FromSlash("/home/u/repo")
	// /home/u/repo-evil は "/home/u/repo" を接頭辞に持つが別物。
	if _, ok := Contained(root, filepath.FromSlash("../repo-evil/x")); ok {
		t.Error("a sibling directory sharing the root's prefix must not be contained")
	}
}
