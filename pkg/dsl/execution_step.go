package dsl

// ExecutionPlan is the ordered list of steps a plan runs.
type ExecutionPlan struct {
	Steps []ExecutionStep `json:"steps"`
}

// ExecutionStep is one step of an ExecutionPlan. One variant field
// (Sequential, Parallel, Exclusive, SubWorkflow or CallPlan) is set, and
// IOMapping, Extras and MessagePaths may accompany it. A consumer that finds
// no variant it knows must fail, not skip the step.
type ExecutionStep struct {
	Sequential  []string          `json:"sequential,omitempty"`
	Parallel    []ParallelBranch  `json:"parallel,omitempty"`
	Exclusive   []ExclusiveBranch `json:"exclusive,omitempty"`
	SubWorkflow *SubWorkflowStep  `json:"sub_workflow,omitempty"`
	CallPlan    *CallPlanStep     `json:"call_plan,omitempty"`
	IOMapping   *IOMapping        `json:"io_mapping,omitempty"`
	Extras      map[string]string `json:"extras,omitempty"`
	// MessagePaths is reserved: Definition's compiler puts message boundaries
	// on a SubWorkflow or CallPlan, never directly on a step, and ExternalWaits
	// does not read it.
	MessagePaths []MessagePath `json:"message_paths,omitempty"`
}

// MessagePath is a message boundary. It sets exactly one of TargetDept and
// Terminates; Steps is the path it leads to.
type MessagePath struct {
	MessageName  string          `json:"message_name"`
	BoundaryID   string          `json:"boundary_id,omitempty"`
	Interrupting bool            `json:"interrupting"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}

// IOMapping maps process variables into and out of a step or stage.
type IOMapping struct {
	Inputs  []IOVar `json:"inputs,omitempty"`
	Outputs []IOVar `json:"outputs,omitempty"`
}

// IOVar is one IOMapping entry; read Source with InputValue or OutputKey.
type IOVar struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// ParallelBranch is one branch of a parallel step.
type ParallelBranch struct {
	DeptID string          `json:"dept"`
	Steps  []ExecutionStep `json:"steps"`
}

// ExclusiveBranch is one branch of an exclusive gateway, taken when
// ConditionExpression holds.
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

// SubWorkflowStep runs a nested plan as one step, with the boundaries on it.
type SubWorkflowStep struct {
	NodeID       string        `json:"node_id,omitempty"`
	Name         string        `json:"name"`
	Plan         ExecutionPlan `json:"plan"`
	ErrorPaths   []ErrorPath   `json:"error_paths,omitempty"`
	TimerPaths   []TimerPath   `json:"timer_paths,omitempty"`
	MessagePaths []MessagePath `json:"message_paths,omitempty"`
}

// CallPlanStep calls another plan of the collaboration by name. ExpandCalls
// replaces it with a SubWorkflowStep; it never reaches an interpreter.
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

// BoundarySteps returns the step paths of every boundary on st: its message
// paths and those of its SubWorkflow or CallPlan.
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

// ErrorPath is an error boundary. It sets exactly one of TargetDept and
// Terminates; Steps is the path it leads to.
type ErrorPath struct {
	BoundaryID   string          `json:"boundary_id,omitempty"`
	ErrorCode    string          `json:"error_code,omitempty"`
	ShortCircuit bool            `json:"short_circuit"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}

// TimerPath is a timer boundary on a sub-workflow or call. It sets exactly
// one of TargetDept and Terminates; Steps is the path it leads to.
type TimerPath struct {
	BoundaryID   string          `json:"boundary_id,omitempty"`
	Duration     string          `json:"duration"`
	Interrupting bool            `json:"interrupting"`
	TargetDept   string          `json:"target_dept,omitempty"`
	Terminates   bool            `json:"terminates,omitempty"`
	Steps        []ExecutionStep `json:"steps,omitempty"`
}
