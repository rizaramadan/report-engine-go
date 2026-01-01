package middleware

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/trace"
)

// LoggerMiddleware creates a middleware that logs HTTP requests with trace correlation
func LoggerMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Get trace ID from context
			span := trace.SpanFromContext(c.Request().Context())
			traceID := span.SpanContext().TraceID().String()

			// Log request
			slog.InfoContext(c.Request().Context(),
				"request_received",
				slog.String("trace_id", traceID),
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.String("remote_ip", c.RealIP()),
			)

			// Call next handler
			err := next(c)

			// Log response
			duration := time.Since(start)
			slog.InfoContext(c.Request().Context(),
				"request_completed",
				slog.String("trace_id", traceID),
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.Int("status", c.Response().Status),
				slog.Duration("duration", duration),
			)

			return err
		}
	}
}

