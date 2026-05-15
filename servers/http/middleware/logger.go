package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kirgolovin/fw/logger"
	"github.com/kirgolovin/fw/utils"
)

func RequestLoggingMiddleware(log *slog.Logger) func(ctx *gin.Context) {
	log.Info("logger middleware enabled")

	return func(ctx *gin.Context) {
		// enrich логгер контекстом middleware
		log := log.With(
			slog.String("component", "middleware/logger"),
		)
		t := time.Now()

		traceID := utils.GetReqID(ctx)

		// Enriched structured logging с trace_id и всеми параметрами
		entry := logger.WithTrace(ctx.Request.Context(), log).With(
			slog.String("method", ctx.Request.Method),
			slog.String("path", ctx.Request.URL.Path),
			slog.String("remote_addr", ctx.Request.RemoteAddr),
			slog.String("user_agent", ctx.Request.UserAgent()),
			slog.String("real_ip", ctx.RemoteIP()),
			slog.String("query_params", ctx.Request.URL.RawQuery),
			slog.String("trace_id", traceID),
		)

		ctx.Next()

		if ctx.Writer.Status() >= 400 {
			errMsg := ctx.Errors.ByType(gin.ErrorTypePrivate).String()
			if errMsg == "" {
				errMsg = http.StatusText(ctx.Writer.Status())
			}
		}

		entry.Info("request completed",
			slog.Int("status", ctx.Writer.Status()),
			slog.String("duration", time.Since(t).String()),
		)
	}
}
