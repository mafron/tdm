package checker

// 台帳外参照 (design_ref, ADR enforces) と work package 連携の検査。
// Implements: SPEC-007, SPEC-041

import (
	"fmt"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
	"github.com/mafron/tdm/internal/work"
)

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
