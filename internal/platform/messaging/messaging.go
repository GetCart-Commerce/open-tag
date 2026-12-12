// Package messaging manages JetStream connections for backend processes.
package messaging

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	checkTimeout = 2 * time.Second
	drainTimeout = 4 * time.Second
)

// Connection owns the NATS connection and its JetStream client.
type Connection struct {
	conn      *nats.Conn
	stream    jetstream.JetStream
	closed    <-chan struct{}
	closeOnce sync.Once
	closeErr  error
}

// Connect validates the URL and allows reconnection if NATS is temporarily unavailable.
func Connect(ctx context.Context, connectionURL string) (*Connection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if connectionURL == "" {
		return nil, errors.New("NATS_URL is required")
	}
	endpoint, err := url.Parse(connectionURL)
	if err != nil || endpoint.Hostname() == "" {
		return nil, errors.New("NATS_URL is invalid")
	}
	switch endpoint.Scheme {
	case "nats", "tls", "ws", "wss":
	default:
		return nil, errors.New("NATS_URL has an unsupported scheme")
	}

	timeout := checkTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = min(timeout, time.Until(deadline))
		if timeout <= 0 {
			return nil, context.DeadlineExceeded
		}
	}
	closed := make(chan struct{})
	conn, err := nats.Connect(connectionURL,
		nats.Timeout(timeout),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.DrainTimeout(drainTimeout),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }),
	)
	if err != nil {
		return nil, errors.New("could not initialize the NATS client")
	}
	if err := ctx.Err(); err != nil {
		conn.Close()
		return nil, err
	}
	stream, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, errors.New("could not initialize the JetStream client")
	}
	return &Connection{conn: conn, stream: stream, closed: closed}, nil
}

func (c *Connection) Name() string { return "nats" }

// Check verifies JetStream availability for the configured account.
func (c *Connection) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.conn.IsConnected() {
		return errors.New("NATS is disconnected")
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	if _, err := c.stream.AccountInfo(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("JetStream is unavailable")
	}
	return nil
}

// JetStream provides access to context-aware JetStream operations.
func (c *Connection) JetStream() jetstream.JetStream { return c.stream }

// Close drains a connected client and closes a disconnected client immediately.
func (c *Connection) Close() error {
	c.closeOnce.Do(func() {
		if !c.conn.IsConnected() {
			c.conn.Close()
			return
		}
		if err := c.conn.Drain(); err != nil {
			c.conn.Close()
			if !errors.Is(err, nats.ErrConnectionClosed) {
				c.closeErr = errors.New("could not drain the NATS connection")
			}
			return
		}
		timer := time.NewTimer(drainTimeout + time.Second)
		defer timer.Stop()
		select {
		case <-c.closed:
		case <-timer.C:
			c.conn.Close()
			c.closeErr = errors.New("NATS connection drain timed out")
		}
	})
	return c.closeErr
}
