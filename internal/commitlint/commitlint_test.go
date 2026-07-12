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
