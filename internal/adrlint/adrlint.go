// Package adrlint は ADR のフォーマット検証を担う。
package adrlint

// Implements: SPEC-016, SPEC-036

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Lint ルール識別子。
const (
	RuleFrontmatter = "frontmatter"
	RuleTitle       = "title"
	RuleSection     = "section"
	RuleStatus      = "status"
	RulePhaseStatus = "phase-status"
	RuleContent     = "content"
	RuleLength      = "length"
)

const maxBodyLines = 200

var forbiddenContentRe = regexp.MustCompile(`(?i)\b(CREATE\s+TABLE|ALTER\s+TABLE|CREATE\s+INDEX)\b|\bkubectl\b|\bhelm `)

var requiredSections = []string{
	"## Status",
	"## Context",
	"## Alternatives Considered",
	"## Decision",
	"## Consequences",
	"## Enforcement",
}

// Violation は1件の規約違反。
type Violation struct {
	Rule    string
	File    string
	Detail  string
	Warning bool
}

func (v Violation) String() string {
	prefix := "error"
	if v.Warning {
		prefix = "warning"
	}
	return fmt.Sprintf("%s: %s: %s: %s", v.Rule, v.File, prefix, v.Detail)
}

var (
	dateRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	phaseRe   = regexp.MustCompile(`^(current|superseded|deprecated)$`)
	titleRe   = regexp.MustCompile(`^# ADR-(\d{4}): .+$`)
	fileNumRe = regexp.MustCompile(`^(\d{4})-.+\.md$`)
	statusRe  = regexp.MustCompile(`^(Proposed|Accepted|Deprecated|Superseded by ADR-\d{4})$`)
)

var allowedFrontmatterKeys = map[string]bool{
	"last-validated": true,
	"phase":          true,
	"depends-on":     true,
	"supersedes":     true,
	"see-also":       true,
	"enforces":       true,
}

// LoadAllowlist は .lint-allowlist を読む。
func LoadAllowlist(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]bool{}, nil
		}
		return nil, fmt.Errorf("adrlint: allowlist: %w", err)
	}
	allow := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		if name := strings.TrimSpace(line); name != "" {
			allow[name] = true
		}
	}
	return allow, nil
}

type document struct {
	file        string
	frontmatter map[string]string
	body        []string
}

// LintDir は dir 直下の ADR を検証する。
func LintDir(dir string, allowlist map[string]bool) ([]Violation, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("adrlint: %w", err)
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".md") ||
			name == "template.md" || strings.HasPrefix(name, ".") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	var vs []Violation
	seenNum := map[string]string{}
	for _, name := range names {
		fileVs, err := lintFile(dir, name)
		if err != nil {
			return nil, err
		}
		vs = append(vs, fileVs...)
		if m := fileNumRe.FindStringSubmatch(name); m != nil {
			num := m[1]
			if first, dup := seenNum[num]; dup {
				vs = append(vs, Violation{
					Rule: RuleTitle, File: name,
					Detail: fmt.Sprintf("ADR number %s duplicated with %s", num, first),
				})
			} else {
				seenNum[num] = name
			}
		}
	}
	if allowlist != nil {
		for i := range vs {
			if allowlist[vs[i].File] {
				vs[i].Warning = true
			}
		}
	}
	return vs, nil
}

func lintFile(dir, name string) ([]Violation, error) {
	data, err := os.ReadFile(filepath.Join(dir, name)) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("adrlint: %w", err)
	}
	doc, fmViolations := parseDocument(name, string(data))
	vs := fmViolations
	if doc.frontmatter != nil {
		vs = append(vs, checkFrontmatterValues(doc)...)
	}
	vs = append(vs, checkTitle(doc)...)
	vs = append(vs, checkSections(doc)...)
	vs = append(vs, checkStatus(doc)...)
	vs = append(vs, checkPhaseStatus(doc)...)
	vs = append(vs, checkContent(doc)...)
	vs = append(vs, checkLength(doc)...)
	return vs, nil
}

func checkLength(doc document) []Violation {
	if len(doc.body) <= maxBodyLines {
		return nil
	}
	return []Violation{{
		Rule: RuleLength, File: doc.file, Warning: true,
		Detail: fmt.Sprintf("body has %d lines, exceeding %d (consider splitting)", len(doc.body), maxBodyLines),
	}}
}

func checkContent(doc document) []Violation {
	var vs []Violation
	for i, line := range doc.body {
		if m := forbiddenContentRe.FindString(line); m != "" {
			vs = append(vs, Violation{
				Rule: RuleContent, File: doc.file,
				Detail: fmt.Sprintf("line %d: DDL/runbook content %q does not belong in an ADR", i+1, strings.TrimSpace(m)),
			})
		}
	}
	return vs
}

func checkPhaseStatus(doc document) []Violation {
	phase := doc.frontmatter["phase"]
	if !phaseRe.MatchString(phase) {
		return nil
	}
	status, ok := doc.statusValue()
	if !ok || !statusRe.MatchString(status) {
		return nil
	}
	consistent := false
	switch phase {
	case "current":
		consistent = status == "Proposed" || status == "Accepted"
	case "superseded":
		consistent = strings.HasPrefix(status, "Superseded by ")
	case "deprecated":
		consistent = status == "Deprecated"
	}
	if !consistent {
		return []Violation{{
			Rule: RulePhaseStatus, File: doc.file,
			Detail: fmt.Sprintf("phase %q and Status %q are inconsistent", phase, status),
		}}
	}
	return nil
}

