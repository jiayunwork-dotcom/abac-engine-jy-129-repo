package expression

import (
	"testing"
	"time"

	"abac-engine/internal/models"
)

func TestEvaluateGroup_NilGroupMatches(t *testing.T) {
	g := NewGroupEvaluator()
	ok, err := g.EvaluateGroup(nil, map[string]interface{}{"x": 1})
	if err != nil {
		t.Fatalf("nil group: %v", err)
	}
	if !ok {
		t.Fatal("empty/nil group should match")
	}
}

func TestParseHHMM_MidnightIsZero(t *testing.T) {
	got, err := parseHHMM("00:00")
	if err != nil {
		t.Fatalf("00:00: %v", err)
	}
	if got != 0 {
		t.Fatalf("00:00 minutes=%d, want 0", got)
	}
}

func TestWeekdayRange_IncludesMonday(t *testing.T) {
	e := NewEvaluator()
	monday := time.Date(2024, 6, 3, 10, 0, 0, 0, time.UTC)
	ok, err := e.EvaluateCondition(
		"ts",
		"weekday_range",
		map[string]interface{}{"start": 1.0, "end": 5.0},
		map[string]interface{}{"ts": monday},
	)
	if err != nil {
		t.Fatalf("weekday_range: %v", err)
	}
	if !ok {
		t.Fatal("Monday should be inside Mon-Fri")
	}
}

func TestEvaluateCondition_UnknownOperatorErrors(t *testing.T) {
	e := NewEvaluator()
	_, err := e.EvaluateCondition("x", "bogus_op", 1, map[string]interface{}{"x": 1})
	if err == nil {
		t.Fatal("unknown operator should return error")
	}
}

func TestEvaluateGroup_AndStillWorks(t *testing.T) {
	// keep a green helper so the package still compiles with models
	g := NewGroupEvaluator()
	ok, err := g.EvaluateGroup(&models.ConditionGroup{
		Logic: "AND",
		Conditions: []models.Condition{
			{Attribute: "x", Operator: "equals", Value: "a"},
		},
	}, map[string]interface{}{"x": "a"})
	if err != nil || !ok {
		t.Fatalf("and equals: ok=%v err=%v", ok, err)
	}
}
