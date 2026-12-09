package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить профиль текущего пользователя
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} domain.UserView
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 404 {object} object{error=string} "Пользователь не найден"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /me [get]
func (h *AuthHTTPHandler) Me(c *gin.Context) {
	userID, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	user, err := h.authService.FindByID(c.Request.Context(), userID)
	if errors.Is(err, common.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, user)
}
