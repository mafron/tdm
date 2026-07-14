package main

// Implements: DES-009

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/mafron/tdm/internal/checker"
	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/scanner"
	"github.com/mafron/tdm/internal/snapshot"
)

func cmdSnapshot(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	file := fs.String("file", "", "output file (default: docs/tdm-metrics.jsonl)")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}
	implLinks, sourceFiles, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}

	opts, err := checker.BuildOptions(rootDir, cfg, false, links, implLinks, sourceFiles)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}
	violations := checker.Check(l, opts)

	s := snapshot.Collect(l, links, violations)
	s.Timestamp = time.Now().UTC().Format(time.RFC3339)

	outPath := *file
	if outPath == "" {
		outPath = filepath.Join(rootDir, "docs", "tdm-metrics.jsonl")
	}

	if err := snapshot.Append(outPath, s); err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm snapshot: %v\n", err)
		return exitError
	}

	_, _ = fmt.Fprintf(out, "Snapshot saved to %s\n", outPath)
	_, _ = fmt.Fprintf(out, "  Requirements: %d active, %d covered\n", s.ActiveReqCount, s.CoveredReqs)
	_, _ = fmt.Fprintf(out, "  Specs: %d total, %d implemented\n", s.SpecCount, s.ImplSpecs)
	if s.DesignCount > 0 {
		_, _ = fmt.Fprintf(out, "  Designs: %d total, %d implemented, %d/%d tested\n",
			s.DesignCount, s.ImplDesigns, s.TestedDesigns, s.TestableDesigns)
	}
	_, _ = fmt.Fprintf(out, "  Test coverage: %d/%d testable specs\n", s.TestedSpecs, s.TestableSpecs)
	_, _ = fmt.Fprintf(out, "  Violations: %d\n", s.ViolationCount)

	return exitOK
}
