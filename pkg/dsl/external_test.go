package dsl_test

import (
	"reflect"
	"testing"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"
)

func externalFixture() *dsl.CompiledCollaboration {
	return &dsl.CompiledCollaboration{
		MainPlan: "main",
		Plans: []*dsl.CompiledPlan{{
			Name: "main",
			Departments: []dsl.DepartmentDef{
				{ID: "Ops", Stages: []dsl.StageDef{
					{Type: string(enums.StageTypeSendTask), NodeID: "Send_Ack", Extras: map[string]string{"message": "ack"}},
					{Type: string(enums.StageTypeReceiveTask), NodeID: "Receive_Ack", Extras: map[string]string{"message": "ack"}},
					{Type: string(enums.StageTypeReceiveTask), NodeID: "Receive_Docs", Extras: map[string]string{"message": "docs"}},
					{Type: string(enums.StageTypePrep), NodeID: "Prep", BoundaryMessage: &dsl.MessagePath{MessageName: "withdraw", BoundaryID: "Boundary_Withdraw", Interrupting: true, Terminates: true}},
					{Type: string(enums.StageTypeReview), NodeID: "Review", BoundaryMessage: &dsl.MessagePath{MessageName: "ack", BoundaryID: "Boundary_Ack", Interrupting: false, Terminates: true}},
				}},
			},
			Execution: dsl.ExecutionPlan{Steps: []dsl.ExecutionStep{{
				SubWorkflow: &dsl.SubWorkflowStep{
					NodeID: "Sub",
					MessagePaths: []dsl.MessagePath{
						{MessageName: "cancel", BoundaryID: "Boundary_Cancel", Interrupting: true, Terminates: true},
					},
				},
			}}},
		}},
		SchemaVersion: dsl.CurrentSchemaVersion,
	}
}

func TestExternalWaits(t *testing.T) {
	got := dsl.ExternalWaits(externalFixture())
	want := []dsl.ExternalWait{
		{Key: "Ops/Receive_Docs", Message: "docs"},
		{Key: "Ops/Prep#Boundary_Withdraw", Message: "withdraw", Boundary: true},
		{Key: "Sub#Boundary_Cancel", Message: "cancel", Boundary: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ExternalWaits = %#v, want %#v", got, want)
	}
}

// A send task that names no message feeds no wait: an unnamed receive task is
// still an outside wait.
func TestExternalWaits_UnnamedSendFeedsNothing(t *testing.T) {
	c := &dsl.CompiledCollaboration{MainPlan: "main", Plans: []*dsl.CompiledPlan{{
		Name: "main",
		Departments: []dsl.DepartmentDef{{ID: "Ops", Stages: []dsl.StageDef{
			{Type: string(enums.StageTypeSendTask), NodeID: "Send"},
			{Type: string(enums.StageTypeReceiveTask), NodeID: "Receive"},
		}}},
	}}}
	got := dsl.ExternalWaits(c)
	if len(got) != 1 || got[0].Key != "Ops/Receive" {
		t.Errorf("ExternalWaits = %#v, want the one receive task", got)
	}
}

func TestExternalWaits_NoMainPlan(t *testing.T) {
	if got := dsl.ExternalWaits(&dsl.CompiledCollaboration{MainPlan: "missing"}); len(got) != 0 {
		t.Errorf("ExternalWaits of a collaboration with no main plan = %#v, want none", got)
	}
	if got := dsl.ExternalWaits(nil); got != nil {
		t.Errorf("ExternalWaits(nil) = %#v, want nil", got)
	}
}

func TestWaitKeys(t *testing.T) {
	if got := dsl.BoundaryWaitKey("Ops/Prep", "B1"); got != "Ops/Prep#B1" {
		t.Errorf("BoundaryWaitKey = %q", got)
	}
}

// A sub_workflow's message boundary is an outside wait wherever the
// sub_workflow sits: on a parallel branch or an exclusive branch.
func TestExternalWaits_SubWorkflowsOnBranches(t *testing.T) {
	sub := func(node, boundary string) []dsl.ExecutionStep {
		return []dsl.ExecutionStep{{SubWorkflow: &dsl.SubWorkflowStep{NodeID: node, MessagePaths: []dsl.MessagePath{
			{MessageName: "cancel", BoundaryID: boundary, Terminates: true},
		}}}}
	}
	c := &dsl.CompiledCollaboration{MainPlan: "main", Plans: []*dsl.CompiledPlan{{
		Name: "main",
		Execution: dsl.ExecutionPlan{Steps: []dsl.ExecutionStep{
			{Parallel: []dsl.ParallelBranch{{DeptID: "Ops", Steps: sub("SubP", "B_P")}}},
			{Exclusive: []dsl.ExclusiveBranch{{Target: "Ops", Steps: sub("SubX", "B_X")}}},
		}},
	}}}
	want := []dsl.ExternalWait{
		{Key: "SubP#B_P", Message: "cancel", Boundary: true},
		{Key: "SubX#B_X", Message: "cancel", Boundary: true},
	}
	if got := dsl.ExternalWaits(c); !reflect.DeepEqual(got, want) {
		t.Errorf("ExternalWaits = %#v, want %#v", got, want)
	}
}

// A stage's own boundary path can hold a sub_workflow whose message boundary
// only an outside party can complete.
func TestExternalWaits_SubWorkflowsOnStageBoundaryPaths(t *testing.T) {
	sub := func(node, boundary string) []dsl.ExecutionStep {
		return []dsl.ExecutionStep{{SubWorkflow: &dsl.SubWorkflowStep{NodeID: node, MessagePaths: []dsl.MessagePath{
			{MessageName: "cancel", BoundaryID: boundary, Terminates: true},
		}}}}
	}
	c := &dsl.CompiledCollaboration{MainPlan: "main", Plans: []*dsl.CompiledPlan{{
		Name: "main",
		Departments: []dsl.DepartmentDef{{ID: "Ops", Stages: []dsl.StageDef{
			{Type: string(enums.StageTypePrep), NodeID: "Prep", BoundaryTimer: &dsl.BoundaryTimer{
				BoundaryID: "B_T", Duration: "PT1H", Interrupting: true, Steps: sub("SubT", "B_ST"),
			}},
			{Type: string(enums.StageTypeReview), NodeID: "Review", BoundaryMessage: &dsl.MessagePath{
				MessageName: "withdraw", BoundaryID: "B_M", Interrupting: true, Steps: sub("SubM", "B_SM"),
			}},
		}}},
	}}}
	want := []dsl.ExternalWait{
		{Key: "Ops/Review#B_M", Message: "withdraw", Boundary: true},
		{Key: "SubT#B_ST", Message: "cancel", Boundary: true},
		{Key: "SubM#B_SM", Message: "cancel", Boundary: true},
	}
	if got := dsl.ExternalWaits(c); !reflect.DeepEqual(got, want) {
		t.Errorf("ExternalWaits = %#v, want %#v", got, want)
	}
}
