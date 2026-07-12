// tdm は REQ/SPEC/DES と実装・テストのトレーサビリティを管理する CLI。
package main

// Implements: DES-001, SPEC-025

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/adrlint"
	"github.com/mafron/tdm/internal/checker"
	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
	"github.com/mafron/tdm/internal/work"
)

var version = "dev"

const (
	exitOK         = 0
	exitViolations = 1
	exitError      = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		return cmdDashboard(out, errOut)
	}
	switch args[0] {
	case "check":
		return cmdCheck(args[1:], out, errOut)
	case "lint-adr":
		return cmdLintADR(args[1:], out, errOut)
	case "json":
		return cmdJSON(args[1:], out, errOut)
	case "req":
		return cmdReq(args[1:], out, errOut)
	case "spec":
		return cmdSpec(args[1:], out, errOut)
	case "des":
		return cmdDes(args[1:], out, errOut)
	case "coverage":
		return cmdCoverage(args[1:], out, errOut)
	case "adr":
		return cmdADR(args[1:], out, errOut)
	case "matrix":
		return cmdMatrix(args[1:], out, errOut)
	case "work":
		return cmdWork(args[1:], out, errOut)
	case "impact":
		return cmdImpact(args[1:], out, errOut)
	case "snapshot":
		return cmdSnapshot(args[1:], out, errOut)
	case "lint-work":
		return cmdLintWork(args[1:], out, errOut)
	case "lint-commits":
		return cmdLintCommits(args[1:], out, errOut)
	case "init":
		return cmdInit(args[1:], out, errOut)
	case "serve":
		return cmdServe(args[1:], out, errOut)
	case "version":
		_, _ = fmt.Fprintf(out, "tdm %s\n", version)
		return exitOK
	case "help", "-h", "--help":
		printUsage(out)
		return exitOK
	default:
		_, _ = fmt.Fprintf(errOut, "tdm: unknown command %q\n", args[0])
		printUsage(errOut)
		return exitError
	}
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, `Usage: tdm <command> [options]

Commands:
  (no command)   Dashboard (project health summary)
  check          Run traceability checks
  lint-adr       Validate ADR format
  req            Browse/filter requirements
  spec [ID]      List specs or show detail
  des [ID]       List designs or show detail
  adr [N]        List ADRs, show detail, or --graph
  matrix         Traceability matrix (REQ x SPEC x Test)
  work [NAME]    Work package list or detail
  impact FILE    Change impact analysis
  snapshot       Save metrics snapshot to JSONL
  coverage       Report cover profile per package (--gate floors, --by-design per ledger entry)
  lint-work      Validate work package structure
  lint-commits   Validate commit trailers (--range REV..REV)
  init           Initialize TDM in current project
  serve          Start web server (--port PORT)
  json           Dump all project data as JSON
  version        Show version
  help           Show this help`)
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".tdm.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	wd, _ := os.Getwd()
	return wd, nil
}

func cmdCheck(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	strict := fs.Bool("strict", false, "apply untested-spec to planned specs too")
	root := fs.String("root", "", "repository root (auto-detected if omitted)")
	ledgerDir := fs.String("ledger-dir", "", "ledger directory (default: from .tdm.yaml or docs/ledger)")
	specDir := fs.String("spec-dir", "", "deprecated alias for --ledger-dir")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm check: %v\n", err)
		return exitError
	}
	sd := cfg.LedgerDir
	if *specDir != "" {
		sd = *specDir
	}
	if *ledgerDir != "" {
		sd = *ledgerDir
	}

	l, err := ledger.Load(filepath.Join(rootDir, sd))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm check: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm check: %v\n", err)
		return exitError
	}
	implLinks, sourceFiles, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm check: %v\n", err)
		return exitError
	}

	violations := checker.Check(l, checker.Options{
		Strict:      *strict,
		Root:        rootDir,
		Links:       links,
		ImplLinks:   implLinks,
		SourceFiles: sourceFiles,
		ADRs:        loadADRs(rootDir, cfg),
		Works:       loadWorks(rootDir, cfg),
		HasWorkDir:  hasWorkDir(rootDir, cfg),
	})
	errors := 0
	for _, v := range violations {
		if v.Severity == model.SeverityWarning {
			_, _ = fmt.Fprintf(out, "warning: %s: %s: %s\n", v.Type, v.ID, v.Detail)
		} else {
			errors++
			_, _ = fmt.Fprintf(out, "%s: %s: %s\n", v.Type, v.ID, v.Detail)
		}
	}
	if errors == 0 {
		_, _ = fmt.Fprintf(out, "tdm check OK (%d requirements, %d specs, %d designs, %d test links, %d impl links)\n",
			len(l.Requirements), len(l.Specs), len(l.Designs), len(links), len(implLinks))
		if warnings := len(violations) - errors; warnings > 0 {
			_, _ = fmt.Fprintf(out, "%d warning(s)\n", warnings)
		}
		return exitOK
	}
	_, _ = fmt.Fprintf(out, "tdm check FAILED: %d violation(s)\n", errors)
	return exitViolations
}

