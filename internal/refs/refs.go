// Package refs は path#heading 参照の解決を担う。
package refs

// Implements: SPEC-007

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

func (r *Resolver) headingsOf(path string) (map[string]bool, error) {
	if hs, ok := r.headings[path]; ok {
		if hs == nil {
			return nil, os.ErrNotExist
		}
		return hs, nil
	}
	f, err := os.Open(filepath.Join(r.root, path)) // #nosec G304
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
