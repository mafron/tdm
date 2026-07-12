// Package checker は台帳とスキャン結果に対するインバリアント検査を担う。
package checker

// Implements: SPEC-001, SPEC-002, SPEC-003, SPEC-004, SPEC-005, SPEC-006, SPEC-007, SPEC-008, SPEC-027, SPEC-029, SPEC-030, SPEC-031, SPEC-034, SPEC-035, SPEC-040, SPEC-041

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
	"github.com/mafron/tdm/internal/work"
)

// Options は Check の動作オプション。
type Options struct {
	Strict      bool             // untested-spec/-design を planned にも適用し design-bypass を検出
	Root        string           // 参照解決の基準となるリポジトリルート
	Links       []model.TestLink // 収集済みのテスト紐づけ
	ImplLinks   []model.ImplLink // 収集済みの実装紐づけ
	SourceFiles []string         // スキャンされた全ソースファイル（相対パス）
	ADRs        []adr.ADR        // enforces 検証用の ADR 一覧
	Works       []work.Package   // strict 免除判定用の v2 work manifest 一覧 (ADR-0010)
	HasWorkDir  bool             // work dir が存在する (planned-without-work を有効化)
}

// inProgressClaims は in-progress な work package が参照する SPEC/DES の
// ID 集合を返す。planned/completed の work は strict 免除を与えない。
func inProgressClaims(works []work.Package) map[string]bool {
	claimed := map[string]bool{}
	for _, w := range works {
		if w.Status != work.StatusInProgress {
			continue
		}
		for _, id := range w.Specs {
			claimed[id] = true
		}
		for _, id := range w.Designs {
			claimed[id] = true
		}
	}
	return claimed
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
	vs = append(vs, checkOrphanDesign(l)...)
	vs = append(vs, checkUntestedDesign(l, opts)...)
	vs = append(vs, checkUnimplementedDesign(l, opts)...)
	vs = append(vs, checkGranularityGap(l, opts)...)
	vs = append(vs, checkDesignBypass(l, opts)...)
	vs = append(vs, checkADRDanglingEnforces(l, opts.ADRs)...)
	vs = append(vs, checkPlannedWithoutWork(l, opts)...)
	if opts.Root != "" {
		vs = append(vs, checkBrokenDesignRef(l, opts.Root)...)
	}
	return vs
}

// specsWithDesigns は DES を1件以上持つ SPEC の ID 集合を返す。
func specsWithDesigns(l *model.Ledger) map[string]bool {
	out := map[string]bool{}
	for _, d := range l.Designs {
		if d.Spec != "" {
			out[d.Spec] = true
		}
	}
	return out
}

// ledgerIDs は specs と designs を合わせた有効 ID 集合を返す。
func ledgerIDs(l *model.Ledger) map[string]bool {
	ids := map[string]bool{}
	for _, s := range l.Specs {
		ids[s.ID] = true
	}
	for _, d := range l.Designs {
		ids[d.ID] = true
	}
	return ids
}

func checkOrphanDesign(l *model.Ledger) []model.Violation {
	specIDs := map[string]bool{}
	for _, s := range l.Specs {
		specIDs[s.ID] = true
	}
	var vs []model.Violation
	for _, d := range l.Designs {
		switch {
		case d.Spec == "":
			vs = append(vs, model.Violation{
				Type:   "orphan-design",
				ID:     d.ID,
				Detail: "spec is empty",
			})
		case !specIDs[d.Spec]:
			vs = append(vs, model.Violation{
				Type:   "orphan-design",
				ID:     d.ID,
				Detail: fmt.Sprintf("references unknown spec %s", d.Spec),
			})
		}
	}
	return vs
}

func checkUntestedDesign(l *model.Ledger, opts Options) []model.Violation {
	tested := map[string]bool{}
	for _, link := range opts.Links {
		for _, id := range link.SpecIDs {
			tested[id] = true
		}
	}
	claimed := inProgressClaims(opts.Works)
	var vs []model.Violation
	for _, d := range l.Designs {
		if d.Verify != "test" || tested[d.ID] {
			continue
		}
		if d.Status == "implemented" || (opts.Strict && d.Status == "planned" && !claimed[d.ID]) {
			vs = append(vs, model.Violation{
				Type:   "untested-design",
				ID:     d.ID,
				Detail: fmt.Sprintf("verify=test status=%s but no test function has a Verifies directive for it", d.Status),
			})
		}
	}
	return vs
}

func checkUnimplementedDesign(l *model.Ledger, opts Options) []model.Violation {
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
	for _, d := range l.Designs {
		if d.Status != "implemented" || implemented[d.ID] {
			continue
		}
		vs = append(vs, model.Violation{
			Type:   "unimplemented-design",
			ID:     d.ID,
			Detail: "status=implemented but no source file has an Implements directive for it",
		})
	}
	return vs
}

