package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

var verifiesPattern = regexp.MustCompile(`(?m)^[ \t]*(?://|#)\s*Verifies:\s*(.+)$`)

// Config はスキャナの設定。
type Config struct {
	TestPatterns []string // テストファイルのグロブパターン (例: "*_test.go", "test_*.py")
}

// DefaultConfig は Go プロジェクト用のデフォルト設定を返す。
func DefaultConfig() Config {
	return Config{
		TestPatterns: []string{"*_test.go"},
	}
}

// MultiLangConfig は複数言語対応のデフォルト設定を返す。
func MultiLangConfig() Config {
	return Config{
		TestPatterns: []string{
			"*_test.go",
			"test_*.py", "*_test.py",
			"*.test.ts", "*.spec.ts",
			"*.test.js", "*.spec.js",
			"*_test.rs",
			"*_spec.rb", "*_test.rb",
		},
	}
}

// CollectTestLinks は root 配下のテストファイルを走査し、
// Verifies ディレクティブを収集する。regex ベースのユニバーサルスキャナ。
func CollectTestLinks(root string, cfg Config) ([]model.TestLink, error) {
	var links []model.TestLink
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (name == "testdata" || name == "docs" ||
				name == "node_modules" || name == "vendor" ||
				name == ".git" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !matchesAny(d.Name(), cfg.TestPatterns) {
			return nil
		}
		var fileLinks []model.TestLink
		var scanErr error
		if strings.HasSuffix(d.Name(), ".go") {
			fileLinks, scanErr = scanGoFileAST(path)
		} else {
			fileLinks, scanErr = scanFile(path)
		}
		if scanErr != nil {
			return scanErr
		}
		links = append(links, fileLinks...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return links, nil
}

func scanFile(path string) ([]model.TestLink, error) {
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	var links []model.TestLink
	for i, line := range lines {
		m := verifiesPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		var specIDs []string
		for _, id := range strings.Split(m[1], ",") {
			if id = strings.TrimSpace(id); id != "" {
				specIDs = append(specIDs, id)
			}
		}
		if len(specIDs) == 0 {
			continue
		}
		funcName := findNextFunc(lines, i+1)
		links = append(links, model.TestLink{File: path, Func: funcName, SpecIDs: specIDs})
	}
	return links, nil
}

var funcPattern = regexp.MustCompile(`^\s*(?:func\s+(\w+)|def\s+(\w+)|(?:it|test|describe)\s*\(\s*["']([^"']+))`)

func findNextFunc(lines []string, startLine int) string {
	limit := startLine + 5
	if limit > len(lines) {
		limit = len(lines)
	}
	for i := startLine; i < limit; i++ {
		if m := funcPattern.FindStringSubmatch(lines[i]); m != nil {
			for _, g := range m[1:] {
				if g != "" {
					return g
				}
			}
		}
	}
	return fmt.Sprintf("line:%d", startLine)
}

func matchesAny(name string, patterns []string) bool {
	for _, p := range patterns {
		if matched, _ := filepath.Match(p, name); matched {
			return true
		}
	}
	return false
}
