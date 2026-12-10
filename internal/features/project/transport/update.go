package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Изменить проект
// @Tags Projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "UUID проекта" Format(uuid)
// @Param body body updateProjectRequest true "Новое название или описание"
// @Success 200 {object} projectResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 404 {object} object{error=string} "Проект не найден или недоступен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects/{id} [patch]
func (h *ProjectHTTPHandler) Update(
	c *gin.Context,
) {
	projectID, userID, ok := projectRequestIDs(c)
	if !ok {
		return
	}

	var req updateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project data"})
		return
	}
	if req.Name == nil && req.Description == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide name or description"})
		return
	}

	project, err := h.projectService.Update(
		c.Request.Context(), projectID, userID, req.Name, req.Description,
	)
	if err != nil {
		writeProjectError(c, err)
		return
	}

	c.JSON(http.StatusOK, toResponse(project))
}
