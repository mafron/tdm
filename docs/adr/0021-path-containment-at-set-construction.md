---
last-validated: 2026-07-14
phase: current
depends-on:
supersedes:
see-also: ADR-0019
enforces: SPEC-058
---

# ADR-0021: Path containment at set construction

## Status
Accepted

## Context
ADR-0019 defends the source viewer with a *closed set*: `/source` never
interprets its `file` query parameter as a path. It looks the parameter up as a
key in a `Viewable` map that TDM builds from ledger references and scanner
findings, and serves 404 when the key is absent. The premise is that a set
assembled solely from TDM's own data cannot point outside the repository.

That premise only holds if every member of the set is itself inside the
repository. It was not enforced. The set builder (`web.addViewable`) guarded a
relative reference with `strings.HasPrefix(rel, "..")` and then stored
`filepath.Join(root, rel)` as the value. A ledger `source:` / `design_ref:` /
ADR reference such as `docs/../../secret.txt` does not begin with `..`, so it
passed the guard; `filepath.Join` then collapsed the `..` segments to a path
*outside* `root`, and `/source` served it. The closed-set model was defeated
because the set's values were never validated for root containment.

The same ledger-reference data was already containment-checked elsewhere:
`refs.resolvePath` computed `filepath.Join(root, path)` and rejected any result
that was neither `root` itself nor prefixed by `root + separator`. Two call
sites consumed the same untrusted data, but only one checked it.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | Keep the `HasPrefix(rel, "..")` guard, document the risk | The guard is unsound: it inspects the *input* string, not the *resolved* path, so any embedded `..` that survives normalization escapes it. |
| B | Sanitize the query parameter in `handleSource` | Reintroduces path interpretation of user input — the exact thing the closed-set model exists to avoid. The leak is in set *construction*, not lookup. |
| C | Duplicate `refs.resolvePath`'s check inside `addViewable` | Two copies of a security-critical check drift apart; the bug was precisely that one site had the check and the other did not. |
| **D (chosen)** | Extract one shared containment helper (`pathutil.Contained`) and validate every set member with it at construction | ← adopted |

## Decision
A closed set is closed only if its members are validated for root containment
at the moment they are added. Membership therefore includes containment: an
entry that resolves outside `root` is never added to `Viewable`.

Root containment is decided by exactly one function, `pathutil.Contained(root,
rel) (full string, ok bool)`. It returns `filepath.Join(root, rel)` and whether
that result is `root` itself or lies under `root + separator`. Both consumers of
ledger-reference paths — `refs.resolvePath` and `web.addViewable` — call it, so
the check cannot be present at one site and absent at another. `resolvePath`
keeps its existing error contract by adapting the boolean into its
"escapes the repository root" error; `addViewable` simply skips a reference that
is not contained.

This hardens, and does not replace, ADR-0019's closed-set model: lookup is still
by set membership, `file` is still never interpreted as a path, and files inside
the repository that TDM has not linked remain unopenable.

## Consequences

### Easier
- One place to reason about, test, and audit "is this path inside the root".
- New consumers of ledger paths inherit the check by calling one helper.
- The closed-set guarantee is now actually true for every entry, not assumed.

### Harder / Trade-offs
- A third package (`internal/pathutil`) now sits on the import path of both
  `refs` and `web`; it is a stdlib-only leaf, so it adds no cycle risk.
- Callers must remember to route path resolution through the helper rather than
  calling `filepath.Join` directly; enforced by review plus the regression test.

## Enforcement
- **Automated**: `internal/pathutil` has 100% unit coverage including the
  embedded-`..` escape, the root-sibling prefix trap, and the root-itself case.
  `internal/web` carries a `// Verifies: SPEC-058` regression test that builds a
  server whose ledger yields an escaping ref (`docs/../../ESCAPED.txt`) and
  asserts `/source` returns 404 without leaking the out-of-root file. The
  existing `refs` tests pin `resolvePath`'s unchanged behavior.
- **Review**: reject any new code that resolves a ledger or query-supplied path
  with a bare `filepath.Join` plus a `HasPrefix(rel, "..")` string check; route
  it through `pathutil.Contained`.
