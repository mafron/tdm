package commitlint

import (
	"testing"

	"github.com/mafron/tdm/internal/work"
)

const trailerPattern = `\[spec:(\S+)\s+task:(\S+)\]`

func v2Works() []work.Package {
	return []work.Package{{
		ID:     "my-work",
		Status: work.StatusInProgress,
		Tasks: []work.Task{
			{ID: "T-1", Title: "first", Status: work.TaskDone},
			{ID: "T-2", Title: "second", Status: work.TaskTodo},
		},
	}}
}

// Verifies: SPEC-042
func TestLint_subjectMatches(t *testing.T) {
	t.Parallel()
	commits := []Commit{
		{Hash: "abc1234", Subject: "feat(work): add parser [spec:my-work task:T-1]"},
		{Hash: "def5678", Subject: "fix(checker): tighten rule [spec:my-work task:T-2]"},
	}
	vs, err := Lint(commits, trailerPattern, v2Works())
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none", vs)
	}
}

// Verifies: SPEC-042
func TestLint_subjectWithoutTrailer(t *testing.T) {
	t.Parallel()
	commits := []Commit{{Hash: "abc1234", Subject: "fix stuff"}}
	vs, err := Lint(commits, trailerPattern, nil)
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(vs) != 1 || vs[0].Rule != RuleTrailer {
		t.Fatalf("violations = %v, want one %q", vs, RuleTrailer)
	}
}

// Verifies: SPEC-042
func TestLint_taskCrossCheck(t *testing.T) {
	t.Parallel()
	commits := []Commit{{Hash: "abc1234", Subject: "feat: x [spec:my-work task:T-99]"}}
	vs, err := Lint(commits, trailerPattern, v2Works())
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(vs) != 1 || vs[0].Rule != RuleTask {
		t.Fatalf("violations = %v, want one %q for T-99 not in my-work", vs, RuleTask)
	}
}

// Verifies: SPEC-042
func TestLint_unknownSlugSkipsCrossCheck(t *testing.T) {
	t.Parallel()
	// Legacy or unknown packages have no manifest: regex match suffices.
	commits := []Commit{{Hash: "abc1234", Subject: "feat: x [spec:legacy-pkg task:T-42]"}}
	vs, err := Lint(commits, trailerPattern, v2Works())
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none for unknown slug", vs)
	}
}

// Verifies: SPEC-042
func TestLint_patternWithoutGroups(t *testing.T) {
	t.Parallel()
	// A pattern with <2 capture groups disables the cross-check.
	commits := []Commit{{Hash: "abc1234", Subject: "feat: x [spec:my-work task:T-99]"}}
	vs, err := Lint(commits, `\[spec:\S+\s+task:\S+\]`, v2Works())
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(vs) != 0 {
		t.Errorf("violations = %v, want none without capture groups", vs)
	}
}

// Verifies: SPEC-042
func TestLint_invalidPattern(t *testing.T) {
	t.Parallel()
	if _, err := Lint(nil, `[unclosed`, nil); err == nil {
		t.Fatal("Lint accepted an invalid pattern")
	}
}

// Verifies: SPEC-042
func TestViolation_String(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		v    Violation
		want string
	}{
		{
			name: "full sha is shortened",
			v:    Violation{Rule: RuleTrailer, Hash: "0123456789abcdef0123456789abcdef01234567", Detail: "no trailer"},
			want: "commit-trailer: 0123456: no trailer",
		},
		{
			name: "short hash is kept",
			v:    Violation{Rule: RuleTask, Hash: "abc1234", Detail: `task "T-99" is not defined in work package "my-work"`},
			want: `commit-task: abc1234: task "T-99" is not defined in work package "my-work"`,
		},
		{
			name: "empty hash",
			v:    Violation{Rule: RuleTrailer, Hash: "", Detail: "detail"},
			want: "commit-trailer: : detail",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.v.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Verifies: SPEC-042
func TestShortHash(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "shorter than 7", in: "abc", want: "abc"},
		{name: "exactly 7 is not truncated", in: "abc1234", want: "abc1234"},
		{name: "8 is truncated", in: "abc12345", want: "abc1234"},
		{
			name: "40-char sha is truncated",
			in:   "0123456789abcdef0123456789abcdef01234567",
			want: "0123456",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := shortHash(tt.in); got != tt.want {
				t.Errorf("shortHash(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
