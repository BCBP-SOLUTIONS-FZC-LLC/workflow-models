package dsltest

import (
	"bytes"
	_ "embed"
)

const LibraryCallsFile = "testdata/library_calls.json"

//go:embed testdata/library_calls.json
var libraryCalls []byte

func LibraryCalls() []byte { return bytes.Clone(libraryCalls) }

const LibraryCallBoundariesFile = "testdata/library_call_boundaries.json"

//go:embed testdata/library_call_boundaries.json
var libraryCallBoundaries []byte

func LibraryCallBoundaries() []byte { return bytes.Clone(libraryCallBoundaries) }

const FlowOrderFile = "testdata/flow_order.json"

//go:embed testdata/flow_order.json
var flowOrder []byte

func FlowOrder() []byte { return bytes.Clone(flowOrder) }
