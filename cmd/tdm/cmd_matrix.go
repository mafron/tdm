package main

// Implements: SPEC-020

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdMatrix(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("matrix", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	phase := fs.Int("phase", 0, "filter by phase (0 = all)")
	untested := fs.Bool("untested", false, "show only specs without tests")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm matrix: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.SpecDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm matrix: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm matrix: %v\n", err)
		return exitError
	}

	testedSet := map[string]bool{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			testedSet[id] = true
		}
	}

	specsByReq := map[string][]model.Spec{}
	for _, s := range l.Specs {
		for _, r := range s.Requirements {
			specsByReq[r] = append(specsByReq[r], s)
		}
	}

	_, _ = fmt.Fprintln(out, "=== Traceability Matrix ===")
	_, _ = fmt.Fprintln(out)

	for _, r := range l.Requirements {
		if *phase > 0 && r.Phase != *phase {
			continue
		}
		if r.Status != "active" {
			continue
		}

		specs := specsByReq[r.ID]
		if *untested {
			hasUntested := false
			for _, s := range specs {
				if s.Verify == "test" && !testedSet[s.ID] {
					hasUntested = true
					break
				}
			}
			if !hasUntested {
				continue
			}
		}

		_, _ = fmt.Fprintf(out, "%s  (phase %d)  %s\n", r.ID, r.Phase, r.Title)
		if len(specs) == 0 {
			_, _ = fmt.Fprintln(out, "  [!] NO SPECS")
		}
		for _, s := range specs {
			mark := matrixMark(s, testedSet)
			_, _ = fmt.Fprintf(out, "  %s %s  %s\n", mark, s.ID, truncate(s.Title, 60))
		}
		_, _ = fmt.Fprintln(out)
	}

	return exitOK
}

func matrixMark(s model.Spec, testedSet map[string]bool) string {
	if s.Status == "planned" {
		return "[..]"
	}
	if s.Verify == "manual" {
		return "[M+]"
	}
	if testedSet[s.ID] {
		return "[++]"
	}
	return "[!?]"
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
