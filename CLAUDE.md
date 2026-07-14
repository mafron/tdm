# TDM

## Quick Start

### Go
- `make test`                  — Run tests (race-enabled; requires cgo)
- `golangci-lint run ./...`    — Lint
- `gofumpt -w ./...`           — Format

### TDM
- `tdm check`     — Run traceability checks
- `tdm lint-adr`  — Validate ADR format
- `tdm lint-work` — Validate work package structure
- `tdm lint-commits` — Validate commit trailers
- `tdm lint-docs` — Validate CLI reference docs against commands
- `tdm serve`     — Start web dashboard
- `make test && make coverage-gate` — Coverage ratchet gate (floors: ADR-0008)
- `make mutation` — Periodic mutation testing; fails only on lived mutants missing from the accepted baseline (SPEC-047, ADR-0014)

## Docs
- Architecture Decisions: See `docs/adr/`
  - ADR template: `docs/adr/template.md`
  - Rules and decisions established in the ADR must be implemented as verifiable tests

## Doc Strategy (docs-in-agent-era)
- Derivable docs : don't write, code is SoT
- Verifiable docs : encode as tests/lint rules
- Immutable records : ADRs in docs/adr/ (append-only)
- Irreducible docs : keep as prose with freshness frontmatter

## Do NOT
- Edit `.env` files
- Run `git commit --no-verify`
- Modify linter config without ADR
- Write docs that duplicate what code already expresses
- Edit existing ADRs except for frontmatter, `## Status`, `## Related`; create a new ADR instead
