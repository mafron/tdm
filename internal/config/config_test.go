package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SpecDir != "docs/spec" {
		t.Errorf("SpecDir = %q, want docs/spec", cfg.SpecDir)
	}
	if cfg.ADRDir != "docs/adr" {
		t.Errorf("ADRDir = %q, want docs/adr", cfg.ADRDir)
	}
	if cfg.DesignDir != "docs/design" {
		t.Errorf("DesignDir = %q, want docs/design", cfg.DesignDir)
	}
	if cfg.WorkDir != "docs/work" {
		t.Errorf("WorkDir = %q, want docs/work", cfg.WorkDir)
	}
	if cfg.ProgressFile != "docs/progress.json" {
		t.Errorf("ProgressFile = %q, want docs/progress.json", cfg.ProgressFile)
	}
	if len(cfg.TestPatterns) == 0 {
		t.Error("want non-empty TestPatterns")
	}
	if cfg.VerifiesPattern == "" {
		t.Error("want non-empty VerifiesPattern")
	}
}

func TestLoad_missingFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	def := DefaultConfig()
	if cfg.SpecDir != def.SpecDir {
		t.Errorf("SpecDir = %q, want default %q", cfg.SpecDir, def.SpecDir)
	}
	if cfg.ADRDir != def.ADRDir {
		t.Errorf("ADRDir = %q, want default %q", cfg.ADRDir, def.ADRDir)
	}
}

func TestLoad_validFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: custom/spec
adr_dir: custom/adr
test_patterns: ["*.test.js"]
`), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SpecDir != "custom/spec" {
		t.Errorf("SpecDir = %q, want custom/spec", cfg.SpecDir)
	}
	if cfg.ADRDir != "custom/adr" {
		t.Errorf("ADRDir = %q, want custom/adr", cfg.ADRDir)
	}
	if len(cfg.TestPatterns) != 1 || cfg.TestPatterns[0] != "*.test.js" {
		t.Errorf("TestPatterns = %v, want [*.test.js]", cfg.TestPatterns)
	}
}

func TestLoad_partialOverride(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: my-specs
`), 0o644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.SpecDir != "my-specs" {
		t.Errorf("SpecDir = %q, want my-specs", cfg.SpecDir)
	}
	def := DefaultConfig()
	if cfg.ADRDir != def.ADRDir {
		t.Errorf("ADRDir = %q, want default %q (not overridden)", cfg.ADRDir, def.ADRDir)
	}
	if cfg.ProgressFile != def.ProgressFile {
		t.Errorf("ProgressFile = %q, want default %q", cfg.ProgressFile, def.ProgressFile)
	}
}

func TestLoad_invalidYAML(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte("{{invalid"), 0o644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("want error for invalid YAML")
	}
}
