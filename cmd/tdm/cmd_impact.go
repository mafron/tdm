package main

// Implements: DES-003, SPEC-064

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/impact"
	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdImpact(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("impact", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	file := fs.Arg(0)
	if file == "" {
		_, _ = fmt.Fprintln(errOut, "tdm impact: file path required")
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	absFile, _ := filepath.Abs(file)
	relFile, _ := filepath.Rel(rootDir, absFile)
	if relFile == ".." || strings.HasPrefix(relFile, ".."+string(filepath.Separator)) {
		_, _ = fmt.Fprintf(errOut, "tdm impact: %s: file is outside the repository root\n", file)
		return exitError
	}

	relLinks := make([]model.TestLink, len(links))
	for i, link := range links {
		rel, _ := filepath.Rel(rootDir, link.File)
		relLinks[i] = model.TestLink{File: rel, Func: link.Func, SpecIDs: link.SpecIDs}
	}

	result := impact.Analyze(relFile, relLinks, l)

	if len(result.Specs) == 0 {
		_, _ = fmt.Fprintf(out, "No specs affected by %s\n", relFile)
		return exitOK
	}

	_, _ = fmt.Fprintf(out, "=== Impact Analysis: %s ===\n\n", relFile)
	for _, s := range result.Specs {
		_, _ = fmt.Fprintf(out, "%s  [%s/%s]  %s\n", s.ID, s.Status, s.Verify, s.Title)
	}

	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintln(out, "Affected requirements:")
	for _, r := range result.Reqs {
		_, _ = fmt.Fprintf(out, "  %s  %s\n", r.ID, r.Title)
	}

	_, _ = fmt.Fprintf(out, "\nSummary: %d specs, %d requirements affected\n",
		len(result.Specs), len(result.Reqs))

	return exitOK
}
