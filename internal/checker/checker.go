// Package checker は台帳とスキャン結果に対するインバリアント検査を担う。
// 検査ルールはドメイン別に checker_chain.go (REQ→SPEC→Test 連鎖) /
// checker_impl.go (双方向トレーサビリティ) / checker_design.go (設計層) /
// checker_refs.go (参照・work 連携) に分かれる。
package checker

// Implements: SPEC-027

import (
	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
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

func idsOf[T any](items []T, id func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, id(item))
	}
	return out
}
