// Package dsltest holds golden compiled collaborations: Definition's golden
// test writes them from its real publish, and Execution's tests run them, so
// both services test one contract (design doc §9.3). Import it from tests
// only.
package dsltest

import (
	"bytes"
	_ "embed"
)

// LibraryCallsFile is the golden LibraryCalls returns, relative to this
// package; Definition's golden test writes it.
const LibraryCallsFile = "testdata/library_calls.json"

//go:embed testdata/library_calls.json
var libraryCalls []byte

// LibraryCalls returns a copy of the golden collaboration of a workflow that
// calls one library module from two lanes, with call-site assignees and a
// nested module.
func LibraryCalls() []byte { return bytes.Clone(libraryCalls) }

// LibraryCallBoundariesFile is the golden LibraryCallBoundaries returns.
const LibraryCallBoundariesFile = "testdata/library_call_boundaries.json"

//go:embed testdata/library_call_boundaries.json
var libraryCallBoundaries []byte

// LibraryCallBoundaries returns a copy of the golden collaboration with an
// interrupting timer and message boundary on calls.
func LibraryCallBoundaries() []byte { return bytes.Clone(libraryCallBoundaries) }

// FlowOrderFile is the golden FlowOrder returns.
const FlowOrderFile = "testdata/flow_order.json"

//go:embed testdata/flow_order.json
var flowOrder []byte

// FlowOrder returns a copy of the golden collaboration whose tasks run in flow
// order across two lanes, with a parallel fork and a call on an exclusive
// branch.
func FlowOrder() []byte { return bytes.Clone(flowOrder) }
