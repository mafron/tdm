# Ledger Directory Rename

## Scope

Rename the artifact-ledger directory from `docs/spec/` to `docs/ledger/`
across the ecosystem: config key (`ledger_dir`, with `spec_dir` kept as a
deprecated alias), defaults, `tdm init` scaffolds, TDM's own repository
layout, and docs. Rationale: requirements.yaml and designs.yaml are siblings
of specs.yaml, not children of a "spec" concept, and the code already names
the concept `internal/ledger` (ADR-0009).

## Specs

- SPEC-038: Ledger directory configuration with legacy alias
- SPEC-020: CLI command dispatch (via DES-004, init scaffold paths)

## Acceptance Criteria

- `.tdm.yaml` accepts `ledger_dir`; explicit `ledger_dir` wins over explicit
  `spec_dir`; `spec_dir` alone still works (deprecated alias, no breakage).
- With neither key set, the default is `docs/ledger`, falling back to
  `docs/spec` when only the legacy directory exists (no-config legacy
  projects keep working).
- `tdm check --ledger-dir` is accepted; `--spec-dir` remains as an alias.
- `tdm init` scaffolds `docs/ledger/*.yaml` and a `.tdm.yaml` using
  `ledger_dir`.
- TDM's own ledger lives in `docs/ledger/`; all gates stay green.
- Archived work packages and immutable ADR bodies keep their historical
  `docs/spec` references (append-only rule).

## Design

- ADR-0009: Ledger Directory Naming

## Tasks

See plan.md.
