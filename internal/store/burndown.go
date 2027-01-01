package store

import (
	"math"
	"time"
)

// The rules, with three examples worked out by hand, are in docs/burndown.md.

// Burndown is how many tasks were left at the end of each day.
type Burndown struct {
	Days []BurndownDay `json:"days"` // from the first task to today, none missing
	Pace *Pace         `json:"pace"` // null without a target date after the first day
}

// BurndownDay is one local day. Left is the day before's, plus Added and
// Reopened, minus Finished and Dropped.
type BurndownDay struct {
	Day      string `json:"day"`
	Left     int    `json:"left"`
	Added    int    `json:"added"`
	Reopened int    `json:"reopened"`
	Finished int    `json:"finished"`
	Dropped  int    `json:"dropped"`
}

// Pace is the steady way from the tasks left on the first day to none on the
// target date.
type Pace struct {
	From   int    `json:"from"`
	Target string `json:"target"`
	Behind int    `json:"behind"` // tasks behind it today, below zero when ahead
}

// statusChange is a task getting a status. The first one is the task itself
// being added.
type statusChange struct {
	task   int64
	status string
	at     time.Time
}

// Burndown rebuilds the days of a project, or of the one story with this ID.
func (s *Store) Burndown(key, story string) (Burndown, error) {
	return s.burndown(key, story, time.Now())
}

func (s *Store) burndown(key, story string, now time.Time) (Burndown, error) {
	project, err := s.Project(key)
	if err != nil {
		return Burndown{}, err
	}
	var storyRow int64
	if story != "" {
		item, err := findItem(s.db, story)
		if err != nil {
			return Burndown{}, err
		}
		if item.Type != "story" || item.Project != project.Key {
			return Burndown{}, InvalidError{"story", item.ID + " is not a story in this project."}
		}
		storyRow = item.row
	}

	rows, err := s.db.Query(`
		SELECT e.item_id, e.new_value, e.at
		FROM events e
		JOIN projects p ON p.id = e.project_id
		JOIN items i ON i.id = e.item_id AND i.type = 'task'
		JOIN items feature ON feature.id = i.parent_id
		WHERE p.key = ? AND e.subject = 'item' AND e.field = 'status' AND (? = 0 OR feature.parent_id = ?)
		ORDER BY e.at, e.id`, project.Key, storyRow, storyRow)
	if err != nil {
		return Burndown{}, err
	}
	defer rows.Close()
	var changes []statusChange
	for rows.Next() {
		var c statusChange
		var at string
		if err := rows.Scan(&c.task, &c.status, &at); err != nil {
			return Burndown{}, err
		}
		if c.at, err = time.Parse(time.RFC3339, at); err != nil {
			return Burndown{}, err
		}
		changes = append(changes, c)
	}
	if err := rows.Err(); err != nil {
		return Burndown{}, err
	}

	days := rebuildDays(changes, now)
	return Burndown{Days: days, Pace: steadyPace(days, project.TargetDate)}, nil
}

// rebuildDays replays the changes, oldest first, one local day at a time.
func rebuildDays(changes []statusChange, now time.Time) []BurndownDay {
	days := []BurndownDay{}
	if len(changes) == 0 {
		return days
	}
	today := dayOf(now, now.Location())
	status := map[int64]string{} // of each task so far
	left := 0
	for day := dayOf(changes[0].at, now.Location()); !day.After(today); day = day.AddDate(0, 0, 1) {
		// What each task that changed today was when the day began. A task that
		// didn't exist yet was nothing.
		before := map[int64]string{}
		for len(changes) > 0 && !dayOf(changes[0].at, now.Location()).After(day) {
			c := changes[0]
			changes = changes[1:]
			if _, seen := before[c.task]; !seen {
				before[c.task] = status[c.task]
			}
			status[c.task] = c.status
		}
		d := BurndownDay{Day: day.Format(time.DateOnly)}
		for task, was := range before {
			d.count(was, status[task])
		}
		left += d.Added + d.Reopened - d.Finished - d.Dropped
		d.Left = left
		days = append(days, d)
	}
	return days
}

// count adds one task's difference between the start and the end of the day.
func (d *BurndownDay) count(was, is string) {
	wasLeft := was != "" && was != "done" && was != "dropped"
	switch {
	case is == "dropped":
		if wasLeft {
			d.Dropped++
		}
		return
	case is == was || is == "done" && wasLeft:
		// It was already there, and nothing was added or reopened.
	case was == "":
		d.Added++
	case !wasLeft:
		d.Reopened++
	}
	if is == "done" && was != "done" {
		d.Finished++
	}
}

// steadyPace returns nil if there is no line to draw.
func steadyPace(days []BurndownDay, targetDate string) *Pace {
	if targetDate == "" || len(days) == 0 || targetDate <= days[0].Day {
		return nil
	}
	first, err1 := time.Parse(time.DateOnly, days[0].Day)
	target, err2 := time.Parse(time.DateOnly, targetDate)
	if err1 != nil || err2 != nil {
		return nil
	}
	from, today := days[0].Left, days[len(days)-1]
	length := target.Sub(first).Hours() / 24
	passed := float64(len(days) - 1)
	due := float64(from) * max(0, 1-passed/length)
	return &Pace{From: from, Target: targetDate, Behind: int(math.Round(float64(today.Left) - due))}
}

// dayOf returns the local day of a moment. It is kept in UTC, where every day
// has 24 hours, so that counting days is safe when the clocks change.
func dayOf(moment time.Time, local *time.Location) time.Time {
	year, month, day := moment.In(local).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
