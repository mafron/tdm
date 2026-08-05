package web

// Implements: DES-013, SPEC-057, DES-025

import (
	"net/http"
	"strings"

	"github.com/mafron/tdm/internal/impact"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
	"github.com/mafron/tdm/internal/snapshot"
)

// refSection は台帳の参照1件と、その見出し配下の散文 (ADR-0019)。
// 参照が「存在する」ことではなく「何が書いてあるか」を画面に出すための型。
type refSection struct {
	Ref   string
	File  string
	Body  string
	Error string
}

// resolveSections は参照リストを、本文つきの節に展開する。
func (s *Server) resolveSections(list model.RefList) []refSection {
	if len(list) == 0 {
		return nil
	}
	r := refs.NewResolver(s.root)
	out := make([]refSection, 0, len(list))
	for _, ref := range list {
		file, _, _ := strings.Cut(ref, "#")
		sec := refSection{Ref: ref, File: file}
		body, err := r.Section(ref)
		if err != nil {
			sec.Error = err.Error()
		} else {
			sec.Body = body
		}
		out = append(out, sec)
	}
	return out
}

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

	activeReqs, plannedReqs, coveredReqs := 0, 0, 0
	for _, req := range d.Ledger.Requirements {
		switch req.Status {
		case "active":
			activeReqs++
			if _, ok := d.SpecsByReq[req.ID]; ok {
				coveredReqs++
			}
		case "planned":
			plannedReqs++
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

	implDesigns, testableDesigns, testedDesigns := 0, 0, 0
	for _, des := range d.Ledger.Designs {
		if des.Status == "implemented" {
			implDesigns++
		}
		if des.Verify == "test" {
			testableDesigns++
			if d.TestedSet[des.ID] {
				testedDesigns++
			}
		}
	}

	type dashData struct {
		ActiveReqs      int
		PlannedReqs     int
		CoveredReqs     int
		TotalSpecs      int
		ImplSpecs       int
		TestableSpecs   int
		TestedSpecs     int
		TotalDesigns    int
		ImplDesigns     int
		TestableDesigns int
		TestedDesigns   int
		LinkCount       int
		ReviewCount     int
		Violations      []model.Violation
	}

	dd := dashData{
		ActiveReqs:      activeReqs,
		PlannedReqs:     plannedReqs,
		CoveredReqs:     coveredReqs,
		TotalSpecs:      len(d.Ledger.Specs),
		ImplSpecs:       implSpecs,
		TestableSpecs:   testableSpecs,
		TestedSpecs:     testedSpecs,
		TotalDesigns:    len(d.Ledger.Designs),
		ImplDesigns:     implDesigns,
		TestableDesigns: testableDesigns,
		TestedDesigns:   testedDesigns,
		LinkCount:       len(d.Links),
		ReviewCount:     len(d.Ledger.ReviewItems),
		Violations:      d.Violations,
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

	// 要求だけが詳細ビューを持たず、description は表示されないまま捨てられていた
	// (ADR-0019)。ID 指定で散文・出典・紐づく SPEC を出す。
	if reqID := r.URL.Query().Get("id"); reqID != "" {
		req, ok := d.ReqMap[reqID]
		if !ok {
			http.NotFound(w, r)
			return
		}
		type reqSpecView struct {
			Spec   model.Spec
			Tested bool
		}
		var specs []reqSpecView
		for _, sp := range d.SpecsByReq[reqID] {
			specs = append(specs, reqSpecView{Spec: sp, Tested: d.TestedSet[sp.ID]})
		}
		detail := struct {
			Req      model.Requirement
			Specs    []reqSpecView
			Sections []refSection
		}{Req: req, Specs: specs, Sections: s.resolveSections(req.Source)}

		if isJSON(r) {
			s.respondJSON(w, detail)
			return
		}
		s.renderTemplate(w, "req-detail", detail)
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

		type specDesignView struct {
			Design model.Design
			Tested bool
		}
		var designs []specDesignView
		for _, des := range d.DesignsBySpec[specID] {
			designs = append(designs, specDesignView{Design: des, Tested: d.TestedSet[des.ID]})
		}

		type specDetail struct {
			Spec     model.Spec
			Reqs     []model.Requirement
			Tests    []model.TestLink
			Designs  []specDesignView
			Sections []refSection
		}
		detail := specDetail{
			Spec: sp, Reqs: linkedReqs, Tests: testFuncs, Designs: designs,
			Sections: s.resolveSections(sp.DesignRef),
		}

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

func (s *Server) handleDes(w http.ResponseWriter, r *http.Request) {
	d, err := s.loadData()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	desID := r.URL.Query().Get("id")
	if desID != "" {
		des, ok := d.DesignMap[desID]
		if !ok {
			http.NotFound(w, r)
			return
		}

		var testFuncs []model.TestLink
		for _, link := range d.Links {
			for _, id := range link.SpecIDs {
				if id == desID {
					testFuncs = append(testFuncs, link)
					break
				}
			}
		}

		type desDetail struct {
			Design    model.Design
			Spec      model.Spec
			Tests     []model.TestLink
			ImplFiles []string
			Sections  []refSection
		}
		detail := desDetail{
			Design:    des,
			Spec:      d.SpecMap[des.Spec],
			Tests:     testFuncs,
			ImplFiles: d.ImplSet[desID],
			Sections:  s.resolveSections(des.DesignRef),
		}

		if isJSON(r) {
			s.respondJSON(w, detail)
			return
		}
		s.renderTemplate(w, "des-detail", detail)
		return
	}

	type desView struct {
		Design      model.Design
		Tested      bool
		Implemented bool
	}
	var designs []desView
	for _, des := range d.Ledger.Designs {
		designs = append(designs, desView{
			Design:      des,
			Tested:      d.TestedSet[des.ID],
			Implemented: len(d.ImplSet[des.ID]) > 0,
		})
	}

	if isJSON(r) {
		s.respondJSON(w, designs)
		return
	}
	s.renderTemplate(w, "des-list", designs)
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
		if req.Status != "active" && req.Status != "planned" {
			continue
		}
		rows = append(rows, matrixRow{Req: req, Specs: d.SpecsByReq[req.ID]})
	}

	if isJSON(r) {
		s.respondJSON(w, rows)
		return
	}
	s.renderTemplate(w, "matrix", map[string]any{
		"Rows":          rows,
		"TestedSet":     d.TestedSet,
		"DesignsBySpec": d.DesignsBySpec,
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

	// d.Links のパスは読み込み時にリポジトリ相対へ正規化済み (SPEC-058)。
	res := impact.Analyze(file, d.Links, d.Ledger)

	result := map[string]any{
		"File":  file,
		"Specs": res.Specs,
		"Reqs":  res.Reqs,
	}

	if isJSON(r) {
		s.respondJSON(w, result)
		return
	}
	s.renderTemplate(w, "impact-result", result)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	snapshots, err := snapshot.LoadAll(s.metricsFile)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if snapshots == nil {
		snapshots = []snapshot.Snapshot{}
	}

	if isJSON(r) {
		s.respondJSON(w, snapshots)
		return
	}
	s.renderTemplate(w, "metrics", snapshots)
}
