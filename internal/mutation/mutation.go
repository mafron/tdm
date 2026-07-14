// Package mutation は gremlins レポートと accepted-mutant baseline の差分検出を担う (ADR-0014)。
package mutation

// Implements: SPEC-050, SPEC-065

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Mutant は gremlins レポート中の lived mutant 1件。
// File はレポート記載のパッケージ相対パス。
type Mutant struct {
	Type string
	File string
	Line int
}

func (m Mutant) String() string {
	return fmt.Sprintf("%s at %s:%d", m.Type, m.File, m.Line)
}

// BaselineEntry は accepted mutant 1件。File はリポジトリ相対パス。
type BaselineEntry struct {
	File   string `yaml:"file"`
	Line   int    `yaml:"line"`
	Type   string `yaml:"type"`
	Reason string `yaml:"reason"`
}

// Baseline は docs/ledger/mutation-baseline.yaml の内容。
type Baseline struct {
	Accepted []BaselineEntry `yaml:"accepted"`
}

// livedLine は gremlins v0.5.0 の "LIVED <TYPE> at <file>:<line>:<col>" 行。
var livedLine = regexp.MustCompile(`^\s*LIVED\s+([A-Z_]+)\s+at\s+(.+):(\d+):(\d+)\s*$`)

// ParseReport は gremlins 出力から lived mutant を抽出する。
// カラムは版間で揺れやすいので無視し、file:line:type を識別子とする。
func ParseReport(r io.Reader) ([]Mutant, error) {
	var mutants []Mutant
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		m := livedLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		line, err := strconv.Atoi(m[3])
		if err != nil {
			return nil, fmt.Errorf("mutation: bad line number in %q: %w", sc.Text(), err)
		}
		mutants = append(mutants, Mutant{Type: m[1], File: m[2], Line: line})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("mutation: %w", err)
	}
	return mutants, nil
}

// LoadBaseline は baseline YAML を読み込む。reason は必須 (ADR-0014)。
func LoadBaseline(path string) (Baseline, error) {
	var base Baseline
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return base, fmt.Errorf("mutation: %w", err)
	}
	if err := yaml.Unmarshal(data, &base); err != nil {
		return base, fmt.Errorf("mutation: %s: %w", path, err)
	}
	for i, e := range base.Accepted {
		if e.File == "" || e.Line == 0 || e.Type == "" || e.Reason == "" {
			return base, fmt.Errorf("mutation: %s: accepted[%d] needs file, line, type, and reason", path, i)
		}
	}
	return base, nil
}

// DiffResult は lived mutant と baseline の突合結果。
type DiffResult struct {
	New   []Mutant        // baseline に無い lived mutant (fail 対象)
	Known []Mutant        // baseline 済みの lived mutant
	Stale []BaselineEntry // このレポートに現れなかった baseline エントリ (情報のみ)
}

// Diff は lived mutant を baseline と突合する。レポートのパスはパッケージ
// 相対 (多くは裸のベース名) なので、リポジトリ相対の baseline パスとは
// サフィックスで照合する。ただしサフィックス照合は識別が一意なときだけ
// accept する: 同一 Type+Line で 2 つ以上の異なる baseline File がベース名に
// 一致した場合、その lived mutant が既知のどれなのか証明できないため
// fail-closed で New に分類する (ベース名衝突による false-negative の回避)。
// 完全一致 (e.File == m.File) は常に一意とみなす。
// Stale は別パッケージのレポートでも出るため fail 条件にはしない。
func Diff(lived []Mutant, base Baseline) DiffResult {
	var d DiffResult
	seen := make([]bool, len(base.Accepted))
	for _, m := range lived {
		// Type+Line が一致する候補を、完全一致とサフィックス一致に分ける。
		// サフィックス一致は distinct な baseline File ごとに index を束ねる。
		var exact []int
		suffix := map[string][]int{}
		for i, e := range base.Accepted {
			if e.Type != m.Type || e.Line != m.Line {
				continue
			}
			switch {
			case e.File == m.File:
				exact = append(exact, i)
			case strings.HasSuffix(e.File, "/"+m.File):
				suffix[e.File] = append(suffix[e.File], i)
			}
		}
		matched := false
		switch {
		case len(exact) > 0:
			// 完全一致は常に一意。
			for _, i := range exact {
				seen[i] = true
			}
			matched = true
		case len(suffix) == 1:
			// ちょうど 1 つの distinct な File だけがサフィックス一致: 一意。
			for _, idxs := range suffix {
				for _, i := range idxs {
					seen[i] = true
				}
			}
			matched = true
		default:
			// 一致なし、または 2 つ以上の distinct File がベース名で衝突。
			// 既知のどれかを証明できないので fail-closed で New 扱いにする。
			matched = false
		}
		if matched {
			d.Known = append(d.Known, m)
		} else {
			d.New = append(d.New, m)
		}
	}
	for i, e := range base.Accepted {
		if !seen[i] {
			d.Stale = append(d.Stale, e)
		}
	}
	return d
}
