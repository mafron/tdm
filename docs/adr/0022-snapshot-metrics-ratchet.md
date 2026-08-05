---
last-validated: 2026-08-05
phase: current
depends-on: ADR-0008
supersedes:
see-also: ADR-0012, ADR-0014
enforces: SPEC-066
---

# ADR-0022: Snapshot Metrics Ratchet — Compare-Only Gate Against the Last JSONL Line

## Status
Accepted

## Context
The coverage gate (ADR-0008, ADR-0012) and the mutation baseline
(ADR-0014) guard test quality, but nothing guards the ledger-level
metrics themselves: covered requirements, implemented/tested specs and
designs, and the violation count can silently regress while every other
gate stays green. `tdm snapshot` already records exactly these metrics
as JSONL history, so the last committed line is a natural baseline.
Adopters wiring tdm into CI (issue #43) currently shell out with
`tail`/`sed` to build this comparison by hand. A decision is needed on
the gate's shape, its metric set, and how legitimate regressions are
recorded.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Nested verb `tdm snapshot diff` | Separate subcommand under snapshot | The CLI registry has no nested verbs; the first one would need new dispatch code and would be invisible to lint-docs (ADR-0013) |
| B: Gate and append | `--gate` compares, then records the current metrics | Self-defeating: a red run would record the regressed values as the new baseline, so the next run passes without any fix |
| C: `--allow-regress` escape flag | Explicit flag to accept a regression | A flag leaves no durable record; the committed JSONL line already is the auditable acceptance, mirroring the ADR-0014 baseline edit |
| **D (chosen): compare-only `--gate` flag** | `snapshot --gate` compares against the last JSONL line, never writes | ← adopted |

## Decision
1. **Shape**: `tdm snapshot --gate` reuses the full snapshot collection
   pipeline, then compares the freshly computed metrics against the last
   line of the metrics JSONL. Gate mode never appends and never creates
   the file.
2. **Metric set**: gated metrics are exactly `covered_reqs`,
   `impl_specs`, `tested_specs`, `impl_designs`, `tested_designs`
   (must not shrink) and `violation_count` (must not grow). Inventory
   counts (`req_count`, `active_req_count`, `spec_count`,
   `design_count`, `link_count`, `testable_*`) legitimately move both
   ways and are not gated.
3. **Old baselines**: JSONL lines predating a metric decode its field as
   zero; zero is a floor no current value can regress below, so old
   baselines can never produce a false failure — new metrics become
   gated from the first baseline line that records them.
4. **Missing baseline**: no metrics file, or an empty one, skips the
   gate (exit 0), matching the SKIP convention of lint-commits and
   mutation-diff. The gate self-activates the day a baseline line is
   committed.
5. **Accepting a regression**: there is no override flag. A legitimate
   drop (a requirement deferred, a spec superseded) is recorded by
   deliberately running plain `tdm snapshot` and committing the new
   baseline line — the dip stays visible in the metrics history and
   trend chart, reviewed like any ledger edit, exactly as accepted
   mutants enter the ADR-0014 baseline and coverage floors change under
   ADR-0008.

## Consequences

### Easier
- CI fails on metric regressions with a one-line delta instead of
  hand-rolled `tail`/`sed` pipelines
- Accepting a regression is a reviewable commit, not a CI flag lost in
  job logs
- The committed JSONL stays the single source of truth for "where the
  ratchet stands"

### Harder / Trade-offs
- Repos that never commit a snapshot line get a permanently skipping
  gate — activation is a deliberate act, not a default
- The baseline is the *last* line, not the historical maximum: a
  committed dip lowers the bar for subsequent runs (intended — that is
  what acceptance means, and the history keeps the dip auditable)
- Metrics move for reasons other than quality (e.g. a violation fixed
  by dropping a requirement shrinks `covered_reqs`); the gate forces
  such changes to also commit a fresh snapshot line

## Enforcement
- **Automated**: `internal/snapshot` unit tests and `cmd/tdm` CLI tests
  verify the gated metric set, regression detection, zero-value old
  baselines, SKIP, no-write behavior, and exit codes (SPEC-066);
  `make snapshot-gate` runs in `ci`
- **Review**: a commit that adds a metrics JSONL line showing a
  regression must state why the drop is legitimate; new metrics added to
  Snapshot should be classified as gated or inventory in SPEC-066
