# Work Packages

A work package is one directory here holding a single work.yaml manifest:
specifications live in the ledger, decisions in ADRs, the manifest only
bundles references and task progress.

```yaml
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
```

Workflow: register SPEC/DES as planned and create the manifest in one
commit; flip tasks to done as you commit; on completion flip ledger
entries to implemented, ADRs to Accepted, and status to completed in one
batch. 'tdm lint-work' validates manifests against the ledger; planned
entries claimed by an in-progress package pass 'tdm check --strict'.

Directories without work.yaml are treated as legacy archives.
