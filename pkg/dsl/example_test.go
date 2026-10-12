package dsl_test

import (
	"fmt"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/dsl"
	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"
)

// A workflow's Ops lane calls a review module whose open slot, Sender, is
// bound to Ops. Expansion clones the module's departments into the workflow,
// scoped by the call's NodeID, and Sender takes Ops's IAM department.
func ExampleExpandCalls() {
	c := &dsl.CompiledCollaboration{
		MainPlan:      "Main",
		SchemaVersion: dsl.CurrentSchemaVersion,
		Plans: []*dsl.CompiledPlan{
			{
				Name:        "Main",
				Departments: []dsl.DepartmentDef{{ID: "Ops", Label: "Operations", IAMDepartmentID: "iam-ops"}},
				Execution: dsl.ExecutionPlan{Steps: []dsl.ExecutionStep{{CallPlan: &dsl.CallPlanStep{
					NodeID: "CA_1", Plan: "review@v1", Departments: map[string]string{"Sender": "Ops"},
				}}}},
			},
			{
				Name: "review@v1",
				Departments: []dsl.DepartmentDef{
					{ID: "Sender", Stages: []dsl.StageDef{{Type: string(enums.StageTypePrep), NodeID: "Prepare"}}},
					{ID: "Legal", IAMDepartmentID: "iam-legal", Stages: []dsl.StageDef{{Type: string(enums.StageTypeApprove), NodeID: "Check"}}},
				},
				Execution: dsl.ExecutionPlan{Steps: []dsl.ExecutionStep{{Sequential: []string{"Sender", "Legal"}}}},
			},
		},
	}
	out, err := dsl.ExpandCalls(c, 100)
	if err != nil {
		fmt.Println(err)
		return
	}
	main := out.Plans[0]
	for _, d := range main.Departments[1:] {
		for i := range d.Stages {
			fmt.Println(dsl.NodeKey(d.ID, &d.Stages[i]), d.IAMDepartmentID)
		}
	}
	sw := main.Execution.Steps[0].SubWorkflow
	fmt.Println(sw.NodeID, sw.Plan.Steps[0].Sequential)
	// Output:
	// CA_1::Sender/Prepare iam-ops
	// CA_1::Legal/Check iam-legal
	// CA_1 [CA_1::Sender CA_1::Legal]
}

// A receive task waits for a message no send task of the plan sends, so only
// an outside party's answer can complete it; a message boundary is addressed
// by its host's node key and its BoundaryID.
func ExampleExternalWaits() {
	c := &dsl.CompiledCollaboration{MainPlan: "Main", Plans: []*dsl.CompiledPlan{{
		Name: "Main",
		Departments: []dsl.DepartmentDef{{ID: "Ops", Stages: []dsl.StageDef{
			{Type: string(enums.StageTypeReceiveTask), NodeID: "Await_Bid", Extras: map[string]string{"message": "bid"}},
			{Type: string(enums.StageTypeReview), NodeID: "Review", BoundaryMessage: &dsl.MessagePath{
				MessageName: "withdraw", BoundaryID: "B_Withdraw", Interrupting: true, Terminates: true,
			}},
		}}},
	}}}
	for _, w := range dsl.ExternalWaits(c) {
		fmt.Println(w.Key, w.Message, w.Boundary)
	}
	// Output:
	// Ops/Await_Bid bid false
	// Ops/Review#B_Withdraw withdraw true
}
