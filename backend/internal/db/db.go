package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps a Postgres connection pool. It is safe to use a nil-pool Store —
// every method will return ErrNoStore so callers can run without a database
// (handy for local dev and the initial Render deploy before Postgres is wired
// up).
type Store struct {
	pool *pgxpool.Pool
}

var ErrNoStore = errors.New("db: not configured")

func New(databaseURL string) (*Store, error) {
	if databaseURL == "" {
		return &Store{}, ErrNoStore
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return &Store{}, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return &Store{}, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	if s == nil || s.pool == nil {
		return
	}
	s.pool.Close()
}

// Pool exposes the underlying pool for query code in sibling packages.
// Returns nil if the store was created without a DATABASE_URL.
func (s *Store) Pool() *pgxpool.Pool {
	if s == nil {
		return nil
	}
	return s.pool
}
