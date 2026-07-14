// Package coverage は Go カバレッジプロファイルの解析とラチェットゲート判定を担う。
package coverage

// Implements: SPEC-037, SPEC-060

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

// PackageCoverage はパッケージ単位に集計したステートメントカバレッジ。
type PackageCoverage struct {
	Package    string
	Statements int
	Covered    int
}

// Percent はカバレッジ率を返す。ステートメント 0 のパッケージは 100 扱い。
func (p PackageCoverage) Percent() float64 {
	if p.Statements == 0 {
		return 100
	}
	return float64(p.Covered) / float64(p.Statements) * 100
}

// ParseProfile は go test -coverprofile の出力を読み、パッケージ別に集計する。
// マージされたプロファイルで重複するブロックは1回だけ数え、
// どこかの実行で count > 0 なら covered とみなす。
func ParseProfile(profilePath string) ([]PackageCoverage, error) {
	f, err := os.Open(profilePath) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("coverage: %w", err)
	}
	defer func() { _ = f.Close() }()

	type block struct {
		pkg     string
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
		// 形式: <file>:<start>,<end> <numStmt> <count>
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
			b = block{pkg: path.Dir(fields[0][:colon]), numStmt: numStmt}
		}
		b.covered = b.covered || count > 0
		blocks[key] = b
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("coverage: %w", err)
	}

	byPkg := map[string]*PackageCoverage{}
	for _, b := range blocks {
		pc, ok := byPkg[b.pkg]
		if !ok {
			pc = &PackageCoverage{Package: b.pkg}
			byPkg[b.pkg] = pc
		}
		pc.Statements += b.numStmt
		if b.covered {
			pc.Covered += b.numStmt
		}
	}

	pkgs := make([]PackageCoverage, 0, len(byPkg))
	for _, pc := range byPkg {
		pkgs = append(pkgs, *pc)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Package < pkgs[j].Package })
	return pkgs, nil
}

// FloorFor は pkg に適用する floor を返す。overrides はパッケージパスの
// サフィックスで照合し (モジュールパス非依存)、最長一致が勝つ。
// 一致がなければ def を返す。
func FloorFor(pkg string, def float64, overrides map[string]float64) float64 {
	best := ""
	floor := def
	for key, v := range overrides {
		if pkg == key || strings.HasSuffix(pkg, "/"+key) {
			if len(key) > len(best) {
				best = key
				floor = v
			}
		}
	}
	return floor
}

// UnmatchedFloors は overrides のうち pkgs のどのパッケージにも一致しない
// キーを昇順で返す。照合規則は FloorFor と同じ (完全一致か "/"+key サフィックス)。
// そうしたキーはカバレッジを1行も出さないコードに対する floor であり、
// Gate はプロファイルにあるパッケージしか走査しないため黙って無視されてしまう
// — ラチェットが本来捕まえるべき退行そのもの。ゲートはこれを失敗として扱う。
// def はすべての存在パッケージに適用されるので孤立し得ず、検査しない。
func UnmatchedFloors(pkgs []PackageCoverage, overrides map[string]float64) []string {
	var unmatched []string
	for key := range overrides {
		matched := false
		for _, p := range pkgs {
			if p.Package == key || strings.HasSuffix(p.Package, "/"+key) {
				matched = true
				break
			}
		}
		if !matched {
			unmatched = append(unmatched, key)
		}
	}
	sort.Strings(unmatched)
	return unmatched
}

// GateResult は1パッケージのゲート判定結果。
type GateResult struct {
	PackageCoverage
	Floor float64
	Pass  bool
}

// Gate は各パッケージのカバレッジを floor と比較する。
// 全パッケージが floor 以上なら ok は真。floor 0 は常に通過する
// (未設定 = ゲート無効のセマンティクス)。
func Gate(pkgs []PackageCoverage, def float64, overrides map[string]float64) ([]GateResult, bool) {
	results := make([]GateResult, 0, len(pkgs))
	ok := true
	for _, p := range pkgs {
		floor := FloorFor(p.Package, def, overrides)
		pass := p.Percent() >= floor
		if !pass {
			ok = false
		}
		results = append(results, GateResult{PackageCoverage: p, Floor: floor, Pass: pass})
	}
	return results, ok
}
