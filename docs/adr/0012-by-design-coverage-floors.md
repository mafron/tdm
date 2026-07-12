---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0008
supersedes:
see-also: ADR-0007
enforces: SPEC-048
---

# ADR-0012: Per-Design Coverage Floors — By-Design Ratchet Gate

## Status
Accepted

## Context
ADR-0008 gates statement coverage per package, and `tdm check` gates
traceability per ledger entry — but nothing connects the two at entry
granularity. `untested-spec`/`untested-design` only verify that a Verifies
directive exists, not that the linked test exercises the implementation:
DES-017 stayed traceability-green at 6.5% statement coverage behind one
shallow 200-OK test, invisible to both existing gates because its package
cleared the package floor. ADR-0008 already names per-design coverage as
the intended next evolution; SPEC-046 delivered the report
(`coverage --by-design`), and this ADR decides how that report becomes an
enforceable gate — specifically the floor configuration schema and the
gate's scope.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Per-entry floors only | Require an explicit floor per ledger ID in `.tdm.yaml` | Every new SPEC/DES needs a config edit; unlisted entries silently escape the gate — the DES-017 failure mode again |
| B: Reuse package-floor keys | Fold ledger IDs into the existing `coverage_floors` map | Mixes path-suffix semantics with flat-ID semantics in one map; a key like `cmd/tdm` and a key like `DES-017` gate different dimensions and cannot share raise-only auditing |
| C: Warning, not a gate | Report entries below floor as warnings in `tdm check` | Warnings without CI failure decay into noise; the package ratchet works precisely because it fails CI |
| **D (chosen): default floor + per-ID overrides, own keys** | `coverage_by_design_floor` default with `coverage_by_design_floors` exact-match overrides, enforced by `coverage --by-design --gate` | ← adopted |

## Decision
`tdm coverage --by-design --gate` enforces statement-coverage floors per
ledger entry (DES and directly-implemented SPEC IDs), extending the
ADR-0008 ratchet from packages to ledger entries:

1. **Schema**: `.tdm.yaml` gains `coverage_by_design_floor` (default floor
   for every gated entry) and `coverage_by_design_floors` (map of ledger ID
   to floor, exact match — no suffix or glob semantics, unlike package
   floors, because IDs are flat identifiers). Zero/unset disables the gate
   (opt-in, same convention as the package gate); an override of `0`
   exempts that entry from a nonzero default.
2. **Ratchet**: floors are set from measured reality, at or below current
   values, and may only be raised; lowering requires a superseding ADR
   (same rule as ADR-0008).
3. **Scope**: only entries that appear in the by-design report — i.e. have
   Implements-linked files present in the coverage profile — are gated.
   Entries whose implementation never appears in a Go cover profile
   (templates, stylesheets) and unimplemented entries remain the
   traceability checker's domain (`unimplemented-*`); an override naming an
   ID absent from the profile is inert.
4. **Contract**: exit codes mirror the package gate — `--gate` with no
   by-design floors configured is a misconfiguration (exit 2); any entry
   below its floor fails CI (exit 1); no Implements-linked coverage at all
   passes (exit 0, nothing to gate).

## Consequences

### Easier
- "Traced but shallow" entries (the DES-017 case) fail CI instead of
  hiding behind a healthy package average
- New ledger entries are gated automatically by the default floor — no
  config edit, no silent escape
- Per-entry overrides give laggards an explicit, individually-ratchetable
  debt entry in `.tdm.yaml`

### Harder / Trade-offs
- A second coverage dimension to maintain: package and by-design floors
  can both block a PR, and the fix for one may not satisfy the other
- Entries implemented across many files share one aggregate number, so a
  new low-coverage file can be masked by well-covered siblings until the
  aggregate sinks below the floor
- Non-Go artifacts stay ungated by design; the gate must not create false
  confidence that every ledger entry is coverage-checked

## Enforcement
- **Automated**: CI runs `coverage --by-design --gate` alongside the
  package gate in `make coverage-gate`; `internal/coverage` unit tests
  verify per-ID floor evaluation and `cmd/tdm` tests verify the exit-code
  contract (SPEC-048)
- **Review**: PRs lowering any by-design floor must cite a superseding
  ADR; floor raises are encouraged whenever measured coverage has headroom;
  overrides added for new laggards must state the classification per the
  ADR-0008 gap review
