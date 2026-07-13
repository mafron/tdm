---
last-validated: 2026-07-13
phase: current
depends-on:
supersedes:
see-also: ADR-0001, ADR-0002, ADR-0004
enforces:
---

# ADR-0018: Predecessor Project Anonymization

## Status
Accepted

## Context

TDM was extracted from a predecessor project, and ADR-0001 and ADR-0002 record
that provenance by name. Recording where a decision came from is exactly what
ADRs are for, and the extraction history is a legitimate part of the design
record.

The predecessor is not public. Naming it in a public repository discloses the
existence of an unreleased project — a disclosure that carries no benefit to a
reader of TDM, because the argument in both ADRs never depends on *which*
project it was. ADR-0001 argues that `commit_trailer_pattern`, `ReviewItem`,
and the `branch` field are workflow concepts inherited from an upstream tool
rather than universal traceability concerns; ADR-0002 argues that traceability
checking is general-purpose and should not be coupled to any single consumer.
Both arguments survive intact when the name is replaced with a generic
reference.

This creates a direct conflict with the append-only rule in CLAUDE.md, which
forbids editing an existing ADR's body. That rule exists to keep the decision
record honest — a decision that can be quietly rewritten is not a record. But
the rule cannot be absolute: a repository that can never redact a disclosure in
an immutable file has no path to publication at all. The resolution is to make
the redaction itself a recorded decision, so the edit is authorized in the open
rather than performed silently.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Leave the name in place | Do nothing; accept the disclosure | Discloses an unreleased project with no benefit to the reader |
| Silently edit ADR-0001/0002 | Replace the name, record nothing | Violates append-only; an unrecorded rewrite of a decision record is exactly what the rule forbids |
| Supersede ADR-0001/0002 with rewritten copies | Issue new ADRs carrying the same arguments, anonymized | Duplicates two long ADRs to change one noun; `supersedes` would falsely imply the decisions themselves changed |
| **Authorize a scoped redaction by ADR** | Record the redaction as a decision; apply it as a name-only substitution | ← adopted |

## Decision

Replace every occurrence of the predecessor project's name with **"the
predecessor project"** (and its adjectival form, "predecessor-specific")
across the repository, including the bodies of ADR-0001 and ADR-0002.

This ADR is the authorization for that edit. The append-only rule in CLAUDE.md
stands; this is a named exception to it, scoped as follows:

- **Permitted**: substituting the proper noun with a generic reference.
- **Not permitted**: altering any argument, alternative, decision, or
  consequence in the redacted ADRs. The substitution must be semantically
  transparent — a reader must reach the same conclusion from the redacted text
  as from the original.

No other redaction is authorized by this ADR. A future redaction of different
content requires its own ADR.

## Consequences

### Easier
- The repository can be published without disclosing an unreleased project.
- The extraction provenance is still recorded, so ADR-0001's and ADR-0002's
  reasoning remains legible: a reader learns that TDM was carved out of an
  earlier tool and why that shaped the data model.
- The precedent is explicit. A future redaction has a template to follow and a
  rule to obey, rather than a judgement call made under pressure.

### Harder / Trade-offs
- The append-only guarantee is now "append-only, except where an ADR authorizes
  otherwise". That is weaker than an absolute rule, and its integrity depends on
  redactions staying scoped and recorded.
- Git history still contains the original name. This ADR redacts the working
  tree, not the past; anyone reading `git log -p` will find it. A history
  rewrite was judged disproportionate for a project name, but this means the
  redaction is a courtesy, not a guarantee.
- "The predecessor project" is less specific than a name, so a reader cannot
  tell whether two ADRs refer to the same upstream. They do.

## Enforcement
- **Automated**: none. The substitution is a one-time edit; a lint rule
  forbidding a string that no longer appears in the tree would assert nothing.
  `tdm lint-adr` continues to validate the redacted ADRs' structure.
- **Review**: reject any edit to an existing ADR's body that is not authorized
  by an ADR naming the edit. When authorizing a redaction, check that the
  substitution changes no argument — diff the before and after and confirm the
  reasoning is untouched.
