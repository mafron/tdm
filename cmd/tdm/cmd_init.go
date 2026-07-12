package main

// Implements: DES-004, SPEC-044

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func cmdInit(args []string, out, errOut io.Writer) int {
	fset := flag.NewFlagSet("init", flag.ContinueOnError)
	level := fset.Int("level", 2, "adoption level (0-4)")
	if err := fset.Parse(args); err != nil {
		return exitError
	}

	dir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
		return exitError
	}

	if *level < 0 || *level > 4 {
		_, _ = fmt.Fprintln(errOut, "tdm init: level must be 0-4")
		return exitError
	}

	type fileEntry struct {
		path    string
		content string
		level   int
	}

	entries := []fileEntry{
		{".tdm.yaml", tdmYAML, 0},
		{"docs/adr/template.md", adrTemplate, 1},
		{"docs/ledger/requirements.yaml", "requirements: []\n", 2},
		{"docs/ledger/specs.yaml", "specs: []\n", 2},
		{"docs/ledger/designs.yaml", "designs: []\n", 2},
		{"docs/work/README.md", workReadme, 3},
	}

	created := 0
	for _, e := range entries {
		if e.level > *level {
			continue
		}
		dest := filepath.Join(dir, e.path)
		if _, err := os.Stat(dest); err == nil {
			_, _ = fmt.Fprintf(out, "  skip %s (already exists)\n", e.path)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil { // #nosec G301 -- scaffolded project dirs use conventional permissions
			_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
			return exitError
		}
		if err := os.WriteFile(dest, []byte(e.content), 0o644); err != nil { // #nosec G306 -- scaffolded project files use conventional permissions
			_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
			return exitError
		}
		_, _ = fmt.Fprintf(out, "  create %s\n", e.path)
		created++
	}

	if *level >= 3 {
		for _, d := range []string{"docs/work"} {
			dest := filepath.Join(dir, d)
			if err := os.MkdirAll(dest, 0o755); err != nil { // #nosec G301 -- scaffolded project dirs use conventional permissions
				_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
				return exitError
			}
			_, _ = fmt.Fprintf(out, "  create %s/\n", d)
		}
	}

	_, _ = fmt.Fprintf(out, "\nInitialized TDM at level %d (%s). %d files created.\n",
		*level, levelName(*level), created)

	_, _ = fmt.Fprintln(out, "\nNext steps:")
	switch {
	case *level <= 1:
		_, _ = fmt.Fprintln(out, "  1. Add your first ADR: docs/adr/0001-<decision>.md")
		_, _ = fmt.Fprintln(out, "  2. Run: tdm lint-adr")
	case *level == 2:
		_, _ = fmt.Fprintln(out, "  1. Add requirements to docs/ledger/requirements.yaml")
		_, _ = fmt.Fprintln(out, "  2. Add specs to docs/ledger/specs.yaml")
		_, _ = fmt.Fprintln(out, "  3. Decompose coarse specs into DES entries in docs/ledger/designs.yaml")
		_, _ = fmt.Fprintln(out, "  4. Add '// Verifies: SPEC-NNN' (or DES-NNN) to test functions")
		_, _ = fmt.Fprintln(out, "  5. Run: tdm check")
	default:
		_, _ = fmt.Fprintln(out, "  1. Create a work package manifest: docs/work/<name>/work.yaml (see docs/work/README.md)")
		_, _ = fmt.Fprintln(out, "  2. Register its SPEC/DES entries as 'planned' in the ledger")
		_, _ = fmt.Fprintln(out, "  3. Run: tdm check && tdm lint-work && tdm lint-adr")
	}

	return exitOK
}

func levelName(l int) string {
	switch l {
	case 0:
		return "Foundation"
	case 1:
		return "Decisions"
	case 2:
		return "Specifications"
	case 3:
		return "Work Packages"
	case 4:
		return "Full Process"
	default:
		return "Unknown"
	}
}

const workReadme = `# Work Packages

A work package is one directory here holding a single work.yaml manifest:
specifications live in the ledger, decisions in ADRs, the manifest only
bundles references and task progress.

` + "```yaml" + `
# docs/work/<name>/work.yaml
id: <name>              # must equal the directory name
branch: feature/<name>
status: in-progress     # planned | in-progress | completed
specs: [SPEC-001]       # ledger references, registered as 'planned' at start
designs: [DES-001]
adrs: [ADR-0001]
tasks:
  - {id: T-1, title: First task, status: todo}   # todo | done
notes: |
  Irreducible background only.
` + "```" + `

Workflow: register SPEC/DES as planned and create the manifest in one
commit; flip tasks to done as you commit; on completion flip ledger
entries to implemented, ADRs to Accepted, and status to completed in one
batch. 'tdm lint-work' validates manifests against the ledger; planned
entries claimed by an in-progress package pass 'tdm check --strict'.

Directories without work.yaml are treated as legacy archives.
`

const tdmYAML = `# Core: where traceability data lives
ledger_dir: docs/ledger
adr_dir: docs/adr

# Scanner: where and how to find test links
source_dirs: [internal, cmd, src, lib]
test_patterns:
  - "*_test.go"
  - "test_*.py"
  - "*_test.py"
  - "*.test.ts"
  - "*.spec.ts"

# Extensions (omit to disable)
work_dir: docs/work
# commit_trailer_pattern: "\\[spec:(\\S+)\\s+task:(\\S+)\\]"

# Quality gates (ADR-0008 pattern): uncomment to enforce statement-coverage
# floors via 'tdm coverage --gate'. Floors should only be raised.
# coverage_default_floor: 85
# coverage_floors:
#   cmd/myapp: 60
`

const adrTemplate = `---
last-validated: YYYY-MM-DD
phase: current
depends-on:
supersedes:
see-also:
enforces:
---

# ADR-NNNN: <title>

## Status
Proposed

## Context
<!-- Why is this decision needed? -->

## Alternatives Considered
| Option | Summary | Why not chosen |
|--------|---------|----------------|
| A | ... | ... |
| B | ... | ... |
| **C (chosen)** | ... | <- adopted |

## Decision
<!-- What was decided and why? -->

## Consequences

### Easier
- ...

### Harder / Trade-offs
- ...

## Enforcement
- **Automated**: <!-- CI checks, lint rules, tests -->
- **Review**: <!-- What reviewers should look for -->
`
