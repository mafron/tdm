---
last-validated: 2026-07-11
phase: current
depends-on:
supersedes:
see-also: ADR-0005, ADR-0006
enforces: SPEC-013, SPEC-015, SPEC-017, SPEC-018
---

# ADR-0001: Data Model and Format Redesign

## Status
Accepted

## Context

TDM was extracted from the predecessor project. The current data model inherits several predecessor-specific conventions without critical evaluation:

1. **Format inconsistency**: Ledgers use YAML, progress uses JSON, snapshots use JSONL, docs use Markdown — but the JSON choice for progress has no rationale. It is the only human-edited structured file that isn't YAML.

2. **`progress.json` duplicates `spec.md`**: Work packages already define tasks in `docs/work/<name>/spec.md` under `## Tasks`. The separate `progress.json` is a second source of truth for the same data, requiring manual synchronization.

3. **Predecessor workflow baked into core**: `commit_trailer_pattern` (the `[spec:XXX task:XXX]` convention), `ReviewItem` as a first-class model entity, and the `branch` field in progress are all predecessor-specific workflow concepts — not universal traceability concerns.

4. **No schema documentation**: `.tdm.yaml` fields, ledger YAML structure, and progress JSON structure are undocumented. Adopters must read Go struct tags to understand expected formats.

5. **Config mixes concerns**: Scanner internals (`comment_prefixes`, `verifies_pattern`) sit alongside directory paths. Most users should never need to touch scanner regex.

### Prior art consulted

| Tool / Standard | Key insight adopted | What we rejected and why |
|---|---|---|
| **Doorstop** (v3.1) | Fixed core attributes (id, text, links, active, reviewed) + arbitrary custom YAML KVPs. Three-bucket config (`attributes.defaults`, `.reviewed`, `.publish`) governs how custom fields behave without polluting core logic. SHA256 fingerprint for review change detection. | One-file-per-item (filename = UID) — too much filesystem overhead for ledger-scale projects. Custom attributes are not typed or validated by Doorstop itself. |
| **StrictDoc** (v0.21.x) | Two-tier grammar: implicit default grammar works out-of-box, explicit `[GRAMMAR]` blocks add typed custom fields (String, SingleChoice, MultipleChoice) with mandatory/optional marking. Custom relation roles (`verifies`, `implements`, `satisfies`) because industries use different naming. All fields optional except STATEMENT-or-TITLE. Strict text-file + Git storage. | Custom SDoc markup — rejected YAML/TOML as "designed for config/serialization, not documents with hundreds of requirements." TDM's ledger scale (tens, not hundreds) makes YAML viable. Full document-tree model is heavier than TDM needs. |
| **Sphinx-needs** (v8.1.x) | Built-in core fields + `needs_fields` config for user-defined fields with schema/type/default. Five default need types (req, spec, impl, test, need) — custom types via `needs_types` with directive, prefix, color. | Tied to Sphinx/RST ecosystem. Embeds requirements inside docs rather than maintaining a separate ledger — conflates documentation with traceability data. |
| **ReqIF** (OMG 1.2) | Separation of SpecType (schema/field definitions) from SpecObject (instance data); explicit optionality per field. | XML-based, enterprise-weight — format is wrong for a CLI tool. Verification failed to confirm specific schema details from the standard. |
| commitlint / semantic-release | Core is a rule engine; conventions are injected via `extends` presets, not hardcoded defaults | Full plugin system is overengineered for TDM's scope |
| ESLint / Renovate | JSON Schema for YAML config enables IDE completion; layered config with sensible defaults | Dynamic `extends` resolution adds dependency complexity |
| Hugo / Jekyll | YAML frontmatter + Markdown body for structured-yet-readable documents | Frontmatter is for metadata, not primary data storage |

**Cross-cutting pattern**: All three file-based tools (Doorstop, StrictDoc, Sphinx-needs) share the same architectural principle — a small set of reserved core fields for universal traceability paired with an explicit extensibility mechanism for project-specific fields. This validates TDM's Principle 2 (core vs extension separation) as an industry-recognized pattern, not an idiosyncratic choice.

**Sources**: Doorstop docs (doorstop.readthedocs.io), StrictDoc user guide + discussion #515 + SDOC-SSS spec, Sphinx-needs configuration docs. Claims adversarially verified (3-vote, 19/25 survived).

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Migrate progress.json to YAML only | Change format from JSON to YAML, keep separate file | Still duplicates spec.md tasks; doesn't address the structural problem |
| B: Derive progress from spec.md only | Parse `## Tasks` checkboxes and frontmatter; eliminate progress file entirely | Mixes immutable spec with mutable progress in one file; git history becomes noisy with checkbox updates indistinguishable from spec changes; different lifecycles and granularity warrant separate files |
| **C: Three-file separation by mutability** | `spec.md` (immutable definition), `plan.md` (semi-stable task breakdown), `status.yaml` (mutable state); `progress.json` eliminated; config restructured into core/extensions | ← adopted |
| D: Keep current model, add documentation only | Document existing formats without changing them | Doesn't solve the duplication or predecessor coupling |

## Decision

Redesign the data model around three principles:

### Principle 1: One source of truth per concern

Each piece of data lives in exactly one place. The format follows from the data's nature:

