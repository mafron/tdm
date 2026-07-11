# Design Layer — Implementation Plan

## Background

The artifact chain is REQ → SPEC → implementation/tests. Checker existence
checks are boolean per SPEC, so coarse specs (SPEC-020 aggregates 11 files,
SPEC-014 aggregates 6) cannot detect missing tests for individual files.
ADRs record decisions but have no enforced link to the artifacts they govern.

## Approach

1. Record the architecture decision as ADR-0007
2. Add a Design entity (DES-NNN) loaded from an optional designs.yaml,
   following the review-items.yaml optional-load pattern
3. Add a severity field to violations; granularity-gap reports as a warning
4. Extend the checker: new design-layer invariants plus DES-aware fixes to
   existing invariants; ADRs flow into checker Options for enforces validation
5. Decompose SPEC-020 and SPEC-014 into DES units and retag directives
6. Write missing CLI tests (init/work/serve) so all DES are tested
7. Session A covers the core; session B adds `tdm des`, web views, templates

## Tasks

- T-1: Create this work package
- T-2: Write ADR-0007 (Design Layer and ADR Enforces Linkage); add `enforces` to ADR template
- T-3: Add REQ-F-008 to requirements.yaml, SPEC-033..036 to specs.yaml
- T-4: Model: Design struct, Ledger.Designs, Violation.Severity (tests first)
- T-5: Ledger: optional designs.yaml load + enum validation (tests first)
- T-6: ADR: Enforces field in adr.go; allow `enforces` key in adrlint (tests first)
- T-7: Checker: extend bad-id-format/duplicate-id to DES (tests first)
- T-8: Checker: orphan-design, untested-design, unimplemented-design (tests first)
- T-9: Checker: granularity-gap (warning severity), design-bypass (strict) (tests first)
- T-10: Checker: adr-dangling-enforces with Options.ADRs (tests first)
- T-11: Checker: DES-aware fixes to untested-spec, unimplemented-spec,
        dangling-test-ref, dangling-impl-ref, broken-design-ref (tests first)
- T-12: CLI: pass ADRs to checker.Check call sites; warning output + exit code split
- T-13: Ledger docs: designs.yaml (SPEC-020 → 11 DES, SPEC-014 → 6 DES)
- T-14: Retag Implements/Verifies directives in cmd/tdm and internal/web to DES
- T-15: New tests for cmd_init, cmd_work, cmd_serve
- T-16: Verification: gofumpt, golangci-lint, go test -race -cover,
        tdm check / --strict / lint-adr / lint-work; update spec statuses
