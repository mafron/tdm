package textutil

import (
	"testing"
	"unicode/utf8"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		limit int
		want  string
	}{
		{"short unchanged", "hi", 10, "hi"},
		{"exact length unchanged", "hello", 5, "hello"},
		{"ascii truncated with ellipsis", "hello world", 8, "hello..."},
		{"tiny limit no ellipsis room", "hello", 2, "he"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Truncate(tt.s, tt.limit); got != tt.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.s, tt.limit, got, tt.want)
			}
		})
	}
}

// A byte-slice cut would split a multibyte rune; Truncate must not.
func TestTruncate_runeSafe(t *testing.T) {
	// Em-dashes are 3 bytes each; a title of six of them plus a word.
	emdash := "———————————— report" // twelve em-dashes then a space and word
	got := Truncate(emdash, 8)
	if !utf8.ValidString(got) {
		t.Fatalf("Truncate produced invalid UTF-8: %q", got)
	}
	if want := "—————..."; got != want {
		t.Errorf("Truncate(emdash, 8) = %q, want %q", got, want)
	}

	jp := "設計判断の記録を残す" // 10 runes, 3 bytes each
	gotJP := Truncate(jp, 6)
	if !utf8.ValidString(gotJP) {
		t.Fatalf("Truncate produced invalid UTF-8: %q", gotJP)
	}
	if want := "設計判..."; gotJP != want {
		t.Errorf("Truncate(jp, 6) = %q, want %q", gotJP, want)
	}
	if n := utf8.RuneCountInString(gotJP); n != 6 {
		t.Errorf("Truncate(jp, 6) rune count = %d, want 6", n)
	}
}