| Data type | Format | Rationale |
|---|---|---|
| Structured ledgers (REQ, SPEC) | YAML | Human-edited, schema-validatable, consistent with config |
| Configuration | YAML | Industry standard for dev tool config |
| Architecture decisions | Markdown | Prose-heavy, append-only records |
| Work package spec | Markdown | Prose-heavy definition (scope, specs); immutable after approval |
| Work package plan | Markdown | Task breakdown and approach; semi-stable |
| Work package status | YAML | Pure mutable state (completion, branch); frequent updates isolated from spec |
| Time-series metrics | JSONL | Append-only, machine-generated, line-per-record for easy diffing |

**Eliminated**: `progress.json` — replaced by per-work-package `status.yaml`.

### Principle 2: Separate core traceability from workflow extensions

The data model splits into two layers:

**Core** (always available, format-stable):
- Requirements ledger (`requirements.yaml`)
- Specifications ledger (`specs.yaml`)
- Test links (scanned from source, not stored)
- 8 invariant checks

**Extensions** (opt-in, loaded only when present):
- Review items (`review-items.yaml`) — loaded if file exists, ignored otherwise
- Work packages (`docs/work/`) — loaded if directory exists
- Commit trailer matching — configured only if user defines a pattern
- Metrics snapshots — recorded only when `tdm snapshot` is run

### Principle 3: Config expresses intent, not internals

Restructure `.tdm.yaml` into semantic groups:

```yaml
# --- Core: where traceability data lives ---
spec_dir: docs/spec        # default
adr_dir: docs/adr          # default

# --- Scanner: where and how to find test links ---
source_dirs: [internal, cmd, src, lib]   # default
test_patterns: ["*_test.go"]             # default; per-language

# --- Extensions (omit to disable) ---
work_dir: docs/work
# commit_trailer_pattern: '\[spec:(\S+)\s+task:(\S+)\]'  # no default
```

**Removed from defaults**:
- `progress_file` — eliminated; progress derived from work packages
- `commit_trailer_pattern` — no default; user defines if needed
- `comment_prefixes` — scanner internal; derive from `test_patterns` file extensions
- `verifies_pattern` — scanner internal; the `Verifies:` directive syntax is part of TDM's specification, not a user-configurable pattern
- `design_dir` — unused in any current code path

### Principle 4: Separate work packages by mutability

Work package data has three distinct lifecycles. Mixing them in one file produces noisy git history where spec changes (significant) are indistinguishable from task completion updates (routine). Each lifecycle gets its own file:

```
docs/work/<name>/
├── spec.md        # Immutable after approval
├── plan.md        # Semi-stable (optional, already exists)
└── status.yaml    # Frequently updated
```

**`spec.md`** — WHAT and WHY (immutable after approval):
```markdown
## Scope
...

## Specs
- SPEC-042: ...
- SPEC-043: ...
```

**`plan.md`** — HOW (semi-stable, defined during planning):
```markdown
## Background
...

## Approach
...

## Tasks
- T-1: Setup project structure
- T-2: Implement core logic
- T-3: Add tests
```

**`status.yaml`** — WHERE we are (frequently updated, pure state):
```yaml
status: in-progress
branch: feature/foo
completed: [T-1]
```

Design rationale:
- **`spec.md` git history** records only specification changes — each diff is a meaningful design decision
- **`plan.md`** defines task identifiers and breakdown; changes are occasional and deliberate
- **`status.yaml`** absorbs all routine state updates; YAML rather than Markdown because status is pure structured data with no prose component
- Task IDs (`T-N` or `T-N.N`) are defined in `plan.md` and referenced in `status.yaml` — the definition/state boundary is explicit
- `progress.json` is eliminated entirely; `tdm` aggregates `status.yaml` files across work packages for dashboard views

### Migration path

1. Existing `progress.json` users: `tdm migrate-progress` (one-time) splits data into per-work-package `status.yaml` files
2. Config fields removed from defaults but still accepted if present (deprecation warnings for 2 minor versions)
3. `ReviewItem` loading unchanged (already optional); documented as extension

## Consequences

### Easier
- New adopters need only YAML ledgers and Markdown — no JSON format to learn
- `spec.md` git history shows only meaningful spec changes, not routine task updates
- `status.yaml` is trivially parseable structured data — no Markdown checkbox parsing ambiguity
- Config is smaller; most projects need only `spec_dir` and `source_dirs`
- The predecessor project can keep its `commit_trailer_pattern` in its own `.tdm.yaml` without polluting TDM defaults

### Harder / Trade-offs
- Three files per work package instead of one — more filesystem structure, but each file has a clear single responsibility
- Task IDs must be consistent between `plan.md` (definition) and `status.yaml` (completion) — `tdm lint-work` can validate this
- The predecessor project's existing `.tdm.yaml` must add `commit_trailer_pattern` explicitly (currently relies on default)
- `verifies_pattern` is no longer user-configurable — projects using non-standard directive syntax must fork or request upstream support. StrictDoc supports custom relation roles (verifies/implements/satisfies) but TDM's single-directive simplicity is a deliberate scope choice; custom roles can be revisited if adoption demand warrants it

## Enforcement
- **Automated**: Tests verify that `DefaultConfig()` excludes removed fields; `progress.json` loading emits deprecation warning; `tdm lint-work` validates task ID consistency between `plan.md` and `status.yaml`
- **Review**: PRs adding new config fields must justify core vs extension placement
