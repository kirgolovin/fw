package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const HeaderTraceID = "X-Request-Id"
const TraceID = "trace_id"

func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		ctx := otel.GetTextMapPropagator().Extract(
			c.Request.Context(),
			propagation.HeaderCarrier(c.Request.Header),
		)

		tracer := otel.Tracer("http")
		spanName := c.FullPath()
		if spanName == "" {
			spanName = "HTTP " + c.Request.Method
		}

		ctx, span := tracer.Start(
			ctx,
			c.Request.Method+" "+spanName,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.method", c.Request.Method),
				attribute.String("http.url", c.Request.URL.String()),
				attribute.String("http.target", c.Request.URL.Path),
				attribute.String("http.host", c.Request.Host),
				attribute.String("http.scheme", c.Request.URL.Scheme),
				attribute.String("http.user_agent", c.Request.UserAgent()),
				attribute.String("http.flavor", c.Request.Proto),
				attribute.String("net.host.ip", c.ClientIP()),
			),
		)
		defer span.End()
		// Сохраняем span в контексте Gin для доступа в обработчиках
		c.Set("currentSpan", span)

		// Store trace ID in context and response headers
		traceID := span.SpanContext().TraceID().String()
		c.Set(TraceID, traceID)
		c.Header(HeaderTraceID, traceID)
		// Inject tracing context
		otel.GetTextMapPropagator().Inject(
			ctx,
			propagation.HeaderCarrier(c.Writer.Header()),
		)

		// Continue processing
		c.Request = c.Request.WithContext(ctx)
		c.Next()

		// Set additional attributes after request processing
		status := c.Writer.Status()
		span.SetAttributes(
			attribute.Int("http.status_code", status),
			attribute.Int("http.response_size", c.Writer.Size()),
			attribute.Float64("http.latency_ms", float64(time.Since(startTime).Milliseconds())),
			attribute.String("trace_id", traceID),
		)

		// Record errors
		if len(c.Errors) > 0 {
			span.SetStatus(codes.Error, "request failed")
			for _, err := range c.Errors {
				span.RecordError(err.Err)
			}
		} else if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, "server error")
		} else if status >= http.StatusBadRequest {
			span.SetStatus(codes.Error, "client error")
		}
	}
}
