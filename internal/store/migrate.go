package store

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
)

// migrate runs the SQL files this database hasn't had yet, in name order.
// SQLite keeps a number for us, user_version: how many files have been run.
func migrate(db *sql.DB, files fs.FS) error {
	names, err := fs.Glob(files, "*.sql") // sorted by name
	if err != nil {
		return err
	}

	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(names) {
		return errors.New("it was made by a newer version of track-my-builds")
	}

	for i := version; i < len(names); i++ {
		script, err := fs.ReadFile(files, names[i])
		if err != nil {
			return err
		}
		// The change and the new number are saved together, so a failure
		// leaves the database exactly as it was.
		err = inTransaction(db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(string(script)); err != nil {
				return err
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("%s: %w", names[i], err)
		}
	}
	return nil
}
