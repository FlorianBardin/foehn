package registry

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Registry struct {
	db *sql.DB
}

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
		return fmt.Errorf("app name already taken: %s", name)
	}
	return nil
}
