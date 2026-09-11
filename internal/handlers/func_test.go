package handlers

import (
	"context"
	"errors"
	"log/slog"
	"testing"
)

func TestFunc(t *testing.T) {
	want := errors.New("handled")
	called := false
	handler := NewFunc(func(context.Context, slog.Record) error {
		called = true
		return want
	})

	if err := handler.Handle(context.Background(), slog.Record{}); !errors.Is(err, want) {
		t.Fatalf("Handle() error = %v, want %v", err, want)
	}
	if !called {
		t.Fatal("function was not called")
	}
}
