package checker

// Implements: SPEC-001, SPEC-002, SPEC-003, SPEC-004, SPEC-005, SPEC-006, SPEC-007, SPEC-008, SPEC-027, SPEC-029, SPEC-030, SPEC-031

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
)

// Options は Check の動作オプション。
type Options struct {
	Strict      bool              // untested-spec を status=planned にも適用
	Root        string            // 参照解決の基準となるリポジトリルート
	Links       []model.TestLink  // 収集済みのテスト紐づけ
	ImplLinks   []model.ImplLink  // 収集済みの実装紐づけ
	SourceFiles []string          // スキャンされた全ソースファイル（相対パス）
}

// Check は台帳とテスト紐づけに対して全違反検査を実行する。
func Check(l *model.Ledger, opts Options) []model.Violation {
	var vs []model.Violation
	vs = append(vs, checkDuplicateID(l)...)
	vs = append(vs, checkBadIDFormat(l)...)
	vs = append(vs, checkOrphanSpec(l)...)
	vs = append(vs, checkUncoveredReq(l)...)
	vs = append(vs, checkManualWithoutProcedure(l)...)
	vs = append(vs, checkUntestedSpec(l, opts)...)
	vs = append(vs, checkDanglingTestRef(l, opts.Links)...)
	vs = append(vs, checkDanglingImplRef(l, opts.ImplLinks)...)
	vs = append(vs, checkUnimplementedSpec(l, opts)...)
	vs = append(vs, checkUnlinkedSource(opts)...)
	if opts.Root != "" {
		vs = append(vs, checkBrokenDesignRef(l, opts.Root)...)
	}
	return vs
}

func checkBrokenDesignRef(l *model.Ledger, root string) []model.Violation {
	resolver := refs.NewResolver(root)
	var vs []model.Violation
	appendBroken := func(ownerID, field string, refList model.RefList) {
		for _, ref := range refList {
			if problem := resolver.Resolve(ref); problem != "" {
				vs = append(vs, model.Violation{
					Type:   "broken-design-ref",
					ID:     ownerID,
					Detail: fmt.Sprintf("%s %q: %s", field, ref, problem),
				})
			}
		}
	}
	for _, r := range l.Requirements {
		appendBroken(r.ID, "source", r.Source)
	}
	for _, s := range l.Specs {
		appendBroken(s.ID, "design_ref", s.DesignRef)
	}
	for _, r := range l.ReviewItems {
		appendBroken(r.ID, "evidence", r.Evidence)
	}
	return vs
}

func checkDanglingTestRef(l *model.Ledger, links []model.TestLink) []model.Violation {
	specIDs := map[string]bool{}
	for _, s := range l.Specs {
		specIDs[s.ID] = true
	}
	var vs []model.Violation
	for _, link := range links {
		for _, id := range link.SpecIDs {
			if !specIDs[id] {
				vs = append(vs, model.Violation{
					Type:   "dangling-test-ref",
					ID:     id,
					Detail: fmt.Sprintf("referenced by %s (%s) but not in specs.yaml", link.Func, link.File),
				})
			}
		}
	}
	return vs
}

func checkUntestedSpec(l *model.Ledger, opts Options) []model.Violation {
	tested := map[string]bool{}
	for _, link := range opts.Links {
		for _, id := range link.SpecIDs {
			tested[id] = true
		}
	}
	var vs []model.Violation
	for _, s := range l.Specs {
		if s.Verify != "test" || tested[s.ID] {
			continue
		}
		if s.Status == "implemented" || (opts.Strict && s.Status == "planned") {
			vs = append(vs, model.Violation{
				Type:   "untested-spec",
				ID:     s.ID,
				Detail: fmt.Sprintf("verify=test status=%s but no test function has a Verifies directive for it", s.Status),
			})
		}
	}
	return vs
}

func checkManualWithoutProcedure(l *model.Ledger) []model.Violation {
	var vs []model.Violation
	for _, s := range l.Specs {
		if s.Verify == "manual" && strings.TrimSpace(s.ManualProcedure) == "" {
			vs = append(vs, model.Violation{
				Type:   "manual-without-procedure",
				ID:     s.ID,
				Detail: "verify=manual but manual_procedure is missing or blank",
			})
		}
	}
	return vs
}

func checkUncoveredReq(l *model.Ledger) []model.Violation {
	covered := map[string]bool{}
	for _, s := range l.Specs {
		for _, ref := range s.Requirements {
			covered[ref] = true
		}
	}
	var vs []model.Violation
	for _, r := range l.Requirements {
		if r.Status == "active" && !covered[r.ID] {
			vs = append(vs, model.Violation{
				Type:   "uncovered-req",
				ID:     r.ID,
				Detail: "active requirement has no spec",
			})
		}
	}
	return vs
}

