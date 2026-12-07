package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

func (h *AuthHTTPHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверно введены данные"})
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, common.InvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверная почта или пароль"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутреняя ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": token})

}
