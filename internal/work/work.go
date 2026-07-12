// Package work parses work package manifests (work.yaml, ADR-0010).
package work

// Implements: DES-020

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ManifestName is the file that marks a directory as a v2 work package.
const ManifestName = "work.yaml"

// Package statuses.
const (
	StatusPlanned    = "planned"
	StatusInProgress = "in-progress"
	StatusCompleted  = "completed"
)

// Task statuses.
const (
	TaskTodo = "todo"
	TaskDone = "done"
)

// Task is one unit of progress inside a work package.
type Task struct {
	ID     string `yaml:"id"`
	Title  string `yaml:"title"`
	Status string `yaml:"status"`
}

// Package is a parsed work.yaml manifest: ledger references plus progress.
type Package struct {
	ID      string   `yaml:"id"`
	Branch  string   `yaml:"branch,omitempty"`
	Status  string   `yaml:"status"`
	Specs   []string `yaml:"specs,omitempty"`
	Designs []string `yaml:"designs,omitempty"`
	ADRs    []string `yaml:"adrs,omitempty"`
	Tasks   []Task   `yaml:"tasks,omitempty"`
	Notes   string   `yaml:"notes,omitempty"`
	Dir     string   `yaml:"-"` // directory name, set by LoadDir
}

// Load parses a work.yaml manifest. Unknown fields are rejected; enum
// values are not validated here (lint-work reports them as violations).
func Load(path string) (Package, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- path is derived from the configured work dir
	if err != nil {
		return Package{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Package
	if err := dec.Decode(&p); err != nil {
		return Package{}, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// LoadDir loads every subdirectory of workDir that contains a work.yaml
// manifest. Dot-directories and manifest-less (legacy) directories are
// skipped; a manifest that fails to parse is an error.
func LoadDir(workDir string) ([]Package, error) {
	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, err
	}
	var pkgs []Package
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(workDir, e.Name(), ManifestName)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		p, err := Load(path)
		if err != nil {
			return nil, err
		}
		p.Dir = e.Name()
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}
