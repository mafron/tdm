package worklint

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	RuleExists  = "exists"
	RuleSection = "section"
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
func LintWorkDir(workDir string) ([]Violation, error) {
	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}

	var vs []Violation
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		workVs, err := lintWork(workDir, e.Name())
		if err != nil {
			return nil, err
		}
		vs = append(vs, workVs...)
	}
	return vs, nil
}

// LintWork は指定 work package を検証する。
func LintWork(workDir, name string) ([]Violation, error) {
	return lintWork(workDir, name)
}

func lintWork(workDir, name string) ([]Violation, error) {
	dir := filepath.Join(workDir, name)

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

	return vs, nil
}

func checkSections(path, displayPath string, required []string) ([]Violation, error) {
	f, err := os.Open(path) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("worklint: %w", err)
	}
	defer f.Close()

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
