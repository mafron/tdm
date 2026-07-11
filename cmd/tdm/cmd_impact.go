package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mafron/tdm/internal/ledger"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/scanner"
)

func cmdImpact(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("impact", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	file := fs.Arg(0)
	if file == "" {
		fmt.Fprintln(errOut, "tdm impact: file path required")
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	l, err := ledger.Load(filepath.Join(rootDir, cfg.SpecDir))
	if err != nil {
		fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	scanCfg := scanner.Config{TestPatterns: cfg.TestPatterns}
	links, err := scanner.CollectTestLinks(rootDir, scanCfg)
	if err != nil {
		fmt.Fprintf(errOut, "tdm impact: %v\n", err)
		return exitError
	}

	reqMap := map[string]model.Requirement{}
	for _, r := range l.Requirements {
		reqMap[r.ID] = r
	}
	specMap := map[string]model.Spec{}
	for _, s := range l.Specs {
		specMap[s.ID] = s
	}

	absFile, _ := filepath.Abs(file)
	relFile, _ := filepath.Rel(rootDir, absFile)
	if relFile == "" {
		relFile = file
	}

	affectedSpecs := map[string]bool{}

	for _, link := range links {
		linkRel, _ := filepath.Rel(rootDir, link.File)
		if linkRel == relFile || link.File == file {
			for _, id := range link.SpecIDs {
				affectedSpecs[id] = true
			}
		}
	}

	if isTestFile(relFile) {
		srcDir := filepath.Dir(relFile)
		for _, link := range links {
			linkRel, _ := filepath.Rel(rootDir, link.File)
			if filepath.Dir(linkRel) == srcDir {
				for _, id := range link.SpecIDs {
					affectedSpecs[id] = true
				}
			}
		}
	} else {
		srcDir := filepath.Dir(relFile)
		for _, link := range links {
			linkRel, _ := filepath.Rel(rootDir, link.File)
			if filepath.Dir(linkRel) == srcDir {
				for _, id := range link.SpecIDs {
					affectedSpecs[id] = true
				}
			}
		}
	}

	for _, s := range l.Specs {
		for _, ref := range s.DesignRef {
			refPath, _, _ := strings.Cut(string(ref), "#")
			if refPath == relFile {
				affectedSpecs[s.ID] = true
			}
		}
	}

	for _, r := range l.Requirements {
		for _, ref := range r.Source {
			refPath, _, _ := strings.Cut(string(ref), "#")
			if refPath == relFile {
				for _, s := range l.Specs {
					for _, rid := range s.Requirements {
						if rid == r.ID {
							affectedSpecs[s.ID] = true
						}
					}
				}
			}
		}
	}

	if len(affectedSpecs) == 0 {
		fmt.Fprintf(out, "No specs affected by %s\n", relFile)
		return exitOK
	}

	fmt.Fprintf(out, "=== Impact Analysis: %s ===\n\n", relFile)

	affectedReqs := map[string]bool{}
	for specID := range affectedSpecs {
		s := specMap[specID]
		fmt.Fprintf(out, "%s  [%s/%s]  %s\n", s.ID, s.Status, s.Verify, s.Title)
		for _, rid := range s.Requirements {
			affectedReqs[rid] = true
		}
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Affected requirements:")
	for rid := range affectedReqs {
		if r, ok := reqMap[rid]; ok {
			fmt.Fprintf(out, "  %s  %s\n", r.ID, r.Title)
		}
	}

	fmt.Fprintf(out, "\nSummary: %d specs, %d requirements affected\n",
		len(affectedSpecs), len(affectedReqs))

	return exitOK
}

func isTestFile(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, "_test.go") ||
		strings.HasPrefix(base, "test_") ||
		strings.Contains(base, ".test.") ||
		strings.Contains(base, ".spec.") ||
		strings.HasSuffix(base, "_test.py") ||
		strings.HasSuffix(base, "_spec.rb")
}
