---
last-validated: 2026-07-11
phase: current
depends-on:
supersedes:
see-also: ADR-0001
enforces: SPEC-020, SPEC-025
---

# ADR-0002: TDM Extraction as Standalone Tool

## Status
Accepted

## Context

Traceability enforcement logic was originally embedded in the predecessor project. As the tool matured, it became clear that traceability checking is a general-purpose concern applicable to any project, not specific to the predecessor project's domain.

Continuing to couple traceability tooling with the predecessor project would limit adoption, conflate release cycles, and make it harder to dogfood the tool on itself.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Keep embedded in the predecessor project | Simpler, no extraction effort | Limits reuse; couples release cycles |
| Extract as a library | Import as a Go module | CLI UX matters; library alone insufficient for CI and developer workflow |
| **Extract as standalone CLI** | Single binary, own repo | ← adopted |
| Build as a platform service | Web API with database | Over-engineering for file-based traceability |

## Decision

Extract TDM as a standalone CLI tool with its own repository. Key design choices:

- **Single binary, CGO_ENABLED=0**: Zero runtime dependencies, trivial CI integration.
- **Single external dependency** (`gopkg.in/yaml.v3`): Minimizes supply chain surface.
- **Language-agnostic `Verifies:` directive**: Uses comment syntax native to each language (`//`, `#`), not a custom DSL.
- **Adoption levels (L0–L4)**: `tdm init --level N` scaffolds only what the project needs, from basic check to full work package management.

## Consequences

### Easier
- Any project can adopt TDM without importing the predecessor project
- TDM can dogfood itself (manage its own development with TDM)
- Independent release cycle and versioning

### Harder / Trade-offs
- Must maintain two repositories instead of one
- The predecessor project loses integrated traceability (must install TDM separately)
- Template files must be kept in sync with actual TDM behavior

## Enforcement
- **Automated**: `go build -o /dev/null ./cmd/tdm` in CI verifies single-binary build; `go list -m all` verifies dependency count
- **Review**: PRs adding new dependencies must justify why `gopkg.in/yaml.v3` alone is insufficient
