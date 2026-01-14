package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

func NewSQLite() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:app.db?_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := runMigrations(db); err != nil {
		return nil, err
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	files, err := os.ReadDir("internal/db/migrations")
	if err != nil {
		return err
	}

	for _, f := range files {
		content, err := os.ReadFile("internal/db/migrations/" + f.Name())
		if err != nil {
			return err
		}

		if _, err := db.Exec(string(content)); err != nil {
			return err
		}
	}

	return nil
}
