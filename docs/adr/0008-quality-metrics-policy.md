---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0002, ADR-0007
supersedes:
see-also: ADR-0004
enforces: SPEC-037
---

# ADR-0008: Quality Metrics Policy — Traceability Gate and Coverage Ratchet

## Status
Accepted

## Context
TDM enforces one quality dimension: traceability. `tdm check` verifies that
every SPEC/DES has at least one test claiming it via a Verifies directive —
an existence check on the functional dimension ("is every specified behavior
claimed by a test?"). Statement coverage measures the orthogonal, technical
dimension ("did tests execute the code?"). Neither subsumes the other: a
design counts as tested after one shallow test that skips most branches
(traced but uncovered), while code can be executed by tests that assert
nothing about any spec (covered but untraced). The gap between the two
metrics is therefore structural — safety standards (DO-178C structural
coverage analysis) treat it as the review signal itself: requirements-based
tests come first, coverage audits their completeness, and residual gaps must
be classified and explained rather than blindly filled. The project had no
recorded policy for this relationship and no enforcement mechanism, so
coverage regressions were invisible to CI.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: 100% coverage mandate | Force every package to full statement coverage | Gains beyond ~90% are logarithmic; forces tests for defensive error paths with no assertion value; industry guidance (Google: 60/75/90 bands) rejects it |
| B: External coverage service (patch coverage) | Codecov-style diff coverage gate | Adds an external dependency and secrets to CI; per-package floors achieve the ratchet with zero dependencies |
| C: Mutation testing as CI gate | Gate on mutation score instead of coverage | Strongest metric but too slow for every CI run; adopted as a periodic recommendation instead |
| D: Shell script gate in CI | Parse `go tool cover` output in the workflow | Not self-managed: the gate itself would be untraceable and untested, violating the project's own model |
| **E (chosen): coverage gate inside `tdm` + ratchet floors** | `tdm coverage` parses cover profiles and gates per-package floors from `.tdm.yaml` | ← adopted |

## Decision
Quality is gated in three layers, each auditing what the previous cannot see:

1. **Gate 1 — Traceability (hard gate, existing)**: `tdm check` and
   `tdm check --strict` must pass with zero errors. This is the functional
   dimension and remains the primary definition of done.
2. **Gate 2 — Coverage ratchet (hard gate, this ADR)**: `tdm coverage --gate`
   runs in CI after tests. Per-package statement-coverage floors live in
   `.tdm.yaml` (`coverage_default_floor` plus `coverage_floors` overrides,
   matched by package-path suffix). Floors are set from measured reality,
   below current values, and **may only be raised**; lowering a floor
   requires a superseding ADR. Absent configuration disables the gate, so
   adopting projects opt in.
3. **Gate 3 — Gap review (process)**: when coverage drops toward a floor or
   a PR leaves new lines uncovered, the uncovered lines are classified at
   review: missing test (add one), dead code (remove it), or accepted
   error-path/wiring (state why in the PR or work package). The gap between
   Gate 1 and Gate 2 is review input, never a number to force to zero.

Supplementary practices: mutation testing is recommended periodically to
audit assertion quality, which neither gate measures. Joining cover profiles
with Implements links to compute per-design coverage (surfacing "traced but
shallow" designs as warnings) is the intended next evolution of the design
layer introduced by ADR-0007.

## Consequences

### Easier
- Coverage regressions fail CI instead of passing silently
- The policy question "is <100% coverage acceptable?" has a recorded answer:
  yes, if floors hold and residual gaps are classified
- Adopting projects get the same gate from config alone, keeping the
  single-binary principle of ADR-0002

### Harder / Trade-offs
- Floors need occasional maintenance as packages grow or split
- A hard floor can block an urgent PR until a test is added or the gap is
  reclassified — intentional friction
- Statement coverage still says nothing about assertion quality; without the
  periodic mutation audit, both gates can be satisfied by weak tests

## Enforcement
- **Automated**: CI runs `tdm coverage --profile cover.out --gate` after the
  test step; `internal/coverage` unit tests verify parsing, aggregation, and
  floor evaluation (SPEC-037); config validation keeps zero-value floors
  meaning "gate disabled"
- **Review**: PRs lowering any floor must cite a superseding ADR; PRs with
  new uncovered lines state the classification (missing test / dead code /
  accepted); floor raises are encouraged whenever measured coverage has
  headroom
