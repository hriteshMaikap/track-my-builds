package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Decision is something that was chosen, and why. Numbers run across the
// project: D1, D2 and so on.
type Decision struct {
	Number      int    `json:"number"`
	Item        string `json:"item"` // the item's ID, empty if it is about the whole project
	Title       string `json:"title"`
	Why         string `json:"why"`
	DecidedBy   string `json:"decidedBy"`
	DecidedOn   string `json:"decidedOn"`
	Result      string `json:"result"`
	Checked     string `json:"checked"`
	Considered  string `json:"considered"`
	WouldChange string `json:"wouldChange"`
	Replaces    int    `json:"replaces"`   // the decision this one took the place of, or 0
	ReplacedBy  int    `json:"replacedBy"` // the decision that took its place, or 0

	row, projectRow int64
	itemRow         sql.NullInt64
}

// ErrDecisionNotFound means the project has no decision with that number.
var ErrDecisionNotFound = NotFoundError("That decision does not exist.")

// selectDecision reads the columns in the order scanDecision expects.
const selectDecision = `
	SELECT d.id, d.project_id, d.item_id, d.number, coalesce(p.key || '-' || i.number, ''),
	       d.title, d.why, d.decided_by, d.decided_on, d.result, d.checked, d.considered, d.would_change,
	       coalesce((SELECT old.number FROM decisions old WHERE old.replaced_by_id = d.id), 0),
	       coalesce((SELECT new.number FROM decisions new WHERE new.id = d.replaced_by_id), 0)
	FROM decisions d
	JOIN projects p ON p.id = d.project_id
	LEFT JOIN items i ON i.id = d.item_id`

// Decisions lists a project's decisions, the newest first.
func (s *Store) Decisions(key string) ([]Decision, error) {
	if _, err := s.Project(key); err != nil {
		return nil, err
	}
	return listDecisions(s.db, "WHERE p.key = ? ORDER BY d.number DESC", key)
}

