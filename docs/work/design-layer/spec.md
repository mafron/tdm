# Design Layer

## Scope

Introduce a design layer (DES) between SPEC and implementation/tests so that
coarse-grained specs (SPEC-020: 11 files, SPEC-014: 6 files) can be decomposed
into individually checkable design units. Add granularity-gap detection and
ADR-to-artifact linkage via an `enforces` frontmatter field.

## Requirements

- REQ-F-008: Design layer with granularity-gap detection and ADR linkage

## Specs

- SPEC-033: designs.yaml loading and validation
- SPEC-034: Design layer invariant checks
- SPEC-035: Granularity gap detection and severity mechanism
- SPEC-036: ADR enforces linkage

## Acceptance Criteria

- `designs.yaml` is optional; projects without it behave exactly as before.
- DES entries validate `verify` (test|manual) and `status` (planned|implemented).
- New invariants: orphan-design, untested-design, unimplemented-design,
  granularity-gap (warning), design-bypass (strict only), adr-dangling-enforces.
- Existing invariants accept DES: bad-id-format/duplicate-id cover DES IDs;
  dangling-test-ref/dangling-impl-ref accept DES refs; untested-spec and
  unimplemented-spec are satisfied via DES; broken-design-ref validates DES
  design_ref.
- Violations carry a severity; warnings do not affect the exit code.
- `tdm check` on TDM itself passes with 0 errors; `tdm check --strict` passes
  with 0 design-bypass violations.
- SPEC-020 and SPEC-014 are decomposed into DES units, all implemented and
  tested (new tests for cmd_init, cmd_work, cmd_serve).

## Design

- ADR-0007: Design Layer and ADR Enforces Linkage

## Tasks

See plan.md (T-1 through T-16).
