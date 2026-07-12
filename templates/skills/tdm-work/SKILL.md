---
name: tdm-work
description: Ledger-first development workflow for TDM-managed projects
trigger: implement|add feature|fix bug|create|build|修正|実装|追加|作成|構築
---

## Principles (ADR-0010)

- Specifications live in the **ledger** (`docs/ledger/`), decisions live in
  **ADRs** (`docs/adr/`), a work package is only a **bundle of references
  plus progress data** (`work.yaml`)
- Plan work before execution; get user approval before starting
- Clarify unknowns via AskUserQuestion before proceeding
- Keep sessions short — reset context at task boundaries using subagents
- Git operations on `.claude/` are restricted to the user only
- Git branching: `feature/<name>`, `bugfix/<name>`, `refactor/<name>` from
  `main`; `main` is a protected branch — no direct commits

## Starting Work

In one commit on the new branch:

1. Register new REQ (if any) and every SPEC/DES for this work in the
   ledger with `status: planned`
2. Draft ADRs as `Proposed` if a design decision is involved
3. Create `docs/work/<slug>/work.yaml` bundling them:

```yaml
id: <slug>            # must equal the directory name
branch: feature/<slug>
status: in-progress   # planned | in-progress | completed
specs: [SPEC-NNN]
designs: [DES-NNN]
adrs: [ADR-NNNN]
tasks:
  - {id: T-1, title: <title>, status: todo}   # todo | done
notes: |
  Irreducible background only. Everything else belongs in the ledger or ADRs.
```

4. Run `tdm check` — planned entries claimed by this package are exempt
   from `--strict`, and `planned-without-work` must stay silent

## Executing

- Follow TDD strictly per task (see tdd-workflow skill); tests carry
  `// Verifies:` and implementations `// Implements:` directives — use DES
  IDs when the SPEC is decomposed
- Commit at functional boundaries with all tests passing:

```
<type>(<scope>): <subject> [spec:<work-slug> task:<task-id>]

<body: why this change is needed, design decisions, rejected alternatives>
```

- Types: feat|fix|refactor|perf|test|docs|chore|build|ci; the trailer is
  validated by `tdm lint-commits`
- Flip the task `todo` → `done` in work.yaml in the same commit
- Run corresponding tests after every code change; resolve failures before
  continuing

## Completing (one batch)

Flip everything in a single completion commit, then verify:

1. Ledger: `planned` → `implemented` for this package's SPEC/DES
2. ADRs: `Proposed` → `Accepted`, fill `enforces:`, update `last-validated`
3. work.yaml: `status: completed`, all tasks `done`
4. Gates — all must pass with 0 violations and 0 warnings:
   `go test -race -cover ./...`, `golangci-lint run ./...`, `gofumpt -l .`,
   `make coverage-gate`, `tdm check`, `tdm check --strict`, `tdm lint-adr`,
   `tdm lint-work`, `tdm lint-commits`

`tdm lint-work` enforces the batch: a completed package referencing
planned entries, Proposed ADRs, or todo tasks is a violation.

## Long-form Design

No `design/` subdirectory. Long-form design prose lives as markdown under
`docs/` and is connected to the ledger via `design_ref: path#heading`
(validated by broken-design-ref). Keep it irreducible — derivable content
belongs in code, decisions in ADRs.

## Legacy Packages

Directories without work.yaml are read-only archives linted under the old
rules. Never convert them and never create new ones. Do not read work
packages outside your scope.
