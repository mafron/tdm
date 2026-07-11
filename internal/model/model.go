package model

// Implements: SPEC-001

// Requirement は要求台帳の1エントリ。
type Requirement struct {
	ID         string   `yaml:"id"          json:"id"`
	Title      string   `yaml:"title"       json:"title"`
	Phase      int      `yaml:"phase"       json:"phase"`
	Status     string   `yaml:"status"      json:"status"`
	Source     RefList  `yaml:"source"      json:"source"`
	ReviewRefs []string `yaml:"review_refs" json:"review_refs"`
}

// Spec は仕様台帳の1エントリ。
type Spec struct {
	ID              string   `yaml:"id"               json:"id"`
	Title           string   `yaml:"title"            json:"title"`
	Requirements    []string `yaml:"requirements"     json:"requirements"`
	DesignRef       RefList  `yaml:"design_ref"       json:"design_ref"`
	Verify          string   `yaml:"verify"           json:"verify"`
	Status          string   `yaml:"status"           json:"status"`
	ManualProcedure string   `yaml:"manual_procedure" json:"manual_procedure,omitempty"`
}

// ReviewItem はレビュー指摘台帳の1エントリ。
type ReviewItem struct {
	ID              string  `yaml:"id"               json:"id"`
	Status          string  `yaml:"status"           json:"status"`
	InferredSummary string  `yaml:"inferred_summary" json:"inferred_summary"`
	Phase           int     `yaml:"phase"            json:"phase"`
	Evidence        RefList `yaml:"evidence"         json:"evidence"`
}

// Ledger は3台帳をまとめたもの。
type Ledger struct {
	Requirements []Requirement
	Specs        []Spec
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

// Violation は検出された違反1件を表す。
type Violation struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	Detail string `json:"detail"`
}
