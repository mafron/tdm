# Design Layer B — Implementation Plan

## Background

Session A (design-layer package) added the DES entity, ledger loading, seven
design invariants, violation severity, and ADR `enforces` parsing. Designs are
only visible to the checker: there is no browse command, no web page, and no
metrics. ADR-0001..0006 still lack `enforces`, SPEC-001 carries a known
granularity-gap warning (three implementation files), and design-bypass only
fires under `--strict`.

## Approach

1. New work package; record the design-bypass promotion decision here since
   ADR-0007's body is append-only.
2. TDD each surface: CLI (`des`, matrix, spec, dashboard), snapshot, web.
3. Register the one genuinely new unit as DES-018 under SPEC-020; everything
   else maps to existing DES/SPEC ids. DES-018 lands implemented+tested in the
   same commit so `--strict` never sees a dangling planned design.
4. Promote design-bypass to always-on with warning severity (error under
   --strict).
5. Finish the migration last: ADR enforces backfill and the SPEC-001 tag fix,
   so a bad ID (hard adr-dangling-enforces error) cannot block earlier commits.

## Tasks

- T-1: Create this work package (spec.md, plan.md, status.yaml)
- T-2: `tdm des` command + dispatch/usage + DES-018 ledger entry (tests first)
- T-3: Promote design-bypass: always-on, warning by default, error under --strict (tests first)
- T-4: `tdm matrix`: DES rows under decomposed specs (tests first)
- T-5: `tdm spec ID`: Designs section in detail view (tests first)
- T-6: Dashboard: Designs coverage line (tests first)
- T-7: Snapshot: design counters with JSONL backward compatibility (tests first)
- T-8: Web: /des list + detail pages, nav link (tests first)
- T-9: Web: spec-detail DES breakdown + dashboard design-coverage card (tests first)
- T-10: `tdm init`: scaffold designs.yaml + Next steps wording (tests first)
- T-11: ADR-0001..0006 enforces frontmatter + remove SPEC-001 from model.go tags
- T-12: Final gates (gofumpt, golangci-lint, go test -race -cover, tdm check
        / --strict / lint-adr / lint-work), close out status.yaml, PR
