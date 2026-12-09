package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить список своих проектов
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Success 200 {array} projectResponse
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects [get]
func (h *ProjectHTTPHandler) ListMyUser(c *gin.Context) {
	userID, ok := http_request.CurrentUserID(c)
	if !ok {
		return
	}

	projects, err := h.projectService.ListByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	response := make([]projectResponse, 0, len(projects))

	for _, project := range projects {
		response = append(response, toResponse(project))
	}

	c.JSON(http.StatusOK, response)
}
