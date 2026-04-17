package logger

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	"golang.org/x/term"
	"gopkg.in/natefinch/lumberjack.v2"
)

// multiHandler fans out log records to multiple slog.Handler instances.
type multiHandler struct {
	handlers []slog.Handler
}

func (m *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		handlers[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: handlers}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	handlers := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		handlers[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: handlers}
}

func NewLogger(isProd bool) *slog.Logger {
	var handler slog.Handler

	if isProd {
		// Production: JSON only → rotating file
		rotatingFile := &lumberjack.Logger{
			Filename:   "logs/app.log",
			MaxSize:    10,   // MB per file before rotation
			MaxBackups: 5,    // keep last 5 rotated files
			MaxAge:     30,   // delete files older than 30 days
			Compress:   true, // gzip rotated files
		}
		handler = slog.NewJSONHandler(rotatingFile, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		// Dev: colored tint → stdout, JSON → rotating file
		rotatingFile := &lumberjack.Logger{
			Filename:   "logs/app.log",
			MaxSize:    5,
			MaxBackups: 3,
			MaxAge:     7,
			Compress:   false,
		}

		colorHandler := tint.NewHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.Kitchen,
			NoColor:    !term.IsTerminal(int(os.Stdout.Fd())), // auto-detect Git Bash / CI
		})

		jsonHandler := slog.NewJSONHandler(rotatingFile, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})

		handler = &multiHandler{
			handlers: []slog.Handler{colorHandler, jsonHandler},
		}
	}

	return slog.New(handler)
}
