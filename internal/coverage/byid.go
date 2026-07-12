package coverage

// Implements: SPEC-046

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// FileCoverage はファイル単位に集計したステートメントカバレッジ。
// File はプロファイル記載のモジュール修飾パス。
type FileCoverage struct {
	File       string
	Statements int
	Covered    int
}

// IDCoverage は台帳エントリ (DES / 直接実装 SPEC) 単位のカバレッジ。
type IDCoverage struct {
	ID         string
	Statements int
	Covered    int
	Files      int
}

// Percent はカバレッジ率を返す。ステートメント 0 は 100 扱い。
func (c IDCoverage) Percent() float64 {
	if c.Statements == 0 {
		return 100
	}
	return float64(c.Covered) / float64(c.Statements) * 100
}

// ParseProfileByFile は go test -coverprofile の出力をファイル別に集計する。
// ParseProfile と同じく、重複ブロックは1回だけ数え、どこかの実行で
// count > 0 なら covered とみなす。
func ParseProfileByFile(profilePath string) ([]FileCoverage, error) {
	f, err := os.Open(profilePath) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("coverage: %w", err)
	}
	defer func() { _ = f.Close() }()

	type block struct {
		file    string
		numStmt int
		covered bool
	}
	blocks := map[string]block{}

	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		fields := strings.Fields(line)
		colon := strings.LastIndex(fields[0], ":")
		if len(fields) != 3 || colon < 0 {
			return nil, fmt.Errorf("coverage: %s:%d: malformed profile line", profilePath, lineNo)
		}
		numStmt, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("coverage: %s:%d: bad statement count: %w", profilePath, lineNo, err)
		}
		count, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, fmt.Errorf("coverage: %s:%d: bad hit count: %w", profilePath, lineNo, err)
		}

		key := fields[0]
		b, ok := blocks[key]
		if !ok {
			b = block{file: fields[0][:colon], numStmt: numStmt}
		}
		b.covered = b.covered || count > 0
		blocks[key] = b
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("coverage: %w", err)
	}

	byFile := map[string]*FileCoverage{}
	for _, b := range blocks {
		fc, ok := byFile[b.file]
		if !ok {
			fc = &FileCoverage{File: b.file}
			byFile[b.file] = fc
		}
		fc.Statements += b.numStmt
		if b.covered {
			fc.Covered += b.numStmt
		}
	}

	files := make([]FileCoverage, 0, len(byFile))
	for _, fc := range byFile {
		files = append(files, *fc)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].File < files[j].File })
	return files, nil
}

// ByID はファイル別カバレッジを Implements 紐づけで台帳 ID 別に集計する。
// links のキーはリポジトリ相対パスで、プロファイルのモジュール修飾パスと
// サフィックスで照合する。紐づけのないファイルは対象外。
func ByID(files []FileCoverage, links map[string][]string) []IDCoverage {
	byID := map[string]*IDCoverage{}
	for _, fc := range files {
		for rel, ids := range links {
			if fc.File != rel && !strings.HasSuffix(fc.File, "/"+rel) {
				continue
			}
			for _, id := range ids {
				c, ok := byID[id]
				if !ok {
					c = &IDCoverage{ID: id}
					byID[id] = c
				}
				c.Statements += fc.Statements
				c.Covered += fc.Covered
				c.Files++
			}
		}
	}

	out := make([]IDCoverage, 0, len(byID))
	for _, c := range byID {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
