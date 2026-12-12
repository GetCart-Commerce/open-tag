// Package cache manages Redis connections for backend processes.
package cache

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const checkTimeout = 2 * time.Second

// Connection owns a Redis client.
type Connection struct {
	client *redis.Client
}

// Connect configures a Redis client without requiring the server to be reachable.
func Connect(ctx context.Context, connectionURL string) (*Connection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(connectionURL) == "" {
		return nil, errors.New("REDIS_URL is required")
	}
	options, err := redis.ParseURL(connectionURL)
	if err != nil {
		return nil, errors.New("REDIS_URL is invalid")
	}
	options.ContextTimeoutEnabled = true
	return &Connection{client: redis.NewClient(options)}, nil
}

func (c *Connection) Name() string { return "redis" }

// Check verifies Redis connectivity without returning connection details.
func (c *Connection) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	if err := c.client.Ping(ctx).Err(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("redis is unavailable")
	}
	return nil
}

// Client provides context-aware Redis operations.
func (c *Connection) Client() *redis.Client { return c.client }

func (c *Connection) Close() error { return c.client.Close() }
