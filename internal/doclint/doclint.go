// Package doclint は CLI リファレンス文書とコマンド一覧の乖離検出を担う (ADR-0013)。
package doclint

// Implements: SPEC-049

import (
	"fmt"
	"sort"
	"strings"
)

// Lint ルール識別子。
const (
	RuleMissingSection = "cli-reference-missing"
	RuleUndocumented   = "undocumented-command"
	RuleUnknown        = "unknown-command-doc"
)

// Violation は CLI リファレンス文書の検証違反。
type Violation struct {
	Rule   string
	File   string
	Detail string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: %s: %s", v.Rule, v.File, v.Detail)
}

// Lint は文書 file の CLI リファレンスを commands (公開コマンド名の集合) と
// 突合する。リファレンスは "CLI Reference" で終わる見出しの直後にある最初の
// コードフェンスで、`tdm <name> ...` 行の第2トークンを文書化コマンドとみなす。
// 集合一致のみを検証し、要約やフラグの文言は見ない (ADR-0013)。
func Lint(commands []string, file string, content []byte) []Violation {
	documented, found := extractCommands(string(content))
	if !found {
		return []Violation{{
			Rule:   RuleMissingSection,
			File:   file,
			Detail: `no "CLI Reference" heading followed by a fenced command list`,
		}}
	}

	var violations []Violation
	known := map[string]bool{}
	for _, c := range commands {
		known[c] = true
		if !documented[c] {
			violations = append(violations, Violation{
				Rule:   RuleUndocumented,
				File:   file,
				Detail: fmt.Sprintf("command %q is not documented", c),
			})
		}
	}
	stale := make([]string, 0, len(documented))
	for d := range documented {
		if !known[d] {
			stale = append(stale, d)
		}
	}
	sort.Strings(stale)
	for _, d := range stale {
		violations = append(violations, Violation{
			Rule:   RuleUnknown,
			File:   file,
			Detail: fmt.Sprintf("documented command %q does not exist", d),
		})
	}
	return violations
}

// extractCommands は CLI Reference 見出し直後のフェンスから文書化コマンド名を
// 集める。見出しかフェンスが見つからなければ found は偽。
func extractCommands(content string) (map[string]bool, bool) {
	lines := strings.Split(content, "\n")
	inSection := false
	inFence := false
	documented := map[string]bool{}
	found := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case !inSection:
			if strings.HasPrefix(trimmed, "#") &&
				strings.HasSuffix(trimmed, "CLI Reference") {
				inSection = true
			}
		case !inFence:
			if strings.HasPrefix(trimmed, "```") {
				inFence = true
				found = true
			}
		default:
			if strings.HasPrefix(trimmed, "```") {
				return documented, true
			}
			fields := strings.Fields(trimmed)
			if len(fields) >= 2 && fields[0] == "tdm" && isCommandName(fields[1]) {
				documented[fields[1]] = true
			}
		}
	}
	return documented, found
}

// isCommandName はトークンがコマンド名の字句 (小文字 kebab-case) かを返す。
// `tdm            Dashboard (...)` のような引数なし行の要約語を除外する。
// 述語を式として書く: 空本体の case 節はカバレッジ上 0 件のブロックになり、
// 条件そのものが解析から見えなくなる。
func isCommandName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		lower := r >= 'a' && r <= 'z'
		tail := i > 0 && (r == '-' || (r >= '0' && r <= '9'))
		if !lower && !tail {
			return false
		}
	}
	return true
}
