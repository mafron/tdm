package main

// Implements: SPEC-050

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mafron/tdm/internal/mutation"
)

// cmdMutationDiff は gremlins レポートを accepted-mutant baseline と突合し、
// baseline に無い lived mutant のみ fail にする (ADR-0014)。
func cmdMutationDiff(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("mutation-diff", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm mutation-diff: %v\n", err)
		return exitError
	}

	if cfg.MutationBaseline == "" {
		_, _ = fmt.Fprintln(out, "tdm mutation-diff SKIP (mutation_baseline not configured)")
		return exitOK
	}

	var report io.Reader = os.Stdin
	if fs.NArg() > 0 {
		f, err := os.Open(fs.Arg(0)) // #nosec G304
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "tdm mutation-diff: %v\n", err)
			return exitError
		}
		defer func() { _ = f.Close() }()
		report = f
	}

	lived, err := mutation.ParseReport(report)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm mutation-diff: %v\n", err)
		return exitError
	}
	base, err := mutation.LoadBaseline(filepath.Join(rootDir, cfg.MutationBaseline))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm mutation-diff: %v\n", err)
		return exitError
	}

	d := mutation.Diff(lived, base)
	for _, m := range d.New {
		_, _ = fmt.Fprintf(out, "NEW   %s (not in baseline)\n", m)
	}
	for _, m := range d.Known {
		_, _ = fmt.Fprintf(out, "known %s (accepted)\n", m)
	}
	for _, e := range d.Stale {
		_, _ = fmt.Fprintf(out, "stale %s at %s:%d (not in this report)\n", e.Type, e.File, e.Line)
	}
	if len(d.New) > 0 {
		_, _ = fmt.Fprintf(out, "tdm mutation-diff FAILED: %d new lived mutant(s)\n", len(d.New))
		return exitViolations
	}
	_, _ = fmt.Fprintf(out, "tdm mutation-diff OK (%d lived, all accepted)\n", len(d.Known))
	return exitOK
}
