package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// contents reads every row of every table, to compare two databases.
func contents(t *testing.T, s *Store) string {
	t.Helper()
	var all strings.Builder
	tables := must(s.db.Query("SELECT name FROM sqlite_schema WHERE type = 'table' ORDER BY name"))(t)
	var names []string
	for tables.Next() {
		var name string
		if err := tables.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	for _, name := range names {
		rows := must(s.db.Query("SELECT * FROM " + name + " ORDER BY 1, 2"))(t)
		columns := must(rows.Columns())(t)
		for rows.Next() {
			values, into := make([]any, len(columns)), make([]any, len(columns))
			for i := range values {
				into[i] = &values[i]
			}
			if err := rows.Scan(into...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(&all, name, values)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	return all.String()
}

func TestBackupAndRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tmb.db")
	s := must(Open(path))(t)
	t.Cleanup(func() { s.Close() })
	add(t, s, "TMB", "track-my-builds")
	for _, n := range []NewItem{
		{Type: "epic", Title: "The MVP"}, {Type: "story", Parent: "TMB-1", Title: "Run a project"},
		{Type: "feature", Parent: "TMB-2", Title: "Build the plan"}, {Type: "task", Parent: "TMB-3", Title: "First"},
	} {
		must(s.AddItem("TMB", n))(t)
	}
	must(s.LogEffort("TMB-4", EffortText{Who: "me", Time: "45m"}))(t)
	must(s.AddComment("TMB-4", "me", "Worth keeping"))(t)

	// The program is running, and its newest changes are still in the second file.
	if _, err := os.Stat(path + "-wal"); err != nil {
		t.Fatalf("this test needs the second file: %v", err)
	}
	original := contents(t, s)
	copied := must(Backup(path))(t)
	if filepath.Dir(copied) != BackupFolder(path) {
		t.Errorf("backup is in %s", copied)
	}

	// Something happens after the backup.
	add(t, s, "LATER", "Later")
	later := contents(t, s)
	if later == original {
		t.Fatal("contents does not see a change")
	}

	if _, err := Restore(path, copied); err == nil || !strings.Contains(err.Error(), "still running") {
		t.Errorf("restoring while it runs: %v", err)
	}
	if contents(t, s) != later {
		t.Error("the refused restore changed the data")
	}
	if files := must(os.ReadDir(BackupFolder(path)))(t); len(files) != 1 {
		t.Errorf("the refused restore left a copy: %v", files)
	}
	s.Close()

	saved := must(Restore(path, copied))(t)
	s = must(Open(path))(t)
	if got := contents(t, s); got != original {
		t.Errorf("restored data differs:\n%s\nwant:\n%s", got, original)
	}
	// History still can't be changed, so the guards were restored too.
	if _, err := s.db.Exec("DELETE FROM events"); err == nil {
		t.Error("the restored history can be deleted")
	}
	s.Close()

	// A restore by mistake can be undone.
	must(Restore(path, saved))(t)
	s = must(Open(path))(t)
	if contents(t, s) != later {
		t.Error("what was there before the restore is not in the saved copy")
	}
	if _, err := os.Stat(path + ".restoring"); err == nil {
		t.Error("a half-finished file was left behind")
	}
}

func TestRestoreRefusesOtherFiles(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "tmb.db")
	s := must(Open(path))(t)
	add(t, s, "TMB", "track-my-builds")
	before := contents(t, s)
	s.Close()

	text := filepath.Join(folder, "notes.db")
	if err := os.WriteFile(text, []byte(strings.Repeat("These are only notes. ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(folder, "empty.db")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	newer := filepath.Join(folder, "newer.db")
	n := must(Open(newer))(t)
	if _, err := n.db.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	n.Close()

	for from, want := range map[string]string{
		text: "could not read", empty: "not a backup", newer: "newer version", filepath.Join(folder, "gone.db"): "could not find",
	} {
		if _, err := Restore(path, from); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", filepath.Base(from), err, want)
		}
	}
	s = must(Open(path))(t)
	defer s.Close()
	if contents(t, s) != before {
		t.Error("a refused restore changed the data")
	}
}

func TestRestoreOnANewComputer(t *testing.T) {
	old := filepath.Join(t.TempDir(), "tmb.db")
	s := must(Open(old))(t)
	add(t, s, "TMB", "track-my-builds")
	s.Close()
	copied := must(Backup(old))(t)

	path := filepath.Join(t.TempDir(), "new", "tmb.db")
	if saved := must(Restore(path, copied))(t); saved != "" {
		t.Errorf("nothing was there, but it saved %s", saved)
	}
	s = must(Open(path))(t)
	defer s.Close()
	must(s.Project("TMB"))(t)
}

func TestBackupMistakes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tmb.db")
	if _, err := Backup(path); err == nil || !strings.Contains(err.Error(), "no data") {
		t.Errorf("without data: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a backup created an empty database")
	}
	s := must(Open(path))(t)
	s.Close()
	now := time.Now()
	first, second := must(backup(path, "", now))(t), must(backup(path, "", now))(t)
	if first == second || !exists(first) || !exists(second) {
		t.Errorf("two backups in one second: %s and %s", first, second)
	}
}
