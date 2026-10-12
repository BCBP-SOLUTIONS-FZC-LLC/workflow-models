package enums

// StageType is a dsl.StageDef.Type value. The set is open: an unknown value
// is a forward-compatible passthrough stage.
type StageType string

// StageDef.Type values Definition's compiler produces.
const (
	StageTypePrep        StageType = "prep"
	StageTypeReview      StageType = "review"
	StageTypeApprove     StageType = "approve"
	StageTypeSendTask    StageType = "send_task"
	StageTypeReceiveTask StageType = "receive_task"
	StageTypeConnector   StageType = "connector"
)
