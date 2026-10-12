package dsl

import "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"

// ExternalWait is a receive task or message boundary that only an outside
// party can complete: Key is its node key, Message the message it waits for.
type ExternalWait struct {
	Key      string
	Message  string
	Boundary bool
}

// BoundaryWaitKey is the key of boundary boundaryID on the node keyed host:
// "<host>#<boundaryID>".
func BoundaryWaitKey(host, boundaryID string) string {
	return host + "#" + boundaryID
}

// ExternalWaits lists the receive tasks and stage message boundaries of c's
// main plan, and the message boundaries on its sub-workflows, those in a
// stage boundary's path included, whose message no send task in that plan
// sends. Waits inside stage boundary paths come before those in the plan's
// steps. It returns nil when c is nil or has no plan named MainPlan. Pass a
// collaboration ExpandCalls accepted: with two plans of one name it reads the
// last. ExecutionStep.MessagePaths are not read: a step has no node key to
// address them by, and Definition's compiler never produces them.
func ExternalWaits(c *CompiledCollaboration) []ExternalWait {
	if c == nil {
		return nil
	}
	var main *CompiledPlan
	for _, p := range c.Plans {
		if p != nil && p.Name == c.MainPlan {
			main = p
		}
	}
	if main == nil {
		return nil
	}
	sent := map[string]bool{}
	for _, d := range main.Departments {
		for _, s := range d.Stages {
			if name := s.Extras["message"]; s.Type == string(enums.StageTypeSendTask) && name != "" {
				sent[name] = true
			}
		}
	}
	var waits []ExternalWait
	var boundaryPaths [][]ExecutionStep
	for _, d := range main.Departments {
		for i := range d.Stages {
			s := &d.Stages[i]
			key := NodeKey(d.ID, s)
			if s.Type == string(enums.StageTypeReceiveTask) && !sent[s.Extras["message"]] {
				waits = append(waits, ExternalWait{Key: key, Message: s.Extras["message"]})
			}
			if m := s.BoundaryMessage; m != nil && m.BoundaryID != "" && !sent[m.MessageName] {
				waits = append(waits, ExternalWait{Key: BoundaryWaitKey(key, m.BoundaryID), Message: m.MessageName, Boundary: true})
			}
			if t := s.BoundaryTimer; t != nil {
				boundaryPaths = append(boundaryPaths, t.Steps)
			}
			if m := s.BoundaryMessage; m != nil {
				boundaryPaths = append(boundaryPaths, m.Steps)
			}
		}
	}
	for _, steps := range boundaryPaths {
		waits = append(waits, subWorkflowWaits(steps, sent)...)
	}
	return append(waits, subWorkflowWaits(main.Execution.Steps, sent)...)
}

func subWorkflowWaits(steps []ExecutionStep, sent map[string]bool) []ExternalWait {
	var waits []ExternalWait
	for _, st := range steps {
		if sw := st.SubWorkflow; sw != nil {
			for _, m := range sw.MessagePaths {
				if m.BoundaryID != "" && !sent[m.MessageName] {
					waits = append(waits, ExternalWait{Key: BoundaryWaitKey(sw.NodeID, m.BoundaryID), Message: m.MessageName, Boundary: true})
				}
			}
			waits = append(waits, subWorkflowWaits(sw.Plan.Steps, sent)...)
		}
		for _, b := range st.Parallel {
			waits = append(waits, subWorkflowWaits(b.Steps, sent)...)
		}
		for _, b := range st.Exclusive {
			waits = append(waits, subWorkflowWaits(b.Steps, sent)...)
		}
		for _, path := range st.BoundarySteps() {
			waits = append(waits, subWorkflowWaits(path, sent)...)
		}
	}
	return waits
}
