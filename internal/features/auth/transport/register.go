package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

func (h *AuthHTTPHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверно введены данные"})
		return
	}

	token, err := h.authService.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if errors.Is(err, common.ErrEmailTaken) {
		c.JSON(http.StatusConflict, gin.H{"errors": "Данная почта уже зарегистрирована"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"access_token": token})
}
