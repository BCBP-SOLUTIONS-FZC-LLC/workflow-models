package dsl

import "strings"

const variablePrefix = "="

// InputValue resolves an input: a Source of "=name" reads variable name from
// vars (nil when unset), and any other Source is the literal text.
func (v IOVar) InputValue(vars map[string]any) any {
	if name, ok := strings.CutPrefix(v.Source, variablePrefix); ok {
		return vars[name]
	}
	return v.Source
}

// OutputKey is the key of the producer's result that an output reads: Source
// without its optional leading "=".
func (v IOVar) OutputKey() string {
	return strings.TrimPrefix(v.Source, variablePrefix)
}
