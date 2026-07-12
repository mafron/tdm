# Work Package Model v2

## Scope

Redesign work packages from prose (spec.md / plan.md / status.yaml) to a
single data manifest (work.yaml), enabling a ledger-first workflow:
specifications live in the ledger, decisions live in ADRs, and a work
package only bundles references plus task progress. Tooling co-evolves:
the checker learns to exempt in-progress planned entries from `--strict`,
gains a `planned-without-work` invariant, `lint-work` validates the new
manifest against the ledger, and a new `lint-commits` command validates
commit trailers. This package itself is managed as the last legacy-format
package; the eight existing packages stay as read-only archives.

## Specs

- SPEC-039: Work package manifest (work.yaml) schema and lint
  (decomposed into DES-020, DES-021)
- SPEC-040: Strict-mode exemption for planned entries under in-progress work
- SPEC-041: Planned-entry work coverage check (planned-without-work)
- SPEC-042: Commit trailer validation (lint-commits)

## Acceptance Criteria

- `work.yaml` (id / branch / status / specs / designs / adrs / tasks / notes)
  is parsed by `internal/work`; directories containing one are linted in v2
  mode, directories without one keep the legacy rules unchanged.
- `lint-work` v2 reports: parse failures, field/enum violations, id-dirname
  mismatch, duplicate task IDs, references to unknown SPEC/DES/ADR IDs, and
  completed packages referencing planned entries / Proposed ADRs / todo tasks.
- `tdm check --strict` no longer fails on planned SPEC/DES referenced by an
  in-progress work package; `unimplemented-*` behavior is unchanged.
- `tdm check` warns (errors under `--strict`) on planned entries not claimed
  by any planned or in-progress work package; silent when no work dir exists.
- `tdm lint-commits` validates commit subjects in a range against
  `commit_trailer_pattern`, cross-checking slug/task captures against v2
  manifests; skips cleanly when the pattern is not configured.
- All gates green: go test -race -cover, golangci-lint, gofumpt,
  coverage-gate, check, check --strict, lint-adr, lint-work, lint-commits.

## Design

- ADR-0010: Work Package Model v2

## Tasks

See plan.md.
