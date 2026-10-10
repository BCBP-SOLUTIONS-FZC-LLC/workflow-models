package dsl_test

import (
	"reflect"
	"testing"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
)

func TestIOVar_InputValue(t *testing.T) {
	vars := map[string]any{"tenderId": "T-7", "count": float64(3)}
	for _, tc := range []struct {
		name   string
		source string
		want   any
	}{
		{"a variable reference", "=tenderId", "T-7"},
		{"a variable that holds a number", "=count", float64(3)},
		{"a variable that is not set", "=missing", nil},
		{"a literal", "https://example.test/doc", "https://example.test/doc"},
		{"a literal that names a variable without the marker", "tenderId", "tenderId"},
		{"an empty literal", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := dsl.IOVar{Source: tc.source, Target: "x"}.InputValue(vars)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("InputValue(%q) = %#v, want %#v", tc.source, got, tc.want)
			}
		})
	}
}

func TestIOVar_OutputKey(t *testing.T) {
	for source, want := range map[string]string{
		"=contentRef": "contentRef",
		"contentRef":  "contentRef",
	} {
		if got := (dsl.IOVar{Source: source}).OutputKey(); got != want {
			t.Errorf("OutputKey(%q) = %q, want %q", source, got, want)
		}
	}
}
