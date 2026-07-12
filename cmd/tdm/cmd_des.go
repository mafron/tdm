package main

// Implements: DES-018

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdDes(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("des", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm des: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm des: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm des: %v\n", err)
		return exitError
	}
	implLinks, _, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm des: %v\n", err)
		return exitError
	}

	linksByID := map[string][]model.TestLink{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			linksByID[id] = append(linksByID[id], link)
		}
	}
	implByID := map[string][]model.ImplLink{}
	for _, link := range implLinks {
		for _, id := range link.SpecIDs {
			implByID[id] = append(implByID[id], link)
		}
	}

	desID := fs.Arg(0)
	if desID == "" {
		return cmdDesList(l, linksByID, out)
	}

	var des *model.Design
	for i := range l.Designs {
		if l.Designs[i].ID == desID {
			des = &l.Designs[i]
			break
		}
	}
	if des == nil {
		_, _ = fmt.Fprintf(errOut, "tdm des: %s not found\n", desID)
		return exitError
	}

	specTitle := "(not found)"
	for _, s := range l.Specs {
		if s.ID == des.Spec {
			specTitle = s.Title
			break
		}
	}

	_, _ = fmt.Fprintf(out, "=== %s ===\n", des.ID)
	_, _ = fmt.Fprintf(out, "Title:    %s\n", des.Title)
	_, _ = fmt.Fprintf(out, "Spec:     %s  %s\n", des.Spec, specTitle)
	_, _ = fmt.Fprintf(out, "Status:   %s\n", des.Status)
	_, _ = fmt.Fprintf(out, "Verify:   %s\n", des.Verify)
	_, _ = fmt.Fprintln(out)

	if len(des.DesignRef) > 0 {
		_, _ = fmt.Fprintln(out, "Design references:")
		for _, ref := range des.DesignRef {
			_, _ = fmt.Fprintf(out, "  %s\n", ref)
		}
		_, _ = fmt.Fprintln(out)
	}

	if impls := implByID[des.ID]; len(impls) > 0 {
		_, _ = fmt.Fprintln(out, "Implementing files:")
		for _, il := range impls {
			_, _ = fmt.Fprintf(out, "  %s\n", il.File)
		}
		_, _ = fmt.Fprintln(out)
	}

	if testLinks := linksByID[des.ID]; len(testLinks) > 0 {
		_, _ = fmt.Fprintln(out, "Tests:")
		for _, tl := range testLinks {
			_, _ = fmt.Fprintf(out, "  %s  %s\n", tl.Func, tl.File)
		}
	}

	return exitOK
}

func cmdDesList(l *model.Ledger, linksByID map[string][]model.TestLink, out io.Writer) int {
	for _, d := range l.Designs {
		statusMark := " "
		if d.Status == "implemented" {
			statusMark = "+"
		}
		testMark := " "
		if len(linksByID[d.ID]) > 0 {
			testMark = "T"
		} else if d.Verify == "manual" {
			testMark = "M"
		}
		_, _ = fmt.Fprintf(out, "[%s%s] %s  %s  (%s)\n", statusMark, testMark, d.ID, d.Title, d.Spec)
	}
	return exitOK
}
