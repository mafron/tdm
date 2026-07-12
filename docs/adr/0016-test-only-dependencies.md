---
last-validated: 2026-07-12
phase: current
depends-on: ADR-0002
supersedes:
see-also: ADR-0008
enforces:
---

# ADR-0016: Test-Only Dependency Policy

## Status
Accepted

## Context
ADR-0002 fixed the dependency stance at a single external module,
`gopkg.in/yaml.v3`, to keep the supply-chain surface minimal and the
binary reproducible. REQ-N-001 restates this. That rule was written about
what links into the shipped binary; it does not distinguish a runtime
import from one reached only by `go test`.

Property-based testing (SPEC-051) wants `pgregory.net/rapid`, a mature
zero-dependency library imported solely from `_test.go` files. It never
appears in the binary's import graph, but it does appear in `go.mod` and
`go list -m all`, so under a literal reading of ADR-0002 it is forbidden.
A decision is needed on whether the minimal-dependency rule governs the
binary or the whole module, and how test-only additions are controlled.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Forbid all non-yaml deps (literal ADR-0002) | Keep `go.mod` at one module | Bars a test-only library with no runtime cost; pushes us to hand-roll generators, more code to own than the dependency saves |
| B: Vendor rapid's generators by copying | Avoid the go.mod entry | Copied code rots without upstream fixes and still adds surface, now unmaintained |
| C: Allow any test dependency freely | Drop the constraint for tests | Loses the deliberate-minimalism property; test deps still run in CI and can carry their own transitive risk |
| **D (chosen): runtime set stays {yaml.v3}; test-only deps allowed per-ADR** | Scope the rule to the binary import graph; each test-only add is justified by an ADR | ← adopted |

## Decision
1. **The minimal-dependency rule scopes to the binary.** The runtime
   dependency set of the shipped binary stays exactly
   `{gopkg.in/yaml.v3}`. This is the invariant ADR-0002 was protecting.
2. **Test-only dependencies are allowed, one ADR each.** A module
   imported only from `_test.go` files may be added when an ADR records
   why the standard library plus existing deps are insufficient. This ADR
   authorizes `pgregory.net/rapid` for SPEC-051.
3. **The binary import graph is the enforced boundary.**
   `go list -deps ./cmd/tdm` must not contain any test-only module; that
   is the machine-checkable form of "runtime set stays {yaml.v3}".
4. **REQ-N-001 is reworded** to say the single *runtime* dependency is
   `gopkg.in/yaml.v3` and test-only dependencies follow this ADR, so the
   ledger and this decision agree.

## Consequences

### Easier
- Property-based and future test tooling can use focused libraries
  instead of bespoke reimplementations
- The rule that actually matters — a minimal shipped binary — is stated
  precisely and is checkable rather than implied

### Harder / Trade-offs
- `go.mod` / `go list -m all` no longer read as the whole dependency
  story; the binary-import-graph check is the one that counts
- Each test-only dependency still costs an ADR, deliberately keeping the
  bar above "just add it"

## Enforcement
- **Automated**: `go list -deps ./cmd/tdm` contains no test-only module
  (e.g. `pgregory.net/rapid`); `go build` output is unchanged by the
  addition. Runnable as a CI step alongside the existing gates
- **Review**: a PR adding a test-only dependency must cite an ADR and
  show the import is confined to `_test.go` files; runtime imports of such
  a module are rejected
