package dsl

import "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"

type StageDef struct {
	Type             string            `json:"type"`
	Activity         string            `json:"activity"`
	NodeID           string            `json:"node_id,omitempty"`
	Name             string            `json:"name,omitempty"`
	Role             string            `json:"role"`
	DefaultAssignees []string          `json:"default_assignees,omitempty"`
	DueDate          string            `json:"due_date,omitempty"`
	FollowUpDate     string            `json:"follow_up_date,omitempty"`
	BoundaryTimer    *BoundaryTimer    `json:"boundary_timer,omitempty"`
	BoundaryMessage  *MessagePath      `json:"boundary_message,omitempty"`
	EngineNote       string            `json:"engine_note,omitempty"`
	Extras           map[string]string `json:"extras,omitempty"`
	IsZeebeUserTask  bool              `json:"is_zeebe_user_task,omitempty"`
	ConnectorType    string            `json:"connector_type,omitempty"`
	IOMapping        *IOMapping        `json:"io_mapping,omitempty"`
}

type BoundaryTimer struct {
	BoundaryID   string          `json:"boundary_id,omitempty"`
	Duration     string          `json:"duration"`
	Interrupting bool            `json:"interrupting"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}

func NodeKey(deptID string, s *StageDef) string {
	if s.NodeID != "" {
		return deptID + "/" + s.NodeID
	}
	return deptID + "/" + s.Type
}

func (s *StageDef) CreatesHumanTask() bool {
	if s.ConnectorType != "" {
		return false
	}
	return s.Type != string(enums.StageTypeSendTask) && s.Type != string(enums.StageTypeReceiveTask)
}
