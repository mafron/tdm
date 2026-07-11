package main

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
		fmt.Fprintf(errOut, "tdm spec: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.SpecDir))
	if err != nil {
		fmt.Fprintf(errOut, "tdm spec: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		fmt.Fprintf(errOut, "tdm spec: %v\n", err)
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
		fmt.Fprintf(errOut, "tdm spec: %s not found\n", specID)
		return exitError
	}

	fmt.Fprintf(out, "=== %s ===\n", spec.ID)
	fmt.Fprintf(out, "Title:    %s\n", spec.Title)
	fmt.Fprintf(out, "Status:   %s\n", spec.Status)
	fmt.Fprintf(out, "Verify:   %s\n", spec.Verify)
	fmt.Fprintln(out)

	if len(spec.Requirements) > 0 {
		fmt.Fprintln(out, "Requirements:")
		for _, rid := range spec.Requirements {
			if r, ok := reqMap[rid]; ok {
				fmt.Fprintf(out, "  %s  %s\n", r.ID, r.Title)
			} else {
				fmt.Fprintf(out, "  %s  (not found)\n", rid)
			}
		}
		fmt.Fprintln(out)
	}

	if len(spec.DesignRef) > 0 {
		fmt.Fprintln(out, "Design references:")
		for _, ref := range spec.DesignRef {
			fmt.Fprintf(out, "  %s\n", ref)
		}
		fmt.Fprintln(out)
	}

	testLinks := linksBySpec[spec.ID]
	if len(testLinks) > 0 {
		fmt.Fprintln(out, "Tests:")
		for _, tl := range testLinks {
			fmt.Fprintf(out, "  %s  %s\n", tl.Func, tl.File)
		}
		fmt.Fprintln(out)
	}

	if spec.ManualProcedure != "" {
		fmt.Fprintln(out, "Manual procedure:")
		for _, line := range strings.Split(spec.ManualProcedure, "\n") {
			fmt.Fprintf(out, "  %s\n", line)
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
		fmt.Fprintf(out, "[%s%s] %s  %s\n", statusMark, testMark, s.ID, s.Title)
	}
	return exitOK
}
