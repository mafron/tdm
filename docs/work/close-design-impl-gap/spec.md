# Close Design-Implementation Gap

## Scope

Resolve all design-implementation gaps identified in the TDM technical evaluation: scanner accuracy (source_dirs wiring, Rust fn, multi-line Verifies, decorator lookahead), project hygiene (version injection, migrate-progress deprecation), web/CLI improvements (data caching, test coverage), and quality infrastructure (benchmarks).

## Specs

- SPEC-021 (Scanner respects source_dirs config)
- SPEC-022 (Rust fn keyword in function detection)
- SPEC-023 (Multi-line Verifies in Go AST scanner)
- SPEC-024 (Extended lookahead for decorated functions)
- SPEC-025 (Build-time version injection)
- SPEC-026 (Web dashboard data caching)
- SPEC-027 (Core package benchmark tests)
- SPEC-020 (CLI command dispatch — test coverage improvement)
- SPEC-014 (Web dashboard endpoints — test coverage improvement)

## Tasks

- T-1: Add REQ-N-002 to requirements.yaml
- T-2: Add SPEC-021 through SPEC-027 to specs.yaml
- T-3: Write ADR-0005 (Design-Implementation Gap Resolution)
- T-4: Add ADR-0005 reference to ADR-0001 Related
- T-5: Create this work package
- T-6: Wire source_dirs into scanner
- T-7: Add fn to funcPattern for Rust
- T-8: Fix extractVerifiesFromDoc to collect all Verifies lines
- T-9: Extend findNextFunc lookahead for decorated functions
- T-10: Implement build-time version injection
- T-11: Add web data caching
- T-12: Improve CLI integration test coverage
- T-13: Improve web handler test coverage
- T-14: Add benchmark tests for core packages
- T-15: Run tdm check --strict (exit 0)
- T-16: Run golangci-lint (green)
- T-17: Run go test -race -cover (green, coverage improved)
- T-18: Update specs status to implemented
- T-19: Mark work package completed
