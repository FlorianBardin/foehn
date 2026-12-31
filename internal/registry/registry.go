package registry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

// Registry stores deployed apps in a SQLite database.
type Registry struct {
	db *sql.DB
}

var (
	// ErrNameTaken is returned when an app name is already used.
	ErrNameTaken = errors.New("app name already taken")
	// ErrAppNotFound is returned when an app does not exist.
	ErrAppNotFound = errors.New("app not found")
)

// Open opens a SQLite database and creates its apps table if needed.
// It also creates a missing database file, but not its parent directory.
func Open(path string) (*Registry, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS apps (
		name       TEXT PRIMARY KEY,
		repo_url   TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Registry{db: db}, nil
}

// Add saves an app with its name and repository URL.
// It returns [ErrNameTaken] if another app already uses this name.
func (r *Registry) Add(ctx context.Context, name string, url string) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO apps (name, repo_url) VALUES (?, ?) ON CONFLICT(name) DO NOTHING`,
		name, url)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrNameTaken, name)
	}
	return nil
}

// Get returns an app's repository URL from its name.
// It returns [ErrAppNotFound] if no app has this name.
func (r *Registry) Get(ctx context.Context, name string) (string, error) {
	var url string
	err := r.db.QueryRowContext(ctx,
		"SELECT repo_url FROM apps WHERE name = ?",
		name).Scan(&url)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s", ErrAppNotFound, name)
	}
	if err != nil {
		return "", err
	}
	return url, nil
}

// Remove deletes an app by name.
// It returns [ErrAppNotFound] if no app has this name.
func (r *Registry) Remove(ctx context.Context, name string) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM apps WHERE name = ?`,
		name)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrAppNotFound, name)
	}
	return nil
}

// Close closes the database connection.
func (r *Registry) Close() error {
	return r.db.Close()
}
