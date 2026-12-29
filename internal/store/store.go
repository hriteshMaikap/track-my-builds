// Package store is the only part of the program that talks to the database.
package store

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // teaches database/sql how to use SQLite
)

// The SQL files are packed into the program when it is built.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store holds the open database.
type Store struct {
	db *sql.DB
}

// Open opens the database at path, creating it if needed, and brings its
// structure up to date.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("could not create the database folder: %w", err)
	}

	// foreign_keys: SQLite ignores links between tables unless told otherwise.
	// journal_mode(WAL): reading doesn't have to wait for writing.
	// busy_timeout: wait up to 5 seconds for another writer before giving up.
	// _txlock: a transaction reserves its turn to write when it begins.
	settings := "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_txlock=immediate"
	db, err := sql.Open("sqlite", path+settings)
	if err != nil {
		return nil, fmt.Errorf("could not open the database: %w", err)
	}

	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(db, files); err != nil {
		db.Close()
		return nil, fmt.Errorf("could not prepare the database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// inTransaction runs work so that either all of its changes are saved or none.
func inTransaction(db *sql.DB, work func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing once Commit has succeeded

	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit()
}
