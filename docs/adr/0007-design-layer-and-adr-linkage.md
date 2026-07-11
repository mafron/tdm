---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0001, ADR-0006
supersedes:
see-also: ADR-0005
enforces: SPEC-033, SPEC-034, SPEC-035, SPEC-036
---

# ADR-0007: Design Layer and ADR Enforces Linkage

## Status
Accepted

## Context
The artifact chain is REQ -> SPEC -> implementation/tests. Checker invariants are boolean per spec: one `// Verifies:` or `// Implements:` reference anywhere satisfies the spec. When a spec is coarse-grained — SPEC-020 aggregates eleven CLI files, SPEC-014 six web files — the checker cannot see that individual files lack tests. The granularity gap is structural: there is no artifact between a spec and the files realizing it. Separately, ADRs record decisions but have no machine-checked link to the artifacts they govern, so a decision can silently lose its enforcing specs.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Finer-grained specs | Split coarse specs into one spec per file | Conflates requirement-facing specs with implementation structure; spec ledger bloats and REQ mapping degrades |
| Per-file test coverage rule | Require every source file to have a sibling test file | Blind to intent; fails for files legitimately verified together or manually |
| Function-level directives | Require Implements on every function | Rejected in ADR-0006 as too granular; same reasoning applies |
| **Design layer (chosen)** | Optional DES entities between SPEC and files, with own verify/status and invariants | Adopted: granularity is opt-in per spec, checker gains per-design visibility |

## Decision
Introduce a design entity `DES-NNN` as an optional layer between specs and implementation:

1. Designs live in `designs.yaml` under `spec_dir`, loaded like `review-items.yaml`: absent file is fine, present file must parse and validate. Each design has `id`, `title`, `spec` (single parent), optional `design_ref`, `verify` (test|manual), `status` (planned|implemented).
2. Source files and tests reference designs with the existing directive syntax: `// Implements: DES-NNN`, `// Verifies: DES-NNN`. The scanner already treats IDs as opaque strings; no scanner change.
3. New invariants: **orphan-design** (parent spec missing), **untested-design** and **unimplemented-design** (per-design analogues of the spec invariants), **granularity-gap** (spec with 3+ directly-linked implementation files but no designs), **design-bypass** (direct `Implements: SPEC-NNN` to a spec that has designs; strict mode only during migration), **adr-dangling-enforces** (see 5). DES IDs join the existing `bad-id-format` / `duplicate-id` checks.
4. Existing invariants become design-aware: a spec with designs delegates its untested/unimplemented obligations to its designs; dangling reference checks accept DES IDs; `broken-design-ref` validates design `design_ref` entries.
5. Violations carry a severity; `granularity-gap` reports as a warning and does not affect the exit code. All other invariants remain errors.
6. ADR frontmatter gains an `enforces` key listing the SPEC/DES IDs that implement the decision. The checker validates referenced IDs exist (**adr-dangling-enforces**). The field is optional per ADR.

Design decomposition is deliberately optional: fine-grained specs stay two-level; only coarse specs pay the annotation cost. `design-bypass` starts strict-only and is promoted to a default error once migration of existing coarse specs completes.

## Consequences

### Easier
- Per-file test gaps inside coarse specs become visible (`untested-design`)
- The granularity gap itself is detected and reported as a warning
- ADR decisions are linked to the artifacts enforcing them, and the link is checked
- Existing projects without `designs.yaml` are unaffected

### Harder / Trade-offs
- A fourth artifact type to maintain; designs can drift from real file structure
- Two-step traceability for decomposed specs (REQ -> SPEC -> DES -> file)
- Severity introduces a second violation class that CI configs must be aware of
- Warning-level findings can be ignored indefinitely

## Enforcement
- **Automated**: `tdm check` validates all design invariants and `adr-dangling-enforces`; `tdm lint-adr` accepts and validates the `enforces` frontmatter key; ledger loading rejects invalid design enums
- **Review**: PRs adding 3+ implementation files to one spec should decompose it into designs; PRs adding ADRs should populate `enforces` when the decision is spec-backed
