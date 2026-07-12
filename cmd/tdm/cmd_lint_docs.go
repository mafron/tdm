package main

// Implements: SPEC-049

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mafron/tdm/internal/doclint"
)

// cmdLintDocs は cli_reference_docs の各文書をコマンド registry と突合する。
func cmdLintDocs(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lint-docs", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-docs: %v\n", err)
		return exitError
	}

	if len(cfg.CLIReferenceDocs) == 0 {
		_, _ = fmt.Fprintln(out, "tdm lint-docs SKIP (cli_reference_docs not configured)")
		return exitOK
	}

	commands := visibleCommandNames()
	var violations []doclint.Violation
	for _, rel := range cfg.CLIReferenceDocs {
		data, err := os.ReadFile(filepath.Join(rootDir, rel)) // #nosec G304
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "tdm lint-docs: %v\n", err)
			return exitError
		}
		violations = append(violations, doclint.Lint(commands, rel, data)...)
	}

	if len(violations) == 0 {
		_, _ = fmt.Fprintf(out, "tdm lint-docs OK (%d files)\n", len(cfg.CLIReferenceDocs))
		return exitOK
	}
	for _, v := range violations {
		_, _ = fmt.Fprintln(out, v)
	}
	_, _ = fmt.Fprintf(out, "tdm lint-docs FAILED: %d violation(s)\n", len(violations))
	return exitViolations
}
