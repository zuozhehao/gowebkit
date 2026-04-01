package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Logger implements the GORM logger interface using slog.
type Logger struct {
	Level         slog.Level
	SlowThreshold time.Duration
}

// NewLogger returns a GORM-compatible logger backed by slog.
func NewLogger(level slog.Level, slowThreshold time.Duration) *Logger {
	return &Logger{Level: level, SlowThreshold: slowThreshold}
}

func (l *Logger) LogMode(level logger.LogLevel) logger.Interface {
	newLogger := *l
	newLogger.Level = toSlogLevel(level)
	return &newLogger
}

func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	if l.Level <= slog.LevelInfo {
		slog.InfoContext(ctx, fmt.Sprintf(msg, args...))
	}
}

func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	if l.Level <= slog.LevelWarn {
		slog.WarnContext(ctx, fmt.Sprintf(msg, args...))
	}
}

func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	if l.Level <= slog.LevelError {
		slog.ErrorContext(ctx, fmt.Sprintf(msg, args...))
	}
}

// Trace logs SQL execution details including duration and rows affected.
func (l *Logger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.Level > slog.LevelError {
		return
	}

	elapsed := time.Since(begin)
	isErr := err != nil && !errors.Is(err, gorm.ErrRecordNotFound)

	var level slog.Level
	var msg string

	switch {
	case isErr:
		level, msg = slog.LevelError, "database error"
	case l.SlowThreshold > 0 && elapsed > l.SlowThreshold && l.Level <= slog.LevelWarn:
		level, msg = slog.LevelWarn, "slow sql detected"
	case l.Level <= slog.LevelInfo:
		level, msg = slog.LevelInfo, "sql trace"
	default:
		return
	}

	if !slog.Default().Enabled(ctx, level) {
		return
	}

	sql, rows := fc()
	attrs := []slog.Attr{
		slog.Duration("duration", elapsed),
		slog.Int64("rows", rows),
		slog.String("sql", sql),
	}

	if isErr {
		attrs = append(attrs, slog.Any("error", err))
	}

	slog.LogAttrs(ctx, level, msg, attrs...)
}

func toSlogLevel(level logger.LogLevel) slog.Level {
	switch level {
	case logger.Info:
		return slog.LevelInfo
	case logger.Warn:
		return slog.LevelWarn
	case logger.Error:
		return slog.LevelError
	default:
		return slog.LevelError + 1
	}
}
