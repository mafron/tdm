package impact

import (
	"fmt"
	"testing"

	"github.com/mafron/tdm/internal/model"
	"pgregory.net/rapid"
)

// Verifies: SPEC-051
//
// Analyze is sound and duplicate-free: every returned requirement is one
// referenced by a returned spec (resolving duplicate spec IDs last-wins,
// as Analyze does), and neither result slice repeats an ID.
func TestAnalyzeSoundnessProperty(t *testing.T) {
	reqPool := []string{"REQ-F-001", "REQ-F-002", "REQ-N-001"}
	specPool := []string{"SPEC-001", "SPEC-002", "SPEC-003"}
	filePool := []string{"a.go", "b.go", "dir/c.go", "dir/d.go"}

	subset := func(rt *rapid.T, pool []string, label string) []string {
		out := []string{}
		for _, s := range pool {
			if rapid.Bool().Draw(rt, fmt.Sprintf("%s-%s", label, s)) {
				out = append(out, s)
			}
		}
		return out
	}

	rapid.Check(t, func(rt *rapid.T) {
		var reqs []model.Requirement
		for _, id := range subset(rt, reqPool, "req") {
			reqs = append(reqs, model.Requirement{ID: id, Status: "active"})
		}

		nSpecs := rapid.IntRange(0, 4).Draw(rt, "nSpecs")
		var specs []model.Spec
		for i := 0; i < nSpecs; i++ {
			specs = append(specs, model.Spec{
				ID:           rapid.SampledFrom(specPool).Draw(rt, fmt.Sprintf("specID%d", i)),
				Requirements: subset(rt, reqPool, fmt.Sprintf("specreq%d", i)),
				Verify:       "test",
				Status:       "implemented",
			})
		}

		nLinks := rapid.IntRange(0, 5).Draw(rt, "nLinks")
		var links []model.TestLink
		for i := 0; i < nLinks; i++ {
			links = append(links, model.TestLink{
				File:    rapid.SampledFrom(filePool).Draw(rt, fmt.Sprintf("linkfile%d", i)),
				SpecIDs: subset(rt, specPool, fmt.Sprintf("linkspec%d", i)),
			})
		}

		ledger := &model.Ledger{Requirements: reqs, Specs: specs}
		filePath := rapid.SampledFrom(filePool).Draw(rt, "filePath")

		res := Analyze(filePath, links, ledger)

		// Last-wins spec resolution, mirroring Analyze's specMap.
		specByID := map[string]model.Spec{}
		for _, s := range specs {
			specByID[s.ID] = s
		}
		reqSet := map[string]bool{}
		for _, r := range reqs {
			reqSet[r.ID] = true
		}

		// No duplicate IDs in either result slice.
		seenSpec := map[string]bool{}
		returnedSpecs := map[string]bool{}
		for _, s := range res.Specs {
			if seenSpec[s.ID] {
				rt.Fatalf("duplicate spec %s in result", s.ID)
			}
			seenSpec[s.ID] = true
			returnedSpecs[s.ID] = true
		}
		seenReq := map[string]bool{}
		gotReqs := map[string]bool{}
		for _, r := range res.Reqs {
			if seenReq[r.ID] {
				rt.Fatalf("duplicate req %s in result", r.ID)
			}
			seenReq[r.ID] = true
			gotReqs[r.ID] = true
		}

		// Soundness: returned reqs == reqs referenced by returned specs and
		// present in the ledger.
		wantReqs := map[string]bool{}
		for id := range returnedSpecs {
			for _, rid := range specByID[id].Requirements {
				if reqSet[rid] {
					wantReqs[rid] = true
				}
			}
		}
		if len(gotReqs) != len(wantReqs) {
			rt.Fatalf("req set size: got %v want %v", gotReqs, wantReqs)
		}
		for id := range wantReqs {
			if !gotReqs[id] {
				rt.Fatalf("missing req %s (got %v want %v)", id, gotReqs, wantReqs)
			}
		}
	})
}

// Verifies: SPEC-051
//
// Analyze is deterministic: the returned spec and requirement ID sets do
// not depend on map iteration order across repeated calls.
func TestAnalyzeDeterminismProperty(t *testing.T) {
	specPool := []string{"SPEC-001", "SPEC-002", "SPEC-003"}
	filePool := []string{"a.go", "b.go", "dir/c.go"}

	rapid.Check(t, func(rt *rapid.T) {
		reqs := []model.Requirement{
			{ID: "REQ-F-001", Status: "active"},
			{ID: "REQ-F-002", Status: "active"},
		}
		nSpecs := rapid.IntRange(0, 3).Draw(rt, "nSpecs")
		var specs []model.Spec
		for i := 0; i < nSpecs; i++ {
			var srq []string
			if rapid.Bool().Draw(rt, fmt.Sprintf("s%d-r1", i)) {
				srq = append(srq, "REQ-F-001")
			}
			if rapid.Bool().Draw(rt, fmt.Sprintf("s%d-r2", i)) {
				srq = append(srq, "REQ-F-002")
			}
			specs = append(specs, model.Spec{
				ID:           rapid.SampledFrom(specPool).Draw(rt, fmt.Sprintf("specID%d", i)),
				Requirements: srq,
				Verify:       "test",
				Status:       "implemented",
			})
		}
		nLinks := rapid.IntRange(0, 4).Draw(rt, "nLinks")
		var links []model.TestLink
		for i := 0; i < nLinks; i++ {
			var ls []string
			for _, sp := range specPool {
				if rapid.Bool().Draw(rt, fmt.Sprintf("l%d-%s", i, sp)) {
					ls = append(ls, sp)
				}
			}
			links = append(links, model.TestLink{
				File:    rapid.SampledFrom(filePool).Draw(rt, fmt.Sprintf("lf%d", i)),
				SpecIDs: ls,
			})
		}
		ledger := &model.Ledger{Requirements: reqs, Specs: specs}
		filePath := rapid.SampledFrom(filePool).Draw(rt, "filePath")

		idSet := func(r Result) (map[string]bool, map[string]bool) {
			s := map[string]bool{}
			for _, x := range r.Specs {
				s[x.ID] = true
			}
			q := map[string]bool{}
			for _, x := range r.Reqs {
				q[x.ID] = true
			}
			return s, q
		}
		s1, q1 := idSet(Analyze(filePath, links, ledger))
		s2, q2 := idSet(Analyze(filePath, links, ledger))
		if fmt.Sprint(s1) != fmt.Sprint(s2) || fmt.Sprint(q1) != fmt.Sprint(q2) {
			rt.Fatalf("nondeterministic: specs %v vs %v, reqs %v vs %v", s1, s2, q1, q2)
		}
	})
}
