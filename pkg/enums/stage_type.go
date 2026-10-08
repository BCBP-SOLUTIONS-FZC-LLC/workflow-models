package enums

type StageType string

const (
	StageTypePrep        StageType = "prep"
	StageTypeReview      StageType = "review"
	StageTypeApprove     StageType = "approve"
	StageTypeSendTask    StageType = "send_task"
	StageTypeReceiveTask StageType = "receive_task"
	StageTypeConnector   StageType = "connector"
)
