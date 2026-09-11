package handlers

import (
	"context"
	"errors"
	"log/slog"
	"testing"
)

type handlerStub struct {
	handleErr   error
	handleCalls int
}

func (h *handlerStub) Enabled(context.Context, slog.Level) bool {
	return true
}

func (h *handlerStub) Handle(context.Context, slog.Record) error {
	h.handleCalls++
	return h.handleErr
}

func (h *handlerStub) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *handlerStub) WithGroup(string) slog.Handler {
	return h
}

func TestMultiHandlerCallsEveryHandlerAndReturnsLastError(t *testing.T) {
	firstErr := errors.New("first")
	lastErr := errors.New("last")
	first := &handlerStub{handleErr: firstErr}
	middle := &handlerStub{}
	last := &handlerStub{handleErr: lastErr}
	handler := NewMulti(first, middle, last)

	err := handler.Handle(context.Background(), slog.Record{})

	if !errors.Is(err, lastErr) {
		t.Fatalf("Handle() error = %v, want %v", err, lastErr)
	}
	for i, child := range []*handlerStub{first, middle, last} {
		if child.handleCalls != 1 {
			t.Fatalf("handler %d calls = %d, want 1", i, child.handleCalls)
		}
	}
}
