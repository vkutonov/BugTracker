package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/auth"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/logger"
	"go.uber.org/zap"
)

func JwtAuthMiddleware(m *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": common.ErrUnauthorized.Error()},
			)
			return
		}

		claims, err := m.ParseToken(parts[1])
		if err != nil || claims.UserID == "" {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": common.ErrUnauthorized.Error()},
			)
			return
		}

		c.Set("x-user-id", claims.UserID)

		ctx := c.Request.Context()

		log := logger.FromContext(ctx).With(
			zap.String("user_id", claims.UserID),
		)

		ctx = logger.ToContext(ctx, log)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
