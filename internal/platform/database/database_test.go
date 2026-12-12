package database

import (
	"context"
	"errors"
	"testing"
)

func TestOpenValidatesConfiguration(t *testing.T) {
	for _, test := range []struct {
		url     string
		message string
	}{
		{"", "DATABASE_URL is required"},
		{"postgres://fixture:example@localhost:invalid", "DATABASE_URL is invalid"},
	} {
		_, err := Open(context.Background(), test.url)
		if err == nil || err.Error() != test.message {
			t.Fatalf("expected %q, got %v", test.message, err)
		}
	}
}

func TestOpenIsLazyAndCheckHonorsCancellation(t *testing.T) {
	conn, err := Open(context.Background(), "postgres://fixture:example@127.0.0.1:1/open_tag")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := conn.Check(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
