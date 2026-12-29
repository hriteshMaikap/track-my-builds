package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// open makes a new database that is thrown away after the test.
func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data", "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func add(t *testing.T, s *Store, key, name string) {
	t.Helper()
	if _, err := s.AddProject(Project{Key: key, Name: name}); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, s *Store, query string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestOpenTwiceKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	add(t, first, "LOOM", "loomis")
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	projects, err := second.Projects()
	if err != nil || len(projects) != 1 || projects[0].Name != "loomis" {
		t.Errorf("after reopening: %v, %v", projects, err)
	}
	if n := count(t, second, "SELECT count(*) FROM tags"); n != 6 {
		t.Errorf("tags = %d, want 6: the first script must run only once", n)
	}
}

func TestSettingsAreOn(t *testing.T) {
	s := open(t)
	if n := count(t, s, "PRAGMA foreign_keys"); n != 1 {
		t.Error("foreign keys are off")
	}
	if n := count(t, s, "PRAGMA busy_timeout"); n != 5000 {
		t.Errorf("busy_timeout = %d, want 5000", n)
	}
	if _, err := s.db.Exec("INSERT INTO events (project_id, actor, subject, subject_id, action) VALUES (99, 'me', 'project', 99, 'created')"); err == nil {
		t.Error("an event for a missing project was accepted")
	}
}

func TestMigrate(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	files := fstest.MapFS{"001.sql": {Data: []byte("CREATE TABLE a (x); INSERT INTO a VALUES (1);")}}
	if err := migrate(db, files); err != nil {
		t.Fatal(err)
	}

	// A second file that fails halfway must leave nothing behind.
	files["002.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE b (x); INSERT INTO missing VALUES (1);")}
	if err := migrate(db, files); err == nil || !strings.Contains(err.Error(), "002.sql") {
		t.Errorf("broken file: error = %v, want one naming 002.sql", err)
	}
	if _, err := db.Exec("SELECT * FROM b"); err == nil {
		t.Error("table b exists after a failed file")
	}

	// Once corrected, it continues from where it stopped.
	files["002.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE b (x);")}
	if err := migrate(db, files); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := db.QueryRow("SELECT count(*) FROM a").Scan(&rows); err != nil || rows != 1 {
		t.Errorf("table a has %d rows (%v), want 1", rows, err)
	}

	// An older program must not touch a newer database.
	delete(files, "002.sql")
	if err := migrate(db, files); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Errorf("newer database: error = %v", err)
	}
}

func TestAddProjectRefusesMistakes(t *testing.T) {
	s := open(t)
	add(t, s, "LOOM", "loomis")

	tests := []struct {
		name      string
		project   Project
		wantField string
	}{
		{"no key", Project{Name: "x"}, "key"},
		{"short key", Project{Key: "A", Name: "x"}, "key"},
		{"long key", Project{Key: "ABCDEF", Name: "x"}, "key"},
		{"digit in key", Project{Key: "AB1", Name: "x"}, "key"},
		{"used key", Project{Key: "LOOM", Name: "x"}, "key"},
		{"used key in small letters", Project{Key: "loom", Name: "x"}, "key"},
		{"blank name", Project{Key: "ABC", Name: "  "}, "name"},
		{"impossible date", Project{Key: "ABC", Name: "x", TargetDate: "2027-02-30"}, "targetDate"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := s.AddProject(test.project)
			var invalid InvalidError
			if !errors.As(err, &invalid) || invalid.Field != test.wantField {
				t.Errorf("error = %v, want a mistake in %s", err, test.wantField)
			}
		})
	}
	if n := count(t, s, "SELECT count(*) FROM projects"); n != 1 {
		t.Errorf("projects = %d, want 1", n)
	}
}

func TestEditAndArchive(t *testing.T) {
	s := open(t)
	added, err := s.AddProject(Project{Key: " tmb ", Name: " track ", TargetDate: "2027-03-31"})
	if err != nil {
		t.Fatal(err)
	}
	if added.Key != "TMB" || added.Name != "track" || added.TargetDate != "2027-03-31" || added.LastActivity == "" {
		t.Errorf("added = %+v", added)
	}

	// Two fields change, one is cleared, and the new key is ignored.
	edited, err := s.EditProject("TMB", Project{Key: "NEW", Name: "track-my-builds", Description: "a tool"})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Key != "TMB" || edited.Name != "track-my-builds" || edited.Description != "a tool" || edited.TargetDate != "" {
		t.Errorf("edited = %+v", edited)
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE action = 'changed'"); n != 3 {
		t.Errorf("events after editing = %d, want 3", n)
	}

	for _, archived := range []bool{true, true, false} { // archiving twice is harmless
		p, err := s.SetArchived("TMB", archived)
		if err != nil || p.Archived != archived {
			t.Errorf("SetArchived(%v) = %+v, %v", archived, p, err)
		}
	}
	if n := count(t, s, "SELECT count(*) FROM events WHERE field = 'state'"); n != 2 {
		t.Errorf("events for archiving = %d, want 2", n)
	}

	if _, err := s.EditProject("NOPE", Project{Name: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("editing a missing project: %v", err)
	}
	if _, err := s.SetArchived("NOPE", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("archiving a missing project: %v", err)
	}
}

func TestProjectsAreOrderedByActivity(t *testing.T) {
	s := open(t)
	if projects, err := s.Projects(); err != nil || projects == nil || len(projects) != 0 {
		t.Errorf("empty list = %v, %v", projects, err)
	}
	add(t, s, "OLD", "old")
	add(t, s, "NEW", "new")
	// A later event, dated by hand so the test doesn't depend on speed.
	if _, err := s.db.Exec(`INSERT INTO events (project_id, actor, subject, subject_id, action, at)
		SELECT id, 'me', 'project', id, 'changed', '2999-01-01T00:00:00.000Z' FROM projects WHERE key = 'OLD'`); err != nil {
		t.Fatal(err)
	}
	projects, err := s.Projects()
	if err != nil || len(projects) != 2 || projects[0].Key != "OLD" {
		t.Errorf("order = %+v, %v", projects, err)
	}
}
