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

// @Summary Обновить токены сессии
// @Description Принимает HttpOnly-cookie refresh_token, выданную при входе или регистрации.
// @Tags Auth
// @Produce json
// @Success 200 {object} object{access_token=string}
// @Header 200 {string} Set-Cookie "Обновлённая HttpOnly-cookie refresh_token"
// @Failure 401 {object} object{error=string} "Refresh-cookie отсутствует или недействительна"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/refresh [post]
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

// @Summary Завершить сессию
// @Description Завершает сессию по cookie refresh_token. Запрос без cookie также возвращает 204.
// @Tags Auth
// @Success 204 "Сессия завершена"
// @Header 204 {string} Set-Cookie "Удаление cookie refresh_token"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/logout [post]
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
