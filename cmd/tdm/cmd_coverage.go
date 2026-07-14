package main

// Implements: DES-019, SPEC-046, SPEC-048

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/coverage"
	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdCoverage(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("coverage", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	profile := fs.String("profile", "", "go test coverprofile file")
	gate := fs.Bool("gate", false, "fail if any package is below its configured floor")
	byDesign := fs.Bool("by-design", false, "aggregate per ledger entry via Implements directives")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if *profile == "" {
		_, _ = fmt.Fprintln(errOut, "tdm coverage: --profile is required")
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm coverage: %v\n", err)
		return exitError
	}

	if *byDesign {
		return coverageByDesign(rootDir, cfg, *profile, *gate, out, errOut)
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
	// A floor configured for a package that emits no coverage would be
	// silently ignored — the ratchet iterates the profile — so an orphaned
	// floor fails the gate (SPEC-060).
	unmatched := coverage.UnmatchedFloors(pkgs, cfg.CoverageFloors)
	for _, key := range unmatched {
		_, _ = fmt.Fprintf(out, "coverage gate: floor set for %q but no package matched it\n", key)
	}
	if !ok || len(unmatched) > 0 {
		if failed > 0 {
			_, _ = fmt.Fprintf(out, "tdm coverage FAILED: %d package(s) below floor\n", failed)
		}
		if len(unmatched) > 0 {
			_, _ = fmt.Fprintf(out, "tdm coverage FAILED: %d configured floor(s) matched no package\n", len(unmatched))
		}
		return exitViolations
	}
	_, _ = fmt.Fprintf(out, "tdm coverage OK (%d packages)\n", len(results))
	return exitOK
}

// coverageByDesign は Implements 紐づけ経由で台帳エントリ単位のカバレッジを表示する。
// gate 指定時は ADR-0012 の floor (完全一致 override 付き) と比較する。
func coverageByDesign(rootDir string, cfg config.Config, profile string, gate bool, out, errOut io.Writer) int {
	if gate && cfg.CoverageByDesignFloor == 0 && len(cfg.CoverageByDesignFloors) == 0 {
		_, _ = fmt.Fprintln(errOut, "tdm coverage: no by-design coverage floors configured (set coverage_by_design_floor or coverage_by_design_floors in .tdm.yaml)")
		return exitError
	}

	files, err := coverage.ParseProfileByFile(profile)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm coverage: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	implLinks, _, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm coverage: %v\n", err)
		return exitError
	}
	links := map[string][]string{}
	for _, link := range implLinks {
		links[link.File] = append(links[link.File], link.SpecIDs...)
	}

	ids := coverage.ByID(files, links)
	if len(ids) == 0 {
		_, _ = fmt.Fprintln(out, "tdm coverage: no Implements-linked coverage found")
		return exitOK
	}

	// タイトルは台帳から best-effort で引く (読めなくても表は出す)。
	titles := map[string]string{}
	if l, lerr := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir)); lerr == nil {
		for _, s := range l.Specs {
			titles[s.ID] = s.Title
		}
		for _, d := range l.Designs {
			titles[d.ID] = d.Title
		}
	}

	if !gate {
		for _, c := range ids {
			_, _ = fmt.Fprintf(out, "%6.1f%%  %-10s %3d file(s)  %s\n", c.Percent(), c.ID, c.Files, titles[c.ID])
		}
		return exitOK
	}

	results, ok := coverage.GateByID(ids, cfg.CoverageByDesignFloor, cfg.CoverageByDesignFloors)
	failed := 0
	for _, r := range results {
		mark := "ok  "
		if !r.Pass {
			mark = "LOW "
			failed++
		}
		_, _ = fmt.Fprintf(out, "%s %6.1f%%  (floor %.0f%%)  %-10s %s\n", mark, r.Percent(), r.Floor, r.ID, titles[r.ID])
	}
	// A by-design floor keyed to a ledger entry with no linked coverage would
	// be silently ignored, so an orphaned floor fails the gate (SPEC-060).
	unmatched := coverage.UnmatchedFloorsByID(ids, cfg.CoverageByDesignFloors)
	for _, key := range unmatched {
		_, _ = fmt.Fprintf(out, "coverage gate: floor set for %q but no ledger entry matched it\n", key)
	}
	if !ok || len(unmatched) > 0 {
		if failed > 0 {
			_, _ = fmt.Fprintf(out, "tdm coverage FAILED: %d ledger entry(ies) below floor\n", failed)
		}
		if len(unmatched) > 0 {
			_, _ = fmt.Fprintf(out, "tdm coverage FAILED: %d configured floor(s) matched no ledger entry\n", len(unmatched))
		}
		return exitViolations
	}
	_, _ = fmt.Fprintf(out, "tdm coverage OK (%d ledger entries)\n", len(results))
	return exitOK
}
