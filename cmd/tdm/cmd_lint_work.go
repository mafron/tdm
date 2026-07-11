package main

// Implements: SPEC-020

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mafron/tdm/internal/worklint"
)

func cmdLintWork(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lint-work", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-work: %v\n", err)
		return exitError
	}

	workDir := filepath.Join(rootDir, cfg.WorkDir)

	var violations []worklint.Violation
	if name := fs.Arg(0); name != "" {
		violations, err = worklint.LintWork(workDir, name)
	} else {
		violations, err = worklint.LintWorkDir(workDir)
	}
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-work: %v\n", err)
		return exitError
	}

	if len(violations) == 0 {
		_, _ = fmt.Fprintln(out, "tdm lint-work OK")
		return exitOK
	}

	for _, v := range violations {
		_, _ = fmt.Fprintln(out, v)
	}
	_, _ = fmt.Fprintf(out, "tdm lint-work FAILED: %d violation(s)\n", len(violations))
	return exitViolations
}
