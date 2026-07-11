package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config はプロジェクトの TDM 設定。
type Config struct {
	SpecDir              string   `yaml:"spec_dir"`
	ADRDir               string   `yaml:"adr_dir"`
	DesignDir            string   `yaml:"design_dir"`
	WorkDir              string   `yaml:"work_dir"`
	ProgressFile         string   `yaml:"progress_file"`
	SourceDirs           []string `yaml:"source_dirs"`
	TestPatterns         []string `yaml:"test_patterns"`
	CommentPrefixes      []string `yaml:"comment_prefixes"`
	VerifiesPattern      string   `yaml:"verifies_pattern"`
	CommitTrailerPattern string   `yaml:"commit_trailer_pattern"`
}

// DefaultConfig はデフォルト設定を返す。
func DefaultConfig() Config {
	return Config{
		SpecDir:              "docs/spec",
		ADRDir:               "docs/adr",
		DesignDir:            "docs/design",
		WorkDir:              "docs/work",
		ProgressFile:         "docs/progress.json",
		SourceDirs:           []string{"internal", "cmd", "src", "lib"},
		TestPatterns:         []string{"*_test.go", "test_*.py", "*_test.py", "*.test.ts", "*.spec.ts"},
		CommentPrefixes:      []string{"//", "#"},
		VerifiesPattern:      `^Verifies:\s*(.+)$`,
		CommitTrailerPattern: `\[spec:(\S+)\s+task:(\S+)\]`,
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
