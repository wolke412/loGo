package core

import (
	"context"
	"io"
	"log"
	"log/slog"
	"testing"

	"github.com/wolke412/logger/internal/handlers"
)

func TestAdditionalHandlerReceivesLogAndSlog(t *testing.T) {
	previousLogger := slog.Default()
	previousWriter := log.Writer()
	previousFlags := log.Flags()
	previousPrefix := log.Prefix()

	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
		log.SetOutput(previousWriter)
		log.SetFlags(previousFlags)
		log.SetPrefix(previousPrefix)
	})

	var calls int
	additional := handlers.NewFunc(func(context.Context, slog.Record) error {
		calls++
		return nil
	})

	setLoggerCallbacks(io.Discard, []slog.Handler{additional})

	log.Print("from log")
	slog.Info("from slog")

	if calls != 2 {
		t.Fatalf("handler called %d times, want 2", calls)
	}
}
