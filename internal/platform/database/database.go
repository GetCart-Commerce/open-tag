// Package database manages PostgreSQL connections for backend processes.
package database

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const checkTimeout = 2 * time.Second

// Connection owns a PostgreSQL connection pool.
type Connection struct {
	pool *pgxpool.Pool
}

// Open configures a pool without requiring the database to be reachable.
func Open(ctx context.Context, connectionURL string) (*Connection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(connectionURL) == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	config, err := pgxpool.ParseConfig(connectionURL)
	if err != nil {
		return nil, errors.New("DATABASE_URL is invalid")
	}
	if config.ConnConfig.ConnectTimeout == 0 {
		config.ConnConfig.ConnectTimeout = checkTimeout
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.New("could not initialize the PostgreSQL pool")
	}
	return &Connection{pool: pool}, nil
}

func (c *Connection) Name() string { return "postgres" }

// Check verifies database connectivity without returning connection details.
func (c *Connection) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	if err := c.pool.Ping(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("PostgreSQL is unavailable")
	}
	return nil
}

// Pool provides access to pgx for parameterized queries or sqlc bindings.
func (c *Connection) Pool() *pgxpool.Pool { return c.pool }

// InTx commits on success and rolls back on error.
func (c *Connection) InTx(ctx context.Context, options pgx.TxOptions, run func(pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, c.pool, options, run)
}

func (c *Connection) Close() error {
	c.pool.Close()
	return nil
}