// granularityGapThreshold は DES 分解を促す SPEC 直接実装ファイル数の下限。
const granularityGapThreshold = 3

func checkGranularityGap(l *model.Ledger, opts Options) []model.Violation {
	decomposed := specsWithDesigns(l)
	files := map[string]map[string]bool{}
	for _, link := range opts.ImplLinks {
		for _, id := range link.SpecIDs {
			if files[id] == nil {
				files[id] = map[string]bool{}
			}
			files[id][link.File] = true
		}
	}
	var vs []model.Violation
	for _, s := range l.Specs {
		if decomposed[s.ID] || len(files[s.ID]) < granularityGapThreshold {
			continue
		}
		vs = append(vs, model.Violation{
			Type:     "granularity-gap",
			ID:       s.ID,
			Detail:   fmt.Sprintf("%d implementation files but no designs; consider decomposing into DES entries", len(files[s.ID])),
			Severity: model.SeverityWarning,
		})
	}
	return vs
}

func checkDesignBypass(l *model.Ledger, opts Options) []model.Violation {
	severity := model.SeverityWarning
	if opts.Strict {
		severity = "" // error
	}
	decomposed := specsWithDesigns(l)
	var vs []model.Violation
	for _, link := range opts.ImplLinks {
		for _, id := range link.SpecIDs {
			if decomposed[id] {
				vs = append(vs, model.Violation{
					Type:     "design-bypass",
					ID:       id,
					Detail:   fmt.Sprintf("%s bypasses the design layer with a direct Implements directive; use a DES id", link.File),
					Severity: severity,
				})
			}
		}
	}
	return vs
}

// checkPlannedWithoutWork は planned な SPEC/DES がどの planned/in-progress
// work package からも参照されていない場合に違反を出す (ADR-0010)。work dir が
// 存在しないリポジトリでは沈黙する。planned な work も claim できる
// (キュー済み work の事前登録をノイズにしないため)。strict 免除より広い。
func checkPlannedWithoutWork(l *model.Ledger, opts Options) []model.Violation {
	if !opts.HasWorkDir {
		return nil
	}
	severity := model.SeverityWarning
	if opts.Strict {
		severity = "" // error
	}
	claimed := map[string]bool{}
	for _, w := range opts.Works {
		if w.Status != work.StatusPlanned && w.Status != work.StatusInProgress {
			continue
		}
		for _, id := range w.Specs {
			claimed[id] = true
		}
		for _, id := range w.Designs {
			claimed[id] = true
		}
	}
	appendUnclaimed := func(vs []model.Violation, id, status string) []model.Violation {
		if status != "planned" || claimed[id] {
			return vs
		}
		return append(vs, model.Violation{
			Type:     "planned-without-work",
			ID:       id,
			Detail:   "status=planned but no planned or in-progress work package references it",
			Severity: severity,
		})
	}
	var vs []model.Violation
	for _, s := range l.Specs {
		vs = appendUnclaimed(vs, s.ID, s.Status)
	}
	for _, d := range l.Designs {
		vs = appendUnclaimed(vs, d.ID, d.Status)
	}
	return vs
}

func checkADRDanglingEnforces(l *model.Ledger, adrs []adr.ADR) []model.Violation {
	if len(adrs) == 0 {
		return nil
	}
	ids := ledgerIDs(l)
	var vs []model.Violation
	for _, a := range adrs {
		for _, ref := range a.Enforces {
			if !ids[ref] {
				vs = append(vs, model.Violation{
					Type:   "adr-dangling-enforces",
					ID:     fmt.Sprintf("ADR-%04d", a.Number),
					Detail: fmt.Sprintf("enforces %s but it is not in specs.yaml or designs.yaml", ref),
				})
			}
		}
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
	for _, d := range l.Designs {
		appendBroken(d.ID, "design_ref", d.DesignRef)
	}
	for _, r := range l.ReviewItems {
		appendBroken(r.ID, "evidence", r.Evidence)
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

func idsOf[T any](items []T, id func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, id(item))
	}
	return out
}

func checkDanglingImplRef(l *model.Ledger, links []model.ImplLink) []model.Violation {
	ids := ledgerIDs(l)
	var vs []model.Violation
	for _, link := range links {
		for _, id := range link.SpecIDs {
			if !ids[id] {
				vs = append(vs, model.Violation{
					Type:   "dangling-impl-ref",
					ID:     id,
					Detail: fmt.Sprintf("referenced by %s but not in specs.yaml or designs.yaml", link.File),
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
	decomposed := specsWithDesigns(l)
	var vs []model.Violation
	for _, s := range l.Specs {
		if s.Status != "implemented" || implemented[s.ID] || decomposed[s.ID] {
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
