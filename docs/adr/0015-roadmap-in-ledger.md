---
last-validated: 2026-08-05
phase: superseded
depends-on:
supersedes:
see-also: ADR-0001, ADR-0010
enforces:
---

# ADR-0015: Roadmap Representation in the Ledger

## Status
Superseded by ADR-0023

## Context
The ledger records only work that is planned, in progress, or done: every
REQ is `active`, every SPEC/DES `planned` or `implemented`. There is no
place for intended-but-not-started direction, so the project carries no
machine-visible roadmap — future work lives, if anywhere, in prose that
`tdm check` never sees, exactly the drift ADR-0004 argues against.

A roadmap must not weaken the traceability invariants. Two checker rules
constrain any representation: `uncovered-req` fires for an `active` REQ
with no spec, and `untested-spec` (plus `planned-without-work`) fires for
a `planned` SPEC that no in-progress work package claims. Pre-registering
future SPECs would therefore trip the gates or force premature work
packages. A decision is needed on how forward-looking intent is expressed
in the ledger without breaking either mode of `tdm check`.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Separate roadmap file (ROADMAP.md) | Keep future items in prose outside the ledger | A second source of truth `tdm check` cannot see; drifts from the ledger it purports to precede — the ADR-0004 failure mode |
| B: New checker statuses / a `roadmap` phase gate | Teach the checker a dedicated future state | Adds code and a rule for something the existing `deferred` status already models; more surface to maintain for no new signal |
| C: Pre-register future SPECs as `planned` | Express roadmap at spec granularity now | Trips `planned-without-work` (and strict `untested-spec`) unless a work package claims them, forcing premature packages; speculative specs rot |
| **D (chosen): deferred REQs carrying `phase`** | Future direction is REQ entries with `status: deferred` and a future `phase`; SPECs are created only at pick-up | ← adopted — zero code change, invariants already exempt deferred REQs |

## Decision
1. **Roadmap items are requirements, not specs.** Forward-looking
   direction is registered in `docs/ledger/requirements.yaml` as REQ
   entries with `status: deferred` and a `phase` greater than the current
   delivery phase (Phase 2 onward). `uncovered-req` checks only `active`
   requirements, so a deferred REQ needs no spec and is exempt in both
   normal and `--strict` mode.
2. **No speculative SPECs or DES.** Specs are still created at the moment
   work starts, per ADR-0010, so `planned` entries are always claimed by
   an in-progress work package and the granularity-gap and
   planned-without-work rules keep their meaning.
3. **Activation flow.** When a roadmap item is picked up: flip its REQ
   `deferred` → `active`, register the SPEC/DES it needs as `planned`,
   and create the work package that claims them — the ordinary
   start-of-work sequence. Completing the work flips those to
   `implemented` as usual.
4. **Semantics of `deferred`.** The status enum
   (`active | deferred | dropped`) has no separate "future" value;
   `deferred` covers both "paused" and "not yet started". A deferred REQ
   with a future `phase` reads as roadmap; the `phase` field is what
   distinguishes intended future work from shelved work.

## Consequences

### Easier
- The roadmap lives in the same ledger `tdm check` already validates; it
  cannot silently drift from delivered work
- Adding or reprioritizing future direction is a one-line status/phase
  edit reviewed like any ledger change
- No new checker code, rule, or status to maintain

### Harder / Trade-offs
- `deferred` is overloaded (paused vs. never-started); readers rely on
  `phase` to tell roadmap items from shelved ones — recorded here so the
  reading is not folklore
- Roadmap granularity is coarse (requirement-level only); finer intent
  cannot be expressed until work actually starts, by design

## Enforcement
- **Automated**: none added — the decision deliberately reuses existing
  invariants. `uncovered-req`'s active-only scope
  (`internal/checker/checker_chain.go`) is what makes deferred REQs safe,
  and its own tests already cover that exemption
- **Review**: a new deferred REQ must carry a future `phase`; reviewers
  reject `planned` SPECs that no work package claims and future work
  smuggled in as `active` requirements without a spec
