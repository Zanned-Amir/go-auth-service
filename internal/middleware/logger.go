package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		// choose log level based on status code
		switch {
		case status >= 500:
			log.Error("request",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"status", status,
				"latency_ms", latency.Milliseconds(),
				"client_ip", c.ClientIP(),
			)
		case status >= 400:
			log.Warn("request",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"status", status,
				"latency_ms", latency.Milliseconds(),
				"client_ip", c.ClientIP(),
			)
		default:
			log.Info("request",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"status", status,
				"latency_ms", latency.Milliseconds(),
				"client_ip", c.ClientIP(),
			)
		}
	}
}
