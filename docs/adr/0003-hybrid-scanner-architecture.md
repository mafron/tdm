---
last-validated: 2026-07-11
phase: current
depends-on: ADR-0002
supersedes:
see-also:
enforces: SPEC-009, SPEC-010
---

# ADR-0003: Hybrid Scanner Architecture

## Status
Accepted

## Context

TDM scans test files to extract `Verifies: SPEC-NNN` directives and link tests to specs. Go test files have specific conventions (Test prefix, `*testing.T` parameter, doc comments) that a regex-based scanner cannot reliably distinguish from helper functions. Other languages (Python, TypeScript, Ruby) have simpler test patterns where regex is sufficient.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Regex only | Single `scanFile()` for all languages | Cannot distinguish Go test functions from helpers; cannot detect `t.Run()` subtests |
| AST only (Go) | Parse all languages with language-specific parsers | Requires parser dependencies per language; defeats minimal-dependency goal |
| **Hybrid: AST for Go, regex for others** | `go/parser` + `go/ast` for Go; regex for everything else | ← adopted |
| Tree-sitter for all | Universal parser framework | Heavy dependency; overkill for comment extraction |

## Decision

Use a hybrid approach in `CollectTestLinks`:

- **Go files** (`*_test.go`): Parse with `go/parser` and `go/ast` from the standard library. This enables:
  - Filtering to only `func Test*(t *testing.T)` signatures (excludes helpers)
  - Detecting `t.Run()` subtests and inheriting the parent's `Verifies:` directive
  - Precise doc comment association (only comments directly above the function)

- **Other languages**: Use regex patterns matching `Verifies:` in the comment line preceding a test function declaration. Pattern configuration via `.tdm.yaml` `test_patterns`.

The AST and regex scanners are verified to produce identical results for simple cases (`TestAST_matchesRegex`).

## Consequences

### Easier
- Go scanner catches subtle issues (helpers with Verifies, distant comments)
- Adding a new language requires only a regex pattern, not a parser
- No external parser dependencies (Go AST is in stdlib)

### Harder / Trade-offs
- Two code paths to maintain for scanning
- Regex scanner may produce false positives for complex non-Go patterns
- Go-specific features (subtest detection) are not available for other languages

## Enforcement
- **Automated**: `TestAST_matchesRegex` ensures AST and regex agree on simple cases; `TestScanGoFileAST_skipsHelpers` guards helper exclusion
- **Review**: New language patterns must include a `TestCollectTestLinks<Language>` test
