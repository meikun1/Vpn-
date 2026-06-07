// Package store wires up the PostgreSQL pool, Redis client, and migrations.
package store

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgres creates and verifies a pgx connection pool.
func NewPostgres(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}

// MigrateUp applies all *.up.sql migrations from fsys that have not yet been
// applied, tracking applied versions in a schema_migrations table.
func MigrateUp(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) (applied []string, err error) {
	if _, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return nil, fmt.Errorf("ensure schema_migrations: %w", err)
	}

	done := map[string]bool{}
	rows, err := pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var v string
		if err = rows.Scan(&v); err != nil {
			rows.Close()
			return nil, err
		}
		done[v] = true
	}
	rows.Close()

	versions, err := upMigrations(fsys)
	if err != nil {
		return nil, err
	}

	for _, v := range versions {
		if done[v.version] {
			continue
		}
		sqlBytes, rerr := fs.ReadFile(fsys, v.file)
		if rerr != nil {
			return applied, rerr
		}
		tx, terr := pool.Begin(ctx)
		if terr != nil {
			return applied, terr
		}
		if _, eerr := tx.Exec(ctx, string(sqlBytes)); eerr != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("apply %s: %w", v.file, eerr)
		}
		if _, eerr := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, v.version); eerr != nil {
			_ = tx.Rollback(ctx)
			return applied, eerr
		}
		if cerr := tx.Commit(ctx); cerr != nil {
			return applied, cerr
		}
		applied = append(applied, v.version)
	}
	return applied, nil
}

type migration struct {
	version string
	file    string
}

func upMigrations(fsys fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []migration
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		version := strings.TrimSuffix(name, ".up.sql")
		out = append(out, migration{version: version, file: name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	return out, nil
}
