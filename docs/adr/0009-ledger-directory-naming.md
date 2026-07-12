---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0001, ADR-0007
supersedes:
see-also: ADR-0004
enforces: SPEC-038
---

# ADR-0009: Ledger Directory Naming

## Status
Accepted

## Context
The artifact ledger — requirements.yaml, specs.yaml, designs.yaml — lives in
`docs/spec/` and is configured by a `spec_dir` key. The directory name claims
one of three sibling artifact types: requirements and designs are not
sub-concepts of "spec". The rest of the system already disagrees with the
directory: the loading package is `internal/ledger`, ADR-0007 describes
designs.yaml as a "design ledger", and check output counts ledger entities.
The mismatch confuses newcomers deciding where an artifact belongs and gives
the documentation tree an inaccurate top-level vocabulary: decisions
(`docs/adr/`), current truth (the ledger), and work in progress
(`docs/work/`) should be named as three peer concepts.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: keep `docs/spec/` | Zero migration cost | The inaccuracy compounds as more artifact types join the ledger |
| B: `docs/tdm/` | Tool-branded directory | Names ownership, not meaning; couples project docs to a tool name |
| C: split per artifact (`docs/requirements/`, `docs/designs/`, …) | One directory per type | Scatters what is loaded, validated, and versioned as one unit |
| **D (chosen): `docs/ledger/` + `ledger_dir` key, `spec_dir` kept as deprecated alias** | Align directory and config with the code's own vocabulary | ← adopted |

## Decision
The canonical artifact-ledger directory is `docs/ledger/`, configured by
`ledger_dir` in `.tdm.yaml`. Resolution order, first match wins:

1. explicit `ledger_dir`
2. explicit `spec_dir` (deprecated alias, accepted indefinitely)
3. `docs/ledger` if it exists at the project root
4. `docs/spec` if it exists (legacy projects without a config file)
5. `docs/ledger`

`tdm check` accepts `--ledger-dir`, keeping `--spec-dir` as an alias.
`tdm init` scaffolds `docs/ledger/` and writes `ledger_dir` in the generated
config. TDM's own repository moves to `docs/ledger/`. Immutable documents
(ADR bodies, archived work packages) keep their historical `docs/spec`
references — the append-only rule outranks naming consistency.

## Consequences

### Easier
- The documentation tree reads as three peer concepts: decisions / ledger /
  work, matching the code's vocabulary
- New artifact types added to the ledger no longer sit under a misleading
  parent name

### Harder / Trade-offs
- Two accepted spellings (`ledger_dir` / `spec_dir`) must be maintained and
  documented until the alias is retired by a superseding ADR
- Historical documents reference `docs/spec`, so readers of old ADRs and
  work packages see a path that no longer exists in this repository

## Enforcement
- **Automated**: config tests verify the five-step resolution order and the
  alias precedence (SPEC-038); init tests verify the scaffolded directory and
  config key; the repository's own gates run against `docs/ledger/`
- **Review**: new docs and scaffolds must not introduce `docs/spec` paths or
  the `spec_dir` key except when discussing the alias itself
