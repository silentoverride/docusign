package main

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB is an interface for database operations, allowing for mocking.
type DB interface {
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

// PgxPoolWrapper is a wrapper for *pgxpool.Pool that implements the DB interface.
type PgxPoolWrapper struct {
	*pgxpool.Pool
}

// NewPgxPoolWrapper creates a new PgxPoolWrapper.
func NewPgxPoolWrapper(pool *pgxpool.Pool) *PgxPoolWrapper {
	return &PgxPoolWrapper{Pool: pool}
}
