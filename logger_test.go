package logger

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestAlsoHandler(t *testing.T) {
	previous := additionalHandlers
	additionalHandlers = nil
	t.Cleanup(func() { additionalHandlers = previous })

	handler := slog.NewTextHandler(io.Discard, nil)
	AlsoHandler(handler)

	if len(additionalHandlers) != 1 || additionalHandlers[0] != handler {
		t.Fatal("handler was not registered")
	}
}

func TestAlsoFunc(t *testing.T) {
	previous := additionalHandlers
	additionalHandlers = nil
	t.Cleanup(func() { additionalHandlers = previous })

	called := false
	AlsoFunc(func(context.Context, slog.Record) error {
		called = true
		return nil
	})

	if len(additionalHandlers) != 1 {
		t.Fatalf("registered handlers = %d, want 1", len(additionalHandlers))
	}

	additionalHandlers[0].Handle(context.Background(), slog.Record{})
	if !called {
		t.Fatal("registered function was not called")
	}
}

func TestAlsoFuncWithSlog(t *testing.T) {
	previous := additionalHandlers
	additionalHandlers = nil
	t.Cleanup(func() { additionalHandlers = previous })

	received := ""
	AlsoFunc(func(_ context.Context, r slog.Record) error {
		received = r.Message
		return nil
	})

	if len(additionalHandlers) != 1 {
		t.Fatalf("registered handlers = %d, want 1", len(additionalHandlers))
	}

	testLog := "testLog"
	slog.Info(testLog)

	if strings.HasSuffix(received, testLog) {
		t.Fatal("registered function was not called")
	}
}
