---
last-validated: 2026-07-11
phase: current
depends-on: ADR-0002
supersedes:
see-also: ADR-0001
enforces: SPEC-016, SPEC-019
---

# ADR-0004: Documentation Strategy (docs-in-agent-era)

## Status
Accepted

## Context

AI coding assistants generate and consume documentation at unprecedented speed, making traditional documentation maintenance unsustainable. Documents drift from code within days. The question is not "what to document" but "what NOT to document" — and where each type of information should live.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Comprehensive docs | Document everything in Markdown | Drifts immediately; agents read code faster than docs |
| No docs | Code is the only documentation | Loses architectural reasoning (the "why") |
| Wiki-based | External wiki for all documentation | Disconnected from code; no version control |
| **4-category classification** | Derivable / Verifiable / Immutable / Irreducible | ← adopted |

## Decision

Classify all potential documentation into four categories with different handling:

1. **Derivable** — Information that can be read from code, git history, or tool output. Do not write; code is the source of truth. Examples: API signatures, module structure, recent changes.

2. **Verifiable** — Constraints and rules that can be machine-checked. Encode as tests or lint rules rather than prose. Examples: ID format rules (`tdm check`), ADR structure (`tdm lint-adr`), work package completeness (`tdm lint-work`).

3. **Immutable records** — Decisions and their reasoning, recorded once and never modified. Keep as ADRs in `docs/adr/` with append-only semantics. The `## Status` and frontmatter may be updated; the body is immutable.

4. **Irreducible** — Information that is neither derivable from code nor encodable as tests, yet necessary for understanding. Keep as prose with freshness frontmatter (`last-validated` date). Examples: methodology overview, onboarding guide.

## Consequences

### Easier
- Near-zero documentation maintenance burden
- AI assistants find authoritative information in code, not stale docs
- ADR append-only rule prevents silent history rewriting

### Harder / Trade-offs
- New contributors must learn to read code as primary documentation
- Some context (design rationale) only exists in ADRs, not in code
- Freshness frontmatter requires periodic review of irreducible docs

## Enforcement
- **Automated**: `tdm lint-adr` validates ADR structure; CLAUDE.md "Do NOT" rules prevent derivable doc creation
- **Review**: PRs adding `.md` files outside `docs/adr/` or `docs/work/` should justify why the content is irreducible
