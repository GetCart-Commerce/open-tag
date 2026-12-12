package cache

import (
	"context"
	"errors"
	"testing"
)

func TestConnectValidatesConfiguration(t *testing.T) {
	for _, test := range []struct {
		url     string
		message string
	}{
		{"", "REDIS_URL is required"},
		{"redis://fixture:example@localhost/unparseable", "REDIS_URL is invalid"},
	} {
		_, err := Connect(context.Background(), test.url)
		if err == nil || err.Error() != test.message {
			t.Fatalf("expected %q, got %v", test.message, err)
		}
	}
}

func TestConnectIsLazyAndCheckHonorsCancellation(t *testing.T) {
	conn, err := Connect(context.Background(), "redis://127.0.0.1:1/0")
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
