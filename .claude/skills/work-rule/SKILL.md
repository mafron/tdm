---
name: work-rule
description: Development workflow rules for TDM-managed projects
trigger: implement|add feature|fix bug|create|build|修正|実装|追加|作成|構築
---

## General
- Plan work before execution; get user approval before starting
- Clarify unknowns via AskUserQuestion before proceeding
- Keep sessions short — reset context at task boundaries using subagents
- Record immutable design decisions in `docs/adr/`
- Git operations on `.claude/` are restricted to the user only

## Documentation
- Work docs live in `docs/work/<work-name>/`:
  - `spec.md`: specification with acceptance criteria
  - `plan.md`: implementation plan with task breakdown
  - `design/`: feature-level design documents
- Update `docs/work/<name>/status.yaml` as tasks complete (add task IDs to `completed` list)
- Retain work directories after completion (reference archive)
- Do not read documentation for work packages outside your scope

## Development
- Follow Test-Driven Development (TDD) strictly
- Create tests corresponding to specs before implementation
- Use `// Verifies: SPEC-NNN` directives in test functions
- Git branching: `feature/<name>`, `bugfix/<name>`, `refactor/<name>` from `main`
- `main` is a protected branch — no direct commits
- Commit at functional boundaries with all tests passing
- Commit message format:
```
<type>(<scope>): <subject> [spec:<work-slug> task:<task-id>]

<body: why this change is needed, design decisions, rejected alternatives>

Co-Authored-By: Claude <noreply@anthropic.com>
```
- Types: feat|fix|refactor|perf|test|docs|chore|build|ci
- Run corresponding tests after every code change; resolve failures before continuing

## Verification
- Run `tdm check` before marking work complete
- Run `tdm lint-adr` if ADRs were created or modified
- All tests must pass, commits must be at functional boundaries

## Definition of Done
- All tests pass
- `tdm check` reports 0 violations
- `status.yaml` is updated with completed task IDs
- SPEC statuses are current in the ledger
