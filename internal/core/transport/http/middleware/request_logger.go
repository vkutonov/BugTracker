package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/logger"
	"go.uber.org/zap"
)

func RequestLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestID := uuid.NewString()

		c.Header("X-Request-ID", requestID)

		requestLog := log.With(
			zap.String("request_id", requestID),
			zap.String("request_method", c.Request.Method),
			zap.String("route", c.FullPath()),
		)

		ctx := logger.ToContext(c.Request.Context(), requestLog)
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		requestLog = logger.FromContext(c.Request.Context())

		requestLog.Info(
			"HTTP request completed",
			zap.Int("status", c.Writer.Status()),
			zap.Int64("durations_ms", int64(time.Since(start).Milliseconds())),
		)

	}
}
