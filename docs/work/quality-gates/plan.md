# Quality Gates — Implementation Plan

## Background

TDM enforces traceability (existence of tests per SPEC/DES) but says nothing
about how much of the implementation those tests execute. Statement coverage
measures the orthogonal, technical dimension. The design-layer-b review
surfaced the question of whether the gap between the two metrics is
acceptable: industry practice (DO-178C structural coverage analysis, Google's
coverage guidance) says the gap is expected and is itself the review signal —
each metric audits the other. What is missing is a recorded policy and an
enforcement mechanism.

## Approach

1. Record the policy as ADR-0008: traceability = hard gate, coverage =
   ratchet-audited indicator with per-package floors, uncovered lines
   classified at PR review, floors raise-only, mutation testing as periodic
   recommendation, per-DES coverage as roadmap.
2. Implement the gate inside `tdm` (single binary, self-managed): a new
   `internal/coverage` package parses Go cover profiles and evaluates floors;
   a new `tdm coverage` command wires it to config and CI.
3. Configure TDM's own floors from measured reality (core 85%, wiring 60%)
   and add the gate to CI after the test step.
4. Ledger entries (REQ-N-003, SPEC-037, DES-019) land in the same commits as
   their implementations so `--strict` never sees planned-but-untested items.

## Tasks

- T-1: Create this work package
- T-2: ADR-0008 Quality Metrics Policy (lint-adr green)
- T-3: internal/coverage: profile parser, per-package aggregation, floor gate;
       config gains coverage_default_floor / coverage_floors; ledger gains
       REQ-N-003 + SPEC-037 (tests first)
- T-4: tdm coverage command + dispatch/usage + DES-019 (tests first)
- T-5: TDM's own floors in .tdm.yaml, Makefile coverprofile, CI gate step,
       CLAUDE.md command list
- T-6: Final gates (go test -race -cover, golangci-lint, gofumpt, tdm check
       / --strict / lint-adr / lint-work, coverage gate), close status.yaml, PR
