package logger

import (
	"context"
	"log/slog"

	"github.com/wolke412/logger/internal/core"
	"github.com/wolke412/logger/internal/handlers"
)

var (
	// logsFolder is the root folder for the dated log structure.
	// If it does not exist, it will be created.
	logsFolder string = "logs"

	// custom set by the user
	additionalHandlers []slog.Handler
)

// registers a handler for Init.
func AlsoHandler(handler slog.Handler) {
	additionalHandlers = append(additionalHandlers, handler)
}

// registers a function for Init.
func AlsoFunc(handle func(context.Context, slog.Record) error) {
	AlsoHandler(handlers.NewFunc(handle))
}

// SetPath sets the root folder for logs.
func SetPath(path string) {
	logsFolder = path
}

func Init() {

	// passes a getter so each daily rotation uses the latest configured path.
	core.Init(
		func() string { return logsFolder },
		additionalHandlers,
	)
}
