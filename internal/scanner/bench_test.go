package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Verifies: SPEC-027
func BenchmarkCollectTestLinks(b *testing.B) {
	dir := b.TempDir()
	// Create a realistic project structure
	for i := range 10 {
		pkg := filepath.Join(dir, fmt.Sprintf("pkg%d", i))
		if err := os.MkdirAll(pkg, 0o750); err != nil {
			b.Fatal(err)
		}
		for j := range 5 {
			content := fmt.Sprintf(`package pkg%d

import "testing"

// Verifies: SPEC-%03d
func TestFunc%d(t *testing.T) {}
`, i, i*5+j+1, j)
			if err := os.WriteFile(filepath.Join(pkg, fmt.Sprintf("x%d_test.go", j)), []byte(content), 0o600); err != nil {
				b.Fatal(err)
			}
		}
	}

	cfg := Config{TestPatterns: []string{"*_test.go"}}
	b.ResetTimer()
	for range b.N {
		_, _ = CollectTestLinks(dir, cfg)
	}
}
