package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Blocker is something that stops work on an item. The item keeps its status,
// and is blocked while any of its blockers is open.
type Blocker struct {
	ID             int64  `json:"id"`
	Kind           string `json:"kind"`
	Reason         string `json:"reason"`
	CausedBy       string `json:"causedBy"`       // the ID of the item that causes it, or empty
	CausedByStatus string `json:"causedByStatus"` // that item's status now
	OpenedAt       string `json:"openedAt"`
	ResolvedAt     string `json:"resolvedAt"` // empty while it is open
	Resolution     string `json:"resolution"`
	OpenMinutes    int64  `json:"openMinutes"` // how long it was open, or has been so far
}

// ErrBlockerNotFound means the item has no blocker with that number.
var ErrBlockerNotFound = NotFoundError("That blocker is no longer there. Reload the page.")

var blockerKinds = []string{"decision", "dependency", "technical", "external", "time"}

// AddBlocker raises a blocker on an item. causedBy is the ID of the item that
// causes it, which may be in another project, or empty.
func (s *Store) AddBlocker(itemID, kind, reason, causedBy string) (ItemDetail, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		item, err := findItem(tx, itemID)
		if err != nil {
			return err
		}
		reason, causedBy = strings.TrimSpace(reason), strings.TrimSpace(causedBy)
		switch {
		case item.Status == "done" || item.Status == "dropped":
			return InvalidError{"", fmt.Sprintf("%s is %s, so nothing can block it. Change its status first.", item.ID, item.Status)}
		case !slices.Contains(blockerKinds, kind):
			return InvalidError{"kind", "Choose decision, dependency, technical, external or time."}
		case reason == "":
			return InvalidError{"reason", "Say what is in the way."}
		}

		var cause sql.NullInt64
		if causedBy != "" {
			other, err := findItem(tx, causedBy)
			if errors.Is(err, ErrItemNotFound) {
				return InvalidError{"causedBy", fmt.Sprintf("There is no item %s.", strings.ToUpper(causedBy))}
			}
			if err != nil {
				return err
			}
			if other.row == item.row {
				return InvalidError{"causedBy", "An item can't block itself."}
			}
			cause = sql.NullInt64{Int64: other.row, Valid: true}
		}

		result, err := tx.Exec("INSERT INTO blockers (item_id, kind, reason, caused_by_id) VALUES (?, ?, ?, ?)", item.row, kind, reason, cause)
		if err != nil {
			return err
		}
		row, err := result.LastInsertId()
		if err != nil {
			return err
		}
		return addItemEvent(tx, item, "blocker", row, "created", "reason", "", reason)
	})
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(itemID)
}

// ResolveBlocker closes one of an item's blockers and records how.
func (s *Store) ResolveBlocker(itemID string, id int64, resolution string) (ItemDetail, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		item, err := findItem(tx, itemID)
		if err != nil {
			return err
		}
		blockers, err := listBlockers(tx, item.row)
		if err != nil {
			return err
		}
		at := slices.IndexFunc(blockers, func(b Blocker) bool { return b.ID == id })
		if at < 0 {
			return ErrBlockerNotFound
		}
		if blockers[at].ResolvedAt != "" {
			return InvalidError{"", "That blocker was already resolved. Reload the page."}
		}
		if resolution = strings.TrimSpace(resolution); resolution == "" {
			return InvalidError{"resolution", "Say how it was resolved."}
		}
		return resolveBlocker(tx, item, id, resolution)
	})
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(itemID)
}

func resolveBlocker(tx *sql.Tx, item Item, id int64, resolution string) error {
	// max() keeps the times in order if the computer's clock was set back.
	_, err := tx.Exec(`
		UPDATE blockers SET resolution = ?, resolved_at = max(opened_at, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
		WHERE id = ?`, resolution, id)
	if err != nil {
		return err
	}
	return addItemEvent(tx, item, "blocker", id, "changed", "resolution", "", resolution)
}

// closeBlockers resolves everything open on an item that is being dropped, so
// it doesn't stay blocked for ever.
func closeBlockers(tx *sql.Tx, item Item) error {
	blockers, err := listBlockers(tx, item.row)
	if err != nil {
		return err
	}
	for _, b := range blockers {
		if b.ResolvedAt != "" {
			continue
		}
		if err := resolveBlocker(tx, item, b.ID, item.ID+" was dropped."); err != nil {
			return err
		}
	}
	return nil
}

// listBlockers lists an item's blockers, the oldest first.
func listBlockers(r reader, itemRow int64) ([]Blocker, error) {
	rows, err := r.Query(`
		SELECT b.id, b.kind, b.reason, coalesce(p.key || '-' || i.number, ''), coalesce(i.status, ''),
		       b.opened_at, coalesce(b.resolved_at, ''), coalesce(b.resolution, '')
		FROM blockers b
		LEFT JOIN items i ON i.id = b.caused_by_id
		LEFT JOIN projects p ON p.id = i.project_id
		WHERE b.item_id = ? ORDER BY b.id`, itemRow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	blockers := []Blocker{}
	for rows.Next() {
		var b Blocker
		if err := rows.Scan(&b.ID, &b.Kind, &b.Reason, &b.CausedBy, &b.CausedByStatus, &b.OpenedAt, &b.ResolvedAt, &b.Resolution); err != nil {
			return nil, err
		}
		if b.OpenMinutes, err = minutesOpen(b, time.Now()); err != nil {
			return nil, err
		}
		blockers = append(blockers, b)
	}
	return blockers, rows.Err()
}

// minutesOpen counts whole minutes from opening to resolving, or to now.
func minutesOpen(b Blocker, now time.Time) (int64, error) {
	opened, err := time.Parse(time.RFC3339, b.OpenedAt)
	if err != nil {
		return 0, err
	}
	end := now
	if b.ResolvedAt != "" {
		if end, err = time.Parse(time.RFC3339, b.ResolvedAt); err != nil {
			return 0, err
		}
	}
	return max(0, int64(end.Sub(opened).Minutes())), nil
}
