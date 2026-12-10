package transport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vkutonov/BugTracker/internal/core/common"
	http_request "github.com/vkutonov/BugTracker/internal/core/transport/http/request"
)

// @Summary Создать проект
// @Tags Projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body createRequest true "Данные проекта"
// @Success 201 {object} projectResponse
// @Failure 400 {object} object{error=string} "Некорректный запрос"
// @Failure 401 {object} object{error=string} "Требуется авторизация"
// @Failure 409 {object} object{error=string} "Код проекта уже занят"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /projects [post]
func (h *ProjectHTTPHandler) CreateProject(c *gin.Context) {
	userID, ok := http_request.CurrentUserID(c)

	if !ok {
		return
	}

	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project data"})
		return
	}

	project, err := h.projectService.CreateProject(c.Request.Context(), userID, req.Code, req.Name, &req.Description)
	if errors.Is(err, common.ErrProjectCodeExists) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, toResponse(*project))
}
