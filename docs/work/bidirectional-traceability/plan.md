## Background

Traceability was one-directional: tests point at specs via Verifies, but
nothing links implementation code back to specs, so unimplemented specs and
orphaned source files were undetectable.

## Approach

1. Add an Implements directive mirroring the Verifies scanner pattern
2. Add ImplLink to the model and collect links in the scanner
3. Add checker invariants: unlinked-source, unimplemented-spec, dangling-impl-ref
4. Surface implementation links in the CLI and web dashboard
5. Tag all TDM source files with Implements directives

## Tasks

- T-1: Add REQ-F-007 to requirements.yaml
- T-2: Add SPEC-028~032 to specs.yaml
- T-3: Create ADR-0006
- T-4: Create work package
- T-5: Add ADR-0006 reference to ADR-0001
- T-6: Add ImplLink type to model
- T-7: Add implementsPattern and CollectImplLinks to scanner
- T-8: Add scanner tests for CollectImplLinks
- T-9: Add ImplLinks/SourceFiles to checker Options
- T-10: Implement checkUnlinkedSource
- T-11: Implement checkUnimplementedSpec
- T-12: Implement checkDanglingImplRef
- T-13: Integrate ImplLinks collection into tdm check
- T-14: Add SourceFiles passing to checker
- T-15: Add implementation link display to web dashboard
- T-16: Add // Implements: to all TDM source files
- T-17: Verify tdm check --strict passes
- T-18: Verify go test -race passes
- T-19: Verify golangci-lint clean
- T-20: Update specs.yaml status to implemented
- T-21: Update work package status to completed
