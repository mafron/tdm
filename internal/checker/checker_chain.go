package checker

// REQ→SPEC→Test 連鎖のインバリアント検査。
// Implements: SPEC-001, SPEC-002, SPEC-003, SPEC-004, SPEC-005, SPEC-006, SPEC-008, SPEC-040

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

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

func checkUntestedSpec(l *model.Ledger, opts Options) []model.Violation {
	tested := map[string]bool{}
	for _, link := range opts.Links {
		for _, id := range link.SpecIDs {
			tested[id] = true
		}
	}
	decomposed := specsWithDesigns(l)
	claimed := inProgressClaims(opts.Works)
	var vs []model.Violation
	for _, s := range l.Specs {
		if s.Verify != "test" || tested[s.ID] || decomposed[s.ID] {
			continue
		}
		if s.Status == "implemented" || (opts.Strict && s.Status == "planned" && !claimed[s.ID]) {
			vs = append(vs, model.Violation{
				Type:   "untested-spec",
				ID:     s.ID,
				Detail: fmt.Sprintf("verify=test status=%s but no test function has a Verifies directive for it", s.Status),
			})
		}
	}
	return vs
}

func checkDanglingTestRef(l *model.Ledger, links []model.TestLink) []model.Violation {
	ids := ledgerIDs(l)
	var vs []model.Violation
	for _, link := range links {
		for _, id := range link.SpecIDs {
			if !ids[id] {
				vs = append(vs, model.Violation{
					Type:   "dangling-test-ref",
					ID:     id,
					Detail: fmt.Sprintf("referenced by %s (%s) but not in specs.yaml or designs.yaml", link.Func, link.File),
				})
			}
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

var (
	reqIDPattern    = regexp.MustCompile(`^REQ-[FN]-\d{3}$`)
	specIDPattern   = regexp.MustCompile(`^SPEC-\d{3}$`)
	desIDPattern    = regexp.MustCompile(`^DES-\d{3}$`)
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
	for _, d := range l.Designs {
		appendBad(d.ID, desIDPattern)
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
	appendDups(idsOf(l.Designs, func(d model.Design) string { return d.ID }), "designs.yaml")
	appendDups(idsOf(l.ReviewItems, func(r model.ReviewItem) string { return r.ID }), "review-items.yaml")
	return vs
}
