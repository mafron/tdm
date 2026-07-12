# Work Package Model v2 — Plan

## Background

Prose work packages duplicate the ledger and ADRs, scattering specification
content across five places. Half the cause is tool constraints: planned
SPEC/DES entries fail `--strict` (so pre-work specs cannot live in the
ledger), and ADRs are append-only (so in-flight decisions leak into work
prose). Fixing the tools makes the prose unnecessary; work packages reduce
to a reference bundle plus progress data.

## Approach

Tests first at each step. Build the work.yaml parser as `internal/work`
(imported by both checker and worklint, mirroring the `Options.ADRs`
precedent), then layer the two checker rules, lint-work v2, and
lint-commits on top. Each new SPEC/DES ledger entry lands `implemented` in
the same commit as its implementation (the strict exemption does not exist
until T-4). Skill and docs flip last; the completion batch flips ADR-0010
to Accepted and fills its `enforces:` once all specs exist.

## Tasks

- T-1: Scaffold this work package and draft ADR-0010 (Proposed)
- T-2: internal/work manifest parsing (TDD) + SPEC-039/DES-020
- T-3: lint-work v2 manifest validation and cmd wiring (TDD) + DES-021
- T-4: Strict exemption for in-progress planned entries (TDD) + SPEC-040
- T-5: planned-without-work checker rule (TDD) + SPEC-041
- T-6: lint-commits trailer validation (TDD) + SPEC-042, REQ-F-006 update
- T-7: tdm-work skill replacing work-rule; template/methodology updates
- T-8: Completion batch (ADR Accepted, enforces filled) and full gates
