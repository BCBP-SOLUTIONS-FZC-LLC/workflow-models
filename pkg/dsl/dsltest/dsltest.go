// Package dsltest holds golden compiled plans shared by definition's publish
// and execution's tests (workflow-models LLD §2.7). Regenerate only through
// definition's golden test, never by hand.
package dsltest

import (
	"bytes"
	_ "embed"
)

const LibraryCallsFile = "testdata/library_calls.json"

//go:embed testdata/library_calls.json
var libraryCalls []byte

// LibraryCalls: two lanes each calling Process_Review, which calls Process_Check; assignee paths per call (LLD §2.7).
func LibraryCalls() []byte { return bytes.Clone(libraryCalls) }

const LibraryCallBoundariesFile = "testdata/library_call_boundaries.json"

//go:embed testdata/library_call_boundaries.json
var libraryCallBoundaries []byte

// LibraryCallBoundaries: interrupting timer and message boundaries on calls that end their path (LLD §2.7).
func LibraryCallBoundaries() []byte { return bytes.Clone(libraryCallBoundaries) }

const FlowOrderFile = "testdata/flow_order.json"

//go:embed testdata/flow_order.json
var flowOrder []byte

// FlowOrder: tasks run in flow order across lanes, with exclusive and parallel gateways (LLD §2.7).
func FlowOrder() []byte { return bytes.Clone(flowOrder) }
