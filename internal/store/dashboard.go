package store

import (
	"time"
)

// The rule for each number is in docs/numbers.md, with a worked example.

// Numbers are what a dashboard shows for one project, or for all together.
type Numbers struct {
	FeaturesDelivered int `json:"featuresDelivered"` // in the chosen period
	MyMinutes         int `json:"myMinutes"`         // in the chosen period
	AgentMinutes      int `json:"agentMinutes"`      // in the chosen period
	Blocked           int `json:"blocked"`           // items blocked now
}

// ProjectNumbers is one project with its numbers.
type ProjectNumbers struct {
	Project
	Numbers       Numbers `json:"numbers"`
	FeaturesDone  int     `json:"featuresDone"` // of all time
	FeaturesTotal int     `json:"featuresTotal"`
}

// Dashboard is everything the main dashboard shows.
type Dashboard struct {
	Since    string           `json:"since"` // the first day that counts, empty for all time
	Total    Numbers          `json:"total"`
	Projects []ProjectNumbers `json:"projects"` // the most recently active first
	Archived int              `json:"archived"` // how many projects are archived
	Next     []Item           `json:"next"`     // what to pick up next, the best first
}

// Counted is an item that a number counts, and why.
type Counted struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	Project      string `json:"project"`
	At           string `json:"at"` // when it was delivered, blocked or reported
	MyMinutes    int    `json:"myMinutes"`
	AgentMinutes int    `json:"agentMinutes"`
	Reason       string `json:"reason"` // what blocks it
}

// Scope says what the numbers are about.
type Scope struct {
	Period   string // week, month or all
	Archived bool   // whether archived projects count too
	Project  string // the key of one project, or empty for all
}

// howManyNext is how many items to suggest.
const howManyNext = 3

// firstDay returns the start of the period that now is in, in local time. For
// all time it returns the zero time, which is before everything.
func firstDay(period string, now time.Time) (time.Time, error) {
	year, month, day := now.Date()
	switch period {
	case "week": // Monday is the first day, and Go counts from Sunday
		return time.Date(year, month, day-(int(now.Weekday())+6)%7, 0, 0, 0, 0, now.Location()), nil
	case "month":
		return time.Date(year, month, 1, 0, 0, 0, 0, now.Location()), nil
	case "", "all":
		return time.Time{}, nil
	}
	return time.Time{}, InvalidError{"period", "Choose week, month or all."}
}

// countedQueries lists the items behind each number. Each query needs the
// scope: the project or empty, whether archived projects count, and the start
// of the period as a moment in UTC and as a local day.
var countedQueries = map[string]string{
	// The moment a feature was delivered is the last time it became done.
	"features": selectCounted + `,
		d.at, 0, 0, ''
		FROM items i JOIN projects p ON p.id = i.project_id
		JOIN (SELECT item_id, max(at) AS at FROM events
		      WHERE subject = 'item' AND field = 'status' AND new_value = 'done' GROUP BY item_id) d ON d.item_id = i.id
		WHERE i.type = 'feature' AND i.status = 'done' AND d.at >= ?3 AND ` + inScope + `
		ORDER BY d.at DESC, i.id DESC`,

	"effort": selectCounted + `,
		'', x.mine, x.agents, ''
		FROM items i JOIN projects p ON p.id = i.project_id
		JOIN (SELECT item_id, coalesce(sum(minutes) FILTER (WHERE who = 'me'), 0) AS mine,
		             coalesce(sum(minutes) FILTER (WHERE who = 'agent'), 0) AS agents
		      FROM effort WHERE worked_on >= ?4 GROUP BY item_id) x ON x.item_id = i.id
		WHERE ` + inScope + `
		ORDER BY x.mine + x.agents DESC, i.id`,

	"bugs": selectCounted + `,
		i.created_at, 0, 0, ''
		FROM items i JOIN projects p ON p.id = i.project_id
		WHERE i.type = 'bug' AND i.status NOT IN ('done', 'dropped') AND ` + inScope + `
		ORDER BY CASE i.severity WHEN 'critical' THEN 1 WHEN 'major' THEN 2 ELSE 3 END, i.id`,

	// An item with several open blockers counts once, with the oldest.
	"blocked": selectCounted + `,
		b.opened_at, 0, 0, b.reason
		FROM items i JOIN projects p ON p.id = i.project_id
		JOIN blockers b ON b.id = (SELECT min(id) FROM blockers WHERE item_id = i.id AND resolved_at IS NULL)
		WHERE ` + inScope + `
		ORDER BY b.opened_at, b.id`,
}

