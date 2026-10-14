package dsl_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
)

func TestParseCondition_AcceptsTheSupportedForms(t *testing.T) {
	for _, tc := range []struct {
		name, expr, field string
		negated           bool
	}{
		{"FEEL equality as designers write it", `= decision = "bid"`, "decision", false},
		{"FEEL equality without spaces", `=decision="bid"`, "decision", false},
		{"double equals", `decision == "bid"`, "decision", false},
		{"inequality", `decision != "no-bid"`, "decision", true},
		{"FEEL inequality", `= decision != "no-bid"`, "decision", true},
		{"a dotted and dashed field", `lead-review.outcome == "ok"`, "lead-review.outcome", false},
		{"a number", `amount == 5`, "amount", false},
		{"a boolean", `approved == true`, "approved", false},
		{"surrounding whitespace", "  decision == \"bid\"  ", "decision", false},
		{"an operator inside the literal", `decision == "a==b"`, "decision", false},
		{"an escaped quote in the literal", `decision == "say \"hi\""`, "decision", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := dsl.ParseCondition(tc.expr)
			if err != nil {
				t.Fatalf("ParseCondition(%q): %v", tc.expr, err)
			}
			if c.Field != tc.field || c.Negated != tc.negated {
				t.Errorf("ParseCondition(%q) = field %q negated %v, want field %q negated %v", tc.expr, c.Field, c.Negated, tc.field, tc.negated)
			}
		})
	}
}

func TestParseCondition_RefusesEverythingElse(t *testing.T) {
	for _, expr := range []string{
		"",
		"   ",
		"=",
		"decision",
		`decision == `,
		`== "bid"`,
		`decision > 5`,
		`decision == "a" and other == "b"`,
		`decision == 'bid'`,
		`decision == bid`,
		`decision == "bid`,
		`decision == "bid" extra`,
		`1decision == "bid"`,
		`decision == "bid" or true`,
		`not(decision == "bid")`,
		`x == NaN`,
		`x == Inf`,
		`x == +Inf`,
		`x == 0x1p-2`,
		`x == 1_000`,
		`x == .5`,
		`x == 5.`,
		`x == 1e`,
		`decision == "a\n"`,
		`decision == "a\`,
		`decision = = "x"`,
	} {
		t.Run(expr, func(t *testing.T) {
			if _, err := dsl.ParseCondition(expr); !errors.Is(err, dsl.ErrInvalidCondition) {
				t.Errorf("ParseCondition(%q) error = %v, want ErrInvalidCondition", expr, err)
			}
		})
	}
}

func TestCondition_Matches(t *testing.T) {
	for _, tc := range []struct {
		name, expr string
		values     map[string]any
		want       bool
	}{
		{"equal string", `decision == "bid"`, map[string]any{"decision": "bid"}, true},
		{"different string", `decision == "bid"`, map[string]any{"decision": "no-bid"}, false},
		{"inequality holds", `decision != "bid"`, map[string]any{"decision": "no-bid"}, true},
		{"inequality fails", `decision != "bid"`, map[string]any{"decision": "bid"}, false},
		{"a missing field never equals", `decision == "bid"`, map[string]any{}, false},
		{"a missing field is unequal", `decision != "bid"`, map[string]any{}, true},
		{"a nil map", `decision == "bid"`, nil, false},
		{"a missing field never equals the text nil", `decision == "<nil>"`, map[string]any{}, false},
		{"an operator inside the literal", `decision != "x==y"`, map[string]any{"decision": "x"}, true},
		{"a number against a decoded JSON number", `amount == 5`, map[string]any{"amount": float64(5)}, true},
		{"a negative number", `delta == -2`, map[string]any{"delta": float64(-2)}, true},
		{"an exponent", `big == 1.5e3`, map[string]any{"big": float64(1500)}, true},
		{"a number with a fraction", `amount == 5.0`, map[string]any{"amount": float64(5)}, true},
		{"a different number", `amount == 5`, map[string]any{"amount": float64(6)}, false},
		{"a number against an int", `amount == 5`, map[string]any{"amount": 5}, true},
		{"a boolean", `approved == true`, map[string]any{"approved": true}, true},
		{"a false boolean", `approved == true`, map[string]any{"approved": false}, false},
		{"a quoted number is text", `code == "5"`, map[string]any{"code": "5"}, true},
		{"an escaped quote", `say == "a \"b\""`, map[string]any{"say": `a "b"`}, true},
		{"an escaped backslash", `path == "a\\b"`, map[string]any{"path": `a\b`}, true},
		{"a nil value is absent", `decision == "bid"`, map[string]any{"decision": nil}, false},
		{"a float32", `amount == 2.5`, map[string]any{"amount": float32(2.5)}, true},
		{"an int64", `amount == 7`, map[string]any{"amount": int64(7)}, true},
		{"a json.Number", `amount == 7`, map[string]any{"amount": json.Number("7")}, true},
		{"a malformed json.Number", `amount == 7`, map[string]any{"amount": json.Number("x")}, false},
		{"a string is not a number", `amount == 7`, map[string]any{"amount": "7"}, false},
		{"a string is not a boolean", `approved == true`, map[string]any{"approved": "true"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := dsl.ParseCondition(tc.expr)
			if err != nil {
				t.Fatalf("ParseCondition(%q): %v", tc.expr, err)
			}
			if got := c.Matches(tc.values); got != tc.want {
				t.Errorf("%q over %v = %v, want %v", tc.expr, tc.values, got, tc.want)
			}
		})
	}
}
