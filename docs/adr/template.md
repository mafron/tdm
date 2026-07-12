---
last-validated: YYYY-MM-DD
phase: current
depends-on:
supersedes:
see-also:
enforces:
---

# ADR-NNNN: <title>

## Status
Proposed

## Context
<!-- Why is this decision needed? What is the problem or constraint? -->

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | ... | ... |
| B | ... | ... |
| **C (chosen)** | ... | ← adopted |

## Decision
<!-- What was decided and why? -->

## Consequences

### Easier
- ...

### Harder / Trade-offs
- ...

## Enforcement
- **Automated**: <!-- CI checks, lint rules, tests that verify this decision -->
- **Review**: <!-- What reviewers should look for in PRs related to this decision -->

<!--
What does NOT belong in an ADR:
- DDL / schemas (put in migrations, reference via See also)
- File paths or function signatures (they drift from code)
- Runbook procedures (put in ops docs)
- Experiment data (put in probe logs)
- In-flight design proposals (draft a Proposed ADR, or write markdown under docs/ linked via ledger design_ref)

Pre-PR check:
  tdm lint-adr
-->
