package adrlint

import (
	"testing"
)

// mustLintDir は LintDir を実行し、エラー時にテストを失敗させるヘルパ。
func mustLintDir(t *testing.T, dir string, allowlist map[string]bool) []Violation {
	t.Helper()
	vs, err := LintDir(dir, allowlist)
	if err != nil {
		t.Fatalf("LintDir(%q): %v", dir, err)
	}
	return vs
}

// violationsFor は指定ファイルに対する違反のみを返す。
func violationsFor(vs []Violation, file string) []Violation {
	var out []Violation
	for _, v := range vs {
		if v.File == file {
			out = append(out, v)
		}
	}
	return out
}

// Verifies: SPEC-016
func TestLintDirValid(t *testing.T) {
	vs := mustLintDir(t, "testdata/valid", nil)
	if len(vs) != 0 {
		t.Errorf("valid dir: expected no violations, got %v", vs)
	}
}

// Verifies: SPEC-036
func TestFrontmatterEnforcesAllowed(t *testing.T) {
	vs := mustLintDir(t, "testdata/valid", nil)
	if fv := violationsFor(vs, "0003-enforces.md"); len(fv) != 0 {
		t.Errorf("enforces key must be allowed, got %v", fv)
	}
}

// Verifies: SPEC-016
func TestRuleTitle(t *testing.T) {
	vs := mustLintDir(t, "testdata/title", nil)
	files := []string{
		"0001-number-mismatch.md",
		"0002-bad-format.md",
		"0003-no-heading.md",
	}
	for _, f := range files {
		fv := violationsFor(vs, f)
		if len(fv) != 1 {
			t.Errorf("%s: expected exactly 1 violation, got %v", f, fv)
			continue
		}
		if fv[0].Rule != RuleTitle {
			t.Errorf("%s: expected rule %q, got %q", f, RuleTitle, fv[0].Rule)
		}
	}
	if len(vs) != len(files) {
		t.Errorf("expected %d violations total, got %d: %v", len(files), len(vs), vs)
	}
}

// Verifies: SPEC-016
func TestRuleTitleDuplicateNumber(t *testing.T) {
	vs := mustLintDir(t, "testdata/dupnum", nil)
	if len(vs) != 1 {
		t.Fatalf("expected exactly 1 violation, got %v", vs)
	}
	if vs[0].Rule != RuleTitle || vs[0].File != "0001-second.md" {
		t.Errorf("expected %q violation on 0001-second.md, got %v", RuleTitle, vs[0])
	}
}

// Verifies: SPEC-016
func TestRuleSections(t *testing.T) {
	vs := mustLintDir(t, "testdata/sections", nil)
	fv := violationsFor(vs, "0001-missing-enforcement.md")
	if len(fv) != 1 || fv[0].Rule != RuleSection {
		t.Errorf("0001: expected 1 %q violation, got %v", RuleSection, fv)
	}
	fv = violationsFor(vs, "0002-missing-context-decision.md")
	if len(fv) != 2 {
		t.Errorf("0002: expected 2 violations (Context, Decision), got %v", fv)
	}
	for _, v := range fv {
		if v.Rule != RuleSection {
			t.Errorf("0002: expected rule %q, got %v", RuleSection, v)
		}
	}
	if len(vs) != 3 {
		t.Errorf("expected 3 violations total, got %d: %v", len(vs), vs)
	}
}

// Verifies: SPEC-016
func TestRuleStatus(t *testing.T) {
	vs := mustLintDir(t, "testdata/status", nil)
	files := []string{
		"0001-bad-value.md",
		"0002-superseded-without-number.md",
		"0003-empty-status.md",
	}
	for _, f := range files {
		fv := violationsFor(vs, f)
		if len(fv) != 1 {
			t.Errorf("%s: expected exactly 1 violation, got %v", f, fv)
			continue
		}
		if fv[0].Rule != RuleStatus {
			t.Errorf("%s: expected rule %q, got %q", f, RuleStatus, fv[0].Rule)
		}
	}
	if len(vs) != len(files) {
		t.Errorf("expected %d violations total, got %d: %v", len(files), len(vs), vs)
	}
}

