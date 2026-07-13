package refs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SPEC-007
func TestResolve_valid(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# Title\n\n## Overview\n\nContent.\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Overview"); msg != "" {
		t.Errorf("want empty (OK), got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_missingFile(t *testing.T) {
	dir := t.TempDir()
	r := NewResolver(dir)
	msg := r.Resolve("nonexistent.md#Heading")
	if !strings.Contains(msg, "not found") {
		t.Errorf("want 'not found' error, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_missingHeading(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("## A\n\n## B\n"), 0o600)

	r := NewResolver(dir)
	msg := r.Resolve("doc.md#C")
	if !strings.Contains(msg, "not found") {
		t.Errorf("want heading not found error, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_noFragment(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("content\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md"); msg != "" {
		t.Errorf("want empty (OK) for file-only ref, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_headingInFenceSkipped(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("## Real\n\n```\n## Fenced\n```\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Real"); msg != "" {
		t.Errorf("want OK for real heading, got %q", msg)
	}
	if msg := r.Resolve("doc.md#Fenced"); !strings.Contains(msg, "not found") {
		t.Errorf("want not found for fenced heading, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_cache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	_ = os.WriteFile(path, []byte("## Cached\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Cached"); msg != "" {
		t.Fatalf("first resolve failed: %q", msg)
	}

	_ = os.Remove(path)

	if msg := r.Resolve("doc.md#Cached"); msg != "" {
		t.Errorf("want cached OK after file deletion, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_multipleLevels(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# H1\n## H2\n### H3\n#### H4\n"), 0o600)

	r := NewResolver(dir)
	for _, h := range []string{"H1", "H2", "H3", "H4"} {
		if msg := r.Resolve("doc.md#" + h); msg != "" {
			t.Errorf("want OK for %s, got %q", h, msg)
		}
	}
}

// sectionDoc は見出し階層・コードフェンス・末尾節を1枚で押さえるための文書。
const sectionDoc = "# Title\n" +
	"intro\n" +
	"\n" +
	"## Context\n" +
	"why it matters\n" +
	"\n" +
	"more context\n" +
	"\n" +
	"### Nested\n" +
	"nested stays inside Context\n" +
	"\n" +
	"## Decision\n" +
	"```go\n" +
	"// ## not a heading\n" +
	"```\n" +
	"decided\n"

// Verifies: SPEC-055
func TestSection(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(sectionDoc), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(dir)

	cases := []struct {
		name string
		ref  string
		want string
	}{
		{
			// 同位の見出し (## Decision) で打ち切り、下位の ### Nested は取り込む。
			name: "stops at the next same-level heading, keeps deeper ones",
			ref:  "doc.md#Context",
			want: "why it matters\n\nmore context\n\n### Nested\nnested stays inside Context",
		},
		{
			// より上位の見出しが無いまま文書が終わる場合は末尾まで。
			// フェンス内の "## not a heading" は見出しとして扱わない。
			name: "runs to end of file and ignores headings inside a fence",
			ref:  "doc.md#Decision",
			want: "```go\n// ## not a heading\n```\ndecided",
		},
		{
			name: "deeper heading yields only its own body",
			ref:  "doc.md#Nested",
			want: "nested stays inside Context",
		},
		{
			name: "no fragment returns the whole document",
			ref:  "doc.md",
			want: strings.TrimSpace(sectionDoc),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := r.Section(tc.ref)
			if err != nil {
				t.Fatalf("Section(%q): %v", tc.ref, err)
			}
			if got != tc.want {
				t.Errorf("Section(%q)\n got: %q\nwant: %q", tc.ref, got, tc.want)
			}
		})
	}
}

// Verifies: SPEC-055
func TestSection_errors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(sectionDoc), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(dir)

	cases := []struct {
		name string
		ref  string
		want string
	}{
		{"missing heading", "doc.md#Nope", `heading "Nope" not found`},
		{"missing file", "gone.md#Context", "file gone.md not found"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := r.Section(tc.ref)
			if err == nil {
				t.Fatalf("want an error for %q, got body %q", tc.ref, body)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error for %q = %v, want it to contain %q", tc.ref, err, tc.want)
			}
		})
	}
}

// Verifies: SPEC-055
//
// 脱出先は「実在して読めるファイル」でなければならない。/etc/passwd を狙うテストは
// サンドボックスで読めないだけで通ってしまい、ガードを外しても落ちない —
// 正しい理由で通っていないテストは、ガードを検証していない。
func TestSection_refusesToEscapeTheRoot(t *testing.T) {
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.md")
	if err := os.WriteFile(secret, []byte("# Secret\n\nnot yours to read\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	escape, err := filepath.Rel(root, secret)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(escape, "..") {
		t.Fatalf("the fixture must actually escape the root, got %q", escape)
	}

	// ガードが無ければ os.ReadFile はこのファイルを読み切り、本文を返す。
	// よってこのテストは、ガードの有無を確実に見分ける。
	body, err := NewResolver(root).Section(escape)
	if err == nil {
		t.Fatalf("Section(%q) escaped the root and returned %q", escape, body)
	}
	if strings.Contains(body, "not yours to read") {
		t.Errorf("Section leaked the contents of a file outside the root")
	}
}

// Verifies: SPEC-055
//
// root そのものへの参照 (path が "") は脱出ではない。resolvePath の
// full != root の枝を、境界の内側から押さえる。
func TestSection_rootItselfIsNotAnEscape(t *testing.T) {
	root := t.TempDir()
	// ディレクトリなので読み込みには失敗するが、"escapes the repository root"
	// ではなく "not found" になる — ガードが root 自身を弾いていない証拠。
	_, err := NewResolver(root).Section("")
	if err == nil {
		t.Fatal("want an error for an empty ref")
	}
	if strings.Contains(err.Error(), "escapes") {
		t.Errorf("the root itself must not be treated as an escape, got: %v", err)
	}
}
