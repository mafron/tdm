package checker

// 実装→SPEC の双方向トレーサビリティ検査。
// Implements: SPEC-029, SPEC-030, SPEC-031

import (
	"fmt"

	"github.com/mafron/tdm/internal/model"
)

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
		// verify=manual はコード外 (プロセス/ビルド成果物) で実装され得る
		// ため Implements 証跡を要求しない。
		if s.Verify == "manual" || s.Status != "implemented" || implemented[s.ID] || decomposed[s.ID] {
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
