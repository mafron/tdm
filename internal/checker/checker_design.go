package checker

// 設計層 (DES) のインバリアント検査。
// Implements: SPEC-034, SPEC-035, SPEC-040

import (
	"fmt"

	"github.com/mafron/tdm/internal/model"
)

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