// loadADRs は enforces 検証用に ADR を読み込む。ディレクトリ不在などは空扱い。
func loadADRs(rootDir string, cfg config.Config) []adr.ADR {
	adrs, err := adr.LoadDir(filepath.Join(rootDir, cfg.ADRDir))
	if err != nil {
		return nil
	}
	return adrs
}

// hasWorkDir は work dir の存在を返す (planned-without-work の有効化判定)。
func hasWorkDir(rootDir string, cfg config.Config) bool {
	if cfg.WorkDir == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(rootDir, cfg.WorkDir))
	return err == nil && info.IsDir()
}

// loadWorks は strict 免除判定用に v2 work manifest を読み込む。
// 読めない場合は空扱い (免除が効かないだけで、実因は lint-work が報告する)。
func loadWorks(rootDir string, cfg config.Config) []work.Package {
	if cfg.WorkDir == "" {
		return nil
	}
	works, err := work.LoadDir(filepath.Join(rootDir, cfg.WorkDir))
	if err != nil {
		return nil
	}
	return works
}

func cmdLintADR(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lint-adr", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	adrDir := fs.String("adr-dir", "", "ADR directory")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-adr: %v\n", err)
		return exitError
	}
	ad := cfg.ADRDir
	if *adrDir != "" {
		ad = *adrDir
	}
	dir := filepath.Join(rootDir, ad)

	allowlist, err := adrlint.LoadAllowlist(filepath.Join(dir, ".lint-allowlist"))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-adr: %v\n", err)
		return exitError
	}

	violations, err := adrlint.LintDir(dir, allowlist)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm lint-adr: %v\n", err)
		return exitError
	}

	errors := 0
	for _, v := range violations {
		_, _ = fmt.Fprintln(out, v)
		if !v.Warning {
			errors++
		}
	}
	if errors == 0 {
		_, _ = fmt.Fprintf(out, "tdm lint-adr OK (%d files checked)\n", countADRFiles(dir))
		return exitOK
	}
	_, _ = fmt.Fprintf(out, "tdm lint-adr FAILED: %d error(s)\n", errors)
	return exitViolations
}

func cmdJSON(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("json", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}
	implLinks, sourceFiles, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}

	violations := checker.Check(l, checker.Options{
		Root: rootDir, Links: links, ImplLinks: implLinks, SourceFiles: sourceFiles,
		ADRs: loadADRs(rootDir, cfg),
	})

	data := struct {
		Requirements []model.Requirement `json:"requirements"`
		Specs        []model.Spec        `json:"specs"`
		Designs      []model.Design      `json:"designs"`
		ReviewItems  []model.ReviewItem  `json:"review_items"`
		TestLinks    []model.TestLink    `json:"test_links"`
		ImplLinks    []model.ImplLink    `json:"impl_links"`
		Violations   []model.Violation   `json:"violations"`
	}{
		Requirements: l.Requirements,
		Specs:        l.Specs,
		Designs:      l.Designs,
		ReviewItems:  l.ReviewItems,
		TestLinks:    links,
		ImplLinks:    implLinks,
		Violations:   violations,
	}

	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}
	return exitOK
}

