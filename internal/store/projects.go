package store

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Project is one project, as the rest of the program sees it.
// Optional fields are empty when they aren't set.
type Project struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	RepoPath     string `json:"repoPath"`
	TargetDate   string `json:"targetDate"`
	Archived     bool   `json:"archived"`
	LastActivity string `json:"lastActivity"`
	MyMinutes    int    `json:"myMinutes"` // time spent on everything in it
	AgentMinutes int    `json:"agentMinutes"`
}

// NotFoundError says what was asked for but isn't there, in words for the screen.
type NotFoundError string

func (e NotFoundError) Error() string { return string(e) }

// ErrNotFound means there is no project with that key.
var ErrNotFound = NotFoundError("That project does not exist.")

// InvalidError is a mistake in what was typed, and the field it is in.
type InvalidError struct {
	Field   string
	Message string
}

func (e InvalidError) Error() string { return e.Message }

var validKey = regexp.MustCompile(`^[A-Z]{2,5}$`)

// selectProject reads the columns in the order scanProject expects.
const selectProject = `
	SELECT p.key, p.name, p.description,
	       coalesce(p.repo_path, ''), coalesce(p.target_date, ''),
	       p.archived_at IS NOT NULL,
	       coalesce((SELECT max(e.at) FROM events e WHERE e.project_id = p.id), p.created_at) AS last_activity,
	       (SELECT coalesce(sum(x.minutes), 0) FROM effort x JOIN items i ON i.id = x.item_id WHERE i.project_id = p.id AND x.who = 'me'),
	       (SELECT coalesce(sum(x.minutes), 0) FROM effort x JOIN items i ON i.id = x.item_id WHERE i.project_id = p.id AND x.who = 'agent')
	FROM projects p`

// Projects lists every project, the most recently active first.
func (s *Store) Projects() ([]Project, error) {
	rows, err := s.db.Query(selectProject + " ORDER BY last_activity DESC, p.id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []Project{} // not nil, so that JSON shows [] and not null
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// AddProject saves a new project and returns it as stored.
func (s *Store) AddProject(p Project) (Project, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		var err error
		_, p, err = addProject(tx, p)
		return err
	})
	if err != nil {
		return Project{}, err
	}
	return s.Project(p.Key)
}

// addProject checks and saves a project. It returns its row number and the
// project as saved.
func addProject(tx *sql.Tx, p Project) (int64, Project, error) {
	p.Key = strings.ToUpper(strings.TrimSpace(p.Key))
	if !validKey.MatchString(p.Key) {
		return 0, p, InvalidError{"key", "Use 2 to 5 letters, such as LOOM."}
	}
	p, err := tidy(p)
	if err != nil {
		return 0, p, err
	}

	var usedBy string
	err = tx.QueryRow("SELECT name FROM projects WHERE key = ?", p.Key).Scan(&usedBy)
	if err == nil {
		return 0, p, InvalidError{"key", fmt.Sprintf("%s is already used by %s.", p.Key, usedBy)}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, p, err
	}

	result, err := tx.Exec(`
		INSERT INTO projects (key, name, description, repo_path, target_date)
		VALUES (?, ?, ?, nullif(?, ''), nullif(?, ''))`,
		p.Key, p.Name, p.Description, p.RepoPath, p.TargetDate)
	if err != nil {
		return 0, p, err
	}
	row, err := result.LastInsertId()
	if err != nil {
		return 0, p, err
	}
	return row, p, addProjectEvent(tx, row, "created", "", "", "")
}

