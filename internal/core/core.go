package core

import (
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/wolke412/logger/internal/filesystem"
	"github.com/wolke412/logger/internal/handlers"
)

var logFiles filesystem.DailyLog

// creates today's log file, configures logging, and block on daily rotation.
// This function is intended to be ran by a goroutine.
func Init(logsFolder func() string, additionalHandlers []slog.Handler) {
	setHandlers := func(file io.Writer) {
		setLoggerCallbacks(file, additionalHandlers)
	}

	logFiles.Open(logsFolder(), setHandlers)

	logFiles.RotateDaily(logsFolder, setHandlers)

	defer logFiles.Close()
}

func setLoggerCallbacks(file io.Writer, additionalHandlers []slog.Handler) {
	consoleHandler := handlers.NewCustom(os.Stdout, true)
	fileHandler := handlers.NewCustom(file, false)
	allHandlers := []slog.Handler{consoleHandler, fileHandler}
	allHandlers = append(allHandlers, additionalHandlers...)
	multiHandler := handlers.NewMulti(allHandlers...)
	handler := slog.New(multiHandler)

	log.SetOutput(io.Discard)
	slog.SetDefault(handler)
}
