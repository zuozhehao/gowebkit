package logger

import (
	"log/slog"
	"os"
	"path/filepath"
)

// New returns a Logger multiplexing the provided handlers.
// It falls back to a stdout TextHandler if none are provided.
func New(handlers ...slog.Handler) *slog.Logger {
	if len(handlers) == 0 {
		return slog.New(NewTextHandler(slog.LevelInfo))
	}
	return slog.New(slog.NewMultiHandler(handlers...))
}

// NewTextHandler returns a TextHandler writing to os.Stdout
// with base source file paths.
func NewTextHandler(level slog.Level) slog.Handler {
	return slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				if src, ok := a.Value.Any().(*slog.Source); ok {
					// Return a new Source to prevent mutating the shared record pointer.
					return slog.Any(a.Key, &slog.Source{
						Function: src.Function,
						File:     filepath.Base(src.File),
						Line:     src.Line,
					})
				}
			}
			return a
		},
	})
}
