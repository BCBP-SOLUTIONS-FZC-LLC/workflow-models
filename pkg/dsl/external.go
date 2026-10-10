package dsl

import "github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"

type ExternalWait struct {
	Key      string
	Message  string
	Boundary bool
}

func BoundaryWaitKey(host, boundaryID string) string {
	return host + "#" + boundaryID
}

func ExternalWaits(c *CompiledCollaboration) []ExternalWait {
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
		}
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
