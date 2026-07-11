package ledger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SPEC-027
func BenchmarkLoad(b *testing.B) {
	dir := b.TempDir()

	var reqEntries []string
	for i := range 50 {
		reqEntries = append(reqEntries, fmt.Sprintf(`  - id: REQ-F-%03d
    title: Requirement %d
    status: active
    phase: 1`, i+1, i+1))
	}
	if err := os.WriteFile(filepath.Join(dir, "requirements.yaml"), []byte(
		"requirements:\n"+strings.Join(reqEntries, "\n")+"\n",
	), 0o600); err != nil {
		b.Fatal(err)
	}

	var specEntries []string
	for i := range 100 {
		specEntries = append(specEntries, fmt.Sprintf(`  - id: SPEC-%03d
    title: Spec %d
    requirements: [REQ-F-%03d]
    verify: test
    status: implemented`, i+1, i+1, i/2+1))
	}
	if err := os.WriteFile(filepath.Join(dir, "specs.yaml"), []byte(
		"specs:\n"+strings.Join(specEntries, "\n")+"\n",
	), 0o600); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for range b.N {
		_, _ = Load(dir)
	}
}