func checkOrphanSpec(l *model.Ledger) []model.Violation {
	reqIDs := map[string]bool{}
	for _, r := range l.Requirements {
		reqIDs[r.ID] = true
	}
	var vs []model.Violation
	for _, s := range l.Specs {
		if len(s.Requirements) == 0 {
			vs = append(vs, model.Violation{
				Type:   "orphan-spec",
				ID:     s.ID,
				Detail: "requirements is empty",
			})
			continue
		}
		for _, ref := range s.Requirements {
			if !reqIDs[ref] {
				vs = append(vs, model.Violation{
					Type:   "orphan-spec",
					ID:     s.ID,
					Detail: fmt.Sprintf("references unknown requirement %s", ref),
				})
			}
		}
	}
	return vs
}

var (
	reqIDPattern    = regexp.MustCompile(`^REQ-[FN]-\d{3}$`)
	specIDPattern   = regexp.MustCompile(`^SPEC-\d{3}$`)
	reviewIDPattern = regexp.MustCompile(`^V-\d{2}$`)
)

func checkBadIDFormat(l *model.Ledger) []model.Violation {
	var vs []model.Violation
	appendBad := func(id string, pattern *regexp.Regexp) {
		if !pattern.MatchString(id) {
			vs = append(vs, model.Violation{
				Type:   "bad-id-format",
				ID:     id,
				Detail: fmt.Sprintf("does not match %s", pattern),
			})
		}
	}
	for _, r := range l.Requirements {
		appendBad(r.ID, reqIDPattern)
	}
	for _, s := range l.Specs {
		appendBad(s.ID, specIDPattern)
	}
	for _, r := range l.ReviewItems {
		appendBad(r.ID, reviewIDPattern)
	}
	return vs
}

func checkDuplicateID(l *model.Ledger) []model.Violation {
	var vs []model.Violation
	appendDups := func(ids []string, kind string) {
		seen := map[string]int{}
		for _, id := range ids {
			seen[id]++
		}
		reported := map[string]bool{}
		for _, id := range ids {
			if seen[id] > 1 && !reported[id] {
				reported[id] = true
				vs = append(vs, model.Violation{
					Type:   "duplicate-id",
					ID:     id,
					Detail: fmt.Sprintf("defined %d times in %s", seen[id], kind),
				})
			}
		}
	}
	appendDups(idsOf(l.Requirements, func(r model.Requirement) string { return r.ID }), "requirements.yaml")
	appendDups(idsOf(l.Specs, func(s model.Spec) string { return s.ID }), "specs.yaml")
	appendDups(idsOf(l.ReviewItems, func(r model.ReviewItem) string { return r.ID }), "review-items.yaml")
	return vs
}

func idsOf[T any](items []T, id func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, id(item))
	}
	return out
}

func checkDanglingImplRef(l *model.Ledger, links []model.ImplLink) []model.Violation {
	specIDs := map[string]bool{}
	for _, s := range l.Specs {
		specIDs[s.ID] = true
	}
	var vs []model.Violation
	for _, link := range links {
		for _, id := range link.SpecIDs {
			if !specIDs[id] {
				vs = append(vs, model.Violation{
					Type:   "dangling-impl-ref",
					ID:     id,
					Detail: fmt.Sprintf("referenced by %s but not in specs.yaml", link.File),
				})
			}
		}
	}
	return vs
}

func checkUnimplementedSpec(l *model.Ledger, opts Options) []model.Violation {
	if len(opts.ImplLinks) == 0 && len(opts.SourceFiles) == 0 {
		return nil
	}
	implemented := map[string]bool{}
	for _, link := range opts.ImplLinks {
		for _, id := range link.SpecIDs {
			implemented[id] = true
		}
	}
	var vs []model.Violation
	for _, s := range l.Specs {
		if s.Status != "implemented" || implemented[s.ID] {
			continue
		}
		vs = append(vs, model.Violation{
			Type:   "unimplemented-spec",
			ID:     s.ID,
			Detail: "status=implemented but no source file has an Implements directive for it",
		})
	}
	return vs
}

func checkUnlinkedSource(opts Options) []model.Violation {
	if len(opts.SourceFiles) == 0 {
		return nil
	}
	linked := map[string]bool{}
	for _, link := range opts.ImplLinks {
		linked[link.File] = true
	}
	var vs []model.Violation
	for _, f := range opts.SourceFiles {
		if !linked[f] {
			vs = append(vs, model.Violation{
				Type:   "unlinked-source",
				ID:     f,
				Detail: "source file has no Implements directive",
			})
		}
	}
	return vs
}
