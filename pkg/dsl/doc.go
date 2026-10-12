// Package dsl is the compiled-plan DSL that workflow-definition-service
// produces and the Execution Service runs: a [CompiledCollaboration] holds
// [CompiledPlan]s, each with departments, their stages and an
// [ExecutionPlan] of [ExecutionStep]s.
//
// The JSON wire shape is the contract between the two services: a change to
// any `json:"..."` tag is a major version bump. [ExecutionStep] is a set of
// mutually exclusive optional fields, not a tagged union; the variant is
// whichever field is set.
//
// Before interpreting a plan, run [ExpandCalls]: it replaces every
// [CallPlanStep] with the [SubWorkflowStep] it stands for, so both services
// agree on node keys ([NodeKey], [BoundaryWaitKey]).
package dsl
