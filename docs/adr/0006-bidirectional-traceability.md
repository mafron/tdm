---
last-validated: 2026-07-11
phase: current
depends-on: ADR-0001, ADR-0003
supersedes:
see-also: ADR-0005
enforces: SPEC-028, SPEC-029, SPEC-030, SPEC-031, SPEC-032
---

# ADR-0006: Bidirectional Traceability via Implements Directive

## Status
Accepted

## Context
TDM enforces traceability from specs to tests via `// Verifies: SPEC-NNN` directives, but has no mechanism to verify that implementation code is linked to specs. This creates a blind spot: source files can exist without any spec coverage, and `tdm check` reports zero violations despite incomplete traceability. The chain REQ -> SPEC -> Test is verified, but SPEC -> Implementation is not, making the tool unable to fulfil its core purpose of full traceability enforcement.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Convention-based mapping | Infer spec linkage from package/file naming | Fragile, requires naming conventions that break under refactoring |
| Config-based mapping | YAML file mapping specs to source files | Drifts from code, no locality — developers forget to update |
| **Implements directive (chosen)** | `// Implements: SPEC-NNN` comments in source files | Adopted: mirrors existing Verifies pattern, co-located with code, language-agnostic |
| Exported-function analysis | Require every exported function to have a directive | Too granular for helpers and internal utilities |

## Decision
Introduce `// Implements: SPEC-NNN` directives for source files, mirroring the existing `// Verifies: SPEC-NNN` pattern for tests. The scanner will collect these from non-test source files, and the checker will enforce three new invariants:

1. **unlinked-source**: Every source file in `source_dirs` with a recognized extension must have at least one `// Implements:` directive.
2. **unimplemented-spec**: Every spec with `status: implemented` must have at least one `// Implements:` reference from source code.
3. **dangling-impl-ref**: Every `// Implements:` reference must point to an existing spec.

Granularity is file-level: a single `// Implements:` comment anywhere in a file is sufficient. Multiple directives per file are allowed for files implementing multiple specs.

Recognized source extensions are hardcoded to match the scanner's existing language support: `.go`, `.py`, `.ts`, `.js`, `.rs`, `.rb`.

## Consequences

### Easier
- Full bidirectional traceability: every spec has both implementation evidence and test evidence
- `tdm check` catches unspecified code, preventing spec drift
- Impact analysis becomes precise rather than heuristic-based
- New developers can trace from any source file to its spec and from any spec to its implementation

### Harder / Trade-offs
- Annotation burden: every source file must carry an `// Implements:` directive
- Initial adoption cost: existing codebases will see many `unlinked-source` violations on first check
- File-level granularity is coarser than function-level — a file may implement only part of a spec

## Enforcement
- **Automated**: `tdm check` validates all three invariants; CI integration catches regressions
- **Review**: PRs adding new source files must include `// Implements:` directives; PRs adding new specs must have corresponding implementation references
