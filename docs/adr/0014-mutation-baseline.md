---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0008
supersedes:
see-also:
enforces: SPEC-050
---

# ADR-0014: Mutation Baseline — Accepted-Mutant Ledger and Diff

## Status
Accepted

## Context
ADR-0008 adopted mutation testing as a periodic manual practice
(SPEC-047): run `make mutation`, classify each lived mutant as missing
test, dead code, or accepted. Classifications land as free text in
work-package notes, so accepted equivalent mutants (currently four in
internal/coverage) must be re-recognized by hand on every run — the
reviewer re-derives last review's conclusions before seeing anything
new. The signal of a mutation run should be its delta, not its raw
list. A decision is needed on where accepted classifications live and
how a run is compared against them.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Free-text notes (status quo) | Keep classifications in work.yaml notes | Not machine-checkable; every run repays the full re-recognition cost |
| B: Inline code annotations | Mark accepted mutants with source comments gremlins could skip | gremlins has no such mechanism; comments would be decoration the tool ignores, drifting silently |
| C: Gate on mutation score | Fail below an efficacy threshold | Already rejected in ADR-0008 (too slow for CI); a score also cannot distinguish new regressions from known equivalents |
| **D (chosen): checked-in baseline + diff step** | Accepted mutants live in a YAML baseline; a diff subcommand fails only on lived mutants not in the baseline | ← adopted |

## Decision
1. **Baseline ledger**: accepted mutants live in
   `docs/ledger/mutation-baseline.yaml`, each entry keyed by
   `file:line` (repo-relative) plus mutant type, with a mandatory
   reason. The baseline is the durable record of SPEC-047 gap-review
   outcomes, replacing free-text notes for accepted classifications.
2. **Diff step**: `tdm mutation-diff [REPORT]` parses gremlins output
   (file argument or stdin) and fails (exit 1) only on LIVED mutants
   absent from the baseline. Known accepted mutants are reported as
   such; baseline entries not seen in the report are listed as stale
   information, never failures — a per-package run must not flag other
   packages' entries.
3. **Opt-in**: the baseline path is configured in `.tdm.yaml`
   (`mutation_baseline`); when unset the command reports SKIP and exits
   0, matching the lint-commits/lint-docs convention.
4. **`make mutation` integration**: the target captures gremlins output
   and pipes it through `mutation-diff`, so the manual cadence of
   ADR-0008 stays, but its outcome becomes pass/fail on new lived
   mutants instead of a list to eyeball.
5. **Maintenance rule**: accepting a new mutant means adding a baseline
   entry with its reason in the same change — reviewed like any ledger
   edit. Line numbers shift when files are edited; the stale listing
   plus the failing new-mutant report make re-baselining explicit
   rather than silent.

## Consequences

### Easier
- A mutation run answers "what changed since the last review?" directly;
  known equivalents no longer consume reviewer attention
- Accepted classifications carry reasons in one auditable file instead
  of being scattered across work-package notes
- New lived mutants produce a nonzero exit, so the manual run has an
  unambiguous outcome

### Harder / Trade-offs
- `file:line` keys are brittle against unrelated edits above them;
  shifted entries surface as stale + new pairs that need re-baselining
- The baseline can hide a real gap if a genuinely missing test is
  misclassified as accepted — the reason field and review are the
  countermeasure, same as ADR-0008's gap review
- Still not a CI gate: the diff only helps whoever runs `make mutation`

## Enforcement
- **Automated**: `make mutation` ends with `tdm mutation-diff`;
  `internal/mutation` unit tests and `cmd/tdm` CLI tests verify report
  parsing, baseline matching, stale listing, SKIP, and exit codes
  (SPEC-050)
- **Review**: baseline additions must state a reason and be justified
  as equivalent mutants per the SPEC-047 procedure; PRs removing
  entries should show the mutant is now killed
