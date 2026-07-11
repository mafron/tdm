package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/checker"
	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/progress"
	"github.com/mafron/tdm/internal/scanner"
)

type Server struct {
	root        string
	cfg         config.Config
	metricsFile string
	mux         *http.ServeMux
	tmpl        *template.Template
}

type projectData struct {
	Ledger     *model.Ledger
	Links      []model.TestLink
	Violations []model.Violation
	ADRs       []adr.ADR
	ADREdges   []adr.Edge
	Progress   *progress.Progress
	TestedSet  map[string]bool
	SpecsByReq map[string][]model.Spec
	ReqMap     map[string]model.Requirement
	SpecMap    map[string]model.Spec
}

func NewServer(root string, cfg config.Config) (*Server, error) {
	funcMap := template.FuncMap{
		"map": func(pairs ...any) map[string]any {
			m := make(map[string]any, len(pairs)/2)
			for i := 0; i+1 < len(pairs); i += 2 {
				if k, ok := pairs[i].(string); ok {
					m[k] = pairs[i+1]
				}
			}
			return m
		},
		"pct": func(n, d int) float64 {
			if d == 0 {
				return 100
			}
			return float64(n) / float64(d) * 100
		},
		"sub": func(a, b int) int { return a - b },
		"statusClass": func(s string) string {
			switch s {
			case "implemented":
				return "status-impl"
			case "planned":
				return "status-planned"
			default:
				return ""
			}
		},
		"matrixMark": func(s model.Spec, tested map[string]bool) string {
			if s.Status == "planned" {
				return "planned"
			}
			if s.Verify == "manual" {
				return "manual"
			}
			if tested[s.ID] {
				return "tested"
			}
			return "untested"
		},
		"adrStatusMark": func(status string) string {
			switch {
			case strings.HasPrefix(status, "Accepted"):
				return "+"
			case strings.HasPrefix(status, "Proposed"):
				return "?"
			case strings.HasPrefix(status, "Superseded"):
				return "S"
			case strings.HasPrefix(status, "Deprecated"):
				return "D"
			default:
				return " "
			}
		},
		"progressPct": func(w progress.WorkPackage) int {
			total := len(w.Tasks)
			if total == 0 {
				return 100
			}
			return w.CompletedTasks() * 100 / total
		},
		"join": strings.Join,
	}

	tmpl, err := template.New("").Funcs(funcMap).Parse(allTemplates)
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	s := &Server{
		root:        root,
		cfg:         cfg,
		metricsFile: filepath.Join(root, "docs", "tdm-metrics.jsonl"),
		mux:         http.NewServeMux(),
		tmpl:        tmpl,
	}

	s.mux.HandleFunc("/", s.handleDashboard)
	s.mux.HandleFunc("/req", s.handleReq)
	s.mux.HandleFunc("/spec", s.handleSpec)
	s.mux.HandleFunc("/adr", s.handleADR)
	s.mux.HandleFunc("/matrix", s.handleMatrix)
	s.mux.HandleFunc("/work", s.handleWork)
	s.mux.HandleFunc("/impact", s.handleImpact)
	s.mux.HandleFunc("/metrics", s.handleMetrics)
	s.mux.HandleFunc("/metrics/chart.svg", s.handleMetricsChart)
	s.mux.HandleFunc("/adr/graph.svg", s.handleADRGraph)
	s.mux.HandleFunc("/style.css", s.handleCSS)

	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) loadData() (*projectData, error) {
	l, err := ledger.Load(filepath.Join(s.root, s.cfg.SpecDir))
	if err != nil {
		return nil, err
	}

	scanCfg := scanner.Config{TestPatterns: s.cfg.TestPatterns}
	links, err := scanner.CollectTestLinks(s.root, scanCfg)
	if err != nil {
		return nil, err
	}

	violations := checker.Check(l, checker.Options{Root: s.root, Links: links})

	adrs, _ := adr.LoadDir(filepath.Join(s.root, s.cfg.ADRDir))
	edges := adr.BuildGraph(adrs)

	prog, _ := progress.LoadFromWorkDir(filepath.Join(s.root, s.cfg.WorkDir))

	testedSet := map[string]bool{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			testedSet[id] = true
		}
	}

	specsByReq := map[string][]model.Spec{}
	for _, sp := range l.Specs {
		for _, r := range sp.Requirements {
			specsByReq[r] = append(specsByReq[r], sp)
		}
	}

	reqMap := map[string]model.Requirement{}
	for _, r := range l.Requirements {
		reqMap[r.ID] = r
	}
	specMap := map[string]model.Spec{}
	for _, sp := range l.Specs {
		specMap[sp.ID] = sp
	}

	return &projectData{
		Ledger:     l,
		Links:      links,
		Violations: violations,
		ADRs:       adrs,
		ADREdges:   edges,
		Progress:   prog,
		TestedSet:  testedSet,
		SpecsByReq: specsByReq,
		ReqMap:     reqMap,
		SpecMap:    specMap,
	}, nil
}

func (s *Server) respondJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func (s *Server) renderTemplate(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func isJSON(r *http.Request) bool {
	return r.URL.Query().Get("format") == "json"
}
