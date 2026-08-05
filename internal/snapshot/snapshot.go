// Package snapshot はメトリクスの JSONL 記録を担う。
package snapshot

// Implements: SPEC-012, DES-024

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/mafron/tdm/internal/model"
)

// Snapshot はある時点のプロジェクトメトリクス。
type Snapshot struct {
	Timestamp      string `json:"timestamp"`
	ReqCount       int    `json:"req_count"`
	ActiveReqCount int    `json:"active_req_count"`
	// planned req は登録済み未着手。導入前の JSONL 行ではゼロ値になる。
	PlannedReqCount int `json:"planned_req_count"`
	CoveredReqs     int `json:"covered_reqs"`
	SpecCount       int `json:"spec_count"`
	ImplSpecs       int `json:"impl_specs"`
	TestableSpecs   int `json:"testable_specs"`
	TestedSpecs     int `json:"tested_specs"`
	LinkCount       int `json:"link_count"`
	ViolationCount  int `json:"violation_count"`
	// 設計層メトリクス。導入前の JSONL 行ではゼロ値になる。
	DesignCount     int `json:"design_count"`
	ImplDesigns     int `json:"impl_designs"`
	TestableDesigns int `json:"testable_designs"`
	TestedDesigns   int `json:"tested_designs"`
}

// Collect は台帳・テストリンク・違反からメトリクスを収集する。
// Timestamp は呼び出し側で設定すること。
func Collect(ledger *model.Ledger, links []model.TestLink, violations []model.Violation) Snapshot {
	coveredSet := map[string]bool{}
	for _, s := range ledger.Specs {
		for _, r := range s.Requirements {
			coveredSet[r] = true
		}
	}

	activeReqs, plannedReqs, coveredReqs := 0, 0, 0
	for _, r := range ledger.Requirements {
		switch r.Status {
		case "active":
			activeReqs++
			if coveredSet[r.ID] {
				coveredReqs++
			}
		case "planned":
			plannedReqs++
		}
	}

	testedSet := map[string]bool{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			testedSet[id] = true
		}
	}

	implSpecs, testableSpecs, testedSpecs := 0, 0, 0
	for _, s := range ledger.Specs {
		if s.Status == "implemented" {
			implSpecs++
		}
		if s.Verify == "test" {
			testableSpecs++
			if testedSet[s.ID] {
				testedSpecs++
			}
		}
	}

	implDesigns, testableDesigns, testedDesigns := 0, 0, 0
	for _, d := range ledger.Designs {
		if d.Status == "implemented" {
			implDesigns++
		}
		if d.Verify == "test" {
			testableDesigns++
			if testedSet[d.ID] {
				testedDesigns++
			}
		}
	}

	return Snapshot{
		ReqCount:        len(ledger.Requirements),
		ActiveReqCount:  activeReqs,
		PlannedReqCount: plannedReqs,
		CoveredReqs:     coveredReqs,
		SpecCount:       len(ledger.Specs),
		ImplSpecs:       implSpecs,
		TestableSpecs:   testableSpecs,
		TestedSpecs:     testedSpecs,
		LinkCount:       len(links),
		ViolationCount:  len(violations),
		DesignCount:     len(ledger.Designs),
		ImplDesigns:     implDesigns,
		TestableDesigns: testableDesigns,
		TestedDesigns:   testedDesigns,
	}
}

// Append は snapshot を JSONL ファイルに追記する。
func Append(path string, s Snapshot) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) // #nosec G304
	if err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	defer func() { _ = f.Close() }()
	return json.NewEncoder(f).Encode(s)
}

// LoadAll は JSONL ファイルから全 snapshot を読み込む。
func LoadAll(path string) ([]Snapshot, error) {
	f, err := os.Open(path) // #nosec G304
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	defer func() { _ = f.Close() }()

	var snapshots []Snapshot
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var s Snapshot
		if err := json.Unmarshal(sc.Bytes(), &s); err != nil {
			return nil, fmt.Errorf("snapshot: parse line: %w", err)
		}
		snapshots = append(snapshots, s)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	return snapshots, nil
}
