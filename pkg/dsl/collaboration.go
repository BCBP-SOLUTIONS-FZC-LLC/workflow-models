package dsl

const CurrentSchemaVersion = 1

type CompiledCollaboration struct {
	MainPlan      string          `json:"main_plan"`
	Plans         []*CompiledPlan `json:"plans"`
	SchemaVersion int             `json:"schema_version"`
}
