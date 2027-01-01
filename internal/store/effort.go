package store

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Effort is time spent on a task or bug, by me or the agent.
type Effort struct {
	ID       int64  `json:"id"`
	Who      string `json:"who"`
	Minutes  int    `json:"minutes"`
	WorkedOn string `json:"workedOn"`
	Note     string `json:"note"`
}

// EffortText is effort as it is typed in. An empty Who means me, and an empty
// WorkedOn means today.
type EffortText struct {
	Who      string `json:"who"`
	Time     string `json:"time"` // such as 45m or 1h 30m
	WorkedOn string `json:"workedOn"`
	Note     string `json:"note"`
}

// ErrEffortNotFound means the item has no effort with that number.
var ErrEffortNotFound = NotFoundError("That entry is no longer there. Reload the page.")

// minutesBelow adds up the effort on item i and everything below it. It needs
// the name of who did it, in quotes, and a closing bracket.
const minutesBelow = `(SELECT coalesce(sum(x.minutes), 0) FROM effort x WHERE x.item_id IN (
		WITH RECURSIVE below (id) AS (
			SELECT i.id
			UNION ALL
			SELECT child.id FROM items child JOIN below ON child.parent_id = below.id
		) SELECT id FROM below) AND x.who = `

// LogEffort adds time to a task or bug.
func (s *Store) LogEffort(itemID string, typed EffortText) (ItemDetail, error) {
	return s.changeOn(itemID, func(tx *sql.Tx, item Item) error {
		if item.Type != "task" && item.Type != "bug" {
			return InvalidError{"", fmt.Sprintf("Log time on a task or bug. %s shows the total of what is inside it.", item.ID)}
		}
		e, err := readEffort(typed)
		if err != nil {
			return err
		}
		result, err := tx.Exec("INSERT INTO effort (item_id, who, minutes, worked_on, note) VALUES (?, ?, ?, ?, ?)",
			item.row, e.Who, e.Minutes, e.WorkedOn, e.Note)
		if err != nil {
			return err
		}
		row, err := result.LastInsertId()
		if err != nil {
			return err
		}
		return addItemEvent(tx, item, "effort", row, "created", "entry", "", e.String())
	})
}

// CorrectEffort replaces an entry. What it said before stays in the history.
func (s *Store) CorrectEffort(itemID string, id int64, typed EffortText) (ItemDetail, error) {
	return s.changeOn(itemID, func(tx *sql.Tx, item Item) error {
		old, err := findEffort(tx, item, id)
		if err != nil {
			return err
		}
		e, err := readEffort(typed)
		if err != nil || e.String() == old.String() {
			return err
		}
		_, err = tx.Exec("UPDATE effort SET who = ?, minutes = ?, worked_on = ?, note = ? WHERE id = ?",
			e.Who, e.Minutes, e.WorkedOn, e.Note, id)
		if err != nil {
			return err
		}
		return addItemEvent(tx, item, "effort", id, "changed", "entry", old.String(), e.String())
	})
}

// RemoveEffort removes an entry logged by mistake. It stays in the history.
func (s *Store) RemoveEffort(itemID string, id int64) (ItemDetail, error) {
	return s.changeOn(itemID, func(tx *sql.Tx, item Item) error {
		old, err := findEffort(tx, item, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM effort WHERE id = ?", id); err != nil {
			return err
		}
		return addItemEvent(tx, item, "effort", id, "removed", "entry", old.String(), "")
	})
}

// String is how an entry is written in the history.
func (e Effort) String() string {
	who := "me"
	if e.Who == "agent" {
		who = "the agent"
	}
	text := fmt.Sprintf("%s by %s on %s", clock(e.Minutes), who, e.WorkedOn)
	if e.Note != "" {
		text += ", " + e.Note
	}
	return text
}

// clock writes minutes as 45m, 2h or 1h 30m.
func clock(minutes int) string {
	hours, rest := minutes/60, minutes%60
	switch {
	case hours == 0:
		return fmt.Sprintf("%dm", rest)
	case rest == 0:
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh %dm", hours, rest)
}

// readEffort checks what was typed and fills in who and when.
func readEffort(typed EffortText) (Effort, error) {
	e := Effort{Who: typed.Who, WorkedOn: typed.WorkedOn, Note: oneLine(typed.Note)}
	today := time.Now().Format(time.DateOnly)
	if e.Who == "" {
		e.Who = "me"
	}
	if e.WorkedOn == "" {
		e.WorkedOn = today
	}
	var err error
	if e.Minutes, err = readMinutes(typed.Time); err != nil {
		return e, err
	}
	if !slices.Contains(people, e.Who) {
		return e, InvalidError{"who", "Time is spent by me or agent."}
	}
	if _, err := time.Parse(time.DateOnly, e.WorkedOn); err != nil {
		return e, InvalidError{"workedOn", "Use a real date, such as 2027-03-31."}
	}
	if e.WorkedOn > today { // dates written this way sort in order
		return e, InvalidError{"workedOn", "That day hasn't come yet."}
	}
	return e, nil
}

// timeText matches hours, minutes or both: 1h 30m, 1.5h, 45m, 90, 1h30.
var timeText = regexp.MustCompile(`^(?:(\d+(?:[.,]\d+)?) ?(?:h|hrs?|hours?))? ?(?:(\d+) ?(?:m|mins?|minutes?)?)?$`)

// readMinutes turns a typed time into minutes. A number alone is minutes.
func readMinutes(text string) (int, error) {
	parts := timeText.FindStringSubmatch(strings.ToLower(oneLine(text)))
	if parts == nil || parts[1] == "" && parts[2] == "" {
		return 0, InvalidError{"time", "Type a time such as 45m, 1h 30m or 1.5h."}
	}
	var total float64
	if parts[1] != "" {
		hours, err := strconv.ParseFloat(strings.Replace(parts[1], ",", ".", 1), 64)
		if err != nil {
			hours = math.Inf(1) // more digits than fit: too long, as below
		}
		total = hours * 60
	}
	if parts[2] != "" {
		minutes, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			minutes = math.Inf(1)
		}
		total += minutes
	}
	total = math.Round(total)
	switch {
	case total < 1:
		return 0, InvalidError{"time", "That is no time at all. Type at least 1m."}
	case total > 24*60:
		return 0, InvalidError{"time", "That is more than a day. Log each day by itself."}
	}
	return int(total), nil
}

func findEffort(tx *sql.Tx, item Item, id int64) (Effort, error) {
	e := Effort{ID: id}
	err := tx.QueryRow("SELECT who, minutes, worked_on, note FROM effort WHERE id = ? AND item_id = ?", id, item.row).
		Scan(&e.Who, &e.Minutes, &e.WorkedOn, &e.Note)
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrEffortNotFound
	}
	return e, err
}

// listEffort lists what was logged on one item itself, the latest day first.
func listEffort(r reader, itemRow int64) ([]Effort, error) {
	rows, err := r.Query("SELECT id, who, minutes, worked_on, note FROM effort WHERE item_id = ? ORDER BY worked_on DESC, id DESC", itemRow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	effort := []Effort{}
	for rows.Next() {
		var e Effort
		if err := rows.Scan(&e.ID, &e.Who, &e.Minutes, &e.WorkedOn, &e.Note); err != nil {
			return nil, err
		}
		effort = append(effort, e)
	}
	return effort, rows.Err()
}
