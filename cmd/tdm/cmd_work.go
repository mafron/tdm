package main

// Implements: SPEC-020

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mafron/tdm/internal/progress"
)

func cmdWork(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("work", flag.ContinueOnError)
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm work: %v\n", err)
		return exitError
	}

	prog, err := progress.LoadFromWorkDir(filepath.Join(rootDir, cfg.WorkDir))
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm work: %v\n", err)
		return exitError
	}

	name := fs.Arg(0)
	if name != "" {
		return cmdWorkDetail(prog, name, out, errOut)
	}

	return cmdWorkList(prog, out)
}

func cmdWorkList(prog *progress.Progress, out io.Writer) int {
	if len(prog.Works) == 0 {
		_, _ = fmt.Fprintln(out, "No work packages found.")
		return exitOK
	}

	_, _ = fmt.Fprintln(out, "=== Work Packages ===")
	_, _ = fmt.Fprintln(out)
	for _, w := range prog.Works {
		completed := w.CompletedTasks()
		total := len(w.Tasks)
		bar := progressBar(completed, total, 20)
		statusMark := " "
		if w.Status != "" && w.Status != "in-progress" {
			statusMark = "+"
		}
		_, _ = fmt.Fprintf(out, "[%s] %-30s %s %d/%d  %s\n",
			statusMark, w.Name, bar, completed, total, w.Status)
	}
	return exitOK
}

func cmdWorkDetail(prog *progress.Progress, name string, out, errOut io.Writer) int {
	var found *progress.WorkPackage
	for i := range prog.Works {
		if prog.Works[i].Name == name {
			found = &prog.Works[i]
			break
		}
	}
	if found == nil {
		_, _ = fmt.Fprintf(errOut, "tdm work: work package %q not found\n", name)
		return exitError
	}

	_, _ = fmt.Fprintf(out, "=== %s ===\n", found.Name)
	_, _ = fmt.Fprintf(out, "Branch: %s\n", found.Branch)
	_, _ = fmt.Fprintf(out, "Status: %s\n", found.Status)
	_, _ = fmt.Fprintf(out, "Tasks:  %d/%d completed\n", found.CompletedTasks(), len(found.Tasks))
	_, _ = fmt.Fprintln(out)

	for _, t := range found.Tasks {
		mark := "[ ]"
		if t.Status != "" && t.Status != "pending" {
			mark = "[x]"
		}
		_, _ = fmt.Fprintf(out, "  %s %s  %s\n", mark, t.ID, t.Title)
		if t.Status != "" && t.Status != "pending" && t.Status != "completed" {
			_, _ = fmt.Fprintf(out, "      %s\n", truncate(t.Status, 70))
		}
	}
	return exitOK
}

func progressBar(done, total, width int) string {
	if total == 0 {
		return "[" + repeat("-", width) + "]"
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	return "[" + repeat("#", filled) + repeat("-", width-filled) + "]"
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]byte, 0, n*len(s))
	for range n {
		out = append(out, s...)
	}
	return string(out)
}
