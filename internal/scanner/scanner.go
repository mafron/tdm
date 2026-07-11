// Package scanner は Verifies/Implements ディレクティブの収集を担う。
package scanner

// Implements: SPEC-010, SPEC-021, SPEC-022, SPEC-024, SPEC-028

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

var (
	verifiesPattern   = regexp.MustCompile(`(?m)^[ \t]*(?://|#)\s*Verifies:\s*(.+)$`)
	implementsPattern = regexp.MustCompile(`(?m)^[ \t]*(?://|#)\s*Implements:\s*(.+)$`)
)

var sourceExtensions = map[string]bool{
	".go": true, ".py": true, ".ts": true, ".js": true, ".rs": true, ".rb": true,
}

// Config はスキャナの設定。
type Config struct {
	TestPatterns []string // テストファイルのグロブパターン (例: "*_test.go", "test_*.py")
	SourceDirs   []string // 走査対象ディレクトリ（空なら root 全体を走査）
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

func walkRoots(root string, cfg Config) []string {
	if len(cfg.SourceDirs) == 0 {
		return []string{root}
	}
	var roots []string
	for _, d := range cfg.SourceDirs {
		abs := filepath.Join(root, d)
		if info, err := os.Stat(abs); err == nil && info.IsDir() {
			roots = append(roots, abs)
		}
	}
	return roots
}

var skipDirs = map[string]bool{
	"testdata": true, "docs": true, "node_modules": true, "vendor": true, ".git": true,
}

func walkSourceTree(roots []string, visit func(path string, d fs.DirEntry) error) error {
	for _, walkRoot := range roots {
		err := filepath.WalkDir(walkRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if path != walkRoot && (skipDirs[name] || strings.HasPrefix(name, ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			return visit(path, d)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// CollectTestLinks は root 配下のテストファイルを走査し、
// Verifies ディレクティブを収集する。
func CollectTestLinks(root string, cfg Config) ([]model.TestLink, error) {
	roots := walkRoots(root, cfg)
	if len(roots) == 0 {
		return nil, nil
	}

	var links []model.TestLink
	err := walkSourceTree(roots, func(path string, d fs.DirEntry) error {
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
	return links, err
}

// CollectImplLinks は root 配下の非テストソースファイルを走査し、
// Implements ディレクティブを収集する。
// 戻り値の2番目はスキャンした全ソースファイルのパス（root からの相対パス）。
func CollectImplLinks(root string, cfg Config) ([]model.ImplLink, []string, error) {
	roots := walkRoots(root, cfg)
	if len(roots) == 0 {
		return nil, nil, nil
	}

	var links []model.ImplLink
	var sourceFiles []string
	err := walkSourceTree(roots, func(path string, d fs.DirEntry) error {
		if matchesAny(d.Name(), cfg.TestPatterns) {
			return nil
		}
		ext := filepath.Ext(d.Name())
		if !sourceExtensions[ext] {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		sourceFiles = append(sourceFiles, rel)

		specIDs := scanFileForImplements(path)
		if len(specIDs) > 0 {
			links = append(links, model.ImplLink{File: rel, SpecIDs: specIDs})
		}
		return nil
	})
	return links, sourceFiles, err
}

func scanFileForImplements(path string) []string {
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return nil
	}
	var specIDs []string
	for _, line := range strings.Split(string(data), "\n") {
		m := implementsPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, id := range strings.Split(m[1], ",") {
			if id = strings.TrimSpace(id); id != "" {
				specIDs = append(specIDs, id)
			}
		}
	}
	return specIDs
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

var funcPattern = regexp.MustCompile(`^\s*(?:(?:func|fn)\s+(\w+)|def\s+(\w+)|(?:it|test|describe)\s*\(\s*["']([^"']+))`)

var decoratorLine = regexp.MustCompile(`^\s*(?:@|#\s|//\s|/\*|<!--)`)

func findNextFunc(lines []string, startLine int) string {
	maxLines := startLine + 10
	if maxLines > len(lines) {
		maxLines = len(lines)
	}
	scanned := 0
	for i := startLine; i < maxLines; i++ {
		if m := funcPattern.FindStringSubmatch(lines[i]); m != nil {
			for _, g := range m[1:] {
				if g != "" {
					return g
				}
			}
		}
		if !decoratorLine.MatchString(lines[i]) {
			scanned++
			if scanned >= 5 {
				break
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
