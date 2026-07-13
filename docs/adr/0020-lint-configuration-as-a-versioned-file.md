---
last-validated: 2026-07-13
phase: current
depends-on:
supersedes:
see-also: ADR-0008
enforces:
---

# ADR-0020: Lint Configuration as a Versioned File

## Status
Accepted

## Context

The repository has no golangci-lint config file. The linter set lives as a flag
string, written out twice — once in the `lint` target of the Makefile, once in
the CI workflow's action arguments. Nothing keeps the two in agreement. A linter
added to one and forgotten in the other produces no error; it produces a quiet
divergence between what a developer sees locally and what CI enforces.

The divergence is not hypothetical. CLAUDE.md tells a developer to run
`golangci-lint run ./...`. With no config file, that command runs golangci-lint's
*standard* set — errcheck, govet, ineffassign, staticcheck, unused — and omits
`gosec` and `revive`, both of which CI enables. A developer following the
project's own instructions has been running a weaker check than the gate they
must pass, and finding out only after pushing.

CLAUDE.md also forbids modifying linter configuration without an ADR. That rule
is why this decision is written down rather than committed as a chore: moving the
configuration into a file *is* a change to how linting is configured, even though
it is designed to change nothing about which linters run.

## Alternatives Considered

| Option | Summary | Why not chosen |
|--------|---------|----------------|
| Leave the flags duplicated | Keep the status quo | Two copies of one fact, and a documented command that under-checks |
| Make CI call `make lint` | Single copy of the flag string, in the Makefile | Fixes the duplication but not the bare-command gap: `golangci-lint run ./...` still runs a weaker set than the gate |
| **Config file, bare command everywhere** | `.golangci.yml` holds the set; the Makefile, CI, and the agent hook all run `golangci-lint run ./...` | ← adopted |

## Decision

Move the linter set into `.golangci.yml`, and have every caller — the Makefile,
the CI workflow, and the agent's post-edit hook — invoke golangci-lint with no
linter flags at all.

The file reproduces the previously-effective set exactly: golangci-lint's
`standard` default (errcheck, govet, ineffassign, staticcheck, unused) plus
`gosec` and `revive`. This was verified by diffing `golangci-lint linters`
before and after the change; the enabled set is identical, and `golangci-lint run
./...` reports no issues under the new configuration.

This ADR authorizes that move. Changing *which* linters run remains subject to
the existing rule: it requires an ADR of its own.

## Consequences

### Easier
- One place to read, and to change, what the project lints for.
- `golangci-lint run ./...` — the command in CLAUDE.md, in the hook, and in any
  developer's muscle memory — now runs precisely the CI gate. The local check and
  the remote check cannot disagree.
- Editors and language servers that pick up `.golangci.yml` automatically now
  show the same diagnostics CI will.

### Harder / Trade-offs
- The linter set is no longer visible at the call site. Someone reading the
  Makefile or the workflow can no longer see what gets checked; they have to open
  the config. That is the cost of having one copy instead of two.
- The config is now a schema-versioned artifact (`version: "2"`). A golangci-lint
  major upgrade may require migrating it, where a flag string would have needed
  only an edit.

## Enforcement
- **Automated**: CI runs `golangci-lint run ./...` with no linter flags, so a
  linter can only be enabled by editing the config file. `golangci-lint config
  verify` validates the file against its schema.
- **Review**: reject a PR that reintroduces `--enable` or `--disable` at a call
  site. Reject a change to the enabled set that does not come with an ADR.
