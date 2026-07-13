package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupProseProject は散文と source 参照を持つ台帳を組む。
func setupProseProject(t *testing.T) string {
	t.Helper()
	dir := setupProject(t)

	write := func(rel, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write("docs/rationale.md", "# Rationale\n\n## Why\n\nbecause it matters\n\n## Other\n\nunrelated\n")

	write("docs/ledger/requirements.yaml", `
requirements:
  - id: REQ-F-001
    title: Test requirement
    description: the reason this exists
    status: active
    phase: 1
    source: [docs/rationale.md#Why]
`)
	write("docs/ledger/specs.yaml", `
specs:
  - id: SPEC-001
    title: Test spec
    description: why this spec exists
    verify: test
    status: implemented
    requirements: [REQ-F-001]
    design_ref: [docs/rationale.md#Why]
  - id: SPEC-020
    title: CLI dispatch
    verify: test
    status: implemented
    requirements: [REQ-F-001]
`)
	write("docs/ledger/designs.yaml", `
designs:
  - id: DES-001
    title: Test design
    description: why this design exists
    spec: SPEC-020
    verify: test
    status: implemented
`)
	return dir
}

// Verifies: SPEC-056
//
// 位置引数が要求 ID そのものなら、一覧のフィルタではなく詳細を出す。
// tdm spec <ID> / tdm des <ID> と対の振る舞い。
func TestCmdReq_detail(t *testing.T) {
	t.Parallel()
	out, errOut, code := runInDir(t, setupProseProject(t), []string{"req", "REQ-F-001"})
	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %s", code, errOut)
	}

	for _, want := range []string{
		"=== REQ-F-001 ===",
		"the reason this exists", // 台帳の散文
		"because it matters",     // source 参照先の見出し配下の本文
		"docs/rationale.md#Why",  // 参照そのもの
		"SPEC-001",               // 紐づく仕様
	} {
		if !strings.Contains(out, want) {
			t.Errorf("tdm req REQ-F-001 output is missing %q\n---\n%s", want, out)
		}
	}
	// 参照先の別の節は引っ張ってこない。
	if strings.Contains(out, "unrelated") {
		t.Errorf("output leaked prose from a heading that was not referenced\n---\n%s", out)
	}
}

// Verifies: SPEC-056
//
// ID に一致しない位置引数は、従来どおり一覧の絞り込みとして働く。
func TestCmdReq_nonIDArgStillFilters(t *testing.T) {
	t.Parallel()
	out, _, code := runInDir(t, setupProseProject(t), []string{"req", "requirement"})
	if code != exitOK {
		t.Fatalf("exit = %d", code)
	}
	if strings.Contains(out, "=== REQ-F-001 ===") {
		t.Errorf("a substring query must not switch to the detail view\n---\n%s", out)
	}
	if !strings.Contains(out, "REQ-F-001") {
		t.Errorf("the filtered list should still contain the match\n---\n%s", out)
	}
}

// Verifies: SPEC-056
func TestCmdSpecAndDes_renderProse(t *testing.T) {
	t.Parallel()
	dir := setupProseProject(t)

	cases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "spec detail carries description and the prose behind design_ref",
			args: []string{"spec", "SPEC-001"},
			want: []string{"why this spec exists", "docs/rationale.md#Why", "because it matters"},
		},
		{
			name: "design detail carries description",
			args: []string{"des", "DES-001"},
			want: []string{"why this design exists"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := runInDir(t, dir, tc.args)
			if code != exitOK {
				t.Fatalf("exit = %d, stderr = %s", code, errOut)
			}
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("output is missing %q\n---\n%s", want, out)
				}
			}
		})
	}
}
