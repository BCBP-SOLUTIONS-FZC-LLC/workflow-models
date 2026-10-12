package dsl

// CurrentSchemaVersion is the CompiledCollaboration.SchemaVersion this module
// writes and reads.
const CurrentSchemaVersion = 1

// CompiledCollaboration is the root artifact Definition publishes: the plan
// to run (MainPlan, by name) and every plan it calls.
type CompiledCollaboration struct {
	MainPlan      string          `json:"main_plan"`
	Plans         []*CompiledPlan `json:"plans"`
	SchemaVersion int             `json:"schema_version"`
}
