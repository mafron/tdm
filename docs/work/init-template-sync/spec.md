# Init Template Sync

## Scope

Fix drift between `tdm init` scaffolds and the current feature set: the
embedded ADR template lacks the `enforces:` frontmatter key (SPEC-036,
present in the repo's own docs/adr/template.md since the design-layer
package), and the scaffolded `.tdm.yaml` gives no hint that coverage floors
(ADR-0008) exist. Remove the unused `cmd/tdm/init_templates/` leftover.

## Specs

- SPEC-020: CLI command dispatch (via DES-004, init command)

## Acceptance Criteria

- `tdm init --level 1` scaffolds an ADR template containing `enforces:`.
- The scaffolded `.tdm.yaml` mentions the coverage gate fields as commented
  examples (gate stays disabled by default).
- `cmd/tdm/init_templates/` no longer exists; nothing referenced it.
- Existing init behavior (levels, idempotent skip) unchanged; all gates green.

## Tasks

See plan.md.
