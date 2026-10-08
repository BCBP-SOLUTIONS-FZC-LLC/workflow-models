// Package enums holds the shared wire-level discriminator constants used by
// pkg/dsl.
package enums

// StageType is the compiled-plan stage discriminator. Unknown values pass through
// for forward compatibility; the constants below are the ones the compiler emits.
type StageType string

const (
	StageTypePrep        StageType = "prep"
	StageTypeReview      StageType = "review"
	StageTypeApprove     StageType = "approve"
	StageTypeSendTask    StageType = "send_task"
	StageTypeReceiveTask StageType = "receive_task"
	StageTypeConnector   StageType = "connector"
)
