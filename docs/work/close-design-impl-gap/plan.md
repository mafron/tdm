## Background

External technical evaluation (3 rounds) characterized TDM as a "design-first" project where ADRs lead implementation. Specific gaps: source_dirs dead config, Rust fn unsupported, Go AST only reading first Verifies line, Python decorator lookahead too short, version hardcoded, migrate-progress unimplemented, no benchmarks, web/CLI test coverage low.

## Approach

1. Bootstrap TDM management artifacts (requirements, specs, ADR, work package)
2. Fix scanner accuracy: source_dirs wiring, Rust fn, multi-line Verifies, extended lookahead
3. Fix project hygiene: version injection via ldflags, migrate-progress deprecation via ADR-0005
4. Improve web/CLI: data caching with TTL, test coverage for error paths
5. Add quality infrastructure: benchmark tests for scanner/checker/ledger
6. Verify: tdm check --strict, lint, test -race -cover

## Tasks

- T-1: requirements.yaml — add REQ-N-002 (Performance regression detection)
- T-2: specs.yaml — add SPEC-021 through SPEC-027 (all planned)
- T-3: ADR-0005 — Design-Implementation Gap Resolution (migrate-progress deprecation, source_dirs wiring, scanner fixes)
- T-4: ADR-0001 — add ADR-0005 to see-also frontmatter
- T-5: Create work package (spec.md, plan.md, status.yaml)
- T-6: scanner.go — add SourceDirs to Config, walk source_dirs when set, fall back to root when empty
- T-7: scanner.go — funcPattern: add fn keyword for Rust
- T-8: go.go — extractVerifiesFromDoc: accumulate all Verifies lines instead of returning on first match
- T-9: scanner.go — findNextFunc: extend lookahead to 10 lines, skip comment/decorator lines from count
- T-10: main.go + Makefile — var version = "dev", ldflags injection with git describe
- T-11: web/server.go — add cache struct with TTL, avoid per-request full reload
- T-12: main_test.go — add error path tests, flag combination tests for CLI
- T-13: server_test.go — add JSON structure validation, error response, graph endpoint tests
- T-14: scanner/checker/ledger _test.go — add BenchmarkCollectTestLinks, BenchmarkCheck, BenchmarkLoad
- T-15: tdm check --strict → exit 0
- T-16: golangci-lint run → green
- T-17: go test -race -cover → all green, coverage improved
- T-18: specs.yaml — update SPEC-021 through SPEC-027 status to implemented
- T-19: status.yaml — mark completed
