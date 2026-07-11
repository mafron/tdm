package checker

import (
	"fmt"
	"testing"

	"github.com/mafron/tdm/internal/model"
)

// Verifies: SPEC-027
func BenchmarkCheck(b *testing.B) {
	var reqs []model.Requirement
	var specs []model.Spec
	var links []model.TestLink

	for i := range 50 {
		reqs = append(reqs, model.Requirement{
			ID:     fmt.Sprintf("REQ-F-%03d", i+1),
			Title:  fmt.Sprintf("Requirement %d", i+1),
			Status: "active",
		})
	}
	for i := range 100 {
		specs = append(specs, model.Spec{
			ID:           fmt.Sprintf("SPEC-%03d", i+1),
			Title:        fmt.Sprintf("Spec %d", i+1),
			Requirements: []string{fmt.Sprintf("REQ-F-%03d", i/2+1)},
			Verify:       "test",
			Status:       "implemented",
		})
	}
	for i := range 100 {
		links = append(links, model.TestLink{
			File:    "pkg/x_test.go",
			Func:    fmt.Sprintf("TestFunc%d", i),
			SpecIDs: []string{fmt.Sprintf("SPEC-%03d", i+1)},
		})
	}

	ledger := &model.Ledger{Requirements: reqs, Specs: specs}
	opts := Options{Links: links}

	b.ResetTimer()
	for range b.N {
		Check(ledger, opts)
	}
}
