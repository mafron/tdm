package checker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/model"
)

// TestBuildOptions_populatesEveryLayer proves the shared builder fills the ADR,
// work, and work-dir inputs — the exact fields the partial call sites on the web
// and snapshot surfaces used to omit — plus the scanned inputs it is handed. A
// single builder is what keeps every surface running the same rule set.
//
// Verifies: SPEC-061
func TestBuildOptions_populatesEveryLayer(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	adrDir := filepath.Join(dir, "docs", "adr")
	workPkg := filepath.Join(dir, "docs", "work", "wp")
	for _, d := range []string{adrDir, workPkg} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	// An ADR that enforces an absent ID so the built Options actually drives
	// adr-dangling-enforces through Check.
	adrBody := `---
last-validated: 2026-01-01
phase: current
enforces: [SPEC-999]
---

# ADR-0001: Test

## Status
Accepted
`
	if err := os.WriteFile(filepath.Join(adrDir, "0001-test.md"), []byte(adrBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workPkg, "work.yaml"), []byte("id: wp\nbranch: feature/wp\nstatus: in-progress\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{ADRDir: "docs/adr", WorkDir: "docs/work"}
	links := []model.TestLink{{SpecIDs: []string{"SPEC-001"}}}
	implLinks := []model.ImplLink{{SpecIDs: []string{"SPEC-001"}}}
	sourceFiles := []string{"internal/foo.go"}

	opts, err := BuildOptions(dir, cfg, true, links, implLinks, sourceFiles)
	if err != nil {
		t.Fatalf("BuildOptions: %v", err)
	}

	if !opts.Strict {
		t.Error("Strict not passed through")
	}
	if opts.Root != dir {
		t.Errorf("Root = %q, want %q", opts.Root, dir)
	}
	if len(opts.Links) != 1 || len(opts.ImplLinks) != 1 || len(opts.SourceFiles) != 1 {
		t.Errorf("scanned inputs not passed through: %+v", opts)
	}
	if len(opts.ADRs) != 1 {
		t.Errorf("ADRs = %d, want 1 (loaded from adr dir)", len(opts.ADRs))
	}
	if len(opts.Works) != 1 {
		t.Errorf("Works = %d, want 1 (loaded from work dir)", len(opts.Works))
	}
	if !opts.HasWorkDir {
		t.Error("HasWorkDir = false, want true (work dir exists)")
	}

	// The built Options must actually make the ADR/work-layer rules fire.
	l := &model.Ledger{}
	found := false
	for _, v := range Check(l, opts) {
		if v.Type == "adr-dangling-enforces" {
			found = true
		}
	}
	if !found {
		t.Error("Check with built Options did not fire adr-dangling-enforces")
	}
}

// TestBuildOptions_noWorkDir keeps the loaders' empty-repo branches honest: a
// config without a work dir yields no works and HasWorkDir false, so
// planned-without-work stays silent.
//
// Verifies: SPEC-061
func TestBuildOptions_noWorkDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cfg := config.Config{ADRDir: "docs/adr", WorkDir: ""}
	opts, err := BuildOptions(dir, cfg, false, nil, nil, nil)
	if err != nil {
		t.Fatalf("BuildOptions: %v", err)
	}

	if opts.Works != nil {
		t.Errorf("Works = %+v, want nil", opts.Works)
	}
	if opts.HasWorkDir {
		t.Error("HasWorkDir = true, want false (no work dir configured)")
	}
	if opts.ADRs != nil {
		t.Errorf("ADRs = %+v, want nil (adr dir absent)", opts.ADRs)
	}
}
