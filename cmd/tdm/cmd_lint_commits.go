package main

// Implements: SPEC-042

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/mafron/tdm/internal/commitlint"
)

func cmdLintCommits(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lint-commits", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	revRange := fs.String("range", "main..HEAD", "git revision range to lint")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-commits: %v\n", err)
		return exitError
	}

	if cfg.CommitTrailerPattern == "" {
		_, _ = fmt.Fprintln(out, "tdm lint-commits SKIP (commit_trailer_pattern not configured)")
		return exitOK
	}

	commits, err := gitCommits(rootDir, *revRange)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-commits: %v\n", err)
		return exitError
	}

	violations, err := commitlint.Lint(commits, cfg.CommitTrailerPattern, loadWorks(rootDir, cfg))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-commits: %v\n", err)
		return exitError
	}

	if len(violations) == 0 {
		_, _ = fmt.Fprintf(out, "tdm lint-commits OK (%d commits)\n", len(commits))
		return exitOK
	}
	for _, v := range violations {
		_, _ = fmt.Fprintln(out, v)
	}
	_, _ = fmt.Fprintf(out, "tdm lint-commits FAILED: %d violation(s)\n", len(violations))
	return exitViolations
}

// gitCommits は指定 range の非マージコミット (hash, subject) を取得する。
func gitCommits(rootDir, revRange string) ([]commitlint.Commit, error) {
	cmd := exec.Command("git", "log", "--no-merges", "--format=%H%x00%s", revRange) // #nosec G204 -- fixed binary, range comes from the user's own flag
	cmd.Dir = rootDir
	data, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("git log %s: %s", revRange, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("git log %s: %w", revRange, err)
	}

	var commits []commitlint.Commit
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if line == "" {
			continue
		}
		hash, subject, ok := strings.Cut(line, "\x00")
		if !ok {
			continue
		}
		commits = append(commits, commitlint.Commit{Hash: hash, Subject: subject})
	}
	return commits, nil
}
