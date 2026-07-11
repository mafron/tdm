package progress

import (
	"encoding/json"
	"fmt"
	"os"
)

// WorkPackage はprogress.json内の1つの作業パッケージ。
type WorkPackage struct {
	Name   string `json:"name"`
	Branch string `json:"branch"`
	Status string `json:"status"`
	Tasks  []Task `json:"tasks"`
}

// Task はWorkPackage内の1タスク。
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// Progress はprogress.json全体。
type Progress struct {
	Works []WorkPackage `json:"works"`
}

// Load はprogress.jsonを読み込む。ファイルが存在しない場合は空を返す。
func Load(path string) (*Progress, error) {
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		if os.IsNotExist(err) {
			return &Progress{}, nil
		}
		return nil, fmt.Errorf("load progress: %w", err)
	}
	var p Progress
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse progress: %w", err)
	}
	return &p, nil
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