// AddDecision records a decision. With Replaces set, that older decision is
// marked as replaced. Number and ReplacedBy are ignored.
func (s *Store) AddDecision(key string, d Decision) (Decision, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		projectRow, _, err := findProject(tx, key)
		if err != nil {
			return err
		}
		d.projectRow = projectRow
		if d, err = tidyDecision(d); err != nil {
			return err
		}
		if d.Item != "" {
			item, err := findItem(tx, d.Item)
			if err != nil {
				return err
			}
			if item.projectRow != projectRow {
				return InvalidError{"item", item.ID + " is in another project."}
			}
			d.itemRow = sql.NullInt64{Int64: item.row, Valid: true}
		}

		if err := tx.QueryRow("SELECT coalesce(max(number), 0) + 1 FROM decisions WHERE project_id = ?", projectRow).Scan(&d.Number); err != nil {
			return err
		}
		result, err := tx.Exec(`
			INSERT INTO decisions (project_id, item_id, number, title, why, decided_by, decided_on, result, checked, considered, would_change)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			projectRow, d.itemRow, d.Number, d.Title, d.Why, d.DecidedBy, d.DecidedOn, d.Result, d.Checked, d.Considered, d.WouldChange)
		if err != nil {
			return err
		}
		if d.row, err = result.LastInsertId(); err != nil {
			return err
		}
		if err := addDecisionEvent(tx, d, "created", "title", "", d.Title); err != nil {
			return err
		}
		if d.Replaces == 0 {
			return nil
		}

		old, err := findDecision(tx, key, d.Replaces)
		if err != nil {
			return err
		}
		if old.ReplacedBy != 0 {
			return InvalidError{"replaces", fmt.Sprintf("D%d was already replaced by D%d. Replace that one instead.", old.Number, old.ReplacedBy)}
		}
		if _, err := tx.Exec("UPDATE decisions SET replaced_by_id = ? WHERE id = ?", d.row, old.row); err != nil {
			return err
		}
		return addDecisionEvent(tx, old, "changed", "replaced_by", "", fmt.Sprintf("D%d", d.Number))
	})
	if err != nil {
		return Decision{}, err
	}
	return findDecision(s.db, key, d.Number)
}

// EditDecision corrects the wording of a decision. To decide something else,
// add a decision that replaces it.
func (s *Store) EditDecision(key string, number int, d Decision) (Decision, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		old, err := findDecision(tx, key, number)
		if err != nil {
			return err
		}
		if d, err = tidyDecision(d); err != nil {
			return err
		}
		_, err = tx.Exec(`
			UPDATE decisions SET title = ?, why = ?, decided_by = ?, decided_on = ?,
			       result = ?, checked = ?, considered = ?, would_change = ?
			WHERE id = ?`,
			d.Title, d.Why, d.DecidedBy, d.DecidedOn, d.Result, d.Checked, d.Considered, d.WouldChange, old.row)
		if err != nil {
			return err
		}
		fields := []struct{ name, before, after string }{
			{"title", old.Title, d.Title},
			{"why", old.Why, d.Why},
			{"decided_by", old.DecidedBy, d.DecidedBy},
			{"decided_on", old.DecidedOn, d.DecidedOn},
			{"result", old.Result, d.Result},
			{"checked", old.Checked, d.Checked},
			{"considered", old.Considered, d.Considered},
			{"would_change", old.WouldChange, d.WouldChange},
		}
		for _, f := range fields {
			if f.before == f.after {
				continue
			}
			if err := addDecisionEvent(tx, old, "changed", f.name, f.before, f.after); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Decision{}, err
	}
	return findDecision(s.db, key, number)
}

// tidyDecision trims the texts, fills in who and when, and checks the rest.
func tidyDecision(d Decision) (Decision, error) {
	d.Title = oneLine(d.Title)
	for _, text := range []*string{&d.Why, &d.Result, &d.Checked, &d.Considered, &d.WouldChange} {
		*text = strings.TrimSpace(*text)
	}
	if d.DecidedBy == "" {
		d.DecidedBy = "me"
	}
	if d.DecidedOn == "" {
		d.DecidedOn = time.Now().Format(time.DateOnly)
	}
	switch _, err := time.Parse(time.DateOnly, d.DecidedOn); {
	case d.Title == "":
		return d, InvalidError{"title", "Say what was decided."}
	case d.Why == "":
		return d, InvalidError{"why", "Say why. That is what you will look for later."}
	case !slices.Contains(people, d.DecidedBy):
		return d, InvalidError{"decidedBy", "A decision is by me or agent."}
	case err != nil:
		return d, InvalidError{"decidedOn", "Use a real date, such as 2027-03-31."}
	}
	return d, nil
}

func findDecision(r reader, key string, number int) (Decision, error) {
	d, err := scanDecision(r.QueryRow(selectDecision+" WHERE p.key = ? AND d.number = ?", key, number))
	if errors.Is(err, sql.ErrNoRows) {
		return Decision{}, ErrDecisionNotFound
	}
	return d, err
}

// listDecisions reads the decisions that match the rest of the query.
func listDecisions(r reader, where string, args ...any) ([]Decision, error) {
	rows, err := r.Query(selectDecision+" "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	decisions := []Decision{}
	for rows.Next() {
		d, err := scanDecision(rows)
		if err != nil {
			return nil, err
		}
		decisions = append(decisions, d)
	}
	return decisions, rows.Err()
}

func scanDecision(row interface{ Scan(...any) error }) (Decision, error) {
	var d Decision
	err := row.Scan(&d.row, &d.projectRow, &d.itemRow, &d.Number, &d.Item, &d.Title, &d.Why, &d.DecidedBy, &d.DecidedOn,
		&d.Result, &d.Checked, &d.Considered, &d.WouldChange, &d.Replaces, &d.ReplacedBy)
	return d, err
}

func addDecisionEvent(tx *sql.Tx, d Decision, action, field, before, after string) error {
	return addEvent(tx, d.projectRow, d.itemRow, "decision", d.row, action, field, before, after)
}
