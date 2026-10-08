package dsl

type ExecutionPlan struct {
	Steps []ExecutionStep `json:"steps"`
}

type ExecutionStep struct {
	Sequential   []string          `json:"sequential,omitempty"`
	Parallel     []ParallelBranch  `json:"parallel,omitempty"`
	Exclusive    []ExclusiveBranch `json:"exclusive,omitempty"`
	SubWorkflow  *SubWorkflowStep  `json:"sub_workflow,omitempty"`
	CallPlan     *CallPlanStep     `json:"call_plan,omitempty"`
	IOMapping    *IOMapping        `json:"io_mapping,omitempty"`
	Extras       map[string]string `json:"extras,omitempty"`
	MessagePaths []MessagePath     `json:"message_paths,omitempty"`
}

type MessagePath struct {
	MessageName  string          `json:"message_name"`
	BoundaryID   string          `json:"boundary_id,omitempty"`
	Interrupting bool            `json:"interrupting"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}

type IOMapping struct {
	Inputs  []IOVar `json:"inputs,omitempty"`
	Outputs []IOVar `json:"outputs,omitempty"`
}

type IOVar struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

type ParallelBranch struct {
	DeptID string          `json:"dept"`
	Steps  []ExecutionStep `json:"steps"`
}

type ExclusiveBranch struct {
	Target              string          `json:"target,omitempty"`
	TargetStage         string          `json:"target_stage,omitempty"`
	TargetNodeID        string          `json:"target_node_id,omitempty"`
	TargetName          string          `json:"target_name,omitempty"`
	ConditionExpression string          `json:"condition_expression"`
	Terminates          bool            `json:"terminates,omitempty"`
	Steps               []ExecutionStep `json:"steps,omitempty"`
	RevertToDept        string          `json:"revert_to_dept,omitempty"`
	RevertToStage       string          `json:"revert_to_stage,omitempty"`
	RevertToNodeID      string          `json:"revert_to_node_id,omitempty"`
	RevertToName        string          `json:"revert_to_name,omitempty"`
}

type SubWorkflowStep struct {
	NodeID       string        `json:"node_id,omitempty"`
	Name         string        `json:"name"`
	Plan         ExecutionPlan `json:"plan"`
	ErrorPaths   []ErrorPath   `json:"error_paths,omitempty"`
	TimerPaths   []TimerPath   `json:"timer_paths,omitempty"`
	MessagePaths []MessagePath `json:"message_paths,omitempty"`
}

type CallPlanStep struct {
	NodeID       string            `json:"node_id"`
	Name         string            `json:"name,omitempty"`
	Plan         string            `json:"plan"`
	Departments  map[string]string `json:"departments,omitempty"`
	Assignees    map[string]string `json:"assignees,omitempty"`
	ErrorPaths   []ErrorPath       `json:"error_paths,omitempty"`
	TimerPaths   []TimerPath       `json:"timer_paths,omitempty"`
	MessagePaths []MessagePath     `json:"message_paths,omitempty"`
}

func (st ExecutionStep) BoundarySteps() [][]ExecutionStep {
	var out [][]ExecutionStep
	add := func(errs []ErrorPath, timers []TimerPath, msgs []MessagePath) {
		for _, p := range errs {
			out = append(out, p.Steps)
		}
		for _, p := range timers {
			out = append(out, p.Steps)
		}
		for _, p := range msgs {
			out = append(out, p.Steps)
		}
	}
	add(nil, nil, st.MessagePaths)
	if sw := st.SubWorkflow; sw != nil {
		add(sw.ErrorPaths, sw.TimerPaths, sw.MessagePaths)
	}
	if cp := st.CallPlan; cp != nil {
		add(cp.ErrorPaths, cp.TimerPaths, cp.MessagePaths)
	}
	return out
}

type ErrorPath struct {
	BoundaryID   string          `json:"boundary_id,omitempty"`
	ErrorCode    string          `json:"error_code,omitempty"`
	ShortCircuit bool            `json:"short_circuit"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}

type TimerPath struct {
	BoundaryID   string          `json:"boundary_id,omitempty"`
	Duration     string          `json:"duration"`
	Interrupting bool            `json:"interrupting"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}
