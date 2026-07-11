package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mafron/tdm/internal/adr"
)

func cmdADR(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("adr", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	graph := fs.Bool("graph", false, "show dependency graph")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		fmt.Fprintf(errOut, "tdm adr: %v\n", err)
		return exitError
	}

	adrs, err := adr.LoadDir(filepath.Join(rootDir, cfg.ADRDir))
	if err != nil {
		fmt.Fprintf(errOut, "tdm adr: %v\n", err)
		return exitError
	}

	if *graph {
		return cmdADRGraph(adrs, out)
	}

	arg := fs.Arg(0)
	if arg != "" {
		num, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintf(errOut, "tdm adr: invalid ADR number %q\n", arg)
			return exitError
		}
		return cmdADRDetail(adrs, num, out, errOut)
	}

	return cmdADRList(adrs, out)
}

func cmdADRList(adrs []adr.ADR, out io.Writer) int {
	for _, a := range adrs {
		statusMark := " "
		switch {
		case strings.HasPrefix(a.Status, "Superseded"):
			statusMark = "S"
		case a.Status == "Deprecated":
			statusMark = "D"
		case a.Status == "Accepted":
			statusMark = "+"
		case a.Status == "Proposed":
			statusMark = "?"
		}
		fmt.Fprintf(out, "[%s] ADR-%04d  %s\n", statusMark, a.Number, a.Title)
	}
	return exitOK
}

func cmdADRDetail(adrs []adr.ADR, num int, out, errOut io.Writer) int {
	var found *adr.ADR
	for i := range adrs {
		if adrs[i].Number == num {
			found = &adrs[i]
			break
		}
	}
	if found == nil {
		fmt.Fprintf(errOut, "tdm adr: ADR-%04d not found\n", num)
		return exitError
	}

	fmt.Fprintf(out, "=== ADR-%04d: %s ===\n", found.Number, found.Title)
	fmt.Fprintf(out, "Status:         %s\n", found.Status)
	fmt.Fprintf(out, "Phase:          %s\n", found.Phase)
	fmt.Fprintf(out, "Last validated: %s\n", found.LastValid)

	if len(found.DependsOn) > 0 {
		fmt.Fprintf(out, "Depends on:     %s\n", strings.Join(found.DependsOn, ", "))
	}
	if len(found.Supersedes) > 0 {
		fmt.Fprintf(out, "Supersedes:     %s\n", strings.Join(found.Supersedes, ", "))
	}
	if len(found.SeeAlso) > 0 {
		fmt.Fprintf(out, "See also:       %s\n", strings.Join(found.SeeAlso, ", "))
	}
	fmt.Fprintln(out)

	for _, sec := range found.BodySections {
		fmt.Fprintln(out, sec.Heading)
		if sec.Content != "" {
			fmt.Fprintln(out, sec.Content)
		}
		fmt.Fprintln(out)
	}

	return exitOK
}

func cmdADRGraph(adrs []adr.ADR, out io.Writer) int {
	edges := adr.BuildGraph(adrs)
	titleMap := map[int]string{}
	for _, a := range adrs {
		titleMap[a.Number] = a.Title
	}

	fmt.Fprintln(out, "ADR Dependency Graph:")
	fmt.Fprintln(out)

	childrenOf := map[int][]adr.Edge{}
	for _, e := range edges {
		childrenOf[e.To] = append(childrenOf[e.To], e)
	}

	for _, a := range adrs {
		fmt.Fprintf(out, "ADR-%04d  %s\n", a.Number, a.Title)
		for _, e := range edges {
			if e.From == a.Number {
				rel := e.Relation
				fmt.Fprintf(out, "  --%s--> ADR-%04d  %s\n", rel, e.To, titleMap[e.To])
			}
		}
	}

	return exitOK
}
