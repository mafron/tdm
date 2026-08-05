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

`tdm check` runs 18 rules in CI, grouped by domain:

- **Chain (REQ → SPEC → Test)**: orphan-spec, uncovered-req, untested-spec, dangling-test-ref, duplicate-id, bad-id-format, manual-without-procedure
- **Bidirectional (code → SPEC)**: unimplemented-spec, dangling-impl-ref, unlinked-source
- **Design layer (DES)**: orphan-design, untested-design, unimplemented-design, granularity-gap, design-bypass
- **References & work packages**: broken-design-ref, adr-dangling-enforces, planned-without-work

`--strict` applies untested-* to planned entries not claimed by an in-progress work package and upgrades design-bypass / planned-without-work from warning to error.

uncovered-req applies to `active` requirements only: `planned` (registered backlog, ADR-0023), `deferred`, and `dropped` requirements are exempt in both modes.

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

## Artifact Ledger

Requirements and specifications are stored in YAML ledgers under `docs/ledger/` (`docs/spec/` is still accepted as a legacy layout, ADR-0009):

```yaml
# requirements.yaml
requirements:
  - id: REQ-F-001
    title: User can create an account
    status: active        # planned | active | deferred | dropped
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

A work package is a single data manifest bundling ledger references and
task progress (ADR-0010). Specifications live in the ledger, decisions in
ADRs — the package holds no prose beyond irreducible notes:

```yaml
# docs/work/<name>/work.yaml
id: auth                # equals the directory name
branch: feature/auth
status: in-progress     # planned | in-progress | completed
specs: [SPEC-047]
designs: [DES-012]
adrs: [ADR-0011]
tasks:
  - {id: T-1, title: Schema migration, status: done}
  - {id: T-2, title: API endpoints, status: todo}
notes: |
  Irreducible background only.
```

`tdm lint-work` validates the manifest against the ledger (unknown
references, status consistency, task ID uniqueness). Entries registered
as `planned` at work start are exempt from `tdm check --strict` while the
package is in-progress, and `planned-without-work` flags planned entries
no package claims. Directories without work.yaml are legacy archives
(spec.md / plan.md / status.yaml) linted under the old rules.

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
| L3 | Work Packages | `docs/work/` + work.yaml manifest guide + TDD workflow |
| L4 | Full Process | Agent workflow assets (tdm-work / tdd-workflow skills, CLAUDE.md) |

Start at L0, adopt incrementally. Each level delivers standalone value.

```bash
tdm init --level 2    # Bootstrap a project at L2
```

## CLI Reference

```
tdm                    Dashboard (project health summary)
tdm check [--strict]   Run traceability invariant checks
tdm lint-adr           Validate ADR format
tdm req [ID]           List/filter requirements or show detail
tdm spec [ID]          List specs or show detail
tdm adr [N] [--graph]  List ADRs, show detail, or dependency graph
tdm matrix [--phase N] Traceability matrix (REQ x SPEC x Test)
tdm des [ID]           List designs or show detail
tdm work [NAME]        Work package list or detail
tdm impact FILE        Change impact analysis
tdm snapshot [--gate]  Save metrics snapshot to JSONL (--gate: fail on regression)
tdm lint-work [NAME]   Validate work package structure
tdm lint-commits       Validate commit trailers (--range REV..REV)
tdm lint-docs          Validate CLI reference docs against commands
tdm mutation-diff      Diff gremlins report against accepted-mutant baseline
tdm coverage           Coverage per package (--gate) or per ledger entry (--by-design)
tdm serve [--port N]   Start web dashboard (127.0.0.1; --host to expose)
tdm json               Dump all data as JSON
tdm init [--level N]   Initialize TDM in a project
tdm version            Show version
```

### Metrics Ratchet

`tdm snapshot` appends the current metrics to `docs/tdm-metrics.jsonl`;
`tdm snapshot --gate` compares fresh metrics against the last committed
line and fails when a monotonic metric regresses (covered requirements,
implemented/tested specs and designs shrink; violations grow) without
appending anything. There is no override flag: a legitimate regression
is accepted by deliberately re-running plain `tdm snapshot` and
committing the new baseline line, keeping the dip auditable in the
metrics history (ADR-0022).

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
# Core
ledger_dir: docs/ledger
adr_dir: docs/adr

# Scanner
source_dirs: [internal, cmd, src, lib]
test_patterns:
  - "*_test.go"
  - "test_*.py"
  - "*.test.ts"

# Extensions
work_dir: docs/work
```
