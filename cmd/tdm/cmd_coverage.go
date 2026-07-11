package main

// Implements: DES-019

import (
	"flag"
	"fmt"
	"io"

	"github.com/mafron/tdm/internal/coverage"
)

func cmdCoverage(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("coverage", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	profile := fs.String("profile", "", "go test coverprofile file")
	gate := fs.Bool("gate", false, "fail if any package is below its configured floor")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if *profile == "" {
		_, _ = fmt.Fprintln(errOut, "tdm coverage: --profile is required")
		return exitError
	}

	_, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm coverage: %v\n", err)
		return exitError
	}

	pkgs, err := coverage.ParseProfile(*profile)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm coverage: %v\n", err)
		return exitError
	}

	if !*gate {
		for _, p := range pkgs {
			_, _ = fmt.Fprintf(out, "%6.1f%%  %s\n", p.Percent(), p.Package)
		}
		return exitOK
	}

	if cfg.CoverageDefaultFloor == 0 && len(cfg.CoverageFloors) == 0 {
		_, _ = fmt.Fprintln(errOut, "tdm coverage: no coverage floors configured (set coverage_default_floor or coverage_floors in .tdm.yaml)")
		return exitError
	}

	results, ok := coverage.Gate(pkgs, cfg.CoverageDefaultFloor, cfg.CoverageFloors)
	failed := 0
	for _, r := range results {
		mark := "ok  "
		if !r.Pass {
			mark = "LOW "
			failed++
		}
		_, _ = fmt.Fprintf(out, "%s %6.1f%%  (floor %.0f%%)  %s\n", mark, r.Percent(), r.Floor, r.Package)
	}
	if !ok {
		_, _ = fmt.Fprintf(out, "tdm coverage FAILED: %d package(s) below floor\n", failed)
		return exitViolations
	}
	_, _ = fmt.Fprintf(out, "tdm coverage OK (%d packages)\n", len(results))
	return exitOK
}
