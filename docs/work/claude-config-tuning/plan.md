## Background

Claude Code configuration files were copied from the predecessor project and need adaptation for TDM. Existing design decisions (extraction, scanner architecture, doc strategy) lack ADR records.

## Approach

1. Tune Claude Code config files using TDM templates as base
2. Write ADRs for decisions already made

## Tasks

- T-1: CLAUDE.md — title to "TDM", add tdm commands, keep Go tooling
- T-2: work-rule skill — replace with templates version, add Japanese triggers and .claude/ git restriction
- T-3: tdd-workflow skill — replace with templates version, add Japanese triggers
- T-4: ADR template — unify to English, keep enriched sections, update lint command
- T-5: .gitignore — add .claude/settings.local.json
- T-6: ADR-0002 — TDM Extraction as Standalone Tool
- T-7: ADR-0003 — Hybrid Scanner Architecture
- T-8: ADR-0004 — Documentation Strategy (docs-in-agent-era)
