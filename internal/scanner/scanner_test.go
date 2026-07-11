package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-010
func TestCollectTestLinksGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `package foo

// Verifies: SPEC-001
// Verifies: SPEC-010
func TestFoo(t *testing.T) {}

// Verifies: SPEC-002, SPEC-003
// Verifies: SPEC-010
func TestBar(t *testing.T) {}
`
	if err := os.WriteFile(filepath.Join(dir, "foo_test.go"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("expected 2 test links, got %d", len(links))
	}

	ids := map[string]bool{}
	for _, l := range links {
		for _, id := range l.SpecIDs {
			ids[id] = true
		}
	}
	for _, want := range []string{"SPEC-001", "SPEC-002", "SPEC-003"} {
		if !ids[want] {
			t.Errorf("expected spec ID %s", want)
		}
	}
}

// Verifies: SPEC-010
func TestCollectTestLinksPython(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `# Verifies: SPEC-010
def test_something():
    pass
`
	if err := os.WriteFile(filepath.Join(dir, "test_example.py"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, MultiLangConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("expected 1 test link, got %d", len(links))
	}
	if links[0].SpecIDs[0] != "SPEC-010" {
		t.Errorf("expected SPEC-010, got %s", links[0].SpecIDs[0])
	}
	if links[0].Func != "test_something" {
		t.Errorf("expected func test_something, got %s", links[0].Func)
	}
}

// Verifies: SPEC-010
func TestCollectTestLinksTypeScript(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `// Verifies: SPEC-020
test('handles edge case', () => {
  expect(true).toBe(true);
});
`
	if err := os.WriteFile(filepath.Join(dir, "example.test.ts"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, MultiLangConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("expected 1 test link, got %d", len(links))
	}
	if links[0].SpecIDs[0] != "SPEC-020" {
		t.Errorf("expected SPEC-020, got %s", links[0].SpecIDs[0])
	}
	if links[0].Func != "handles edge case" {
		t.Errorf("expected func 'handles edge case', got %s", links[0].Func)
	}
}

// Verifies: SPEC-010
func TestSkipsDotDirs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".hidden")
	if err := os.MkdirAll(hidden, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `// Verifies: SPEC-099
// Verifies: SPEC-010
func TestHidden(t *testing.T) {}
`
	if err := os.WriteFile(filepath.Join(hidden, "x_test.go"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected 0 links from hidden dir, got %d", len(links))
	}
}
