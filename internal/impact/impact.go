// Package impact は変更ファイルからの影響範囲分析を担う。
package impact

// Implements: SPEC-011

import (
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

// Result は影響分析の結果。
type Result struct {
	Specs []model.Spec
	Reqs  []model.Requirement
}

// Analyze は filePath（root 相対）に影響を受ける spec/req を返す。
// links の File フィールドも root 相対であること。
func Analyze(filePath string, links []model.TestLink, ledger *model.Ledger) Result {
	specMap := map[string]model.Spec{}
	for _, s := range ledger.Specs {
		specMap[s.ID] = s
	}
	reqMap := map[string]model.Requirement{}
	for _, r := range ledger.Requirements {
		reqMap[r.ID] = r
	}

	affected := map[string]bool{}

	// Pass 1: direct test-link match
	for _, link := range links {
		if link.File == filePath {
			for _, id := range link.SpecIDs {
				affected[id] = true
			}
		}
	}

	// Pass 2: same-directory proximity
	srcDir := filepath.Dir(filePath)
	for _, link := range links {
		if filepath.Dir(link.File) == srcDir {
			for _, id := range link.SpecIDs {
				affected[id] = true
			}
		}
	}

	// Pass 3: design reference match
	for _, s := range ledger.Specs {
		for _, ref := range s.DesignRef {
			refPath, _, _ := strings.Cut(string(ref), "#")
			if refPath == filePath {
				affected[s.ID] = true
			}
		}
	}

	// Pass 4: requirement source reverse lookup
	for _, r := range ledger.Requirements {
		for _, ref := range r.Source {
			refPath, _, _ := strings.Cut(string(ref), "#")
			if refPath == filePath {
				for _, s := range ledger.Specs {
					for _, rid := range s.Requirements {
						if rid == r.ID {
							affected[s.ID] = true
						}
					}
				}
			}
		}
	}

	var specs []model.Spec
	affectedReqs := map[string]bool{}
	for id := range affected {
		if s, ok := specMap[id]; ok {
			specs = append(specs, s)
			for _, rid := range s.Requirements {
				affectedReqs[rid] = true
			}
		}
	}

	var reqs []model.Requirement
	for rid := range affectedReqs {
		if r, ok := reqMap[rid]; ok {
			reqs = append(reqs, r)
		}
	}

	return Result{Specs: specs, Reqs: reqs}
}

// IsTestFile はパスがテストファイルか判定する。
func IsTestFile(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, "_test.go") ||
		strings.HasPrefix(base, "test_") ||
		strings.Contains(base, ".test.") ||
		strings.Contains(base, ".spec.") ||
		strings.HasSuffix(base, "_test.py") ||
		strings.HasSuffix(base, "_spec.rb")
}
