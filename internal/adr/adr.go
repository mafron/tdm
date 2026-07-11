package adr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ADR はパースされた1つの ADR。
type ADR struct {
	Number       int
	Slug         string
	Title        string
	Phase        string
	Status       string
	LastValid    string
	DependsOn    []string
	Supersedes   []string
	SeeAlso      []string
	BodySections []Section
}

// Section は ADR 内のセクション。
type Section struct {
	Heading string
	Content string
}

type frontmatter struct {
	LastValidated string      `yaml:"last-validated"`
	Phase         string      `yaml:"phase"`
	DependsOn     interface{} `yaml:"depends-on"`
	Supersedes    interface{} `yaml:"supersedes"`
	SeeAlso       interface{} `yaml:"see-also"`
}

var (
	fileNumRe = regexp.MustCompile(`^(\d{4})-.+\.md$`)
	titleRe   = regexp.MustCompile(`^# ADR-\d{4}: (.+)$`)
	statusRe  = regexp.MustCompile(`^(Proposed|Accepted|Deprecated|Superseded by ADR-\d{4})$`)
)

// LoadDir は dir 直下の ADR ファイルを読み込む。
func LoadDir(dir string) ([]ADR, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var adrs []ADR
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".md") ||
			name == "template.md" || strings.HasPrefix(name, ".") {
			continue
		}
		a, err := parseADR(dir, name)
		if err != nil {
			return nil, err
		}
		adrs = append(adrs, a)
	}
	sort.Slice(adrs, func(i, j int) bool { return adrs[i].Number < adrs[j].Number })
	return adrs, nil
}

func parseADR(dir, name string) (ADR, error) {
	data, err := os.ReadFile(filepath.Join(dir, name)) // #nosec G304
	if err != nil {
		return ADR{}, err
	}

	a := ADR{Slug: name}
	if m := fileNumRe.FindStringSubmatch(name); m != nil {
		fmt.Sscanf(m[1], "%d", &a.Number)
	}

	content := string(data)
	lines := strings.Split(content, "\n")

	fmEnd := -1
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				fmEnd = i
				break
			}
		}
	}

	if fmEnd > 0 {
		var fm frontmatter
		if err := yaml.Unmarshal([]byte(strings.Join(lines[1:fmEnd], "\n")), &fm); err == nil {
			a.Phase = fm.Phase
			a.LastValid = fm.LastValidated
			a.DependsOn = toStringSlice(fm.DependsOn)
			a.Supersedes = toStringSlice(fm.Supersedes)
			a.SeeAlso = toStringSlice(fm.SeeAlso)
		}
		lines = lines[fmEnd+1:]
	}

	var currentHeading string
	var currentContent strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") && a.Title == "" {
			if m := titleRe.FindStringSubmatch(trimmed); m != nil {
				a.Title = m[1]
			}
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			if currentHeading != "" {
				a.BodySections = append(a.BodySections, Section{
					Heading: currentHeading,
					Content: strings.TrimSpace(currentContent.String()),
				})
			}
			currentHeading = trimmed
			currentContent.Reset()
			continue
		}
		if currentHeading != "" {
			currentContent.WriteString(line)
			currentContent.WriteString("\n")
		}
	}
	if currentHeading != "" {
		a.BodySections = append(a.BodySections, Section{
			Heading: currentHeading,
			Content: strings.TrimSpace(currentContent.String()),
		})
	}

	for _, sec := range a.BodySections {
		if sec.Heading == "## Status" {
			a.Status = strings.TrimSpace(sec.Content)
			break
		}
	}

	return a, nil
}

func toStringSlice(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case string:
		if val == "" {
			return nil
		}
		return []string{val}
	case []interface{}:
		var out []string
		for _, item := range val {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// Edge は ADR 間の関係。
type Edge struct {
	From     int
	To       int
	Relation string // "depends-on", "supersedes", "see-also"
}

// BuildGraph は ADR 一覧から関係グラフを構築する。
func BuildGraph(adrs []ADR) []Edge {
	numRe := regexp.MustCompile(`ADR-(\d{4})`)
	var edges []Edge
	for _, a := range adrs {
		addEdges := func(refs []string, rel string) {
			for _, ref := range refs {
				if m := numRe.FindStringSubmatch(ref); m != nil {
					var to int
					fmt.Sscanf(m[1], "%d", &to)
					edges = append(edges, Edge{From: a.Number, To: to, Relation: rel})
				}
			}
		}
		addEdges(a.DependsOn, "depends-on")
		addEdges(a.Supersedes, "supersedes")
		addEdges(a.SeeAlso, "see-also")
	}
	return edges
}
