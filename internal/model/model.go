// Package model は台帳エンティティと検査結果の型を定義する。
package model

// Implements: SPEC-033, SPEC-035, SPEC-053

// Requirement は要求台帳の1エントリ。
type Requirement struct {
	ID          string   `yaml:"id"          json:"id"`
	Title       string   `yaml:"title"       json:"title"`
	Description string   `yaml:"description" json:"description,omitempty"`
	Phase       int      `yaml:"phase"       json:"phase"`
	Status      string   `yaml:"status"      json:"status"`
	Source      RefList  `yaml:"source"      json:"source"`
	ReviewRefs  []string `yaml:"review_refs" json:"review_refs"`
}

// Spec は仕様台帳の1エントリ。
type Spec struct {
	ID              string   `yaml:"id"               json:"id"`
	Title           string   `yaml:"title"            json:"title"`
	Description     string   `yaml:"description"      json:"description,omitempty"`
	Requirements    []string `yaml:"requirements"     json:"requirements"`
	DesignRef       RefList  `yaml:"design_ref"       json:"design_ref"`
	Verify          string   `yaml:"verify"           json:"verify"`
	Status          string   `yaml:"status"           json:"status"`
	ManualProcedure string   `yaml:"manual_procedure" json:"manual_procedure,omitempty"`
}

// Design は設計台帳の1エントリ。SPEC を実装単位に分解する。
type Design struct {
	ID          string  `yaml:"id"          json:"id"`
	Title       string  `yaml:"title"       json:"title"`
	Description string  `yaml:"description" json:"description,omitempty"`
	Spec        string  `yaml:"spec"        json:"spec"`
	DesignRef   RefList `yaml:"design_ref"  json:"design_ref,omitempty"`
	Verify      string  `yaml:"verify"      json:"verify"`
	Status      string  `yaml:"status"      json:"status"`
}

// ReviewItem はレビュー指摘台帳の1エントリ。
type ReviewItem struct {
	ID              string  `yaml:"id"               json:"id"`
	Status          string  `yaml:"status"           json:"status"`
	InferredSummary string  `yaml:"inferred_summary" json:"inferred_summary"`
	Phase           int     `yaml:"phase"            json:"phase"`
	Evidence        RefList `yaml:"evidence"         json:"evidence"`
}

// Ledger は全台帳をまとめたもの。
type Ledger struct {
	Requirements []Requirement
	Specs        []Spec
	Designs      []Design
	ReviewItems  []ReviewItem
}

// TestLink は1テスト関数の Verifies ディレクティブによる SPEC への紐づけ。
type TestLink struct {
	File    string   `json:"file"`
	Func    string   `json:"func"`
	SpecIDs []string `json:"spec_ids"`
}

// ImplLink は1ソースファイルの Implements ディレクティブによる SPEC への紐づけ。
type ImplLink struct {
	File    string   `json:"file"`
	SpecIDs []string `json:"spec_ids"`
}

// SeverityWarning は報告のみで exit code に影響しない違反の重大度。空文字は error 扱い。
const SeverityWarning = "warning"

// Violation は検出された違反1件を表す。
type Violation struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Detail   string `json:"detail"`
	Severity string `json:"severity,omitempty"`
}
