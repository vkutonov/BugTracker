package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

// @Summary Войти в систему
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body LoginRequest true "Данные входа"
// @Success 200 {object} object{access_token=string}
// @Header 200 {string} Set-Cookie "HttpOnly-cookie refresh_token"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Неверная почта или пароль"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/login [post]
func (h *AuthHTTPHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверно введены данные"})
		return
	}

	tokens, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, common.InvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверная почта или пароль"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутреняя ошибка сервера"})
		return
	}

	writeAuthTokens(c, http.StatusOK, tokens)

}
