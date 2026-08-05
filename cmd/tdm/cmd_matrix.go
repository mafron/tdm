package main

// Implements: DES-006, SPEC-062, DES-025

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
	"github.com/mafron/tdm/internal/textutil"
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

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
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

	implLinks, _, err := scanner.CollectImplLinks(rootDir, scanCfg)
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
	implSet := map[string]bool{}
	for _, link := range implLinks {
		for _, id := range link.SpecIDs {
			implSet[id] = true
		}
	}

	specsByReq := map[string][]model.Spec{}
	for _, s := range l.Specs {
		for _, r := range s.Requirements {
			specsByReq[r] = append(specsByReq[r], s)
		}
	}

	designsBySpec := map[string][]model.Design{}
	for _, d := range l.Designs {
		designsBySpec[d.Spec] = append(designsBySpec[d.Spec], d)
	}

	_, _ = fmt.Fprintln(out, "=== Traceability Matrix ===")
	_, _ = fmt.Fprintln(out)

	for _, r := range l.Requirements {
		if *phase > 0 && r.Phase != *phase {
			continue
		}
		if r.Status != "active" && r.Status != "planned" {
			continue
		}

		specs := specsByReq[r.ID]
		if *untested {
			hasUntested := false
			for _, s := range specs {
				if s.Verify == "test" && !testedSet[s.ID] && !testedViaDesigns(designsBySpec[s.ID], testedSet) {
					hasUntested = true
					break
				}
			}
			if !hasUntested {
				continue
			}
		}

		tag := ""
		if r.Status == "planned" {
			tag = "[planned]  "
		}
		_, _ = fmt.Fprintf(out, "%s  (phase %d)  %s%s\n", r.ID, r.Phase, tag, r.Title)
		// spec を持たない planned はバックログの正常状態なので警告しない (ADR-0023)。
		if len(specs) == 0 && r.Status == "active" {
			_, _ = fmt.Fprintln(out, "  [!] NO SPECS")
		}
		for _, s := range specs {
			mark := matrixMark(s, testedSet, designsBySpec[s.ID])
			_, _ = fmt.Fprintf(out, "  %s %s  %s\n", mark, s.ID, truncate(s.Title, 60))
			for _, d := range designsBySpec[s.ID] {
				_, _ = fmt.Fprintf(out, "    %s %s  %s\n", desMark(d, testedSet, implSet), d.ID, truncate(d.Title, 56))
			}
		}
		_, _ = fmt.Fprintln(out)
	}

	return exitOK
}

func matrixMark(s model.Spec, testedSet map[string]bool, designs []model.Design) string {
	if s.Status == "planned" {
		return "[..]"
	}
	if s.Verify == "manual" {
		return "[M+]"
	}
	if testedSet[s.ID] || testedViaDesigns(designs, testedSet) {
		return "[++]"
	}
	return "[!?]"
}

// testedViaDesigns は分解済み SPEC の充足判定 (checker の untested-spec と同じ扱い):
// verify=test の全 DES がテスト済みなら真。
func testedViaDesigns(designs []model.Design, testedSet map[string]bool) bool {
	if len(designs) == 0 {
		return false
	}
	for _, d := range designs {
		if d.Verify == "test" && !testedSet[d.ID] {
			return false
		}
	}
	return true
}

func desMark(d model.Design, testedSet, implSet map[string]bool) string {
	if d.Status == "planned" {
		return "[..]"
	}
	implMark := " "
	if implSet[d.ID] {
		implMark = "+"
	}
	testMark := " "
	switch {
	case d.Verify == "manual":
		testMark = "M"
	case testedSet[d.ID]:
		testMark = "T"
	}
	return "[" + implMark + testMark + "]"
}

func truncate(s string, n int) string {
	return textutil.Truncate(strings.ReplaceAll(s, "\n", " "), n)
}
