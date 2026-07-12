// Package config は .tdm.yaml の読み込みと既定値を担う。
package config

// Implements: SPEC-015, SPEC-038

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config はプロジェクトの TDM 設定。
type Config struct {
	// Core: where traceability data lives.
	// LedgerDir は Load が解決した正準値 (ADR-0009)。
	LedgerDir string `yaml:"ledger_dir"`
	// Deprecated: LedgerDir の旧称エイリアス。読み込み時に LedgerDir へ解決される。
	SpecDir string `yaml:"spec_dir,omitempty"`
	ADRDir  string `yaml:"adr_dir"`

	// Scanner: where and how to find test links
	SourceDirs   []string `yaml:"source_dirs"`
	TestPatterns []string `yaml:"test_patterns"`

	// Extensions (omit to disable)
	WorkDir              string `yaml:"work_dir"`
	CommitTrailerPattern string `yaml:"commit_trailer_pattern,omitempty"`
	// CLI リファレンス文書 (ADR-0013): lint-docs が突合するファイル。
	CLIReferenceDocs []string `yaml:"cli_reference_docs,omitempty"`
	// Accepted-mutant baseline (ADR-0014): mutation-diff が突合するファイル。
	MutationBaseline string `yaml:"mutation_baseline,omitempty"`

	// Quality gates (ADR-0008): statement-coverage ratchet floors in percent.
	// Zero values disable the coverage gate.
	CoverageDefaultFloor float64            `yaml:"coverage_default_floor,omitempty"`
	CoverageFloors       map[string]float64 `yaml:"coverage_floors,omitempty"`
	// Per-ledger-entry floors (ADR-0012): overrides match IDs exactly.
	CoverageByDesignFloor  float64            `yaml:"coverage_by_design_floor,omitempty"`
	CoverageByDesignFloors map[string]float64 `yaml:"coverage_by_design_floors,omitempty"`

	// Deprecated: accepted if present, ignored otherwise
	DesignDir       string   `yaml:"design_dir,omitempty"`
	ProgressFile    string   `yaml:"progress_file,omitempty"`
	CommentPrefixes []string `yaml:"comment_prefixes,omitempty"`
	VerifiesPattern string   `yaml:"verifies_pattern,omitempty"`
}

// DefaultConfig はデフォルト設定を返す。
func DefaultConfig() Config {
	return Config{
		LedgerDir:    "docs/ledger",
		ADRDir:       "docs/adr",
		SourceDirs:   []string{"internal", "cmd", "src", "lib"},
		TestPatterns: []string{"*_test.go", "test_*.py", "*_test.py", "*.test.ts", "*.spec.ts"},
		WorkDir:      "docs/work",
	}
}

const configFileName = ".tdm.yaml"

// Load は root から .tdm.yaml を探して読み込む。
// ファイルが存在しない場合はデフォルト設定を返す。
// LedgerDir は次の優先順で解決する (ADR-0009):
// 明示の ledger_dir > 明示の spec_dir > 実在する docs/ledger >
// 実在する docs/spec (レガシー配置) > docs/ledger。
func Load(root string) (Config, error) {
	cfg := DefaultConfig()
	path := filepath.Join(root, configFileName)
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		if os.IsNotExist(err) {
			cfg.LedgerDir = resolveLedgerDir(root, "", "")
			return cfg, nil
		}
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	// unmarshal はデフォルト値への上書きなので、明示指定の検出は生値で行う。
	var raw Config
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return cfg, err
	}
	cfg.LedgerDir = resolveLedgerDir(root, raw.LedgerDir, raw.SpecDir)
	return cfg, nil
}

func resolveLedgerDir(root, explicitLedger, explicitSpec string) string {
	if explicitLedger != "" {
		return explicitLedger
	}
	if explicitSpec != "" {
		return explicitSpec
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "ledger")); err == nil {
		return "docs/ledger"
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "spec")); err == nil {
		return "docs/spec"
	}
	return "docs/ledger"
}
