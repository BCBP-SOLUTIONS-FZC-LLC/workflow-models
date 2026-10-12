package dsl_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl/dsltest"
)

// FuzzExpandCalls feeds arbitrary collaborations to ExpandCalls and
// ExternalWaits. Neither may panic; a successful expansion leaves no CallPlan
// step and does not modify its input. `go test` replays the seeds only; run
// `go test -fuzz FuzzExpandCalls ./pkg/dsl` to search further.
func FuzzExpandCalls(f *testing.F) {
	f.Add(dsltest.LibraryCalls())
	f.Add(dsltest.LibraryCallBoundaries())
	f.Add(dsltest.FlowOrder())
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"main_plan":"m","plans":[null,{"name":"m","execution":{"steps":[{"call_plan":{"node_id":"C","plan":"m"}}]}}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var c dsl.CompiledCollaboration
		if json.Unmarshal(b, &c) != nil {
			return
		}
		before, err := json.Marshal(&c)
		if err != nil {
			t.Fatalf("marshal input: %v", err)
		}
		_ = dsl.ExternalWaits(&c)
		out, err := dsl.ExpandCalls(&c, 200)
		after, _ := json.Marshal(&c)
		if !bytes.Equal(before, after) {
			t.Fatal("ExpandCalls modified its input")
		}
		if err != nil {
			return
		}
		for _, p := range out.Plans {
			if p != nil && hasCall(p.Execution.Steps) {
				t.Fatalf("plan %q keeps a CallPlan step after expansion", p.Name)
			}
		}
		_ = dsl.ExternalWaits(out)
	})
}

func hasCall(steps []dsl.ExecutionStep) bool {
	for _, st := range steps {
		if st.CallPlan != nil {
			return true
		}
		for _, b := range st.Parallel {
			if hasCall(b.Steps) {
				return true
			}
		}
		for _, b := range st.Exclusive {
			if hasCall(b.Steps) {
				return true
			}
		}
		if st.SubWorkflow != nil && hasCall(st.SubWorkflow.Plan.Steps) {
			return true
		}
		for _, path := range st.BoundarySteps() {
			if hasCall(path) {
				return true
			}
		}
	}
	return false
}
