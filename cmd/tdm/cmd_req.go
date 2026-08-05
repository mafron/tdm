package main

// Implements: DES-007, SPEC-056, DES-025

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdReq(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("req", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	phase := fs.Int("phase", 0, "filter by phase (0 = all)")
	status := fs.String("status", "", "filter by status (planned|active|deferred|dropped)")
	uncovered := fs.Bool("uncovered", false, "show only uncovered requirements")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	query := strings.Join(fs.Args(), " ")

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm req: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm req: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm req: %v\n", err)
		return exitError
	}

	specsByReq := map[string][]model.Spec{}
	for _, s := range l.Specs {
		for _, r := range s.Requirements {
			specsByReq[r] = append(specsByReq[r], s)
		}
	}

	testedSet := map[string]bool{}
	linksBySpec := map[string][]model.TestLink{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			testedSet[id] = true
			linksBySpec[id] = append(linksBySpec[id], link)
		}
	}

	// 位置引数が要求 ID そのものなら詳細を出す。tdm spec / tdm des と対の表示 (SPEC-056)。
	for _, r := range l.Requirements {
		if r.ID == query {
			return reqDetail(out, refs.NewResolver(rootDir), r, specsByReq[r.ID], linksBySpec)
		}
	}

	for _, r := range l.Requirements {
		if *phase > 0 && r.Phase != *phase {
			continue
		}
		if *status != "" && r.Status != *status {
			continue
		}
		specs := specsByReq[r.ID]
		if *uncovered && len(specs) > 0 {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(r.ID+" "+r.Title), strings.ToLower(query)) {
			continue
		}

		implCount := 0
		testCount := 0
		for _, s := range specs {
			if s.Status == "implemented" {
				implCount++
			}
			if testedSet[s.ID] {
				testCount++
			}
		}

		statusBadge := fmtStatus(r.Status)
		_, _ = fmt.Fprintf(out, "%s  %s  phase:%d  specs:%d (impl:%d test:%d)\n",
			r.ID, statusBadge, r.Phase, len(specs), implCount, testCount)
		_, _ = fmt.Fprintf(out, "  %s\n", r.Title)
	}

	return exitOK
}

func fmtStatus(s string) string {
	switch s {
	case "planned":
		return "[planned] "
	case "active":
		return "[active]  "
	case "deferred":
		return "[deferred]"
	case "dropped":
		return "[dropped] "
	default:
		return "[" + s + "]"
	}
}
