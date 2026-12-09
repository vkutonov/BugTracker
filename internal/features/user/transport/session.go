package transport

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
	"github.com/vkutonov/BugTracker/internal/core/domain"
)

const refreshCookie = "refresh_token"

func setRefreshCookie(c *gin.Context, value string, expires time.Time, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/api/v1/auth",
		Expires:  expires,
		MaxAge:   maxAge,
		HttpOnly: true,
	})
}

func writeAuthTokens(c *gin.Context, status int, tokens domain.AuthTokens) {
	setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt, 0)
	c.JSON(status, gin.H{"access_token": tokens.AccessToken})
}

func (h *AuthHTTPHandler) Refresh(c *gin.Context) {
	refresh, err := c.Cookie(refreshCookie)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	tokens, err := h.authService.Refresh(c.Request.Context(), refresh)
	if errors.Is(err, common.ErrUnauthorized) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	writeAuthTokens(c, http.StatusOK, tokens)
}

func (h *AuthHTTPHandler) Logout(c *gin.Context) {
	refresh, err := c.Cookie(refreshCookie)
	if err == nil && refresh != "" {
		if err := h.authService.Logout(c.Request.Context(), refresh); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	setRefreshCookie(c, "", time.Time{}, -1)
	c.Status(http.StatusNoContent)
}
