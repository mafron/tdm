// Package progress は作業パッケージの進捗読み込みを担う。
package progress

// Implements: SPEC-017

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// WorkPackage は1つの作業パッケージの進捗。
type WorkPackage struct {
	Name         string `yaml:"-"          json:"name"`
	Branch       string `yaml:"branch"     json:"branch"`
	Status       string `yaml:"status"     json:"status"`
	Tasks        []Task `yaml:"-"          json:"tasks"`
	completedSet map[string]bool
}

// Task はWorkPackage内の1タスク。
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// Progress は全work packageの進捗を集約したもの。
type Progress struct {
	Works []WorkPackage `json:"works"`
}

// LoadFromWorkDir は workDir 配下の各サブディレクトリを走査し、
// plan.md からタスク定義、status.yaml から状態を読み込んで Progress を構築する。
func LoadFromWorkDir(workDir string) (*Progress, error) {
	entries, err := os.ReadDir(workDir)
	if err != nil {
		if os.IsNotExist(err) {
			return &Progress{}, nil
		}
		return nil, fmt.Errorf("load progress: %w", err)
	}

	var works []WorkPackage
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		w, err := loadWorkPackage(workDir, e.Name())
		if err != nil {
			return nil, err
		}
		works = append(works, w)
	}
	return &Progress{Works: works}, nil
}

func loadWorkPackage(workDir, name string) (WorkPackage, error) {
	dir := filepath.Join(workDir, name)
	w := WorkPackage{Name: name}

	statusPath := filepath.Join(dir, "status.yaml")
	if data, err := os.ReadFile(statusPath); err == nil { // #nosec G304 -- path is derived from the configured work dir
		if err := yaml.Unmarshal(data, &w); err != nil {
			return w, fmt.Errorf("parse %s: %w", statusPath, err)
		}
		w.Name = name

		var raw struct {
			Completed []string `yaml:"completed"`
		}
		if err := yaml.Unmarshal(data, &raw); err == nil {
			w.completedSet = toSet(raw.Completed)
		}
	}

	planPath := filepath.Join(dir, "plan.md")
	if tasks, err := parseTasksFromPlan(planPath); err == nil {
		for i := range tasks {
			if w.completedSet[tasks[i].ID] {
				tasks[i].Status = "completed"
			}
		}
		w.Tasks = tasks
	}

	return w, nil
}

var taskLinePattern = regexp.MustCompile(`^-\s+(\S+?):\s*(.+)$`)

func parseTasksFromPlan(path string) ([]Task, error) {
	f, err := os.Open(path) // #nosec G304 -- path is derived from the configured work dir
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var tasks []Task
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
		if !inTasks {
			continue
		}
		m := taskLinePattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		tasks = append(tasks, Task{
			ID:     m[1],
			Title:  strings.TrimSpace(m[2]),
			Status: "pending",
		})
	}
	return tasks, sc.Err()
}

// CompletedTasks はWorkPackage内の完了タスク数を返す。
func (w WorkPackage) CompletedTasks() int {
	n := 0
	for _, t := range w.Tasks {
		if t.Status != "" && t.Status != "pending" {
			n++
		}
	}
	return n
}

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
}
