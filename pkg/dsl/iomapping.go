package dsl

import "strings"

const variablePrefix = "="

func (v IOVar) InputValue(vars map[string]any) any {
	if name, ok := strings.CutPrefix(v.Source, variablePrefix); ok {
		return vars[name]
	}
	return v.Source
}

func (v IOVar) OutputKey() string {
	return strings.TrimPrefix(v.Source, variablePrefix)
}
