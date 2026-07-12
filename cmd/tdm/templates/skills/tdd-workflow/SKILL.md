---
name: tdd-workflow
description: TDD workflow with traceability directives
trigger: test|tdd|spec|verify|テスト|テスト駆動|仕様|検証
---

## TDD Cycle

For each SPEC in the current work package:

1. **Red**: Write a failing test with `// Verifies: SPEC-NNN` directive
2. **Green**: Implement the minimum code to make the test pass
3. **Refactor**: Clean up while keeping tests green
4. **Commit**: One commit per SPEC or logical group; flip the finished
   task `todo` → `done` in the work package's work.yaml (tdm-work skill)

## Verifies Directive

Place the directive immediately before the test function:

```go
// Verifies: SPEC-047
func TestToolGateBlocksDenied(t *testing.T) { ... }
```

```python
# Verifies: SPEC-047
def test_tool_gate_blocks_denied():
    ...
```

```typescript
// Verifies: SPEC-047
test('tool gate blocks denied tools', () => { ... });
```

Multiple SPECs per directive:
```go
// Verifies: SPEC-047, SPEC-048
func TestToolGateIntegration(t *testing.T) { ... }
```

## Verification

After implementing:
```bash
tdm check          # Ensure no orphan/untested/dangling violations
tdm spec SPEC-NNN  # Verify test links are detected
tdm matrix         # Visual confirmation of coverage
```

## Manual Verification

For specs with `verify: manual`:
- Add `manual_procedure` field to the spec in the YAML ledger
- Document step-by-step verification instructions
- Record results where the manual_procedure says (e.g. a docs/ page
  linked via design_ref); v2 work packages have no prose files
