package enums_test

import (
	"testing"

	"github.com/BCBP-SOLUTIONS-FZC-LLC/workflow-models/v2/pkg/enums"
)

func TestStageTypeWireValues(t *testing.T) {
	want := map[enums.StageType]string{
		enums.StageTypePrep:        "prep",
		enums.StageTypeReview:      "review",
		enums.StageTypeApprove:     "approve",
		enums.StageTypeSendTask:    "send_task",
		enums.StageTypeReceiveTask: "receive_task",
		enums.StageTypeConnector:   "connector",
	}
	for got, wire := range want {
		if string(got) != wire {
			t.Errorf("stage type %q, want wire value %q", got, wire)
		}
	}
}

func TestAllowedBPMNElementsHaveNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range enums.AllowedBPMNElements() {
		if name == "" {
			t.Fatal("allowlist holds an empty element name")
		}
		if seen[name] {
			t.Errorf("element %q listed twice", name)
		}
		seen[name] = true
	}
}

// AllowedBPMNElements hands each caller its own copy: changing one cannot
// change the allowlist another caller in the same process sees.
func TestAllowedBPMNElementsReturnsACopy(t *testing.T) {
	first := enums.AllowedBPMNElements()
	first[0] = "tampered"
	if enums.AllowedBPMNElements()[0] == "tampered" {
		t.Error("changing a returned slice changed the allowlist")
	}
}
