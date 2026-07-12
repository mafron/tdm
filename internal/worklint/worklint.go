// Package worklint は作業パッケージ構造の検証を担う。
package worklint

// Implements: SPEC-013

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mafron/tdm/internal/work"
)

// Lint ルール識別子。
const (
	RuleExists  = "exists"
	RuleSection = "section"
	RuleTaskID  = "task-id"
)

// Violation は work package の検証違反。
type Violation struct {
	Rule   string
	File   string
	Detail string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: %s: %s", v.Rule, v.File, v.Detail)
}

var specRequiredSections = []string{
	"## Scope",
	"## Specs",
	"## Tasks",
}

var planRequiredSections = []string{
	"## Background",
	"## Approach",
}

// LintWorkDir は workDir 配下の全 work package を検証する。
func LintWorkDir(workDir string, ctx Context) ([]Violation, error) {
	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}

	var vs []Violation
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		workVs, err := lintWork(workDir, e.Name(), ctx)
		if err != nil {
			return nil, err
		}
		vs = append(vs, workVs...)
	}
	return vs, nil
}

// LintWork は指定 work package を検証する。
func LintWork(workDir, name string, ctx Context) ([]Violation, error) {
	return lintWork(workDir, name, ctx)
}

func lintWork(workDir, name string, ctx Context) ([]Violation, error) {
	dir := filepath.Join(workDir, name)

	// work.yaml があれば v2 パッケージ: 旧形式ルールは適用しない (ADR-0010)。
	if _, err := os.Stat(filepath.Join(dir, work.ManifestName)); err == nil {
		return lintWorkV2(workDir, name, ctx), nil
	}

	var vs []Violation

	specPath := filepath.Join(dir, "spec.md")
	if _, err := os.Stat(specPath); os.IsNotExist(err) {
		vs = append(vs, Violation{
			Rule:   RuleExists,
			File:   filepath.Join(name, "spec.md"),
			Detail: "spec.md is missing",
		})
	} else if err == nil {
		svs, err := checkSections(specPath, filepath.Join(name, "spec.md"), specRequiredSections)
		if err != nil {
			return nil, err
		}
		vs = append(vs, svs...)
	}

	planPath := filepath.Join(dir, "plan.md")
	if _, err := os.Stat(planPath); err == nil {
		pvs, err := checkSections(planPath, filepath.Join(name, "plan.md"), planRequiredSections)
		if err != nil {
			return nil, err
		}
		vs = append(vs, pvs...)
	}

	statusPath := filepath.Join(dir, "status.yaml")
	if _, err := os.Stat(statusPath); err == nil {
		tvs, err := checkTaskIDConsistency(dir, name)
		if err != nil {
			return nil, err
		}
		vs = append(vs, tvs...)
	}

	return vs, nil
}

var taskLinePattern = regexp.MustCompile(`^-\s+(\S+?):\s*.+$`)

func checkTaskIDConsistency(dir, name string) ([]Violation, error) {
	planPath := filepath.Join(dir, "plan.md")
	planIDs := map[string]bool{}
	if f, err := os.Open(planPath); err == nil { // #nosec G304 -- path is derived from the configured work dir
		defer func() { _ = f.Close() }()
		inTasks := false
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimRight(sc.Text(), " \t")
			if line == "## Tasks" {
				inTasks = true
				continue
			}
			if inTasks && strings.HasPrefix(line, "## ") {
				break
			}
			if inTasks {
				if m := taskLinePattern.FindStringSubmatch(line); m != nil {
					planIDs[m[1]] = true
				}
			}
		}
	}

	statusPath := filepath.Join(dir, "status.yaml")
	data, err := os.ReadFile(statusPath) // #nosec G304 -- path is derived from the configured work dir
	if err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}
	var raw struct {
		Completed []string `yaml:"completed"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("worklint: parse %s: %w", statusPath, err)
	}

	var vs []Violation
	for _, id := range raw.Completed {
		if len(planIDs) > 0 && !planIDs[id] {
			vs = append(vs, Violation{
				Rule:   RuleTaskID,
				File:   filepath.Join(name, "status.yaml"),
				Detail: fmt.Sprintf("completed task %q not defined in plan.md ## Tasks", id),
			})
		}
	}
	return vs, nil
}

func checkSections(path, displayPath string, required []string) ([]Violation, error) {
	f, err := os.Open(path) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}
	defer func() { _ = f.Close() }()

	present := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), " \t")
		if strings.HasPrefix(line, "## ") {
			present[line] = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}

	var vs []Violation
	for _, sec := range required {
		if !present[sec] {
			vs = append(vs, Violation{
				Rule:   RuleSection,
				File:   displayPath,
				Detail: fmt.Sprintf("required section %q is missing", sec),
			})
		}
	}
	return vs, nil
}
