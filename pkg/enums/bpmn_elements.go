package enums

import "slices"

var allowedBPMNElements = []string{
	"definitions",
	"collaboration",
	"participant",
	"process",
	"laneSet",
	"lane",
	"flowNodeRef",
	"error",
	"message",
	"dataStoreReference",
	"dataInputAssociation",
	"dataOutputAssociation",
	"sourceRef",
	"targetRef",
	"textAnnotation",
	"text",
	"association",
	"property",
	"documentation",

	"task",
	"startEvent",
	"endEvent",
	"userTask",
	"sendTask",
	"receiveTask",
	"serviceTask",
	"parallelGateway",
	"exclusiveGateway",
	"inclusiveGateway",
	"eventBasedGateway",
	"subProcess",
	"callActivity",

	"boundaryEvent",
	"intermediateCatchEvent",
	"timerEventDefinition",
	"errorEventDefinition",
	"messageEventDefinition",
	"timeDuration",

	"sequenceFlow",
	"messageFlow",
	"extensionElements",
	"conditionExpression",
	"incoming",
	"outgoing",
}

// AllowedBPMNElements returns the Tier-1 BPMN element allowlist Definition's
// compiler enforces, diagram-only elements included. Each call returns a new
// slice the caller may change.
func AllowedBPMNElements() []string { return slices.Clone(allowedBPMNElements) }
