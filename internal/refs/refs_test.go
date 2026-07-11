package refs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SPEC-007
func TestResolve_valid(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# Title\n\n## Overview\n\nContent.\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Overview"); msg != "" {
		t.Errorf("want empty (OK), got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_missingFile(t *testing.T) {
	dir := t.TempDir()
	r := NewResolver(dir)
	msg := r.Resolve("nonexistent.md#Heading")
	if !strings.Contains(msg, "not found") {
		t.Errorf("want 'not found' error, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_missingHeading(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("## A\n\n## B\n"), 0o600)

	r := NewResolver(dir)
	msg := r.Resolve("doc.md#C")
	if !strings.Contains(msg, "not found") {
		t.Errorf("want heading not found error, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_noFragment(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("content\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md"); msg != "" {
		t.Errorf("want empty (OK) for file-only ref, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_headingInFenceSkipped(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("## Real\n\n```\n## Fenced\n```\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Real"); msg != "" {
		t.Errorf("want OK for real heading, got %q", msg)
	}
	if msg := r.Resolve("doc.md#Fenced"); !strings.Contains(msg, "not found") {
		t.Errorf("want not found for fenced heading, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_cache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	_ = os.WriteFile(path, []byte("## Cached\n"), 0o600)

	r := NewResolver(dir)
	if msg := r.Resolve("doc.md#Cached"); msg != "" {
		t.Fatalf("first resolve failed: %q", msg)
	}

	_ = os.Remove(path)

	if msg := r.Resolve("doc.md#Cached"); msg != "" {
		t.Errorf("want cached OK after file deletion, got %q", msg)
	}
}

// Verifies: SPEC-007
func TestResolve_multipleLevels(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# H1\n## H2\n### H3\n#### H4\n"), 0o600)

	r := NewResolver(dir)
	for _, h := range []string{"H1", "H2", "H3", "H4"} {
		if msg := r.Resolve("doc.md#" + h); msg != "" {
			t.Errorf("want OK for %s, got %q", h, msg)
		}
	}
}
