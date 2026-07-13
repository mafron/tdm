package main

// Implements: SPEC-056

import (
	"fmt"
	"io"
	"strings"

	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/refs"
)

// writeDescription は台帳エントリの散文を出力する (ADR-0019)。空なら何も書かない。
func writeDescription(out io.Writer, desc string) {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return
	}
	for _, line := range strings.Split(desc, "\n") {
		_, _ = fmt.Fprintf(out, "  %s\n", strings.TrimSpace(line))
	}
	_, _ = fmt.Fprintln(out)
}

// writeRefSections は参照を並べ、解決できた見出し配下の散文を続けて出力する。
// 参照は「存在する」ことではなく「何が書いてあるか」を見せるためにある (ADR-0019)。
func writeRefSections(out io.Writer, r *refs.Resolver, label string, list model.RefList) {
	if len(list) == 0 {
		return
	}
	_, _ = fmt.Fprintf(out, "%s:\n", label)
	for _, ref := range list {
		_, _ = fmt.Fprintf(out, "  %s\n", ref)
		body, err := r.Section(ref)
		if err != nil {
			_, _ = fmt.Fprintf(out, "    (%v)\n", err)
			continue
		}
		for _, line := range strings.Split(body, "\n") {
			_, _ = fmt.Fprintf(out, "    %s\n", line)
		}
	}
	_, _ = fmt.Fprintln(out)
}

// reqDetail は要求1件の詳細を出力する。tdm spec / tdm des と対になる表示 (SPEC-056)。
func reqDetail(
	out io.Writer,
	r *refs.Resolver,
	req model.Requirement,
	specs []model.Spec,
	linksBySpec map[string][]model.TestLink,
) int {
	_, _ = fmt.Fprintf(out, "=== %s ===\n", req.ID)
	_, _ = fmt.Fprintf(out, "Title:    %s\n", req.Title)
	_, _ = fmt.Fprintf(out, "Status:   %s\n", req.Status)
	_, _ = fmt.Fprintf(out, "Phase:    %d\n", req.Phase)
	_, _ = fmt.Fprintln(out)

	writeDescription(out, req.Description)
	writeRefSections(out, r, "Source", req.Source)

	if len(specs) == 0 {
		_, _ = fmt.Fprintln(out, "Specs:")
		_, _ = fmt.Fprintln(out, "  (none — this requirement is uncovered)")
		return exitOK
	}

	_, _ = fmt.Fprintln(out, "Specs:")
	for _, s := range specs {
		statusMark := " "
		if s.Status == "implemented" {
			statusMark = "+"
		}
		testMark := " "
		if len(linksBySpec[s.ID]) > 0 {
			testMark = "T"
		} else if s.Verify == "manual" {
			testMark = "M"
		}
		_, _ = fmt.Fprintf(out, "  [%s%s] %s  %s\n", statusMark, testMark, s.ID, s.Title)
	}
	return exitOK
}
