# Design Layer B — CLI/Web Exposure and Migration Completion

## Scope

Expose the design layer (DES) introduced in the design-layer package to users:
a `tdm des` browse command, DES breakdowns in matrix/spec/dashboard output,
web `/des` pages with design coverage, init scaffolding, and snapshot metrics.
Complete the migration: backfill `enforces` frontmatter on ADR-0001..0006,
resolve the SPEC-001 granularity-gap warning, and promote the design-bypass
check to always-on.

## Requirements

- REQ-F-008: Design layer with granularity-gap detection and ADR linkage

## Specs

- SPEC-020: CLI command dispatch (via new DES-018 and existing DES-001/004/006/009/010)
- SPEC-012: Snapshot metrics collection (design counters)
- SPEC-014: Web dashboard endpoints (via DES-012/013/014)
- SPEC-035: Granularity gap detection and violation severity (design-bypass promotion)
- SPEC-036: ADR enforces frontmatter linkage (backfill on ADR-0001..0006)

## Acceptance Criteria

- `tdm des` lists designs; `tdm des DES-NNN` shows parent spec, verify/status,
  implementing files, and verifying tests. Absent designs.yaml yields an empty
  list, not an error.
- `tdm matrix` shows DES rows under decomposed specs; `tdm spec ID` lists the
  spec's designs; the dashboard reports design coverage.
- Web `/des` and `/des?id=` render list/detail (HTML and JSON); spec detail
  shows the DES breakdown; the dashboard shows a design-coverage card.
- `tdm init` (level 2+) scaffolds `docs/spec/designs.yaml`.
- Snapshots record design counts; pre-existing JSONL lines still load.
- design-bypass fires without `--strict` as a warning; as an error with it.
- ADR-0001..0006 carry `enforces` frontmatter; `tdm check` passes with zero
  errors and zero warnings; `--strict` also passes.

## Decisions

- **design-bypass promotion (2026-07-12)**: ADR-0007 left the check strict-only
  "during migration". TDM's own tree is fully retagged, so the check is promoted
  to always-on — but with `Severity: warning` by default and error only under
  `--strict`. Rationale: adopting projects mid-migration keep a green CI while
  gaining visibility; TDM itself must stay clean either way. A future package
  may promote it to a default error once external adoption warrants it.
  (Recorded here because ADR-0007's body is append-only.)
- **ADR-0005 enforces narrowed to SPEC-021..024**: SPEC-025 is enforced by
  ADR-0002 (single-binary build) and SPEC-026/027 appear nowhere in ADR-0005's
  text; `enforces` is optional, so they stay unlinked.

## Design

- ADR-0007: Design Layer and ADR Enforces Linkage (session B scope)

## Tasks

See plan.md (T-1 through T-12).
