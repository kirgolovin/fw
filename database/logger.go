package database

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm/logger"
)

type SlogGormLogger struct {
	*slog.Logger
}

func (l SlogGormLogger) LogMode(level logger.LogLevel) logger.Interface {
	return l
}

func (l SlogGormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Info(msg, data...)
}

func (l SlogGormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Warn(msg, data...)
}

func (l SlogGormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.Logger.Error(msg, data...)
}

func (l SlogGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if !l.Logger.Enabled(ctx, slog.LevelDebug) {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	if err != nil {
		l.Logger.ErrorContext(ctx, "gorm trace",
			"error", err,
			"elapsed", elapsed.String(),
			"sql", sql,
			"rows", rows,
		)

		return
	}

	l.Logger.DebugContext(ctx, "gorm trace",
		"elapsed", elapsed.String(),
		"sql", sql,
		"rows", rows,
	)
}
