---
last-validated: 2026-07-12
phase: current
depends-on:
supersedes:
see-also: ADR-0010
enforces: SPEC-049
---

# ADR-0013: CLI Reference Drift Check — Lint Docs Against the Command Registry

## Status
Accepted

## Context
README.md and docs/methodology.md hand-maintain CLI reference sections
that restate the command dispatch table — content the project's own doc
strategy classifies as derivable. They drifted silently for five work
packages until PR #15 caught up manually, because no gate compares prose
to code. The dispatch table itself lives in a switch statement, so any
checker would need its own command list — which could then drift from
the switch, reproducing the disease inside the cure. A decision is
needed on the checking mechanism and its source of truth.

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A: Generate docs from code | Regenerate CLI reference sections from printUsage | Adds a generation step users must remember (whose omission then needs its own check) plus marker comments in prose files; docs stay tool-owned instead of prose-owned |
| B: Full-text sync | Compare flags and summary text, not just names | Docs legitimately word summaries differently per audience; false positives would train people to ignore the gate |
| C: Manual review | Status quo — catch drift in PR review | Demonstrably failed for five consecutive work packages |
| **D (chosen): name-set lint against a command registry** | Dispatch, usage text, and `lint-docs` all read one registry; the lint compares command-name sets per doc | ← adopted |

## Decision
1. **Single source of truth**: the CLI's commands live in one registry
   (name, summary, handler, hidden flag). Command dispatch iterates it
   and the usage text is generated from it, so neither can drift from
   the other structurally. `help` is registered hidden: it is an alias
   surface (`help`/`-h`/`--help`), not a documented command.
2. **Check granularity**: `tdm lint-docs` compares the set of visible
   registry command names against the commands documented in each
   configured file — every visible command must appear, and every
   documented command must exist. Summaries and flags are prose, not
   checked (option B rejected above).
3. **Doc location contract**: in each configured file, the CLI reference
   is the first fenced code block following a heading that ends in
   "CLI Reference"; documented commands are the second token of lines
   starting with `tdm`. A configured file missing that section is a
   violation, not a skip.
4. **Opt-in**: files are listed in `.tdm.yaml` under
   `cli_reference_docs`; when unset the command reports SKIP and exits 0
   (same convention as `lint-commits`). Exit codes follow the lint
   family: violations 1, bad invocation/unreadable file 2.

## Consequences

### Easier
- Adding, renaming, or removing a command fails CI until every
  configured reference doc is updated — drift is caught in the same PR
  that creates it
- New commands are added in one place; dispatch and usage text follow
  automatically

### Harder / Trade-offs
- Only command names are gated; a stale summary or flag list in the
  docs still passes — accepted to keep prose human-owned
- The heading contract ("CLI Reference" + fenced block) is a convention
  docs authors must know; violating it looks like missing docs
- Other derivable prose (invariant counts, view lists) stays unchecked
  until someone extends the lint

## Enforcement
- **Automated**: CI runs `tdm lint-docs`; `internal/doclint` unit tests
  and `cmd/tdm` CLI tests verify extraction, set comparison, SKIP, and
  exit codes (SPEC-049)
- **Review**: PRs adding a command must update every file in
  `cli_reference_docs` (the gate enforces this); reviewers watch for
  summaries that contradict actual behavior, which the lint cannot see