const (
	selectCounted = `SELECT p.key || '-' || i.number, i.title, i.type, i.status, p.key`
	// A project that is asked for by name counts even if it is archived.
	inScope = `CASE WHEN ?1 = '' THEN ?2 OR p.archived_at IS NULL ELSE p.key = ?1 END`
)

// Counted lists the items behind a number: features, effort, blocked or bugs.
func (s *Store) Counted(number string, scope Scope) ([]Counted, error) {
	return s.counted(number, scope, time.Now())
}

func (s *Store) counted(number string, scope Scope, now time.Time) ([]Counted, error) {
	query, known := countedQueries[number]
	if !known {
		return nil, NotFoundError("There is no such number.")
	}
	first, err := firstDay(scope.Period, now)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(query, scope.Project, scope.Archived,
		first.UTC().Format("2006-01-02T15:04:05.000Z"), first.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Counted{}
	for rows.Next() {
		var c Counted
		if err := rows.Scan(&c.ID, &c.Title, &c.Type, &c.Status, &c.Project, &c.At, &c.MyMinutes, &c.AgentMinutes, &c.Reason); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Dashboard works out the numbers for every project. Each one is added up
// from the list behind it, so the two can't disagree.
func (s *Store) Dashboard(scope Scope) (Dashboard, error) {
	return s.dashboard(scope, time.Now())
}

func (s *Store) dashboard(scope Scope, now time.Time) (Dashboard, error) {
	board := Dashboard{Projects: []ProjectNumbers{}}
	first, err := firstDay(scope.Period, now)
	if err != nil {
		return board, err
	}
	if !first.IsZero() {
		board.Since = first.Format(time.DateOnly)
	}

	byProject := map[string]*Numbers{}
	of := func(c Counted) *Numbers {
		if byProject[c.Project] == nil {
			byProject[c.Project] = &Numbers{}
		}
		return byProject[c.Project]
	}
	for number, add := range map[string]func(n *Numbers, c Counted){
		"features": func(n *Numbers, c Counted) { n.FeaturesDelivered++ },
		"blocked":  func(n *Numbers, c Counted) { n.Blocked++ },
		"effort": func(n *Numbers, c Counted) {
			n.MyMinutes += c.MyMinutes
			n.AgentMinutes += c.AgentMinutes
		},
	} {
		list, err := s.counted(number, scope, now)
		if err != nil {
			return board, err
		}
		for _, c := range list {
			add(of(c), c)
			add(&board.Total, c)
		}
	}

	progress, err := s.featureProgress()
	if err != nil {
		return board, err
	}
	projects, err := s.Projects()
	if err != nil {
		return board, err
	}
	for _, p := range projects {
		if p.Archived {
			board.Archived++
		}
		if p.Archived && !scope.Archived || scope.Project != "" && p.Key != scope.Project {
			continue
		}
		row := ProjectNumbers{Project: p, FeaturesDone: progress[p.Key].done, FeaturesTotal: progress[p.Key].total}
		if n := byProject[p.Key]; n != nil {
			row.Numbers = *n
		}
		board.Projects = append(board.Projects, row)
	}
	board.Next, err = s.next()
	return board, err
}

type progress struct{ done, total int }

// featureProgress counts the features of each project. Dropped ones don't count.
func (s *Store) featureProgress() (map[string]progress, error) {
	rows, err := s.db.Query(`
		SELECT p.key, count(*) FILTER (WHERE i.status = 'done'), count(*)
		FROM items i JOIN projects p ON p.id = i.project_id
		WHERE i.type = 'feature' AND i.status <> 'dropped' GROUP BY p.key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := map[string]progress{}
	for rows.Next() {
		var key string
		var p progress
		if err := rows.Scan(&key, &p.done, &p.total); err != nil {
			return nil, err
		}
		all[key] = p
	}
	return all, rows.Err()
}

// next suggests what to pick up: work in progress first, then what is ready.
// Within each, the highest priority comes first, and then the oldest. Blocked
// items are left out, because they can't be worked on.
func (s *Store) next() ([]Item, error) {
	return listItems(s.db, `
		WHERE i.type IN ('task', 'bug') AND i.status IN ('in_progress', 'ready') AND p.archived_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM blockers b WHERE b.item_id = i.id AND b.resolved_at IS NULL)
		ORDER BY i.status = 'ready',
		         CASE i.priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
		         i.id
		LIMIT ?`, howManyNext)
}