func (d document) statusValue() (string, bool) {
	inStatus := false
	var lines []string
	for _, line := range d.body {
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "## Status" {
			inStatus = true
			continue
		}
		if inStatus {
			if strings.HasPrefix(trimmed, "#") {
				break
			}
			if s := strings.TrimSpace(line); s != "" {
				lines = append(lines, s)
			}
		}
	}
	if !inStatus {
		return "", false
	}
	return strings.Join(lines, " "), true
}

func checkStatus(doc document) []Violation {
	status, ok := doc.statusValue()
	if !ok {
		return nil
	}
	if status == "" {
		return []Violation{{
			Rule: RuleStatus, File: doc.file,
			Detail: "Status section is empty",
		}}
	}
	if !statusRe.MatchString(status) {
		return []Violation{{
			Rule: RuleStatus, File: doc.file,
			Detail: fmt.Sprintf("Status %q is not one of Proposed|Accepted|Deprecated|Superseded by ADR-NNNN", status),
		}}
	}
	return nil
}

func checkSections(doc document) []Violation {
	present := map[string]bool{}
	for _, line := range doc.body {
		present[strings.TrimRight(line, " \t")] = true
	}
	var vs []Violation
	for _, sec := range requiredSections {
		if !present[sec] {
			vs = append(vs, Violation{
				Rule: RuleSection, File: doc.file,
				Detail: fmt.Sprintf("required section %q is missing", sec),
			})
		}
	}
	return vs
}

func checkTitle(doc document) []Violation {
	var heading string
	for _, line := range doc.body {
		if strings.HasPrefix(line, "#") {
			heading = strings.TrimRight(line, " \t")
			break
		}
	}
	if heading == "" {
		return []Violation{{
			Rule: RuleTitle, File: doc.file,
			Detail: "no heading found in body",
		}}
	}
	m := titleRe.FindStringSubmatch(heading)
	if m == nil {
		return []Violation{{
			Rule: RuleTitle, File: doc.file,
			Detail: fmt.Sprintf("first heading %q does not match `# ADR-NNNN: <title>` format", heading),
		}}
	}
	fm := fileNumRe.FindStringSubmatch(doc.file)
	if fm == nil {
		return []Violation{{
			Rule: RuleTitle, File: doc.file,
			Detail: "filename does not match `NNNN-<slug>.md` format",
		}}
	}
	if m[1] != fm[1] {
		return []Violation{{
			Rule: RuleTitle, File: doc.file,
			Detail: fmt.Sprintf("heading number %s does not match filename number %s", m[1], fm[1]),
		}}
	}
	return nil
}

func parseDocument(name, content string) (document, []Violation) {
	doc := document{file: name}
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		doc.body = lines
		return doc, []Violation{{
			Rule: RuleFrontmatter, File: name,
			Detail: "no frontmatter (file does not start with `---`)",
		}}
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			end = i
			break
		}
	}
	if end == -1 {
		doc.body = lines
		return doc, []Violation{{
			Rule: RuleFrontmatter, File: name,
			Detail: "frontmatter not closed (only one `---`)",
		}}
	}
	doc.body = lines[end+1:]

	var node yaml.Node
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &node); err != nil {
		return doc, []Violation{{
			Rule: RuleFrontmatter, File: name,
			Detail: fmt.Sprintf("invalid frontmatter YAML: %v", err),
		}}
	}
	if len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
		return doc, []Violation{{
			Rule: RuleFrontmatter, File: name,
			Detail: "frontmatter is not a YAML mapping",
		}}
	}
	var vs []Violation
	doc.frontmatter = map[string]string{}
	mapping := node.Content[0]
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key, val := mapping.Content[i].Value, mapping.Content[i+1].Value
		if !allowedFrontmatterKeys[key] {
			vs = append(vs, Violation{
				Rule: RuleFrontmatter, File: name,
				Detail: fmt.Sprintf("non-standard frontmatter key %q", key),
			})
			continue
		}
		doc.frontmatter[key] = strings.TrimSpace(val)
	}
	return doc, vs
}

func checkFrontmatterValues(doc document) []Violation {
	var vs []Violation
	if v, ok := doc.frontmatter["last-validated"]; !ok {
		vs = append(vs, Violation{
			Rule: RuleFrontmatter, File: doc.file,
			Detail: "required key last-validated is missing",
		})
	} else if !dateRe.MatchString(v) {
		vs = append(vs, Violation{
			Rule: RuleFrontmatter, File: doc.file,
			Detail: fmt.Sprintf("last-validated %q is not YYYY-MM-DD format", v),
		})
	}
	if v, ok := doc.frontmatter["phase"]; !ok {
		vs = append(vs, Violation{
			Rule: RuleFrontmatter, File: doc.file,
			Detail: "required key phase is missing",
		})
	} else if !phaseRe.MatchString(v) {
		vs = append(vs, Violation{
			Rule: RuleFrontmatter, File: doc.file,
			Detail: fmt.Sprintf("phase %q is not one of current|superseded|deprecated", v),
		})
	}
	return vs
}
