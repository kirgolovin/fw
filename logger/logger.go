package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/kirgolovin/fw/utils"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func SetupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}

// WithTrace добавляет trace_id из контекста к slog.Logger
func WithTrace(ctx context.Context, log *slog.Logger) *slog.Logger {
	traceID := utils.GetReqID(ctx)
	return log.With(
		slog.String("trace_id", traceID),
	)
}
