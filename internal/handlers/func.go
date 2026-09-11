package handlers

import (
	"context"
	"log/slog"
)

type Func struct {
	handle func(context.Context, slog.Record) error
}

func NewFunc(handle func(context.Context, slog.Record) error) *Func {
	return &Func{handle: handle}
}

func (f *Func) Enabled(context.Context, slog.Level) bool {
	return true
}

func (f *Func) Handle(ctx context.Context, record slog.Record) error {
	return f.handle(ctx, record)
}

func (f *Func) WithAttrs([]slog.Attr) slog.Handler {
	return f
}

func (f *Func) WithGroup(string) slog.Handler {
	return f
}
