package main

// Implements: DES-004, SPEC-044, SPEC-045

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// tmplFS は init が書き出す唯一のスキャフォールド源 (ADR-0011)。
// 配布テンプレートと生成内容は同一バイトになる。
//
//go:embed all:templates
var tmplFS embed.FS

type fileEntry struct {
	src   string // tmplFS 内のパス
	dest  string // 生成先 (プロジェクト相対)
	level int
}

var scaffoldEntries = []fileEntry{
	{"templates/.tdm.yaml", ".tdm.yaml", 0},
	{"templates/docs/adr/template.md", "docs/adr/template.md", 1},
	{"templates/docs/ledger/requirements.yaml", "docs/ledger/requirements.yaml", 2},
	{"templates/docs/ledger/specs.yaml", "docs/ledger/specs.yaml", 2},
	{"templates/docs/ledger/designs.yaml", "docs/ledger/designs.yaml", 2},
	{"templates/docs/work/README.md", "docs/work/README.md", 3},
	{"templates/skills/tdm-work/SKILL.md", ".claude/skills/tdm-work/SKILL.md", 4},
	{"templates/skills/tdd-workflow/SKILL.md", ".claude/skills/tdd-workflow/SKILL.md", 4},
	{"templates/CLAUDE.md.tmpl", "CLAUDE.md", 4},
}

func cmdInit(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	level := fs.Int("level", 2, "adoption level 0-4")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if *level < 0 || *level > 4 {
		_, _ = fmt.Fprintf(errOut, "tdm init: level must be 0-4, got %d\n", *level)
		return exitError
	}

	dir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
		return exitError
	}

	created := 0
	for _, e := range scaffoldEntries {
		if e.level > *level {
			continue
		}
		dest := filepath.Join(dir, e.dest)
		if _, err := os.Stat(dest); err == nil {
			_, _ = fmt.Fprintf(out, "  skip %s (already exists)\n", e.dest)
			continue
		}
		content, err := tmplFS.ReadFile(e.src)
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
			return exitError
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil { // #nosec G301 -- scaffolded project dirs use conventional permissions
			_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
			return exitError
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil { // #nosec G306 -- scaffolded project files use conventional permissions
			_, _ = fmt.Fprintf(errOut, "tdm init: %v\n", err)
			return exitError
		}
		_, _ = fmt.Fprintf(out, "  create %s\n", e.dest)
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
		if *level >= 4 {
			_, _ = fmt.Fprintln(out, "  4. Review CLAUDE.md and .claude/skills/ (agent workflow)")
			_, _ = fmt.Fprintln(out, "  5. Optional: set commit_trailer_pattern in .tdm.yaml and gate with tdm lint-commits")
		}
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
