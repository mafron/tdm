---
last-validated: 2026-07-14
phase: current
depends-on: ADR-0001
supersedes:
see-also: ADR-0004, ADR-0007
enforces: SPEC-053, SPEC-054, SPEC-055, SPEC-056, SPEC-057, SPEC-058
---

# ADR-0019: Ledger Prose and Strict Decoding

## Status
Accepted

## Context

`requirements.yaml` carries a `description` on all 15 entries. `model.Requirement`
has no field for it. `yaml.v3` discards unknown keys without complaint, so every
one of those descriptions has been silently dropped at load time since the ledger
was written. The prose reaches no surface: not `tdm req`, not the web dashboard,
not `tdm json`. It has been dead text in a file the author believed was live.

This is the failure mode TDM exists to prevent, occurring inside TDM. ADR-0004
argues that prose rots because nothing verifies it, and that the remedy is to
encode what matters as machine-checked rules. A loader that accepts a key it
does not understand — and says nothing — is a rot machine: it lets the ledger and
the model drift apart with no signal at any point. The bug is not that someone
forgot a struct field. The bug is that forgetting was survivable.

Two things follow, and they are separable but pointless apart. Prose must have a
home in the model, or there is nothing to surface. And the loader must reject what
it cannot represent, or the next field to go missing will go missing just as
quietly.

There is a third question underneath: where does prose belong at all? ADR-0004
classifies documentation as derivable, verifiable, immutable, or irreducible.
A requirement's rationale — *why* this requirement exists, in the author's words —
is irreducible: no test can derive it and no rule can verify it. It belongs
somewhere durable and adjacent to the entry it explains. Two homes are defensible:
inline in the ledger, or in a prose document the ledger points at. The existing
model already anticipates the second (`Requirement.Source`, `Spec.DesignRef` are
`RefList` fields resolving `path#heading`), but no ledger entry uses them, and
`internal/refs` can only confirm a heading exists — it cannot read what is under it.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Delete the `description` keys | Accept that the ledger holds identifiers, not prose | Throws away 15 authored rationales and leaves TDM unable to answer "why does this requirement exist?" — the question traceability is for |
| Add `Description`, leave the loader permissive | Fix the symptom | The next dropped field is silent too. Fixes one bug, preserves the class |
| Move all prose to documents, link via `source:` | Ledger stays identifiers-only; prose lives in Markdown | Forces a file per rationale; a two-sentence "why" does not warrant a document, and the indirection makes the common case worse |
| **Both homes, strict loader** | Short prose inline (`description`); long-form prose in documents reachable via `source:` / `design_ref:`, with the referenced section readable, not merely checkable. Loader rejects unknown keys | ← adopted |

## Decision

**1. Prose is first-class in the ledger.** `Requirement`, `Spec`, and `Design`
each carry a `description`: the irreducible "why", in the author's words, held
next to the entry it explains. It is optional — an entry whose title says
everything needs no more.

**2. The loader is strict.** The ledger decoder rejects any key it cannot
represent. A misspelled or unknown field is a load error naming the file and the
key, not a silent drop. This is what makes (1) hold: a field can no longer be
authored into a void.

**3. Long-form prose is reachable, not merely checkable.** `internal/refs` gains
section extraction: given `path#heading`, return the prose under that heading, up
to the next heading of the same or higher level. `source:` and `design_ref:` stop
being assertions that a document exists and become a way to read it. An entry
whose rationale needs a page rather than a sentence points at that page, and every
surface can render it in place.

**4. Every surface shows the prose.** The web dashboard gains a requirement detail
view — requirements were the only ledger entity without one — and the spec and
design detail views render `description` and any resolved section. The CLI gains
`tdm req <ID>`, matching `tdm spec <ID>` and `tdm des <ID>`. Prose that no surface
renders is prose that will rot again.

**5. The web layer never opens a path it was handed.** A file is viewable only if
it is already a member of a set TDM derived for itself: a ledger `source` /
`design_ref` target, or a file the scanner linked via `Verifies:` / `Implements:`.
The viewer resolves an entry ID to a path; it never accepts a path as input. Path
traversal is not filtered — it is unrepresentable, because there is no input to
traverse with.

## Consequences

### Easier
- The "why" behind a requirement is finally answerable from the tool that claims
  to trace requirements.
- A ledger key that the model cannot hold now fails loudly at load, so this class
  of drift cannot recur — including in adopters' ledgers, where it was equally
  silent.
- Rationale that outgrows a sentence has somewhere to go, and pointing at it costs
  one line.

### Harder / Trade-offs
- **Strict decoding is a breaking change.** A ledger carrying an extra key loads
  today and fails after this change. That is the point — the key was doing nothing
  — but an adopter will experience it as a break, and the error message has to be
  good enough to make the fix obvious.
- Prose in the ledger will rot like all prose. Nothing verifies that a description
  still describes its entry. This ADR buys visibility, not freshness; it does not
  pretend otherwise.
- Two homes for prose is a choice adopters must now make. The rule of thumb —
  a sentence inline, a page in a document — is guidance, not a constraint, and
  guidance drifts.

## Enforcement
- **Automated**: a ledger fixture with an unknown key must fail to load, and the
  error must name the offending key. A test asserts that every `description` in
  the repository's own ledger reaches the rendered surface, so a field that stops
  being displayed fails CI rather than disappearing. A test asserts the web viewer
  rejects a path that is not in the ledger-or-scanner set, including one that
  resolves inside the repository — membership, not containment, is the rule.
- **Review**: reject a new ledger field that the model does not hold. Reject a web
  handler that takes a filesystem path from a query parameter, however carefully
  it sanitizes it.
