package handlers

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestCustomHandlerWithoutColor(t *testing.T) {
	var output bytes.Buffer
	handler := NewCustom(&output, false)
	record := slog.NewRecord(
		time.Date(2026, time.January, 2, 3, 4, 5, 6_000_000, time.UTC),
		slog.LevelInfo,
		"\x1b[31mhello\x1b[0m",
		0,
	)
	record.AddAttrs(slog.String("key", "\x1b[32mvalue\x1b[0m"))

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	want := "[2026-01-02 03:04:05.006] INFO hello key=value\n"
	if got := output.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestCustomHandlerWithColor(t *testing.T) {
	var output bytes.Buffer
	handler := NewCustom(&output, true)
	record := slog.NewRecord(time.Time{}, slog.LevelWarn, "warning", 0)

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if !ansiEscape.MatchString(output.String()) {
		t.Fatalf("output does not contain ANSI color: %q", output.String())
	}
	if got, want := stripAnsi(output.String()), "[0001-01-01 00:00:00.000] WARN warning\n"; got != want {
		t.Fatalf("stripped output = %q, want %q", got, want)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestCustomHandlerReturnsWriterError(t *testing.T) {
	want := errors.New("write failed")
	handler := NewCustom(errorWriter{err: want}, false)
	record := slog.NewRecord(time.Time{}, slog.LevelInfo, "message", 0)

	if err := handler.Handle(context.Background(), record); !errors.Is(err, want) {
		t.Fatalf("Handle() error = %v, want %v", err, want)
	}
}
