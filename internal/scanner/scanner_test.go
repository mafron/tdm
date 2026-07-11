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
	if err := os.WriteFile(filepath.Join(dir, "foo_test.go"), []byte(content), 0o600); err != nil {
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
	for _, want := range []string{"SPEC-001", "SPEC-002", "SPEC-003", "SPEC-010"} {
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
	if err := os.WriteFile(filepath.Join(dir, "test_example.py"), []byte(content), 0o600); err != nil {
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
	if err := os.WriteFile(filepath.Join(dir, "example.test.ts"), []byte(content), 0o600); err != nil {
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

// Verifies: SPEC-021
func TestCollectTestLinksSourceDirs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	// Create two source dirs and one excluded dir
	for _, sub := range []string{"internal", "cmd", "excluded"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	goContent := []byte("package x\nimport \"testing\"\n// Verifies: SPEC-100\nfunc TestX(t *testing.T) {}\n")
	for _, f := range []string{
		filepath.Join(dir, "internal", "a_test.go"),
		filepath.Join(dir, "cmd", "b_test.go"),
		filepath.Join(dir, "excluded", "c_test.go"),
	} {
		if err := os.WriteFile(f, goContent, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cfg := Config{TestPatterns: []string{"*_test.go"}, SourceDirs: []string{"internal", "cmd"}}
	links, err := CollectTestLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Errorf("expected 2 links (internal + cmd), got %d", len(links))
	}

	// Without SourceDirs, all 3 should be found
	cfgAll := Config{TestPatterns: []string{"*_test.go"}}
	linksAll, err := CollectTestLinks(dir, cfgAll)
	if err != nil {
		t.Fatal(err)
	}
	if len(linksAll) != 3 {
		t.Errorf("expected 3 links (all dirs), got %d", len(linksAll))
	}
}

// Verifies: SPEC-021
func TestCollectTestLinksSourceDirsNonexistent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfg := Config{TestPatterns: []string{"*_test.go"}, SourceDirs: []string{"does-not-exist"}}
	links, err := CollectTestLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected 0 links for nonexistent source_dirs, got %d", len(links))
	}
}

// Verifies: SPEC-022
func TestCollectTestLinksRust(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `// Verifies: SPEC-050
fn test_rust_function() {
    assert!(true);
}
`
	if err := os.WriteFile(filepath.Join(dir, "lib_test.rs"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := Config{TestPatterns: []string{"*_test.rs"}}
	links, err := CollectTestLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}
	if links[0].Func != "test_rust_function" {
		t.Errorf("expected func test_rust_function, got %s", links[0].Func)
	}
}

// Verifies: SPEC-024
func TestCollectTestLinksPythonDecorator(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	content := `# Verifies: SPEC-060
@pytest.mark.parametrize("x", [1, 2, 3])
@pytest.mark.slow
@pytest.mark.integration
def test_decorated(x):
    assert x > 0
`
	if err := os.WriteFile(filepath.Join(dir, "test_deco.py"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	links, err := CollectTestLinks(dir, MultiLangConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}
	if links[0].Func != "test_decorated" {
		t.Errorf("expected func test_decorated, got %s", links[0].Func)
	}
}

// Verifies: SPEC-028
func TestCollectImplLinks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o750); err != nil {
		t.Fatal(err)
	}

	// Source file with Implements directive
	if err := os.WriteFile(filepath.Join(dir, "internal", "foo.go"), []byte(
		"package foo\n// Implements: SPEC-001, SPEC-002\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	// Test file — should be excluded
	if err := os.WriteFile(filepath.Join(dir, "internal", "foo_test.go"), []byte(
		"package foo\n// Implements: SPEC-999\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	// Non-source file — should be excluded
	if err := os.WriteFile(filepath.Join(dir, "internal", "README.md"), []byte(
		"// Implements: SPEC-888\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := Config{TestPatterns: []string{"*_test.go"}, SourceDirs: []string{"internal"}}
	links, sourceFiles, err := CollectImplLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 {
		t.Fatalf("expected 1 impl link, got %d", len(links))
	}
	if links[0].File != "internal/foo.go" {
		t.Errorf("expected file internal/foo.go, got %s", links[0].File)
	}
	if len(links[0].SpecIDs) != 2 || links[0].SpecIDs[0] != "SPEC-001" || links[0].SpecIDs[1] != "SPEC-002" {
		t.Errorf("expected [SPEC-001 SPEC-002], got %v", links[0].SpecIDs)
	}
	if len(sourceFiles) != 1 || sourceFiles[0] != "internal/foo.go" {
		t.Errorf("expected sourceFiles [internal/foo.go], got %v", sourceFiles)
	}
}

// Verifies: SPEC-028
func TestCollectImplLinksMultipleFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	for _, sub := range []string{"pkg1", "pkg2"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg1", "a.go"), []byte(
		"package pkg1\n// Implements: SPEC-010\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg2", "b.go"), []byte(
		"package pkg2\n// Implements: SPEC-011\n// Implements: SPEC-012\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := Config{TestPatterns: []string{"*_test.go"}}
	links, sourceFiles, err := CollectImplLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("expected 2 impl links, got %d", len(links))
	}
	if len(sourceFiles) != 2 {
		t.Errorf("expected 2 source files, got %d", len(sourceFiles))
	}
	totalSpecs := 0
	for _, l := range links {
		totalSpecs += len(l.SpecIDs)
	}
	if totalSpecs != 3 {
		t.Errorf("expected 3 total spec IDs, got %d", totalSpecs)
	}
}

// Verifies: SPEC-028
func TestCollectImplLinksNoDirective(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "bare.go"), []byte(
		"package bare\nfunc Hello() {}\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := Config{TestPatterns: []string{"*_test.go"}}
	links, sourceFiles, err := CollectImplLinks(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("expected 0 impl links for file without directive, got %d", len(links))
	}
	if len(sourceFiles) != 1 {
		t.Errorf("expected 1 source file even without directive, got %d", len(sourceFiles))
	}
}

// Verifies: SPEC-010
func TestSkipsDotDirs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".hidden")
	if err := os.MkdirAll(hidden, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `// Verifies: SPEC-099
// Verifies: SPEC-010
func TestHidden(t *testing.T) {}
`
	if err := os.WriteFile(filepath.Join(hidden, "x_test.go"), []byte(content), 0o600); err != nil {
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