// EditProject changes everything except the key, which is fixed.
func (s *Store) EditProject(key string, changed Project) (Project, error) {
	changed, err := tidy(changed)
	if err != nil {
		return Project{}, err
	}

	err = inTransaction(s.db, func(tx *sql.Tx) error {
		id, old, err := findProject(tx, key)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`
			UPDATE projects
			SET name = ?, description = ?, repo_path = nullif(?, ''), target_date = nullif(?, '')
			WHERE id = ?`,
			changed.Name, changed.Description, changed.RepoPath, changed.TargetDate, id)
		if err != nil {
			return err
		}

		// One event for each field that is really different.
		fields := []struct{ name, before, after string }{
			{"name", old.Name, changed.Name},
			{"description", old.Description, changed.Description},
			{"repo_path", old.RepoPath, changed.RepoPath},
			{"target_date", old.TargetDate, changed.TargetDate},
		}
		for _, f := range fields {
			if f.before == f.after {
				continue
			}
			if err := addProjectEvent(tx, id, "changed", f.name, f.before, f.after); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Project{}, err
	}
	return s.Project(key)
}

// SetArchived archives a project or brings it back.
func (s *Store) SetArchived(key string, archived bool) (Project, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		id, old, err := findProject(tx, key)
		if err != nil {
			return err
		}
		if old.Archived == archived {
			return nil // nothing to change
		}

		before, after := "active", "archived"
		change := "UPDATE projects SET archived_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now') WHERE id = ?"
		if !archived {
			before, after = after, before
			change = "UPDATE projects SET archived_at = NULL WHERE id = ?"
		}
		if _, err := tx.Exec(change, id); err != nil {
			return err
		}
		return addProjectEvent(tx, id, "changed", "state", before, after)
	})
	if err != nil {
		return Project{}, err
	}
	return s.Project(key)
}

// Project reads one project by its key.
func (s *Store) Project(key string) (Project, error) {
	p, err := scanProject(s.db.QueryRow(selectProject+" WHERE p.key = ?", key))
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	return p, err
}

// findProject reads a project inside a transaction, with its row id.
func findProject(tx *sql.Tx, key string) (int64, Project, error) {
	var id int64
	err := tx.QueryRow("SELECT id FROM projects WHERE key = ?", key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, Project{}, ErrNotFound
	}
	if err != nil {
		return 0, Project{}, err
	}
	p, err := scanProject(tx.QueryRow(selectProject+" WHERE p.id = ?", id))
	return id, p, err
}

// scanProject copies one row into a Project. It accepts anything with a Scan
// method, which both a single row and a list of rows have.
func scanProject(row interface{ Scan(...any) error }) (Project, error) {
	var p Project
	err := row.Scan(&p.Key, &p.Name, &p.Description, &p.RepoPath, &p.TargetDate, &p.Archived, &p.LastActivity, &p.MyMinutes, &p.AgentMinutes)
	return p, err
}

// tidy trims the text fields and checks them.
func tidy(p Project) (Project, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.RepoPath = strings.TrimSpace(p.RepoPath)
	p.TargetDate = strings.TrimSpace(p.TargetDate)
	if p.Name == "" {
		return p, InvalidError{"name", "Give the project a name."}
	}
	if p.TargetDate != "" {
		if _, err := time.Parse(time.DateOnly, p.TargetDate); err != nil {
			return p, InvalidError{"targetDate", "Use a real date, such as 2027-03-31."}
		}
	}
	return p, nil
}

// addProjectEvent records a change to a project in the history.
func addProjectEvent(tx *sql.Tx, id int64, action, field, before, after string) error {
	return addEvent(tx, id, sql.NullInt64{}, "project", id, action, field, before, after)
}

// addEvent adds one line to the history. Until the MCP connection exists,
// every change is made by "me". An empty text is saved as no value.
func addEvent(tx *sql.Tx, projectRow int64, itemRow sql.NullInt64, subject string, subjectRow int64, action, field, before, after string) error {
	_, err := tx.Exec(`
		INSERT INTO events (project_id, item_id, actor, subject, subject_id, action, field, old_value, new_value)
		VALUES (?, ?, 'me', ?, ?, ?, nullif(?, ''), nullif(?, ''), nullif(?, ''))`,
		projectRow, itemRow, subject, subjectRow, action, field, before, after)
	return err
}
