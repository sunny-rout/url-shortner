package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sunny-rout/url-shortner/go/observability"
	"go.uber.org/zap"
)

// RequestLogger logs every request with Zap — structured JSON in prod.
func RequestLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Generate unique request ID — trace requests across logs
		requestID := uuid.New().String()
		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)

		c.Next() // process request

		duration := time.Since(start)
		status := c.Writer.Status()

		// Structured log — every field is queryable in log aggregators
		logger.Info("request",
			zap.String("request_id", requestID),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
		)
	}
}

// MetricsMiddleware records Prometheus metrics for every request.
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath() // e.g. "/api/v1/shorten" not "/api/v1/shorten?foo=bar"
		if path == "" {
			path = "unknown"
		}

		c.Next()

		duration := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", c.Writer.Status())

		// Record request count
		observability.HTTPRequestsTotal.WithLabelValues(
			c.Request.Method, path, status,
		).Inc()

		// Record latency
		observability.HTTPRequestDuration.WithLabelValues(
			c.Request.Method, path,
		).Observe(duration)
	}
}
