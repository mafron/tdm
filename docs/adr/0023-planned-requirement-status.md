---
last-validated: 2026-08-05
phase: current
depends-on:
supersedes: ADR-0015
see-also: ADR-0001, ADR-0010
enforces: SPEC-067
---

# ADR-0023: `planned` Requirement Status — Registered Backlog as a First-Class State

## Status
Proposed

## Context
ADR-0015 represented roadmap items as `deferred` requirements carrying a
future `phase`, explicitly recording the trade-off that `deferred` is
overloaded (paused vs. never-started). That reading breaks at adoption
scale: a project importing a complete conformance checklist on day one
(262 requirements, issue #44) must register every not-yet-started entry
as `deferred` — a status that claims the work was paused — because
`uncovered-req` fires for every `active` requirement without a spec, and
the matrix hides everything that is not `active`. The workaround keeps
`tdm check` green by making the ledger lie, and the backlog invisible.
A decision is needed on how registered-but-unclaimed requirements are
expressed honestly.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Keep deferred+phase (ADR-0015) | Not-started items stay `deferred` with a future phase | Dishonest at bulk-import scale; the backlog is invisible in the matrix; `deferred` stops meaning anything |
| B: Exempt uncovered-req below a phase threshold | Teach the checker that future-phase actives need no spec | Encodes lifecycle policy in a check; `phase` becomes load-bearing magic that changes rule behavior |
| **C (chosen): `planned` requirement status** | Enum grows to `planned\|active\|deferred\|dropped`, symmetric with SPEC/DES `planned\|implemented` | ← adopted — one enum value, zero new checker rules, backlog renders |

## Decision
1. **Enum**: requirement status is `planned | active | deferred |
   dropped`. `planned` means registered and not yet claimed by work;
   `deferred` means paused after work started; `dropped` is unchanged.
2. **Checker**: `uncovered-req` keeps its active-only scope, so
   `planned` requirements are exempt in both normal and `--strict`
   mode. No new rule is added: a `planned` requirement with no work
   package claiming it is the normal state of a backlog, not a
   violation — which is also why the strict "planned requirement
   without work" check proposed in issue #44 is explicitly rejected
   (work packages claim specs/designs, not requirements).
3. **Rendering**: planned requirements appear in the CLI and web
   matrix, tagged as planned, without the NO SPECS alarm; the
   dashboard counts them separately.
4. **Metrics**: snapshots record `planned_req_count`. Coverage
   numerators and denominators stay active-only — a bulk-imported
   backlog must not dilute the coverage of work actually underway.
5. **Activation flow** (unchanged from ADR-0015): picking up a planned
   requirement flips it to `active`, registers its SPEC/DES as
   `planned`, and creates the work package that claims them.
6. **`phase` stays orthogonal**: it groups requirements by delivery
   phase and drives `--phase` filters; it no longer doubles as the
   marker distinguishing roadmap from shelved work.

## Consequences

### Easier
- Day-one import of a full requirement backlog keeps `tdm check` green
  without abusing `deferred`
- The backlog is visible in the matrix and dashboard from day one, and
  coverage growth over it is measurable (`planned_req_count` vs
  `covered_reqs`)
- `deferred` and `dropped` regain distinct, honest meanings

### Harder / Trade-offs
- One more status for readers of the ledger to know
- Matrix output grows with backlog size (mitigated by `--phase`)
- Existing ledgers using the ADR-0015 convention should migrate
  not-started `deferred` entries to `planned` for the statuses to read
  honestly (this repo's Phase-2 roadmap migrates in the same change)

## Enforcement
- **Automated**: ledger enum validation accepts the four statuses; an
  explicit checker test locks the `uncovered-req` exemption for
  `planned`; snapshot, matrix, dashboard, and CLI tests cover the
  separate counting and rendering (SPEC-067)
- **Review**: new not-started requirements enter as `planned`, not
  `deferred`; reviewers reject `deferred` on work that never started
  and `active` requirements smuggled in without a spec
