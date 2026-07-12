package doclint

import "testing"

const goodDoc = `# Tool

Intro prose.

## CLI Reference

` + "```" + `
tdm                    Dashboard (project health summary)
tdm check [--strict]   Run traceability invariant checks
tdm serve [--port N]   Start web dashboard
` + "```" + `

Trailing prose.
`

// Verifies: SPEC-049
func TestLint_ok(t *testing.T) {
	vs := Lint([]string{"check", "serve"}, "README.md", []byte(goodDoc))
	if len(vs) != 0 {
		t.Errorf("want no violations, got %v", vs)
	}
}

// Verifies: SPEC-049
func TestLint_undocumentedCommand(t *testing.T) {
	vs := Lint([]string{"check", "serve", "coverage"}, "README.md", []byte(goodDoc))
	if len(vs) != 1 || vs[0].Rule != RuleUndocumented {
		t.Fatalf("want one %s violation, got %v", RuleUndocumented, vs)
	}
	if vs[0].File != "README.md" {
		t.Errorf("violation must carry the file, got %+v", vs[0])
	}
}

// Verifies: SPEC-049
func TestLint_unknownDocumentedCommand(t *testing.T) {
	vs := Lint([]string{"check"}, "README.md", []byte(goodDoc))
	if len(vs) != 1 || vs[0].Rule != RuleUnknown {
		t.Fatalf("want one %s violation for serve, got %v", RuleUnknown, vs)
	}
}

// Verifies: SPEC-049
func TestLint_missingSection(t *testing.T) {
	doc := "# Tool\n\nNo reference here.\n"
	vs := Lint([]string{"check"}, "docs/methodology.md", []byte(doc))
	if len(vs) != 1 || vs[0].Rule != RuleMissingSection {
		t.Fatalf("want one %s violation, got %v", RuleMissingSection, vs)
	}
}

// Verifies: SPEC-049
func TestLint_headingWithoutFenceIsMissing(t *testing.T) {
	doc := "## CLI Reference\n\nProse only, no fence.\n"
	vs := Lint([]string{"check"}, "README.md", []byte(doc))
	if len(vs) != 1 || vs[0].Rule != RuleMissingSection {
		t.Fatalf("want %s when heading has no fenced block, got %v", RuleMissingSection, vs)
	}
}

// Verifies: SPEC-049
func TestLint_extraction(t *testing.T) {
	doc := "### My CLI Reference\n\n```text\n" +
		"tdm impact FILE   Change impact analysis\n" + // arg after name
		"tdm               Dashboard\n" + // bare tdm line is ignored
		"other line\n" + // non-tdm lines ignored
		"tdm impact FILE   duplicate is fine\n" +
		"```\n"
	vs := Lint([]string{"impact"}, "README.md", []byte(doc))
	if len(vs) != 0 {
		t.Errorf("want no violations (language tag, args, duplicates, bare tdm), got %v", vs)
	}
}

// Verifies: SPEC-049
func TestLint_onlyFirstFenceAfterHeadingChecked(t *testing.T) {
	doc := "## CLI Reference\n\n```\ntdm check   Run checks\n```\n\n```\ntdm bogus   Not a command list\n```\n"
	vs := Lint([]string{"check"}, "README.md", []byte(doc))
	if len(vs) != 0 {
		t.Errorf("fences after the first must be ignored, got %v", vs)
	}
}

// Verifies: SPEC-049
func TestViolation_String(t *testing.T) {
	v := Violation{Rule: RuleUndocumented, File: "README.md", Detail: `command "coverage" is not documented`}
	want := `undocumented-command: README.md: command "coverage" is not documented`
	if v.String() != want {
		t.Errorf("String() = %q, want %q", v.String(), want)
	}
}
