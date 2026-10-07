package dsl

import "strings"

const variablePrefix = "="

// InputValue resolves an input against the variables: "=name" reads the
// variable name, anything else is a literal.
func (v IOVar) InputValue(vars map[string]any) any {
	if name, ok := strings.CutPrefix(v.Source, variablePrefix); ok {
		return vars[name]
	}
	return v.Source
}

// OutputKey is the key of the producer's result an output reads, with or
// without the leading "=".
func (v IOVar) OutputKey() string {
	return strings.TrimPrefix(v.Source, variablePrefix)
}
