package dsl

type CompiledPlan struct {
	Name           string             `json:"name"`
	TaskQueue      string             `json:"task_queue,omitempty"`
	Departments    []DepartmentDef    `json:"departments"`
	Execution      ExecutionPlan      `json:"execution"`
	VisualElements []VisualElementDef `json:"visual_elements,omitempty"`
}

type VisualElementDef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

type DepartmentDef struct {
	ID              string            `json:"id"`
	Label           string            `json:"label"`
	IAMDepartmentID string            `json:"iam_department_id,omitempty"`
	Props           map[string]string `json:"props,omitempty"`
	Stages          []StageDef        `json:"stages"`
}
