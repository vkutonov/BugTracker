package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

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
