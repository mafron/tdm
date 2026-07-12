# Ledger Directory Rename — Plan

## Background

`docs/spec/` holds requirements.yaml, specs.yaml, and designs.yaml — the
parent name claims one of three sibling artifact types. The loading package
(`internal/ledger`), ADR-0007, and the dashboard all call this concept the
ledger; only the directory (and the `spec_dir` config key) disagree.

## Approach

Tests first at each step. Introduce `ledger_dir` as the canonical config key
with a resolution chain (explicit ledger_dir > explicit spec_dir > existing
docs/ledger > existing docs/spec > docs/ledger), switch all call sites to the
resolved field, update init scaffolds, then move TDM's own files. ADR bodies
and archived work packages keep historical paths (append-only).

## Tasks

- T-1: Create this work package
- T-2: ADR-0009 + config resolution (`ledger_dir`, alias, fallback) + SPEC-038
       (tests first, single commit so enforces never dangles)
- T-3: Switch call sites and --ledger-dir flag; update init scaffolds and
       test fixtures (tests first)
- T-4: Move TDM's own docs/spec to docs/ledger; update .tdm.yaml and CLAUDE.md
- T-5: Final gates and PR
