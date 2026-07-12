---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0007
see-also: ADR-0001, ADR-0008
enforces: SPEC-039, SPEC-040, SPEC-041, SPEC-042
---

# ADR-0010: Work Package Model v2

## Status
Accepted

## Context

Work packages (spec.md / plan.md / status.yaml, SPEC-013) predate the
design ledger and the strict gate. Their prose now duplicates what the
ledger and ADRs record, and specification content ends up scattered across
requirements.yaml, specs.yaml, work spec.md, work plan.md, and ADRs — with
no tool able to tell which copy is authoritative.

Half of the duplication is forced by the tools themselves:

- A planned SPEC/DES fails `tdm check --strict` (untested-spec /
  untested-design), so specifications for not-yet-started work cannot live
  in the ledger; they get written into work prose instead.
- ADRs are append-only, so in-flight decision drafts also land in work
  prose rather than as Proposed ADRs.

The principle to restore: specifications belong to the ledger, decisions
belong to ADRs, and a work package is only a bundle of references plus
progress data. That requires co-evolving the checker so the ledger can
hold pre-work (planned) entries without breaking the strict gate.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | Keep prose, lint harder | Drift is structural: two sources of truth cannot be linted into one |
| B | YAML frontmatter inside spec.md | Still prose + data in one file; parsing is fragile and duplication remains |
| **C (chosen)** | Single work.yaml data manifest; ledger holds the specs | ← adopted |

## Decision

**Ledger-first work packages.** A work package is a directory under the
work dir containing a single `work.yaml` manifest with: `id` (equals the
directory name), `branch`, `status` (planned | in-progress | completed),
`specs` / `designs` / `adrs` (ledger and ADR references), `tasks` (id,
title, status: todo | done), and `notes` (the only prose field, reserved
for irreducible background). Specifications referenced by the package are
registered in the ledger as `planned` at work start and flipped to
`implemented` on completion; decisions are drafted as Proposed ADRs and
flipped to Accepted in the same completion batch.

**Strict exemption.** `tdm check --strict` exempts a planned SPEC/DES from
untested-spec / untested-design when an *in-progress* work package
references it. Packages with status planned or completed grant no
exemption. (`unimplemented-*` rules never applied to planned entries;
that is unchanged.)

**planned-without-work invariant.** A planned SPEC/DES not referenced by
any planned or in-progress work package is reported as
`planned-without-work` — a warning normally, an error under `--strict`
(same severity model as design-bypass). Planned packages count as claiming
so that queued, pre-registered work does not generate noise; the rule is
skipped entirely when the work dir does not exist, so repositories that do
not use work packages are unaffected.

**Legacy format is a read-only archive.** A directory without work.yaml is
linted under the unchanged legacy rules (spec.md sections, plan.md
sections, status.yaml task consistency). Existing legacy packages are
never converted, and no new legacy packages are created.

**Commit trailer validation.** `tdm lint-commits` validates commit
subjects in a revision range against the configured
`commit_trailer_pattern`. When the pattern captures a work slug and task
ID, they are cross-checked against v2 manifests (the task must exist in
the package's work.yaml). An unset pattern disables the command (same
opt-in model as the coverage gate, ADR-0008).

**Design prose.** The per-work `design/` directory convention is
abolished. Long-form design documents live as markdown under docs/ and are
connected to the ledger via `design_ref` (path#heading, validated by
broken-design-ref).

## Consequences

### Easier
- Zero-drift status: progress and scope are machine-checkable data.
- Pre-work specifications live in the ledger from day one; the strict gate
  stays usable throughout the work cycle.
- Completion is one mechanical batch flip (planned→implemented,
  Proposed→Accepted, work→completed) that lint-work verifies.

### Harder / Trade-offs
- Irreducible background must fit the `notes:` field; there is no longer a
  natural home for long work-scoped prose (by design).
- Two lint modes (legacy and v2) coexist indefinitely.
- The checker now reads work manifests, coupling `tdm check` output to the
  work dir's contents.

## Enforcement
- **Automated**: `tdm lint-work` (v2 manifest rules), `tdm check`
  (planned-without-work, strict exemption), `tdm lint-commits` (trailer
  pattern), `tdm lint-adr`.
- **Review**: new work uses work.yaml; no new legacy-format directories;
  completion PRs contain the full batch flip.
