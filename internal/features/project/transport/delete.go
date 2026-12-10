package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Удалить проект
// @Tags Projects
// @Security BearerAuth
// @Param id path string true "UUID проекта" Format(uuid)
// @Success 204 "Проект удалён"
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 404 {object} object{error=string} "Проект не найден или недоступен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects/{id} [delete]
func (h *ProjectHTTPHandler) Delete(c *gin.Context) {
	projectID, userID, ok := projectRequestIDs(c)
	if !ok {
		return
	}

	err := h.projectService.Delete(c.Request.Context(), projectID, userID)
	if err != nil {
		writeProjectError(c, err)
		return
	}

	c.JSON(http.StatusNoContent, http.NoBody)
}
