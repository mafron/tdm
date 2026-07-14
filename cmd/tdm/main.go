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
	"github.com/mafron/tdm/internal/pctutil"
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
	if args[0] == "-h" || args[0] == "--help" {
		printUsage(out)
		return exitOK
	}
	for _, c := range cliCommands() {
		if args[0] == c.name {
			return c.run(args[1:], out, errOut)
		}
	}
	_, _ = fmt.Fprintf(errOut, "tdm: unknown command %q\n", args[0])
	printUsage(errOut)
	return exitError
}

// cliCommand は CLI コマンド1件の登録情報。dispatch・usage 表示・lint-docs の
// 突合が全てこの registry を読む (ADR-0013 の単一 SoT)。
type cliCommand struct {
	name    string
	usage   string // 名前+引数の表示形 (usage 列揃え用)
	summary string
	// hidden はリファレンス文書への記載を要求しないコマンド
	// (usage には表示される)。
	hidden bool
	run    func(args []string, out, errOut io.Writer) int
}

// cliCommands は登録コマンドを usage の表示順で返す。
// 初期化サイクル (help → printUsage → registry) を避けるため関数にしている。
func cliCommands() []cliCommand {
	return []cliCommand{
		{name: "check", usage: "check", summary: "Run traceability checks", run: cmdCheck},
		{name: "lint-adr", usage: "lint-adr", summary: "Validate ADR format", run: cmdLintADR},
		{name: "req", usage: "req", summary: "Browse/filter requirements", run: cmdReq},
		{name: "spec", usage: "spec [ID]", summary: "List specs or show detail", run: cmdSpec},
		{name: "des", usage: "des [ID]", summary: "List designs or show detail", run: cmdDes},
		{name: "adr", usage: "adr [N]", summary: "List ADRs, show detail, or --graph", run: cmdADR},
		{name: "matrix", usage: "matrix", summary: "Traceability matrix (REQ x SPEC x Test)", run: cmdMatrix},
		{name: "work", usage: "work [NAME]", summary: "Work package list or detail", run: cmdWork},
		{name: "impact", usage: "impact FILE", summary: "Change impact analysis", run: cmdImpact},
		{name: "snapshot", usage: "snapshot", summary: "Save metrics snapshot to JSONL", run: cmdSnapshot},
		{name: "coverage", usage: "coverage", summary: "Report cover profile per package (--gate floors, --by-design per ledger entry)", run: cmdCoverage},
		{name: "lint-work", usage: "lint-work", summary: "Validate work package structure", run: cmdLintWork},
		{name: "lint-commits", usage: "lint-commits", summary: "Validate commit trailers (--range REV..REV)", run: cmdLintCommits},
		{name: "lint-docs", usage: "lint-docs", summary: "Validate CLI reference docs against commands", run: cmdLintDocs},
		{name: "mutation-diff", usage: "mutation-diff", summary: "Diff gremlins report against accepted-mutant baseline", run: cmdMutationDiff},
		{name: "init", usage: "init", summary: "Initialize TDM in current project", run: cmdInit},
		{name: "serve", usage: "serve", summary: "Start web server (--port PORT)", run: cmdServe},
		{name: "json", usage: "json", summary: "Dump all project data as JSON", run: cmdJSON},
		{
			name: "version", usage: "version", summary: "Show version",
			run: func(_ []string, out, _ io.Writer) int {
				_, _ = fmt.Fprintf(out, "tdm %s\n", version)
				return exitOK
			},
		},
		{
			name: "help", usage: "help", summary: "Show this help", hidden: true,
			run: func(_ []string, out, _ io.Writer) int {
				printUsage(out)
				return exitOK
			},
		},
	}
}

// visibleCommandNames はリファレンス文書に記載必須のコマンド名を返す。
func visibleCommandNames() []string {
	var names []string
	for _, c := range cliCommands() {
		if !c.hidden {
			names = append(names, c.name)
		}
	}
	return names
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage: tdm <command> [options]")
	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w, "Commands:")
	_, _ = fmt.Fprintf(w, "  %-14s %s\n", "(no command)", "Dashboard (project health summary)")
	for _, c := range cliCommands() {
		_, _ = fmt.Fprintf(w, "  %-14s %s\n", c.usage, c.summary)
	}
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
	adrs, err := loadADRs(rootDir, cfg)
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
		ADRs:        adrs,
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

// loadADRs は enforces 検証用に ADR を読み込む。ディレクトリ不在は空扱い
// (ADR を持たないプロジェクトでも check は動く) だが、壊れた ADR
// (frontmatter のパース失敗など) は握り潰さずエラーとして返す。
func loadADRs(rootDir string, cfg config.Config) ([]adr.ADR, error) {
	adrs, err := adr.LoadDir(filepath.Join(rootDir, cfg.ADRDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return adrs, nil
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
	adrs, err := loadADRs(rootDir, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm json: %v\n", err)
		return exitError
	}

	violations := checker.Check(l, checker.Options{
		Root: rootDir, Links: links, ImplLinks: implLinks, SourceFiles: sourceFiles,
		ADRs: adrs,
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
	adrs, err := loadADRs(rootDir, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm: %v\n", err)
		return exitError
	}

	violations := checker.Check(l, checker.Options{
		Root: rootDir, Links: links, ImplLinks: implLinks, SourceFiles: sourceFiles,
		ADRs: adrs,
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
		activeReqs, coveredReqs, activeReqs, pctutil.Pct(coveredReqs, activeReqs))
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
			len(l.Designs), implementedDesigns, testedDesigns, testableDesigns, pctutil.Pct(testedDesigns, testableDesigns))
	}
	_, _ = fmt.Fprintf(out, "Test coverage: %d/%d testable specs verified (%.0f%%)\n",
		testedSpecs, testableSpecs, pctutil.Pct(testedSpecs, testableSpecs))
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
