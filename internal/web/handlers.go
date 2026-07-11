package web

import (
	"net/http"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	activeReqs, coveredReqs := 0, 0
	for _, req := range d.Ledger.Requirements {
		if req.Status == "active" {
			activeReqs++
			if _, ok := d.SpecsByReq[req.ID]; ok {
				coveredReqs++
			}
		}
	}

	implSpecs, testableSpecs, testedSpecs := 0, 0, 0
	for _, sp := range d.Ledger.Specs {
		if sp.Status == "implemented" {
			implSpecs++
		}
		if sp.Verify == "test" {
			testableSpecs++
			if d.TestedSet[sp.ID] {
				testedSpecs++
			}
		}
	}

	type dashData struct {
		ActiveReqs    int
		CoveredReqs   int
		TotalSpecs    int
		ImplSpecs     int
		TestableSpecs int
		TestedSpecs   int
		LinkCount     int
		ReviewCount   int
		Violations    []model.Violation
	}

	dd := dashData{
		ActiveReqs:    activeReqs,
		CoveredReqs:   coveredReqs,
		TotalSpecs:    len(d.Ledger.Specs),
		ImplSpecs:     implSpecs,
		TestableSpecs: testableSpecs,
		TestedSpecs:   testedSpecs,
		LinkCount:     len(d.Links),
		ReviewCount:   len(d.Ledger.ReviewItems),
		Violations:    d.Violations,
	}

	if isJSON(r) {
		s.respondJSON(w, dd)
		return
	}
	s.renderTemplate(w, "dashboard", dd)
}

func (s *Server) handleReq(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	type reqView struct {
		Req       model.Requirement
		SpecCount int
		ImplCount int
		TestCount int
	}

	var reqs []reqView
	for _, req := range d.Ledger.Requirements {
		specs := d.SpecsByReq[req.ID]
		impl, tested := 0, 0
		for _, sp := range specs {
			if sp.Status == "implemented" {
				impl++
			}
			if d.TestedSet[sp.ID] {
				tested++
			}
		}
		reqs = append(reqs, reqView{
			Req:       req,
			SpecCount: len(specs),
			ImplCount: impl,
			TestCount: tested,
		})
	}

	if isJSON(r) {
		s.respondJSON(w, reqs)
		return
	}
	s.renderTemplate(w, "req", reqs)
}

func (s *Server) handleSpec(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	specID := r.URL.Query().Get("id")
	if specID != "" {
		sp, ok := d.SpecMap[specID]
		if !ok {
			http.NotFound(w, r)
			return
		}

		var testFuncs []model.TestLink
		for _, link := range d.Links {
			for _, id := range link.SpecIDs {
				if id == specID {
					testFuncs = append(testFuncs, link)
					break
				}
			}
		}

		var linkedReqs []model.Requirement
		for _, rid := range sp.Requirements {
			if req, ok := d.ReqMap[rid]; ok {
				linkedReqs = append(linkedReqs, req)
			}
		}

		type specDetail struct {
			Spec  model.Spec
			Reqs  []model.Requirement
			Tests []model.TestLink
		}
		detail := specDetail{Spec: sp, Reqs: linkedReqs, Tests: testFuncs}

		if isJSON(r) {
			s.respondJSON(w, detail)
			return
		}
		s.renderTemplate(w, "spec-detail", detail)
		return
	}

	type specView struct {
		Spec   model.Spec
		Tested bool
	}
	var specs []specView
	for _, sp := range d.Ledger.Specs {
		specs = append(specs, specView{Spec: sp, Tested: d.TestedSet[sp.ID]})
	}

	if isJSON(r) {
		s.respondJSON(w, specs)
		return
	}
	s.renderTemplate(w, "spec-list", specs)
}

func (s *Server) handleADR(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if isJSON(r) {
		s.respondJSON(w, d.ADRs)
		return
	}
	s.renderTemplate(w, "adr", map[string]any{
		"ADRs":  d.ADRs,
		"Edges": d.ADREdges,
	})
}

func (s *Server) handleMatrix(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	type matrixRow struct {
		Req   model.Requirement
		Specs []model.Spec
	}
	var rows []matrixRow
	for _, req := range d.Ledger.Requirements {
		if req.Status != "active" {
			continue
		}
		rows = append(rows, matrixRow{Req: req, Specs: d.SpecsByReq[req.ID]})
	}

	if isJSON(r) {
		s.respondJSON(w, rows)
		return
	}
	s.renderTemplate(w, "matrix", map[string]any{
		"Rows":      rows,
		"TestedSet": d.TestedSet,
	})
}

func (s *Server) handleWork(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if isJSON(r) {
		s.respondJSON(w, d.Progress)
		return
	}
	s.renderTemplate(w, "work", d.Progress)
}

func (s *Server) handleImpact(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	file := r.URL.Query().Get("file")
	if file == "" {
		if isJSON(r) {
			s.respondJSON(w, map[string]string{"error": "file parameter required"})
			return
		}
		s.renderTemplate(w, "impact", nil)
		return
	}

	affectedSpecs := map[string]bool{}
	for _, link := range d.Links {
		rel := link.File
		if strings.Contains(rel, file) || file == rel {
			for _, id := range link.SpecIDs {
				affectedSpecs[id] = true
			}
		}
	}

	for _, sp := range d.Ledger.Specs {
		for _, ref := range sp.DesignRef {
			if strings.Contains(string(ref), file) {
				affectedSpecs[sp.ID] = true
			}
		}
	}

	var specs []model.Spec
	affectedReqs := map[string]bool{}
	for id := range affectedSpecs {
		if sp, ok := d.SpecMap[id]; ok {
			specs = append(specs, sp)
			for _, rid := range sp.Requirements {
				affectedReqs[rid] = true
			}
		}
	}

	var reqs []model.Requirement
	for rid := range affectedReqs {
		if req, ok := d.ReqMap[rid]; ok {
			reqs = append(reqs, req)
		}
	}

	result := map[string]any{
		"File":  file,
		"Specs": specs,
		"Reqs":  reqs,
	}

	if isJSON(r) {
		s.respondJSON(w, result)
		return
	}
	s.renderTemplate(w, "impact-result", result)
}
