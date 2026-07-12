package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-015
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.LedgerDir != "docs/ledger" {
		t.Errorf("LedgerDir = %q, want docs/ledger", cfg.LedgerDir)
	}
	if cfg.SpecDir != "" {
		t.Errorf("SpecDir = %q, want empty (deprecated alias, ADR-0009)", cfg.SpecDir)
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
	if cfg.LedgerDir != def.LedgerDir {
		t.Errorf("LedgerDir = %q, want default %q", cfg.LedgerDir, def.LedgerDir)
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
	if cfg.LedgerDir != "custom/spec" {
		t.Errorf("LedgerDir = %q, want custom/spec via spec_dir alias", cfg.LedgerDir)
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
	if cfg.LedgerDir != "my-specs" {
		t.Errorf("LedgerDir = %q, want my-specs via spec_dir alias", cfg.LedgerDir)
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

// Verifies: SPEC-049
func TestLoad_cliReferenceDocs(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
cli_reference_docs: [README.md, docs/methodology.md]
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.CLIReferenceDocs) != 2 || cfg.CLIReferenceDocs[0] != "README.md" {
		t.Errorf("CLIReferenceDocs = %v, want [README.md docs/methodology.md]", cfg.CLIReferenceDocs)
	}

	// Absent key keeps nil (lint-docs disabled).
	if def := DefaultConfig(); def.CLIReferenceDocs != nil {
		t.Errorf("default CLIReferenceDocs must be nil, got %v", def.CLIReferenceDocs)
	}
}

// Verifies: SPEC-050
func TestLoad_mutationBaseline(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
mutation_baseline: docs/ledger/mutation-baseline.yaml
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.MutationBaseline != "docs/ledger/mutation-baseline.yaml" {
		t.Errorf("MutationBaseline = %q", cfg.MutationBaseline)
	}

	// Absent key keeps empty (mutation-diff disabled).
	if def := DefaultConfig(); def.MutationBaseline != "" {
		t.Errorf("default MutationBaseline must be empty, got %q", def.MutationBaseline)
	}
}

// Verifies: SPEC-048
func TestLoad_coverageByDesignFloors(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
coverage_by_design_floor: 70
coverage_by_design_floors:
  DES-017: 90
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CoverageByDesignFloor != 70 {
		t.Errorf("CoverageByDesignFloor = %v, want 70", cfg.CoverageByDesignFloor)
	}
	if cfg.CoverageByDesignFloors["DES-017"] != 90 {
		t.Errorf("CoverageByDesignFloors[DES-017] = %v, want 90", cfg.CoverageByDesignFloors["DES-017"])
	}

	// Absent fields keep zero values (gate disabled).
	def := DefaultConfig()
	if def.CoverageByDesignFloor != 0 || def.CoverageByDesignFloors != nil {
		t.Errorf("default by-design floors must be zero, got %v / %v",
			def.CoverageByDesignFloor, def.CoverageByDesignFloors)
	}
}

// Verifies: SPEC-038
func TestLoad_ledgerDirCanonical(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: my/ledger
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "my/ledger" {
		t.Errorf("LedgerDir = %q, want my/ledger", cfg.LedgerDir)
	}
}

// Verifies: SPEC-038
func TestLoad_specDirAlias(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
spec_dir: legacy/spec
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "legacy/spec" {
		t.Errorf("LedgerDir = %q, want legacy/spec (deprecated alias)", cfg.LedgerDir)
	}
}

// Verifies: SPEC-038
func TestLoad_ledgerDirWinsOverAlias(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".tdm.yaml"), []byte(`
ledger_dir: new/ledger
spec_dir: old/spec
`), 0o600)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "new/ledger" {
		t.Errorf("LedgerDir = %q, want new/ledger (explicit ledger_dir wins)", cfg.LedgerDir)
	}
}

// Verifies: SPEC-038
func TestLoad_defaultPrefersExistingDir(t *testing.T) {
	// No config keys: docs/ledger wins when present.
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "docs", "ledger"), 0o750)
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "docs/ledger" {
		t.Errorf("LedgerDir = %q, want docs/ledger", cfg.LedgerDir)
	}

	// Legacy project: only docs/spec exists, no config file.
	legacy := t.TempDir()
	_ = os.MkdirAll(filepath.Join(legacy, "docs", "spec"), 0o750)
	cfg, err = Load(legacy)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "docs/spec" {
		t.Errorf("LedgerDir = %q, want docs/spec fallback for legacy layout", cfg.LedgerDir)
	}

	// Fresh project: neither exists — canonical default.
	fresh := t.TempDir()
	cfg, err = Load(fresh)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LedgerDir != "docs/ledger" {
		t.Errorf("LedgerDir = %q, want docs/ledger default", cfg.LedgerDir)
	}
}
