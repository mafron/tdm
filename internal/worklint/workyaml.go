package worklint

// Implements: DES-021

import (
	"fmt"
	"path/filepath"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/work"
)

// v2 (work.yaml) lint ルール識別子。
const (
	RuleParse             = "parse"
	RuleField             = "field"
	RuleUnknownRef        = "unknown-ref"
	RuleStatusConsistency = "status-consistency"
)

// Context は work.yaml の参照検証に使う台帳と ADR。nil/空なら参照系
// チェックはスキップされ、形式チェックのみ行う。
type Context struct {
	Ledger *model.Ledger
	ADRs   []adr.ADR
}

var packageStatuses = map[string]bool{
	work.StatusPlanned:    true,
	work.StatusInProgress: true,
	work.StatusCompleted:  true,
}

var taskStatuses = map[string]bool{
	work.TaskTodo: true,
	work.TaskDone: true,
}

func lintWorkV2(workDir, name string, ctx Context) []Violation {
	file := filepath.Join(name, work.ManifestName)

	p, err := work.Load(filepath.Join(workDir, name, work.ManifestName))
	if err != nil {
		return []Violation{{Rule: RuleParse, File: file, Detail: err.Error()}}
	}

	var vs []Violation
	appendV := func(rule, format string, args ...any) {
		vs = append(vs, Violation{Rule: rule, File: file, Detail: fmt.Sprintf(format, args...)})
	}

	if p.ID == "" {
		appendV(RuleField, "id is missing")
	} else if p.ID != name {
		appendV(RuleField, "id %q does not match directory name %q", p.ID, name)
	}
	if !packageStatuses[p.Status] {
		appendV(RuleField, "status %q is not one of planned|in-progress|completed", p.Status)
	}

	seen := map[string]bool{}
	for _, task := range p.Tasks {
		switch {
		case task.ID == "":
			appendV(RuleField, "task %q has no id", task.Title)
		case seen[task.ID]:
			appendV(RuleTaskID, "duplicate task id %q", task.ID)
		default:
			seen[task.ID] = true
		}
		if !taskStatuses[task.Status] {
			appendV(RuleField, "task %q status %q is not one of todo|done", task.ID, task.Status)
		}
	}

	vs = append(vs, checkRefs(p, file, ctx)...)
	return vs
}

func checkRefs(p work.Package, file string, ctx Context) []Violation {
	var vs []Violation
	appendV := func(rule, format string, args ...any) {
		vs = append(vs, Violation{Rule: rule, File: file, Detail: fmt.Sprintf(format, args...)})
	}
	completed := p.Status == work.StatusCompleted

	if ctx.Ledger != nil {
		status := map[string]string{}
		for _, s := range ctx.Ledger.Specs {
			status[s.ID] = s.Status
		}
		for _, d := range ctx.Ledger.Designs {
			status[d.ID] = d.Status
		}
		for _, ids := range [][]string{p.Specs, p.Designs} {
			for _, id := range ids {
				st, ok := status[id]
				switch {
				case !ok:
					appendV(RuleUnknownRef, "%s is not in the ledger", id)
				case completed && st == "planned":
					appendV(RuleStatusConsistency, "completed work references %s with ledger status planned", id)
				}
			}
		}
	}

	if len(ctx.ADRs) > 0 {
		adrStatus := map[string]string{}
		for _, a := range ctx.ADRs {
			adrStatus[fmt.Sprintf("ADR-%04d", a.Number)] = a.Status
		}
		for _, id := range p.ADRs {
			st, ok := adrStatus[id]
			switch {
			case !ok:
				appendV(RuleUnknownRef, "%s is not in the ADR directory", id)
			case completed && st == "Proposed":
				appendV(RuleStatusConsistency, "completed work references %s still in Proposed status", id)
			}
		}
	}

	if completed {
		for _, task := range p.Tasks {
			if task.Status != work.TaskDone {
				appendV(RuleStatusConsistency, "completed work has task %q with status %q", task.ID, task.Status)
			}
		}
	}
	return vs
}
