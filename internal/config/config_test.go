package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-015
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.SpecDir != "docs/spec" {
		t.Errorf("SpecDir = %q, want docs/spec", cfg.SpecDir)
	}
	if cfg.ADRDir != "docs/adr" {
		t.Errorf("ADRDir = %q, want docs/adr", cfg.ADRDir)
	}
	if cfg.WorkDir != "docs/work" {
		t.Errorf("WorkDir = %q, want docs/work", cfg.WorkDir)
	}
	if len(cfg.TestPatterns) == 0 {
		t.Error("want non-empty TestPatterns")
	}
	// Removed from defaults per ADR-0001
	if cfg.DesignDir != "" {
		t.Errorf("DesignDir = %q, want empty (removed from defaults)", cfg.DesignDir)
	}
	if cfg.ProgressFile != "" {
		t.Errorf("ProgressFile = %q, want empty (removed from defaults)", cfg.ProgressFile)
	}
	if cfg.VerifiesPattern != "" {
		t.Errorf("VerifiesPattern = %q, want empty (removed from defaults)", cfg.VerifiesPattern)
	}
	if cfg.CommitTrailerPattern != "" {
		t.Errorf("CommitTrailerPattern = %q, want empty (removed from defaults)", cfg.CommitTrailerPattern)
	}
}

// Verifies: SPEC-015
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

// Verifies: SPEC-015
func TestLoad_validFile(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: custom/spec
adr_dir: custom/adr
test_patterns: ["*.test.js"]
`), 0o600)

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

// Verifies: SPEC-015
func TestLoad_partialOverride(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: my-specs
`), 0o600)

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
	if cfg.WorkDir != def.WorkDir {
		t.Errorf("WorkDir = %q, want default %q", cfg.WorkDir, def.WorkDir)
	}
}

// Verifies: SPEC-015
func TestLoad_invalidYAML(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte("{{invalid"), 0o600)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("want error for invalid YAML")
	}
}

// Verifies: SPEC-015, SPEC-037
func TestLoad_coverageFloors(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
coverage_default_floor: 85
coverage_floors:
  cmd/tdm: 60
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CoverageDefaultFloor != 85 {
		t.Errorf("CoverageDefaultFloor = %v, want 85", cfg.CoverageDefaultFloor)
	}
	if cfg.CoverageFloors["cmd/tdm"] != 60 {
		t.Errorf("CoverageFloors[cmd/tdm] = %v, want 60", cfg.CoverageFloors["cmd/tdm"])
	}

	// Absent fields keep zero values (gate disabled).
	def := DefaultConfig()
	if def.CoverageDefaultFloor != 0 || def.CoverageFloors != nil {
		t.Errorf("default coverage floors must be zero, got %v / %v",
			def.CoverageDefaultFloor, def.CoverageFloors)
	}
}