func cmdDashboard(out, errOut io.Writer) int {
	rootDir, cfg, err := resolveConfig("")
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.LedgerDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns, SourceDirs: cfg.SourceDirs}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm: %v\n", err)
		return exitError
	}
	implLinks, sourceFiles, err := scanner.CollectImplLinks(rootDir, scanCfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm: %v\n", err)
		return exitError
	}

	violations := checker.Check(l, checker.Options{
		Root: rootDir, Links: links, ImplLinks: implLinks, SourceFiles: sourceFiles,
		ADRs: loadADRs(rootDir, cfg),
	})

	activeReqs := 0
	coveredReqs := 0
	coveredSet := map[string]bool{}
	for _, s := range l.Specs {
		for _, r := range s.Requirements {
			coveredSet[r] = true
		}
	}
	for _, r := range l.Requirements {
		if r.Status == "active" {
			activeReqs++
			if coveredSet[r.ID] {
				coveredReqs++
			}
		}
	}

	implementedSpecs := 0
	testedSpecs := 0
	testableSpecs := 0
	testedSet := map[string]bool{}
	for _, link := range links {
		for _, id := range link.SpecIDs {
			testedSet[id] = true
		}
	}
	for _, s := range l.Specs {
		if s.Status == "implemented" {
			implementedSpecs++
		}
		if s.Verify == "test" {
			testableSpecs++
			if testedSet[s.ID] {
				testedSpecs++
			}
		}
	}

	_, _ = fmt.Fprintln(out, "=== TDM Project Dashboard ===")
	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintf(out, "Requirements:  %d active, %d/%d covered (%.0f%%)\n",
		activeReqs, coveredReqs, activeReqs, pct(coveredReqs, activeReqs))
	_, _ = fmt.Fprintf(out, "Specs:         %d total, %d implemented, %d planned\n",
		len(l.Specs), implementedSpecs, len(l.Specs)-implementedSpecs)
	if len(l.Designs) > 0 {
		implementedDesigns := 0
		testedDesigns := 0
		testableDesigns := 0
		for _, d := range l.Designs {
			if d.Status == "implemented" {
				implementedDesigns++
			}
			if d.Verify == "test" {
				testableDesigns++
				if testedSet[d.ID] {
					testedDesigns++
				}
			}
		}
		_, _ = fmt.Fprintf(out, "Designs:       %d total, %d implemented, %d/%d tested (%.0f%%)\n",
			len(l.Designs), implementedDesigns, testedDesigns, testableDesigns, pct(testedDesigns, testableDesigns))
	}
	_, _ = fmt.Fprintf(out, "Test coverage: %d/%d testable specs verified (%.0f%%)\n",
		testedSpecs, testableSpecs, pct(testedSpecs, testableSpecs))
	_, _ = fmt.Fprintf(out, "Test links:    %d\n", len(links))
	_, _ = fmt.Fprintf(out, "Review items:  %d\n", len(l.ReviewItems))

	if len(violations) > 0 {
		_, _ = fmt.Fprintf(out, "\nViolations:    %d\n", len(violations))
		for _, v := range violations {
			if v.Severity == model.SeverityWarning {
				_, _ = fmt.Fprintf(out, "  warning: %s: %s: %s\n", v.Type, v.ID, v.Detail)
			} else {
				_, _ = fmt.Fprintf(out, "  %s: %s: %s\n", v.Type, v.ID, v.Detail)
			}
		}
	} else {
		_, _ = fmt.Fprintln(out, "\nHealth:        OK (no violations)")
	}

	return exitOK
}

func resolveConfig(root string) (string, config.Config, error) {
	if root == "" {
		var err error
		root, err = findRoot()
		if err != nil {
			return "", config.Config{}, err
		}
	}
	cfg, err := config.Load(root)
	if err != nil {
		return "", config.Config{}, err
	}
	return root, cfg, nil
}

func pct(n, d int) float64 {
	if d == 0 {
		return 100
	}
	return float64(n) / float64(d) * 100
}

func countADRFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && filepath.Ext(name) == ".md" && name != "template.md" {
			count++
		}
	}
	return count
}
