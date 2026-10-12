package dsl

// CompiledPlan is one compiled BPMN process: its departments (lanes) with
// their stages, and the ExecutionPlan that orders them.
type CompiledPlan struct {
	Name           string             `json:"name"`
	TaskQueue      string             `json:"task_queue,omitempty"`
	Departments    []DepartmentDef    `json:"departments"`
	Execution      ExecutionPlan      `json:"execution"`
	VisualElements []VisualElementDef `json:"visual_elements,omitempty"`
}

// VisualElementDef is a diagram element that compiles to no stage or step,
// kept so a UI can still draw it.
type VisualElementDef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// DepartmentDef is a lane of the process: the IAM department that owns its
// stages, and those stages in lane order.
type DepartmentDef struct {
	ID              string            `json:"id"`
	Label           string            `json:"label"`
	IAMDepartmentID string            `json:"iam_department_id,omitempty"`
	Props           map[string]string `json:"props,omitempty"`
	Stages          []StageDef        `json:"stages"`
}
