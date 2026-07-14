package pctutil

import (
	"math"
	"testing"
)

func TestPct(t *testing.T) {
	tests := []struct {
		name string
		n, d int
		want float64
	}{
		{"zero denominator is full", 0, 0, 100},
		{"zero denominator ignores numerator", 5, 0, 100},
		{"half", 1, 2, 50},
		{"full", 3, 3, 100},
		{"unrounded fraction", 1, 3, float64(1) / float64(3) * 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Pct(tt.n, tt.d); got != tt.want {
				t.Errorf("Pct(%d, %d) = %v, want %v", tt.n, tt.d, got, tt.want)
			}
		})
	}
}

// The unrounded result is what callers that round (metrics_chart's pctVal) wrap.
func TestPct_roundingWrapper(t *testing.T) {
	if got := math.Round(Pct(1, 3)); got != 33 {
		t.Errorf("math.Round(Pct(1,3)) = %v, want 33", got)
	}
	if got := math.Round(Pct(2, 3)); got != 67 {
		t.Errorf("math.Round(Pct(2,3)) = %v, want 67", got)
	}
	// The non-rounding callers keep the fraction.
	if got := Pct(2, 3); got == math.Round(got) {
		t.Errorf("Pct(2,3) should be unrounded, got %v", got)
	}
}
