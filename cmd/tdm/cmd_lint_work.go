package main

// Implements: DES-005

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/ledger"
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

	// 台帳と ADR は参照検証用に best-effort で読む。読めなければ
	// 形式チェックのみになる (実因は check / lint-adr が報告する)。
	var ctx worklint.Context
	if l, lerr := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir)); lerr == nil {
		ctx.Ledger = l
	}
	if adrs, aerr := adr.LoadDir(filepath.Join(rootDir, cfg.ADRDir)); aerr == nil {
		ctx.ADRs = adrs
	}

	var violations []worklint.Violation
	if name := fs.Arg(0); name != "" {
		violations, err = worklint.LintWork(workDir, name, ctx)
	} else {
		violations, err = worklint.LintWorkDir(workDir, ctx)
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
