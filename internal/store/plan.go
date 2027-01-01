package store

import "database/sql"

// PlannedItem is an item to add together with everything under it.
type PlannedItem struct {
	NewItem
	Status   string             `json:"status"`
	Criteria []PlannedCriterion `json:"criteria"`
	Items    []PlannedItem      `json:"items"`
}

// PlannedCriterion is a criterion to add, already met or not.
type PlannedCriterion struct {
	Text string `json:"text"`
	Met  bool   `json:"met"`
}

// AddPlan adds a project with all its items. If anything in it is wrong,
// nothing is added.
func (s *Store) AddPlan(p Project, items []PlannedItem) error {
	return inTransaction(s.db, func(tx *sql.Tx) error {
		row, p, err := addProject(tx, p)
		if err != nil {
			return err
		}
		return addPlanned(tx, row, p.Key, "", items)
	})
}

func addPlanned(tx *sql.Tx, projectRow int64, key, parent string, items []PlannedItem) error {
	for _, planned := range items {
		planned.Parent = parent
		item, err := addItem(tx, projectRow, key, planned.NewItem)
		if err != nil {
			return err
		}
		for _, c := range planned.Criteria {
			criterion, err := addCriterion(tx, item, c.Text)
			if err != nil {
				return err
			}
			if err := tickCriterion(tx, item, criterion, c.Met); err != nil {
				return err
			}
		}
		if err := addPlanned(tx, projectRow, key, item.ID, planned.Items); err != nil {
			return err
		}
		// Last, because a finished feature takes no more criteria.
		if planned.Status != "" && planned.Status != item.Status {
			if err := changeItem(tx, item.ID, ItemChange{Status: &planned.Status}); err != nil {
				return err
			}
		}
	}
	return nil
}
