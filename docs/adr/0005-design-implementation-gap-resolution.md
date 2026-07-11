---
last-validated: 2026-07-11
phase: current
depends-on: ADR-0001, ADR-0003
supersedes:
see-also: ADR-0002
enforces: SPEC-021, SPEC-022, SPEC-023, SPEC-024
---

# ADR-0005: Design-Implementation Gap Resolution

## Status
Accepted

## Context

A three-round external technical evaluation identified a pattern: TDM's ADRs establish sound architectural policies, but the implementation does not fully follow through. Specific gaps:

1. **`source_dirs` dead config**: ADR-0001's config design includes `source_dirs`, and `tdm init` writes it to `.tdm.yaml`, but the scanner ignores it entirely — `CollectTestLinks` always walks from root.
2. **`migrate-progress` unimplemented**: ADR-0001 references `tdm migrate-progress` as a one-time migration tool from the old `progress.json` format, but no such command exists in the CLI dispatch.
3. **Scanner accuracy gaps**: ADR-0003 acknowledges "regex scanner may produce false positives for complex non-Go patterns" in general terms, but specific holes remain: Rust `fn` keyword not matched, Go AST only reading the first `Verifies:` line, Python decorator lookahead too short.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Leave gaps as-is | Accept design-ahead-of-implementation as natural | Evaluation showed this erodes technical credibility; "dead config" is a user-facing defect |
| Remove unimplemented features from config/docs | Delete `source_dirs` from config, strike `migrate-progress` from ADR-0001 | Deleting a useful feature because it's unwired wastes the design work |
| **Wire implementations to match policy** | Implement `source_dirs`, fix scanner gaps; formally deprecate `migrate-progress` | ← adopted |

## Decision

1. **Wire `source_dirs`** into `scanner.Config` and `CollectTestLinks`. When `source_dirs` is non-empty, scan only the specified directories; when empty, fall back to root-walk (backward compatible).

2. **Formally deprecate `migrate-progress`**. TDM was extracted as a standalone tool (ADR-0002) with no existing users of the old `progress.json` format. The migration tool serves no purpose. It is removed from planned work. ADR-0001's reference to it is now historical context, not a commitment.

3. **Close scanner accuracy gaps** under ADR-0003's existing hybrid architecture:
   - Add `fn` to `funcPattern` for Rust support.
   - Change `extractVerifiesFromDoc` to accumulate all `Verifies:` lines, not just the first.
   - Extend `findNextFunc` lookahead and skip comment/decorator lines.

## Consequences

### Easier
- `.tdm.yaml` settings work as documented — eliminates "write it but it does nothing" confusion
- Scanner covers Rust projects without function name fallback to `line:N`
- Multiple `Verifies:` lines on one Go function are all captured
- ADR backlog is clean: no more phantom commands in planned work

### Harder / Trade-offs
- `source_dirs` wiring touches call sites across `cmd/` and `internal/web/`
- Extended lookahead may increase false positive rate for function detection in edge cases
- Accumulating all `Verifies:` lines changes behavior for any existing function with multiple lines (previously silent data loss)

## Enforcement
- **Automated**: `TestCollectTestLinksSourceDirs` verifies `source_dirs` filtering; `TestScanGoFileAST_multiVerifies` verifies multi-line accumulation; `TestCollectTestLinksRust` verifies `fn` keyword; `tdm check --strict` catches any untested spec
- **Review**: New config fields must have corresponding scanner/checker wiring before merge
