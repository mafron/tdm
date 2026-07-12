package doclint

import "testing"

const twoFieldDoc = `# Tool

## CLI Reference

` + "```" + `
tdm check
tdm serve [--port N]   Start web dashboard
` + "```" + `
`

// Verifies: SPEC-049
//
// A reference line with no description ("tdm check" — exactly two fields)
// still documents the command; the field count is a lower bound, not an
// exact match.
func TestLint_twoFieldLineDocumentsCommand(t *testing.T) {
	vs := Lint([]string{"check", "serve"}, "README.md", []byte(twoFieldDoc))
	if len(vs) != 0 {
		t.Errorf("both commands are documented, got violations: %v", vs)
	}
}

// Verifies: SPEC-049
func TestIsCommandName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"check", true},
		{"lint-adr", true},
		{"lint-commits", true},
		{"a1", true},
		// Character-class boundaries: both ends of a-z and of 0-9 must be
		// accepted, or a command named e.g. "az0" would be silently ignored.
		{"az", true},
		{"a0", true},
		{"a9", true},
		{"", false},           // empty is not a command name
		{"-leading", false},   // '-' is only legal after the first rune
		{"1leading", false},   // digits likewise
		{"Dashboard", false},  // uppercase: a summary word, not a command
		{"check.md", false},   // '.' is not allowed
		{"two words", false},  // whitespace is not allowed
		{"[--strict]", false}, // argument syntax is not a command
	}
	for _, c := range cases {
		if got := isCommandName(c.in); got != c.want {
			t.Errorf("isCommandName(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
