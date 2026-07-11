// Package config は .tdm.yaml の読み込みと既定値を担う。
package config

// Implements: SPEC-015

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config はプロジェクトの TDM 設定。
type Config struct {
	// Core: where traceability data lives
	SpecDir string `yaml:"spec_dir"`
	ADRDir  string `yaml:"adr_dir"`

	// Scanner: where and how to find test links
	SourceDirs   []string `yaml:"source_dirs"`
	TestPatterns []string `yaml:"test_patterns"`

	// Extensions (omit to disable)
	WorkDir              string `yaml:"work_dir"`
	CommitTrailerPattern string `yaml:"commit_trailer_pattern,omitempty"`

	// Quality gates (ADR-0008): statement-coverage ratchet floors in percent.
	// Zero values disable the coverage gate.
	CoverageDefaultFloor float64            `yaml:"coverage_default_floor,omitempty"`
	CoverageFloors       map[string]float64 `yaml:"coverage_floors,omitempty"`

	// Deprecated: accepted if present, ignored otherwise
	DesignDir       string   `yaml:"design_dir,omitempty"`
	ProgressFile    string   `yaml:"progress_file,omitempty"`
	CommentPrefixes []string `yaml:"comment_prefixes,omitempty"`
	VerifiesPattern string   `yaml:"verifies_pattern,omitempty"`
}

// DefaultConfig はデフォルト設定を返す。
func DefaultConfig() Config {
	return Config{
		SpecDir:      "docs/spec",
		ADRDir:       "docs/adr",
		SourceDirs:   []string{"internal", "cmd", "src", "lib"},
		TestPatterns: []string{"*_test.go", "test_*.py", "*_test.py", "*.test.ts", "*.spec.ts"},
		WorkDir:      "docs/work",
	}
}

const configFileName = ".tdm.yaml"

// Load は root から .tdm.yaml を探して読み込む。
// ファイルが存在しない場合はデフォルト設定を返す。
func Load(root string) (Config, error) {
	cfg := DefaultConfig()
	path := filepath.Join(root, configFileName)
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
