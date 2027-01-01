// Package sample holds an example project to try things on: the plan for
// loomis US-1.
package sample

import (
	_ "embed"
	"encoding/json"

	"trackmybuilds/internal/store"
)

//go:embed loomis.json
var loomis []byte

// Load adds the sample project, unless the database already has projects.
func Load(data *store.Store) error {
	projects, err := data.Projects()
	if err != nil || len(projects) > 0 {
		return err
	}
	var plan struct {
		Project store.Project       `json:"project"`
		Items   []store.PlannedItem `json:"items"`
	}
	if err := json.Unmarshal(loomis, &plan); err != nil {
		return err
	}
	return data.AddPlan(plan.Project, plan.Items)
}
