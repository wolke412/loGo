package handlers

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"regexp"

	"github.com/wolke412/paint"
)

// Regex to match ANSI escape codes.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripAnsi(input string) string {
	return ansiEscape.ReplaceAllString(input, "")
}

type CustomHandler struct {
	w io.Writer

	// Indicates whether this stream should accept ANSI colors.
	useColor bool
}

func NewCustom(w io.Writer, useColor bool) *CustomHandler {
	return &CustomHandler{w: w, useColor: useColor}
}

func (h *CustomHandler) Enabled(_ context.Context, level slog.Level) bool {
	return true
}

func (h *CustomHandler) Handle(_ context.Context, r slog.Record) error {
	ts := r.Time.Format("2006-01-02 15:04:05.000") // Custom timestamp format
	level := r.Level.String()
	msg := r.Message

	// Strip incoming color if any
	if !h.useColor {
		msg = stripAnsi(msg)
	}

	attrs := ""

	r.Attrs(func(a slog.Attr) bool {
		key := (a.Key)
		val := (fmt.Sprint(a.Value))

		if !h.useColor {
			key = stripAnsi(key)
			val = stripAnsi(val)
		}

		attrs += fmt.Sprintf(" %s=%v", key, val)
		return true
	})

	levelStr := level
	if h.useColor {
		FG := paint.WHITE
		BG := paint.NOCOLOR
		if level == "ERROR" {
			FG = paint.RED
		}
		if level == "WARN" {
			FG = paint.YELLOW
		}
		if level == "INFO" {
			FG = paint.CYAN
		}
		levelStr = paint.Both(FG, BG, level)
	}

	_, err := fmt.Fprintf(h.w, "[%s] %s %s%s\n", ts, levelStr, msg, attrs)
	return err
}

// WithAttrs ignores structured nesting for simplicity.
func (h *CustomHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

// WithGroup ignores grouping for simplicity.
func (h *CustomHandler) WithGroup(name string) slog.Handler {
	return h
}
