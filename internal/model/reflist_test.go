package model

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// Verifies: SPEC-018
func TestRefList_scalarRefs(t *testing.T) {
	input := `
refs:
  - simple.md
  - "doc.md#Heading"
`
	var out struct {
		Refs RefList `yaml:"refs"`
	}
	if err := yaml.Unmarshal([]byte(input), &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Refs) != 2 {
		t.Fatalf("want 2 refs, got %d", len(out.Refs))
	}
	if out.Refs[0] != "simple.md" {
		t.Errorf("refs[0] = %q, want simple.md", out.Refs[0])
	}
	if out.Refs[1] != "doc.md#Heading" {
		t.Errorf("refs[1] = %q, want doc.md#Heading", out.Refs[1])
	}
}

// Verifies: SPEC-018
func TestRefList_mappingRefs(t *testing.T) {
	// YAML interprets "doc.md#Phase 1: MVP" (unquoted) as a mapping {doc.md#Phase 1: MVP}
	input := `
refs:
  - doc.md#Phase 1: MVP
`
	var out struct {
		Refs RefList `yaml:"refs"`
	}
	if err := yaml.Unmarshal([]byte(input), &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Refs) != 1 {
		t.Fatalf("want 1 ref, got %d", len(out.Refs))
	}
	if out.Refs[0] != "doc.md#Phase 1: MVP" {
		t.Errorf("refs[0] = %q, want %q", out.Refs[0], "doc.md#Phase 1: MVP")
	}
}

// Verifies: SPEC-018
func TestRefList_nonSequenceError(t *testing.T) {
	input := `
refs: not-a-list
`
	var out struct {
		Refs RefList `yaml:"refs"`
	}
	if err := yaml.Unmarshal([]byte(input), &out); err == nil {
		t.Fatal("want error for non-sequence")
	}
}

// Verifies: SPEC-018
func TestRefList_invalidMappingError(t *testing.T) {
	// A mapping with more than one key-value pair is invalid
	input := `
refs:
  - key1: val1
    key2: val2
`
	var out struct {
		Refs RefList `yaml:"refs"`
	}
	if err := yaml.Unmarshal([]byte(input), &out); err == nil {
		t.Fatal("want error for multi-key mapping")
	}
}
