# Quality Gates — Coverage Ratchet alongside Traceability

## Scope

Define and enforce the relationship between the two quality metrics TDM-managed
projects rely on: traceability (does every SPEC/DES have a test claiming it?)
and statement coverage (did tests execute the code?). Record the policy as
ADR-0008 and implement a `tdm coverage` command that parses a Go cover profile,
reports per-package coverage, and gates CI against ratchet floors configured
in `.tdm.yaml`.

## Requirements

- REQ-N-003: Test quality gates

## Specs

- SPEC-037: Coverage profile analysis and ratchet gate
- SPEC-020: CLI command dispatch (via new DES-019)
- SPEC-015: Config loading with defaults (coverage floor fields)

## Acceptance Criteria

- `tdm coverage --profile cover.out` prints per-package statement coverage.
- `tdm coverage --profile cover.out --gate` exits non-zero when any package
  falls below its floor; floors come from `.tdm.yaml`
  (`coverage_default_floor`, `coverage_floors`). Zero/absent config disables
  the gate (backward compatible).
- Floor keys match packages by path suffix (e.g. `cmd/tdm`), so configs stay
  module-path independent.
- CI runs the gate after tests; TDM's own floors: default 85%, `cmd/tdm` and
  `internal/web` 60%.
- ADR-0008 records the policy: traceability is the hard gate, coverage is a
  ratchet-audited indicator, uncovered lines are classified (missing test /
  dead code / accepted error path) at PR review, floors may only be raised.
- `tdm check` / `--strict` / `lint-adr` / `lint-work` stay green.

## Decisions

- **Gate lives inside `tdm`, not a script**: keeps the single-binary principle
  (ADR-0002), makes the gate itself traceable (SPEC-037/DES-019), and lets any
  TDM-adopting project reuse it via config alone.
- **Floors, not 100%**: per Google's guidance and DO-178C practice, coverage
  is an audit of test completeness, not a target; the residual gap must be
  explained, not blindly filled. Details in ADR-0008.
- **Per-DES coverage deferred**: joining cover profiles with Implements links
  (design-level coverage warnings) is the natural next step; recorded as
  roadmap in ADR-0008, not implemented here.

## Design

- ADR-0008: Quality Metrics Policy (traceability gate + coverage ratchet)

## Tasks

See plan.md (T-1 through T-6).