// Verifies: SPEC-016
func TestRulePhaseStatus(t *testing.T) {
	vs := mustLintDir(t, "testdata/phasestatus", nil)
	files := []string{
		"0001-current-deprecated.md",
		"0002-superseded-accepted.md",
		"0003-deprecated-proposed.md",
	}
	for _, f := range files {
		fv := violationsFor(vs, f)
		if len(fv) != 1 {
			t.Errorf("%s: expected exactly 1 violation, got %v", f, fv)
			continue
		}
		if fv[0].Rule != RulePhaseStatus {
			t.Errorf("%s: expected rule %q, got %q", f, RulePhaseStatus, fv[0].Rule)
		}
	}
	if fv := violationsFor(vs, "0004-deprecated-ok.md"); len(fv) != 0 {
		t.Errorf("0004: expected no violations, got %v", fv)
	}
	if len(vs) != len(files) {
		t.Errorf("expected %d violations total, got %d: %v", len(files), len(vs), vs)
	}
}

// Verifies: SPEC-016
func TestRuleContent(t *testing.T) {
	vs := mustLintDir(t, "testdata/content", nil)
	expected := map[string]int{
		"0001-ddl.md":             1, // CREATE TABLE (コードフェンス内でも検出)
		"0002-runbook.md":         2, // kubectl と helm
		"0003-alter-and-index.md": 2, // ALTER TABLE (小文字) と CREATE INDEX
	}
	total := 0
	for f, want := range expected {
		fv := violationsFor(vs, f)
		if len(fv) != want {
			t.Errorf("%s: expected %d violations, got %v", f, want, fv)
		}
		for _, v := range fv {
			if v.Rule != RuleContent {
				t.Errorf("%s: expected rule %q, got %v", f, RuleContent, v)
			}
		}
		total += want
	}
	if len(vs) != total {
		t.Errorf("expected %d violations total, got %d: %v", total, len(vs), vs)
	}
}

// Verifies: SPEC-016
func TestRuleLengthWarning(t *testing.T) {
	vs := mustLintDir(t, "testdata/length", nil)
	if len(vs) != 1 {
		t.Fatalf("expected exactly 1 violation, got %v", vs)
	}
	v := vs[0]
	if v.Rule != RuleLength || v.File != "0001-long.md" {
		t.Errorf("expected %q violation on 0001-long.md, got %v", RuleLength, v)
	}
	if !v.Warning {
		t.Errorf("length violation must be a warning (block しない), got %v", v)
	}
}

// Verifies: SPEC-016
func TestAllowlistDowngradesToWarning(t *testing.T) {
	allow, err := LoadAllowlist("testdata/allowlist/.lint-allowlist")
	if err != nil {
		t.Fatalf("LoadAllowlist: %v", err)
	}
	if !allow["0001-grandfathered.md"] || len(allow) != 1 {
		t.Fatalf("expected allowlist {0001-grandfathered.md}, got %v", allow)
	}

	vs := mustLintDir(t, "testdata/allowlist", allow)
	// template.md と隠しファイルは検査対象外なので違反は 2 ファイル分のみ。
	fv := violationsFor(vs, "0001-grandfathered.md")
	if len(fv) != 1 || !fv[0].Warning {
		t.Errorf("0001: expected 1 downgraded warning, got %v", fv)
	}
	fv = violationsFor(vs, "0002-not-listed.md")
	if len(fv) != 1 || fv[0].Warning {
		t.Errorf("0002: expected 1 blocking violation, got %v", fv)
	}
	if len(vs) != 2 {
		t.Errorf("expected 2 violations total (template.md/.hidden.md are exempt), got %v", vs)
	}
}

// Verifies: SPEC-016
func TestLoadAllowlistMissingFileIsEmpty(t *testing.T) {
	allow, err := LoadAllowlist("testdata/allowlist/no-such-file")
	if err != nil {
		t.Fatalf("missing allowlist should not be an error, got %v", err)
	}
	if len(allow) != 0 {
		t.Errorf("expected empty allowlist, got %v", allow)
	}
}

// Verifies: SPEC-016
func TestRuleFrontmatter(t *testing.T) {
	vs := mustLintDir(t, "testdata/frontmatter", nil)
	files := []string{
		"0001-missing-last-validated.md",
		"0002-bad-date.md",
		"0003-bad-phase.md",
		"0004-unknown-key.md",
		"0005-no-frontmatter.md",
	}
	for _, f := range files {
		fv := violationsFor(vs, f)
		if len(fv) != 1 {
			t.Errorf("%s: expected exactly 1 violation, got %v", f, fv)
			continue
		}
		if fv[0].Rule != RuleFrontmatter {
			t.Errorf("%s: expected rule %q, got %q", f, RuleFrontmatter, fv[0].Rule)
		}
		if fv[0].Warning {
			t.Errorf("%s: frontmatter violation must not be a warning", f)
		}
	}
	if len(vs) != len(files) {
		t.Errorf("expected %d violations total, got %d: %v", len(files), len(vs), vs)
	}
}
