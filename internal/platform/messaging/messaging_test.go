package messaging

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
		{"", "NATS_URL is required"},
		{"nats://fixture:example@localhost:invalid", "NATS_URL is invalid"},
		{"https://fixture:example@localhost:4222", "NATS_URL has an unsupported scheme"},
	} {
		_, err := Connect(context.Background(), test.url)
		if err == nil || err.Error() != test.message {
			t.Fatalf("expected %q, got %v", test.message, err)
		}
	}
}

func TestConnectHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Connect(ctx, "nats://127.0.0.1:4222")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
