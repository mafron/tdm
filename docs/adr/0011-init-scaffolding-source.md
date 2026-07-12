---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0010
see-also: ADR-0008, ADR-0009
enforces: SPEC-045
---

# ADR-0011: Init Scaffolding Source and Full Process Level

## Status
Accepted

## Context

`tdm init` scaffolds projects from string constants inside cmd_init.go,
while a parallel `templates/` directory at the repository root carries
near-identical copies for manual distribution. The two have already
drifted twice (docs/spec naming survived ADR-0009; the work-rule skill
survived ADR-0010) because nothing ties them together.

Separately, init Level 4 ("Full Process") has never scaffolded anything
beyond Level 3 — it was deliberately left empty until the v2 work
workflow (ADR-0010) had seen real use. It now has: the tdm-work skill
drove a full package cycle end to end.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | Keep consts and templates/ in parallel | Proven to drift; no check ties them |
| B | Load templates from disk at runtime | Breaks the single-binary requirement (REQ-N-001) |
| **C (chosen)** | go:embed one template tree under cmd/tdm/templates/, init reads only from it | ← adopted |

## Decision

**Single scaffold source.** The template tree moves to
`cmd/tdm/templates/` and is compiled into the binary with `go:embed`
(stdlib only — REQ-N-001 holds). The scaffold constants in cmd_init.go
are deleted; `tdm init` reads every file it writes from the embedded
tree. The root-level `templates/` directory is removed.

**Level 4 definition.** Full Process scaffolds, on top of Level 3, the
agent workflow assets: `.claude/skills/tdm-work/SKILL.md`,
`.claude/skills/tdd-workflow/SKILL.md`, and `CLAUDE.md`. The scaffolded
`.tdm.yaml` keeps `commit_trailer_pattern` commented at every level —
trailer linting stays opt-in (same model as the coverage gate,
ADR-0008); Level 4's next-steps output points to it.

## Consequences

### Easier
- Scaffolds cannot drift from the distributed templates — they are the
  same bytes.
- Level 4 delivers the complete ledger-first workflow out of the box.

### Harder / Trade-offs
- Template edits require a rebuild to take effect (acceptable: init runs
  from a released binary).
- Binary grows by the embedded tree size (a few KB).

## Enforcement
- **Automated**: cmd/tdm init tests assert per-level scaffold sets and
  that Level 4 writes the skills and CLAUDE.md.
- **Review**: no new scaffold constants in cmd_init.go; template changes
  land in cmd/tdm/templates/ only.
