// Package repo contains PostgreSQL-backed repositories. Every method takes a
// context and uses the shared pgx pool. Business rules live in the service
// layer; repos are thin data access.
package repo

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a lookup matches no row.
var ErrNotFound = errors.New("not found")

// Store aggregates all repositories over a single connection pool.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Pool exposes the underlying pool for transactional operations.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }
