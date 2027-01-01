package store

import (
	"database/sql"
	"errors"
)

// Criterion is one thing that must be true before an item counts as finished.
type Criterion struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Met  bool   `json:"met"`
}

// ErrCriterionNotFound means the item has no such criterion.
var ErrCriterionNotFound = NotFoundError("That criterion is no longer there. Reload the page.")

// AddCriterion adds a criterion to an epic, story or feature.
func (s *Store) AddCriterion(itemID, text string) (ItemDetail, error) {
	return s.changeCriteria(itemID, func(tx *sql.Tx, item Item) error {
		_, err := addCriterion(tx, item, text)
		return err
	})
}

func addCriterion(tx *sql.Tx, item Item, text string) (Criterion, error) {
	c := Criterion{Text: oneLine(text)}
	switch {
	case item.Type == "task" || item.Type == "bug":
		return c, InvalidError{"text", "Tasks and bugs have \"Done when\" instead of criteria."}
	case c.Text == "":
		return c, InvalidError{"text", "Write what must be true."}
	case finishedFeature(item):
		return c, InvalidError{"text", item.ID + " is done. Change its status before adding a criterion."}
	}
	result, err := tx.Exec(`
		INSERT INTO criteria (item_id, text, position)
		VALUES (?, ?, (SELECT coalesce(max(position), -1) + 1 FROM criteria WHERE item_id = ?))`,
		item.row, c.Text, item.row)
	if err != nil {
		return c, err
	}
	if c.ID, err = result.LastInsertId(); err != nil {
		return c, err
	}
	return c, addItemEvent(tx, item, "criterion", c.ID, "created", "text", "", c.Text)
}

// TickCriterion marks a criterion as met, or not met.
func (s *Store) TickCriterion(itemID string, criterion int64, met bool) (ItemDetail, error) {
	return s.changeCriteria(itemID, func(tx *sql.Tx, item Item) error {
		c, err := findCriterion(tx, item, criterion)
		if err != nil {
			return err
		}
		return tickCriterion(tx, item, c, met)
	})
}

func tickCriterion(tx *sql.Tx, item Item, c Criterion, met bool) error {
	if c.Met == met {
		return nil
	}
	if !met && finishedFeature(item) {
		return InvalidError{"met", item.ID + " is done. Change its status before unticking a criterion."}
	}
	change, before, after := "strftime('%Y-%m-%dT%H:%M:%fZ', 'now')", "no", "yes"
	if !met {
		change, before, after = "NULL", "yes", "no"
	}
	if _, err := tx.Exec("UPDATE criteria SET met_at = "+change+" WHERE id = ?", c.ID); err != nil {
		return err
	}
	return addItemEvent(tx, item, "criterion", c.ID, "changed", "met", before, after)
}

// RemoveCriterion removes a criterion. Its text stays in the history.
func (s *Store) RemoveCriterion(itemID string, criterion int64) (ItemDetail, error) {
	return s.changeCriteria(itemID, func(tx *sql.Tx, item Item) error {
		c, err := findCriterion(tx, item, criterion)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM criteria WHERE id = ?", c.ID); err != nil {
			return err
		}
		return addItemEvent(tx, item, "criterion", c.ID, "removed", "text", c.Text, "")
	})
}

// changeCriteria runs work on an item in a transaction and returns the result.
func (s *Store) changeCriteria(itemID string, work func(tx *sql.Tx, item Item) error) (ItemDetail, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		item, err := findItem(tx, itemID)
		if err != nil {
			return err
		}
		return work(tx, item)
	})
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(itemID)
}

// A finished feature has met all its criteria, so they can't be reopened.
func finishedFeature(item Item) bool { return item.Type == "feature" && item.Status == "done" }

func findCriterion(tx *sql.Tx, item Item, id int64) (Criterion, error) {
	c := Criterion{ID: id}
	err := tx.QueryRow("SELECT text, met_at IS NOT NULL FROM criteria WHERE id = ? AND item_id = ?", id, item.row).Scan(&c.Text, &c.Met)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrCriterionNotFound
	}
	return c, err
}

func listCriteria(r reader, itemRow int64) ([]Criterion, error) {
	rows, err := r.Query("SELECT id, text, met_at IS NOT NULL FROM criteria WHERE item_id = ? ORDER BY position, id", itemRow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	criteria := []Criterion{}
	for rows.Next() {
		var c Criterion
		if err := rows.Scan(&c.ID, &c.Text, &c.Met); err != nil {
			return nil, err
		}
		criteria = append(criteria, c)
	}
	return criteria, rows.Err()
}
