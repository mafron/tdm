# Traceable Development Methodology (TDM)

A language-agnostic development methodology that enforces traceability from requirements through specifications to tests, with machine-verified invariants at every level.

## Conceptual Model

### Entities

| Entity | ID Format | Purpose |
|---|---|---|
| Requirement | `REQ-{F\|N}-NNN` | Stakeholder need (F=functional, N=non-functional) |
| Specification | `SPEC-NNN` | Single verifiable behavior |
| Design Decision | `ADR-NNNN` | Immutable architecture decision record |
| Review Item | `V-NN` | External review finding |
| Work Package | slug | Planning and tracking unit |
| Task | `T-{prefix}.N` | Atomic work item within a work package |

### Traceability Chain

```
Requirements  ←──  Review Items
    |
    | requirements[] (N:M)
    v
Specifications
    |
    | "Verifies: SPEC-NNN" directive (test code comment)
    v
Tests
    |
    | [spec:slug task:ID] commit trailer
    v
Work Packages → Tasks → Commits
```

### Machine-Enforced Invariants

These 8 checks run in CI via `tdm check`:

1. **orphan-spec**: Every SPEC references a valid, active REQ
2. **uncovered-req**: Every active REQ has at least one SPEC
3. **untested-spec**: Every implemented SPEC with verify:test has a `Verifies:` directive
4. **dangling-test-ref**: Every `Verifies:` directive references a SPEC that exists in the ledger
5. **duplicate-id**: No duplicate REQ or SPEC IDs
6. **bad-id-format**: All IDs follow the prescribed format
7. **broken-design-ref**: All `design_ref` path#heading references resolve
8. **manual-without-procedure**: Every verify:manual SPEC has a `manual_procedure` field

## Verifies Directive

The traceability link between tests and specs uses a comment directive placed immediately before the test function:

```go
// Verifies: SPEC-047
func TestToolGateBlocksDenied(t *testing.T) { ... }
```

```python
# Verifies: SPEC-047, SPEC-048
def test_tool_gate_integration():
    ...
```

```typescript
// Verifies: SPEC-001
test('message handler responds', () => { ... });
```

TDM's universal scanner detects these across Go, Python, TypeScript/JavaScript, Rust, and Ruby.

## Spec Ledger

Requirements and specifications are stored in YAML ledgers under `docs/spec/`:

```yaml
# requirements.yaml
requirements:
  - id: REQ-F-001
    title: User can create an account
    status: active        # active | deferred | dropped
    phase: 1
    source:
      - docs/design/overview.md#User Management

# specs.yaml
specs:
  - id: SPEC-001
    title: POST /users returns 201 with valid payload
    verify: test           # test | manual
    status: implemented    # planned | implemented
    requirements: [REQ-F-001]
    design_ref:
      - docs/design/api.md#Create User
```

## ADR Format

Architecture Decision Records follow a structured format with machine-lintable frontmatter:

```yaml
---
last-validated: 2026-01-15
phase: current
depends-on: ADR-0001
supersedes:
see-also: ADR-0003
---
```

Required sections: Status, Context, Alternatives Considered (table), Decision, Consequences (Easier / Harder), Enforcement (Automated / Review).

`tdm lint-adr` validates format, frontmatter, and content constraints.

## Work Package Structure

```
docs/work/<name>/
├── spec.md                 # What to build (acceptance criteria)
├── plan.md                 # How to build it (task breakdown)
├── design/                 # Feature-level design docs
├── e2e.md                  # End-to-end test records
└── next-session-prompt.md  # AI session handoff context
```

Progress is tracked in `docs/progress.json`:

```json
{
  "works": [
    {
      "name": "feature-auth",
      "branch": "feature/auth",
      "status": "in_progress",
      "tasks": [
        {"id": "T-1.0", "title": "Schema migration", "status": "completed"},
        {"id": "T-1.1", "title": "API endpoints", "status": "pending"}
      ]
    }
  ]
}
```

## Document Strategy (docs-in-agent-era)

| Category | Policy | Location |
|---|---|---|
| Derivable | Don't write — code is SoT | N/A |
| Verifiable | Encode as tests or lint rules | Test code, CI config |
| Immutable | Append-only ADRs | `docs/adr/` |
| Irreducible | Prose with freshness frontmatter | `docs/design/` |

## Adoption Levels

| Level | Name | What You Get |
|---|---|---|
| L0 | Foundation | Project conventions, commit rules, lint/format |
| L1 | Decisions | ADR directory + template + linter in CI |
| L2 | Specifications | YAML ledgers + `Verifies:` directives + `tdm check` in CI |
| L3 | Work Packages | `docs/work/` structure + progress tracking + TDD workflow |
| L4 | Full Process | Session handoff templates + probe-driven development |

Start at L0, adopt incrementally. Each level delivers standalone value.

```bash
tdm init --level 2    # Bootstrap a project at L2
```

## CLI Reference

```
tdm                    Dashboard (project health summary)
tdm check [--strict]   Run traceability invariant checks
tdm lint-adr           Validate ADR format
tdm req [--phase N]    Browse/filter requirements
tdm spec [ID]          List specs or show detail
tdm adr [N] [--graph]  List ADRs, show detail, or dependency graph
tdm matrix [--phase N] Traceability matrix (REQ x SPEC x Test)
tdm work [NAME]        Work package list or detail
tdm impact FILE        Change impact analysis
tdm serve [--port N]   Start web dashboard
tdm json               Dump all data as JSON
tdm init [--level N]   Initialize TDM in a project
```

## Commit Convention

```
<type>(<scope>): <subject> [spec:<work-slug> task:<task-id>]

<body: why, not what>

Co-Authored-By: Claude <noreply@anthropic.com>
```

Types: `feat|fix|refactor|perf|test|docs|chore|build|ci`

## Configuration

`.tdm.yaml` at project root:

```yaml
spec_dir: docs/spec
adr_dir: docs/adr
work_dir: docs/work
progress_file: docs/progress.json
source_dirs: [internal, cmd, src, lib]
test_patterns:
  - "*_test.go"
  - "test_*.py"
  - "*.test.ts"
comment_prefixes: ["//", "#"]
```
