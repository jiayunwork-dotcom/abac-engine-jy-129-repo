package analysis

import "testing"

func TestGetRange_GteIncludesExactValue(t *testing.T) {
	a := NewPolicyAnalyzer()
	lo, _ := a.getRange("gte", 10)
	if lo != 10 {
		t.Fatalf("gte 10 lower=%v, want 10", lo)
	}
}
