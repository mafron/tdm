// Package refs は path#heading 参照の解決を担う。
package refs

// Implements: SPEC-007, SPEC-055

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/pathutil"
)

var headingPattern = regexp.MustCompile(`^#{1,4}[ \t]+(.+?)[ \t]*$`)

// Resolver は "path#見出し" 参照を root 相対で解決する。
// ファイルごとの見出し集合をキャッシュする。
type Resolver struct {
	root     string
	headings map[string]map[string]bool
}

// NewResolver は新しい Resolver を返す。
func NewResolver(root string) *Resolver {
	return &Resolver{root: root, headings: map[string]map[string]bool{}}
}

// Resolve は参照を検証し、問題があればその内容を返す。問題なければ "" を返す。
func (r *Resolver) Resolve(ref string) string {
	path, heading, hasHeading := strings.Cut(ref, "#")
	hs, err := r.headingsOf(path)
	if err != nil {
		return fmt.Sprintf("file %s not found", path)
	}
	if hasHeading && !hs[heading] {
		return fmt.Sprintf("heading %q not found in %s", heading, path)
	}
	return ""
}

// Section は参照が指す見出し配下の散文を返す (ADR-0019)。同位以上の見出しに
// 達した時点で打ち切る。見出しを持たない参照はファイル全体を返す。
// Resolve が「存在するか」しか答えないのに対し、Section は中身を読ませる。
func (r *Resolver) Section(ref string) (string, error) {
	path, heading, hasHeading := strings.Cut(ref, "#")
	full, err := r.resolvePath(path)
	if err != nil {
		return "", fmt.Errorf("file %s not found", path)
	}
	data, err := os.ReadFile(full) // #nosec G304 -- resolvePath は root 配下に限定する
	if err != nil {
		return "", fmt.Errorf("file %s not found", path)
	}
	lines := strings.Split(string(data), "\n")
	if !hasHeading {
		return strings.TrimSpace(string(data)), nil
	}

	start, level := -1, 0
	inFence := false
	for i, line := range lines {
		if isFence(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		m := headingPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if start < 0 {
			if m[1] == heading {
				start, level = i+1, headingLevel(line)
			}
			continue
		}
		if headingLevel(line) <= level {
			return trimBlank(lines[start:i]), nil
		}
	}
	if start < 0 {
		return "", fmt.Errorf("heading %q not found in %s", heading, path)
	}
	return trimBlank(lines[start:]), nil
}

// resolvePath は root 相対の参照を絶対パスにし、root の外を指す参照を拒む。
// 封じ込め判定は pathutil.Contained に集約する (ADR-0021)。
func (r *Resolver) resolvePath(path string) (string, error) {
	root, err := filepath.Abs(r.root)
	if err != nil {
		return "", err
	}
	full, ok := pathutil.Contained(root, path)
	if !ok {
		return "", fmt.Errorf("ref %s escapes the repository root", path)
	}
	return full, nil
}

func isFence(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

func headingLevel(line string) int {
	n := 0
	for _, c := range line {
		if c != '#' {
			break
		}
		n++
	}
	return n
}

// trimBlank は前後の空行を落として1つの散文ブロックにする。
func trimBlank(lines []string) string {
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (r *Resolver) headingsOf(path string) (map[string]bool, error) {
	if hs, ok := r.headings[path]; ok {
		if hs == nil {
			return nil, os.ErrNotExist
		}
		return hs, nil
	}
	full, err := r.resolvePath(path)
	if err != nil {
		r.headings[path] = nil
		return nil, err
	}
	f, err := os.Open(full) // #nosec G304 -- resolvePath は root 配下に限定する
	if err != nil {
		r.headings[path] = nil
		return nil, err
	}
	defer func() { _ = f.Close() }()
	hs := map[string]bool{}
	inFence := false
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := headingPattern.FindStringSubmatch(line); m != nil {
			hs[m[1]] = true
		}
	}
	if err := scanner.Err(); err != nil {
		r.headings[path] = nil
		return nil, err
	}
	r.headings[path] = hs
	return hs, nil
}
