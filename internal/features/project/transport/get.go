package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Получить проект
// @Tags Projects
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта" Format(uuid)
// @Success 200 {object} projectResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 404 {object} object{error=string} "Проект не найден или недоступен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects/{id} [get]
func (h *ProjectHTTPHandler) GetProject(c *gin.Context) {
	projectID, userID, ok := projectRequestIDs(c)

	if !ok {
		return
	}

	project, err := h.projectService.GetProject(c.Request.Context(), projectID, userID)
	if err != nil {
		writeProjectError(c, err)
		return
	}

	c.JSON(http.StatusOK, toResponse(project))

}

func projectRequestIDs(c *gin.Context) (projectID, userID uuid.UUID, ok bool) {
	userID, ok = http_request.CurrentUserID(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}

	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return uuid.Nil, uuid.Nil, false
	}

	return projectID, userID, true
}

func writeProjectError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, common.ErrProjectNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, common.ErrProjectForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
