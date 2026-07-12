# Init Template Sync — Plan

## Background

Session B added ADR `enforces` linkage and the quality-gates package added
coverage floors, but the templates embedded in `cmd_init.go` were not
updated, so newly scaffolded projects cannot discover either feature. The
`cmd/tdm/init_templates/` directory is an unused leftover (a lone .keep,
zero references).

## Approach

Tests first: extend the init test to assert the scaffolded template content,
then sync the two embedded constants and delete the leftover directory.

## Tasks

- T-1: Sync init templates (enforces key, coverage floor hints) and remove
       cmd/tdm/init_templates/ (tests first)
- T-2: Gates and PR
