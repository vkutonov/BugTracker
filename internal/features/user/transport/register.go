package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
)

// @Summary Зарегистрировать пользователя
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body RegisterRequest true "Данные регистрации"
// @Success 201 {object} object{access_token=string}
// @Header 201 {string} Set-Cookie "HttpOnly-cookie refresh_token"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 409 {object} object{errors=string} "Почта уже зарегистрирована"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/register [post]
func (h *AuthHTTPHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверно введены данные"})
		return
	}

	tokens, err := h.authService.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if errors.Is(err, common.ErrEmailTaken) {
		c.JSON(http.StatusConflict, gin.H{"errors": "Данная почта уже зарегистрирована"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	writeAuthTokens(c, http.StatusCreated, tokens)
}
