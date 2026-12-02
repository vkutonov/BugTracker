package transport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *ProjectHTTPHandler) ListMyUser(c *gin.Context) {
	userID, ok := currentUserID(c)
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
