package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Backup copies the database at path into the backups folder next to it, and
// returns the new file. It is safe while the program is running: SQLite makes
// the copy, so it holds every saved change and no half-written one. Copying
// the file by hand can miss the newest changes, which are in a second file.
func Backup(path string) (string, error) {
	return backup(path, "", time.Now())
}

func backup(path, note string, now time.Time) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("there is no data to back up yet: %w", err)
	}
	folder := BackupFolder(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", fmt.Errorf("could not create the backup folder: %w", err)
	}
	name := strings.TrimSuffix(filepath.Base(path), ".db") + now.Format("-2006-01-02-150405") + note
	to := filepath.Join(folder, name+".db")
	for i := 2; exists(to); i++ { // another one in the same second
		to = filepath.Join(folder, fmt.Sprintf("%s-%d.db", name, i))
	}
	if err := copyDatabase(path, to); err != nil {
		return "", fmt.Errorf("could not back up: %w", err)
	}
	return to, nil
}

// BackupFolder is where the backups of the database at path are kept.
func BackupFolder(path string) string {
	return filepath.Join(filepath.Dir(path), "backups")
}

// Restore replaces the database at path with a backup. What was there is
// backed up first, and that file is returned: empty if there was nothing. The
// program must not be running on this database.
func Restore(path, from string) (saved string, err error) {
	if _, err := os.Stat(from); err != nil {
		return "", fmt.Errorf("could not find the backup: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("could not create the database folder: %w", err)
	}

	// Everything is prepared and checked in a second file. Until the last step,
	// a failure leaves the present data as it was.
	ready := path + ".restoring"
	if err := os.Remove(ready); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	defer os.Remove(ready) // does nothing once it has been renamed
	if err := copyDatabase(from, ready); err != nil {
		return "", fmt.Errorf("could not read the backup: %w", err)
	}
	if err := checkCopy(ready); err != nil {
		return "", err
	}

	if exists(path) {
		if err := checkUnused(path); err != nil {
			return "", err
		}
		if saved, err = backup(path, "-before-restore", time.Now()); err != nil {
			return "", err
		}
	}
	if err := os.Rename(ready, path); err != nil {
		return "", fmt.Errorf("could not replace the data (is track-my-builds still running?): %w", err)
	}
	return saved, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// checkUnused makes sure that no program has the database open. SQLite moves
// its second file into the first and removes it when the last program lets go.
// If it is still there after we let go, someone else is using it.
func checkUnused(path string) error {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	var tables int
	err = db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&tables)
	db.Close()
	if err != nil {
		return fmt.Errorf("could not read the present data: %w", err)
	}
	if exists(path + "-wal") {
		return errors.New("track-my-builds is still running. Stop it with Ctrl+C, then restore again")
	}
	return nil
}

// checkCopy makes sure that a file is a sound database of this program, and
// brings an older one up to date.
func checkCopy(path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	var tables int
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("could not check the backup: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("the backup is damaged: %s", result)
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name IN ('projects', 'items', 'events')").Scan(&tables); err != nil {
		return err
	}
	if tables != 3 {
		return errors.New("that file is not a backup of track-my-builds")
	}
	db.Close()

	data, err := Open(path)
	if err != nil {
		return err
	}
	return data.Close()
}

// copyDatabase writes a complete copy of a database to a new file.
func copyDatabase(from, to string) error {
	db, err := sql.Open("sqlite", from+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec("VACUUM INTO ?", to)
	return err
}
