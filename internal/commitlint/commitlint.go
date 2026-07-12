// Package commitlint はコミット件名の trailer 検証を担う (ADR-0010)。
package commitlint

// Implements: SPEC-042

import (
	"fmt"
	"regexp"

	"github.com/mafron/tdm/internal/work"
)

// Lint ルール識別子。
const (
	RuleTrailer = "commit-trailer"
	RuleTask    = "commit-task"
)

// Commit は検証対象の1コミット。
type Commit struct {
	Hash    string
	Subject string
}

// Violation はコミット trailer の検証違反。
type Violation struct {
	Rule   string
	Hash   string
	Detail string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: %s: %s", v.Rule, shortHash(v.Hash), v.Detail)
}

func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// Lint は各コミット件名を pattern と照合する。pattern がキャプチャ群を
// 2つ以上持つ場合、第1群を work slug、第2群を task ID と解釈し、slug に
// 一致する v2 manifest があれば task の実在を検証する (manifest を持たない
// legacy/未知 slug は正規表現一致のみ)。
func Lint(commits []Commit, pattern string, works []work.Package) ([]Violation, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("commitlint: invalid commit_trailer_pattern: %w", err)
	}

	tasks := map[string]map[string]bool{}
	for _, w := range works {
		ids := map[string]bool{}
		for _, task := range w.Tasks {
			ids[task.ID] = true
		}
		tasks[w.ID] = ids
	}

	var vs []Violation
	for _, c := range commits {
		m := re.FindStringSubmatch(c.Subject)
		if m == nil {
			vs = append(vs, Violation{
				Rule:   RuleTrailer,
				Hash:   c.Hash,
				Detail: fmt.Sprintf("subject %q does not match commit_trailer_pattern", c.Subject),
			})
			continue
		}
		if len(m) < 3 {
			continue // キャプチャ群が2未満: cross-check なし
		}
		slug, task := m[1], m[2]
		ids, ok := tasks[slug]
		if !ok {
			continue
		}
		if !ids[task] {
			vs = append(vs, Violation{
				Rule:   RuleTask,
				Hash:   c.Hash,
				Detail: fmt.Sprintf("task %q is not defined in work package %q", task, slug),
			})
		}
	}
	return vs, nil
}
