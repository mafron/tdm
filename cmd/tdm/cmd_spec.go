package main

// Implements: DES-010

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

func cmdSpec(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("spec", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm spec: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm spec: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm spec: %v\n", err)
		return exitError
	}

	linksBySpec := map[string][]model.TestLink{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			linksBySpec[id] = append(linksBySpec[id], link)
		}
	}

	reqMap := map[string]model.Requirement{}
	for _, r := range l.Requirements {
		reqMap[r.ID] = r
	}

	specID := fs.Arg(0)
	if specID == "" {
		return cmdSpecList(l, linksBySpec, out)
	}

	var spec *model.Spec
	for i := range l.Specs {
		if l.Specs[i].ID == specID {
			spec = &l.Specs[i]
			break
		}
	}
	if spec == nil {
		_, _ = fmt.Fprintf(errOut, "tdm spec: %s not found\n", specID)
		return exitError
	}

	_, _ = fmt.Fprintf(out, "=== %s ===\n", spec.ID)
	_, _ = fmt.Fprintf(out, "Title:    %s\n", spec.Title)
	_, _ = fmt.Fprintf(out, "Status:   %s\n", spec.Status)
	_, _ = fmt.Fprintf(out, "Verify:   %s\n", spec.Verify)
	_, _ = fmt.Fprintln(out)

	if len(spec.Requirements) > 0 {
		_, _ = fmt.Fprintln(out, "Requirements:")
		for _, rid := range spec.Requirements {
			if r, ok := reqMap[rid]; ok {
				_, _ = fmt.Fprintf(out, "  %s  %s\n", r.ID, r.Title)
			} else {
				_, _ = fmt.Fprintf(out, "  %s  (not found)\n", rid)
			}
		}
		_, _ = fmt.Fprintln(out)
	}

	if len(spec.DesignRef) > 0 {
		_, _ = fmt.Fprintln(out, "Design references:")
		for _, ref := range spec.DesignRef {
			_, _ = fmt.Fprintf(out, "  %s\n", ref)
		}
		_, _ = fmt.Fprintln(out)
	}

	var designs []model.Design
	for _, d := range l.Designs {
		if d.Spec == spec.ID {
			designs = append(designs, d)
		}
	}
	if len(designs) > 0 {
		_, _ = fmt.Fprintln(out, "Designs:")
		for _, d := range designs {
			statusMark := " "
			if d.Status == "implemented" {
				statusMark = "+"
			}
			testMark := " "
			if len(linksBySpec[d.ID]) > 0 {
				testMark = "T"
			} else if d.Verify == "manual" {
				testMark = "M"
			}
			_, _ = fmt.Fprintf(out, "  [%s%s] %s  %s\n", statusMark, testMark, d.ID, d.Title)
		}
		_, _ = fmt.Fprintln(out)
	}

	testLinks := linksBySpec[spec.ID]
	if len(testLinks) > 0 {
		_, _ = fmt.Fprintln(out, "Tests:")
		for _, tl := range testLinks {
			_, _ = fmt.Fprintf(out, "  %s  %s\n", tl.Func, tl.File)
		}
		_, _ = fmt.Fprintln(out)
	}

	if spec.ManualProcedure != "" {
		_, _ = fmt.Fprintln(out, "Manual procedure:")
		for _, line := range strings.Split(spec.ManualProcedure, "\n") {
			_, _ = fmt.Fprintf(out, "  %s\n", line)
		}
	}

	return exitOK
}

func cmdSpecList(l *model.Ledger, linksBySpec map[string][]model.TestLink, out io.Writer) int {
	for _, s := range l.Specs {
		statusMark := " "
		if s.Status == "implemented" {
			statusMark = "+"
		}
		testMark := " "
		if len(linksBySpec[s.ID]) > 0 {
			testMark = "T"
		} else if s.Verify == "manual" {
			testMark = "M"
		}
		_, _ = fmt.Fprintf(out, "[%s%s] %s  %s\n", statusMark, testMark, s.ID, s.Title)
	}
	return exitOK
}
