package pathutil

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-058
//
// root を絶対パスへ解決できないとき (相対 root で os.Getwd が失敗する = 作業
// ディレクトリが消えている) は fail-closed で contained=false を返す。作業
// ディレクトリを削除して Getwd を失敗させ、その分岐を突く。
func TestContained_unresolvableRelativeRootFailsClosed(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "gone")
	if err := os.Mkdir(gone, 0o750); err != nil {
		t.Fatal(err)
	}
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.Chdir(gone); err != nil {
		t.Fatal(err)
	}
	// Removing the current working directory is a Unix trick; Windows locks the
	// cwd and refuses, so skip there rather than fail on a supported target.
	if err := os.Remove(gone); err != nil {
		t.Skipf("cannot remove the working directory on this platform: %v", err)
	}
	if _, err := os.Getwd(); err == nil {
		t.Skip("os.Getwd still resolves a removed cwd on this platform")
	}

	if full, ok := Contained(".", "x"); ok {
		t.Errorf("unresolvable relative root must fail closed, got ok=true full=%q", full)
	}
}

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
// 相対 root（`tdm serve --root .` や `--root sub/dir`）でも封じ込め判定が壊れて
// はならない。Contained は内部で root を絶対パスへ正規化するため、呼び出し側が
// Abs していなくても root 配下のファイルは contained、脱出参照は rejected になる。
func TestContained_relativeRootIsNormalized(t *testing.T) {
	t.Parallel()

	for _, root := range []string{".", filepath.FromSlash("sub/dir")} {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			t.Fatalf("Abs(%q): %v", root, err)
		}

		full, ok := Contained(root, filepath.FromSlash("docs/x.md"))
		if !ok {
			t.Errorf("Contained(%q, docs/x.md) ok = false, want true (in-root file under a relative root)", root)
		}
		if want := filepath.Join(absRoot, filepath.FromSlash("docs/x.md")); full != want {
			t.Errorf("Contained(%q, docs/x.md) full = %q, want absolute %q", root, full, want)
		}

		if _, ok := Contained(root, filepath.FromSlash("docs/../../secret.txt")); ok {
			t.Errorf("Contained(%q, docs/../../secret.txt) ok = true, want false (escape under a relative root)", root)
		}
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
